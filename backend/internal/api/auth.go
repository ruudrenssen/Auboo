package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/ruudrenssen/auboo/backend/internal/store"
)

// SessionCookie is the name of the Web Player's Session cookie (ADR 0006).
const SessionCookie = "auboo_session"

const (
	// SessionLifetime is how long a Session lasts without use.
	SessionLifetime = 90 * 24 * time.Hour
	// sessionRenewAfter is how often a used Session's expiry is moved forward.
	sessionRenewAfter = 24 * time.Hour
	// playerTouchAfter is how often a Paired Player's "last used" time is updated.
	playerTouchAfter = 10 * time.Minute
	// MinPasswordLength and MaxPasswordBytes bound new passwords. bcrypt only reads 72 bytes.
	MinPasswordLength = 8
	MaxPasswordBytes  = 72
	maxNameLength     = 40
)

// HashPassword hashes a password for storage.
func HashPassword(password string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(h), err
}

// dummyHash is compared against when a name is unknown, so a wrong name and a
// wrong password take the same time.
var dummyHash, _ = HashPassword("auboo-dummy-password")

func checkPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// NewToken returns a random token and the hash that is stored for it.
func NewToken() (token, hash string) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand never fails on supported platforms
	}
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, HashToken(token)
}

// HashToken is how a token is looked up: only its SHA-256 is stored.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func validatePassword(p string) string {
	switch {
	case utf8.RuneCountInString(p) < MinPasswordLength:
		return "The password needs at least 8 characters"
	case len(p) > MaxPasswordBytes:
		return "The password can be at most 72 bytes"
	}
	return ""
}

func validateName(n string) string {
	switch {
	case n == "":
		return "A name is needed"
	case utf8.RuneCountInString(n) > maxNameLength:
		return "The name can be at most 40 characters"
	case strings.ContainsFunc(n, func(r rune) bool { return r < 0x20 || r == 0x7f }):
		return "The name can't hold control characters"
	}
	return ""
}

type ctxKey int

const listenerKey ctxKey = 0

// caller is who made a request: a Listener, through a Session (a Web Player)
// or through a Paired Player's token.
type caller struct {
	Listener store.Listener
	Session  store.Session // empty for a Paired Player
	Player   *store.Player // nil for a Session
}

func callerFrom(ctx context.Context) (caller, bool) {
	c, ok := ctx.Value(listenerKey).(caller)
	return c, ok
}

// requestToken returns the Session token from the Authorization header or the cookie.
func requestToken(r *http.Request) string {
	if h := r.Header.Get("Authorization"); h != "" {
		if t, ok := strings.CutPrefix(h, "Bearer "); ok {
			return strings.TrimSpace(t)
		}
		return ""
	}
	if c, err := r.Cookie(SessionCookie); err == nil {
		return c.Value
	}
	return ""
}

func (s *Server) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// authenticate looks up the caller of a request, renewing its Session when due.
func (s *Server) authenticate(w http.ResponseWriter, r *http.Request) (caller, bool) {
	tok := requestToken(r)
	if tok == "" {
		return caller{}, false
	}
	now := s.now()
	hash := HashToken(tok)
	sess, l, err := s.Store.SessionListener(r.Context(), hash, now)
	if errors.Is(err, store.ErrNotFound) {
		return s.authenticatePlayer(r, hash, now)
	}
	if err != nil {
		s.logger().Error("look up session", "err", err)
		return caller{}, false
	}
	if now.Sub(sess.LastUsedAt) >= sessionRenewAfter {
		sess.LastUsedAt, sess.ExpiresAt = now, now.Add(SessionLifetime)
		if err := s.Store.TouchSession(r.Context(), sess.TokenHash, sess.LastUsedAt, sess.ExpiresAt); err != nil {
			s.logger().Error("renew session", "err", err)
		} else if r.Header.Get("Authorization") == "" {
			setSessionCookie(w, r, tok, sess.ExpiresAt)
		}
	}
	return caller{Listener: l, Session: sess}, true
}

// authenticatePlayer looks up a Paired Player's token (ADR 0003).
func (s *Server) authenticatePlayer(r *http.Request, hash string, now time.Time) (caller, bool) {
	p, l, err := s.Store.PlayerListener(r.Context(), hash)
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			s.logger().Error("look up player", "err", err)
		}
		return caller{}, false
	}
	if now.Sub(p.LastUsedAt) >= playerTouchAfter {
		p.LastUsedAt = now
		if err := s.Store.TouchPlayer(r.Context(), p.ID, now); err != nil {
			s.logger().Error("touch player", "err", err)
		}
	}
	return caller{Listener: l, Player: &p}, true
}

// signedIn wraps a handler that needs a signed-in Listener.
func (s *Server) signedIn(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, ok := s.authenticate(w, r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "unauthorized", "Sign in first")
			return
		}
		h(w, r.WithContext(context.WithValue(r.Context(), listenerKey, c)))
	}
}

// adminOnly wraps a handler that only an Admin may use.
func (s *Server) adminOnly(h http.HandlerFunc) http.HandlerFunc {
	return s.signedIn(func(w http.ResponseWriter, r *http.Request) {
		if c, _ := callerFrom(r.Context()); !c.Listener.Admin {
			writeError(w, http.StatusForbidden, "forbidden", "Only an Admin can do this")
			return
		}
		h(w, r)
	})
}

// sameSite rejects state-changing requests that a browser marks as coming from
// another site. The SameSite cookie already blocks most of them; this covers
// older browsers that send Sec-Fetch-Site but treat SameSite loosely.
func sameSite(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			writeError(w, http.StatusForbidden, "cross_site", "Requests from other sites are not allowed")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func setSessionCookie(w http.ResponseWriter, r *http.Request, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookie,
		Value:    token,
		Path:     Prefix,
		Expires:  expires,
		MaxAge:   int(time.Until(expires).Seconds()),
		HttpOnly: true,
		Secure:   isHTTPS(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func clearSessionCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: SessionCookie, Value: "", Path: Prefix, MaxAge: -1,
		HttpOnly: true, Secure: isHTTPS(r), SameSite: http.SameSiteLaxMode})
}

// isHTTPS reports whether the browser reached the Web Player over HTTPS, also
// behind a reverse proxy such as Caddy.
func isHTTPS(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

// clientIP is the address of the browser. Behind Caddy, it is the last entry
// Caddy added to X-Forwarded-For; the service itself is not published.
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[len(parts)-1])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// signInLimiter slows down password guessing: after 10 failed sign-ins from one
// address within 15 minutes, that address must wait.
type signInLimiter struct {
	mu       sync.Mutex
	failures map[string][]time.Time
}

const (
	signInWindow   = 15 * time.Minute
	signInMaxFails = 10
)

func (l *signInLimiter) recent(ip string, now time.Time) []time.Time {
	kept := l.failures[ip][:0]
	for _, t := range l.failures[ip] {
		if now.Sub(t) < signInWindow {
			kept = append(kept, t)
		}
	}
	if len(kept) == 0 {
		delete(l.failures, ip)
	} else {
		l.failures[ip] = kept
	}
	return kept
}

func (l *signInLimiter) blocked(ip string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.failures == nil {
		return false
	}
	return len(l.recent(ip, now)) >= signInMaxFails
}

func (l *signInLimiter) fail(ip string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.failures == nil {
		l.failures = map[string][]time.Time{}
	}
	l.failures[ip] = append(l.recent(ip, now), now)
}

func (l *signInLimiter) reset(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.failures, ip)
}
