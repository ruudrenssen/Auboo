package api

import (
	"crypto/rand"
	"errors"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ruudrenssen/auboo/backend/internal/store"
)

// Pairing follows the OAuth device authorization grant (RFC 8628, ADR 0003):
// an App or Device asks to pair and shows a Pairing Code, a Listener confirms
// it in the Web Player, and the App or Device then collects its own token.
// A Device without a screen is confirmed from the Players waiting nearby (ADR 0007).

const (
	// pairingLifetime is how long a Pairing request can be confirmed.
	pairingLifetime = 10 * time.Minute
	// waitingNearbyFor is how long a screenless Device shows up as waiting nearby.
	waitingNearbyFor = 5 * time.Minute
	// pollInterval is how often a Player may ask whether it was confirmed.
	pollInterval = 5 * time.Second
	// userCodeAlphabet has no vowels (no accidental words) and no look-alikes.
	userCodeAlphabet = "BCDFGHJKLMNPQRSTVWXZ"
)

// newUserCode returns a Pairing Code such as "KDTW-MBQZ".
func newUserCode() string {
	var sb strings.Builder
	for i := range 8 {
		if i == 4 {
			sb.WriteByte('-')
		}
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(userCodeAlphabet))))
		if err != nil {
			panic(err)
		}
		sb.WriteByte(userCodeAlphabet[n.Int64()])
	}
	return sb.String()
}

// normalizeUserCode accepts a typed Pairing Code in any case, with or without the dash or spaces.
func normalizeUserCode(code string) string {
	var sb strings.Builder
	for _, r := range strings.ToUpper(code) {
		if r >= 'A' && r <= 'Z' {
			sb.WriteRune(r)
		}
	}
	c := sb.String()
	if len(c) != 8 {
		return ""
	}
	return c[:4] + "-" + c[4:]
}

// startPairing is called by an App or Device that wants to pair.
func (s *Server) startPairing(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name      string `json:"name"`
		Kind      string `json:"kind"`
		HasScreen *bool  `json:"hasScreen"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	if msg := validateName(body.Name); msg != "" {
		writeError(w, http.StatusBadRequest, "invalid", msg)
		return
	}
	if body.Kind != "app" && body.Kind != "device" {
		writeError(w, http.StatusBadRequest, "invalid", `kind must be "app" or "device"`)
		return
	}
	hasScreen := body.HasScreen == nil || *body.HasScreen
	now := s.now()
	deviceCode, hash := NewToken()
	p := store.PairingRequest{ID: uuid.NewString(), DeviceCodeHash: hash, UserCode: newUserCode(),
		Name: body.Name, Kind: body.Kind, HasScreen: hasScreen, CreatedAt: now, ExpiresAt: now.Add(pairingLifetime)}
	err := s.Store.CreatePairing(r.Context(), p, now)
	if errors.Is(err, store.ErrTooManyPairings) {
		writeError(w, http.StatusTooManyRequests, "too_many_requests", "Too many Players are waiting to pair. Try again in a few minutes.")
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"deviceCode":              deviceCode,
		"userCode":                p.UserCode,
		"verificationUri":         "/pair",
		"verificationUriComplete": "/pair?code=" + p.UserCode,
		"expiresIn":               int(pairingLifetime.Seconds()),
		"interval":                int(pollInterval.Seconds()),
	})
}

// pairingToken is polled by the App or Device until a Listener confirmed it.
func (s *Server) pairingToken(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DeviceCode string `json:"deviceCode"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	now := s.now()
	p, err := s.Store.PairingByDeviceCode(r.Context(), HashToken(body.DeviceCode), now)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusGone, "expired", "This Pairing request expired. Start again.")
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	// Leave a little slack for network jitter.
	if !p.LastPollAt.IsZero() && now.Sub(p.LastPollAt) < pollInterval-time.Second {
		writeError(w, http.StatusTooManyRequests, "slow_down", "Ask at most every 5 seconds")
		return
	}
	if err := s.Store.TouchPairingPoll(r.Context(), p.ID, now); err != nil {
		s.internalError(w, err)
		return
	}
	if p.ListenerID == "" {
		writeJSON(w, http.StatusAccepted, map[string]string{"status": "pending"})
		return
	}
	token, hash := NewToken()
	player := store.Player{ID: store.NewPlayerID(), ListenerID: p.ListenerID, Name: p.Name, Kind: p.Kind,
		TokenHash: hash, CreatedAt: now, LastUsedAt: now}
	if err := s.Store.CompletePairing(r.Context(), p.ID, player); errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusGone, "expired", "This Pairing request expired. Start again.")
		return
	} else if err != nil {
		s.internalError(w, err)
		return
	}
	l, err := s.Store.Listener(r.Context(), p.ListenerID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"token":    token,
		"player":   playerJSON{ID: player.ID, Kind: player.Kind, Name: player.Name, CreatedAt: now, LastUsedAt: now},
		"listener": toListenerJSON(l),
	})
}

type waitingJSON struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
}

// waitingNearby lists Devices without a screen that are waiting to pair (ADR 0007).
func (s *Server) waitingNearby(w http.ResponseWriter, r *http.Request) {
	now := s.now()
	ps, err := s.Store.WaitingPairings(r.Context(), now.Add(-waitingNearbyFor), now)
	if err != nil {
		s.internalError(w, err)
		return
	}
	out := make([]waitingJSON, 0, len(ps))
	for _, p := range ps {
		out = append(out, waitingJSON{ID: p.ID, Name: p.Name, CreatedAt: p.CreatedAt})
	}
	writeJSON(w, http.StatusOK, map[string]any{"waiting": out})
}

// confirmPairing pairs a waiting App or Device to the signed-in Listener, by
// its Pairing Code or, for a Device without a screen, by its request id.
func (s *Server) confirmPairing(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UserCode  string `json:"userCode"`
		RequestID string `json:"requestId"`
		Name      string `json:"name"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	c, _ := callerFrom(r.Context())
	if c.Player != nil {
		writeError(w, http.StatusForbidden, "forbidden", "Confirm Pairing in the Web Player")
		return
	}
	now := s.now()
	var p store.PairingRequest
	var err error
	switch {
	case body.UserCode != "":
		code := normalizeUserCode(body.UserCode)
		if code == "" {
			writeError(w, http.StatusBadRequest, "invalid", "A Pairing Code has 8 letters, such as KDTW-MBQZ")
			return
		}
		p, err = s.Store.PairingByUserCode(r.Context(), code, now)
	case body.RequestID != "":
		var waiting []store.PairingRequest
		waiting, err = s.Store.WaitingPairings(r.Context(), now.Add(-waitingNearbyFor), now)
		if err == nil {
			err = store.ErrNotFound
			for _, wp := range waiting {
				if wp.ID == body.RequestID {
					p, err = wp, nil
				}
			}
		}
	default:
		writeError(w, http.StatusBadRequest, "invalid", "Give a userCode or a requestId")
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "No Player is waiting with that code. Check it, or start Pairing again on the Player.")
		return
	}
	if err != nil {
		s.internalError(w, err)
		return
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		name = p.Name
	} else if msg := validateName(name); msg != "" {
		writeError(w, http.StatusBadRequest, "invalid", msg)
		return
	}
	ok, err := s.Store.ConfirmPairing(r.Context(), p.ID, c.Listener.ID, name, now)
	if err != nil {
		s.internalError(w, err)
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "That Player was just paired or stopped waiting")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"name": name, "kind": p.Kind})
}

// playerJSON is one entry in "Your Players": a Paired Player or a signed-in Web Player.
type playerJSON struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind"` // app, device or browser
	Name       string    `json:"name"`
	Current    bool      `json:"current"`
	CreatedAt  time.Time `json:"createdAt"`
	LastUsedAt time.Time `json:"lastUsedAt"`
}

// listPlayers lists the caller's Paired Players and Sessions together.
func (s *Server) listPlayers(w http.ResponseWriter, r *http.Request) {
	c, _ := callerFrom(r.Context())
	players, err := s.Store.Players(r.Context(), c.Listener.ID)
	if err != nil {
		s.internalError(w, err)
		return
	}
	sessions, err := s.Store.Sessions(r.Context(), c.Listener.ID, s.now())
	if err != nil {
		s.internalError(w, err)
		return
	}
	out := make([]playerJSON, 0, len(players)+len(sessions))
	for _, p := range players {
		out = append(out, playerJSON{ID: p.ID, Kind: p.Kind, Name: p.Name, Current: c.Player != nil && c.Player.ID == p.ID,
			CreatedAt: p.CreatedAt, LastUsedAt: p.LastUsedAt})
	}
	for _, sess := range sessions {
		out = append(out, playerJSON{ID: store.SessionID(sess.TokenHash), Kind: "browser", Name: browserName(sess.UserAgent),
			Current: sess.TokenHash == c.Session.TokenHash, CreatedAt: sess.CreatedAt, LastUsedAt: sess.LastUsedAt})
	}
	writeJSON(w, http.StatusOK, map[string]any{"players": out})
}

// renamePlayer renames one of the caller's Paired Players.
func (s *Server) renamePlayer(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	if msg := validateName(body.Name); msg != "" {
		writeError(w, http.StatusBadRequest, "invalid", msg)
		return
	}
	c, _ := callerFrom(r.Context())
	switch err := s.Store.RenamePlayer(r.Context(), c.Listener.ID, r.PathValue("playerId"), body.Name); {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such Paired Player")
	case err != nil:
		s.internalError(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// removePlayer Unpairs a Paired Player, or signs out a Web Player.
func (s *Server) removePlayer(w http.ResponseWriter, r *http.Request) {
	c, _ := callerFrom(r.Context())
	id := r.PathValue("playerId")
	err := s.Store.DeletePlayer(r.Context(), c.Listener.ID, id)
	if errors.Is(err, store.ErrNotFound) {
		err = s.Store.DeleteSessionByID(r.Context(), c.Listener.ID, id)
		if err == nil && id == store.SessionID(c.Session.TokenHash) {
			clearSessionCookie(w, r)
		}
	}
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such Player")
	case err != nil:
		s.internalError(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// browserName turns a User-Agent into a short name such as "Safari on iPhone".
func browserName(ua string) string {
	browser := "Browser"
	for _, b := range []struct{ token, name string }{
		{"Edg/", "Edge"}, {"Firefox/", "Firefox"}, {"Chrome/", "Chrome"}, {"Safari/", "Safari"},
	} {
		if strings.Contains(ua, b.token) {
			browser = b.name
			break
		}
	}
	for _, o := range []struct{ token, name string }{
		{"iPhone", "iPhone"}, {"iPad", "iPad"}, {"Android", "Android"}, {"Mac OS X", "Mac"},
		{"Windows", "Windows"}, {"CrOS", "Chromebook"}, {"Linux", "Linux"},
	} {
		if strings.Contains(ua, o.token) {
			return browser + " on " + o.name
		}
	}
	return browser
}
