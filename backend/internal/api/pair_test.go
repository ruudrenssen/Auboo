package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

// fakePlayer is an App or Device as it will talk to the service: no cookies,
// only its own token once paired.
type fakePlayer struct {
	e          *authEnv
	deviceCode string
	userCode   string
	token      string
}

func (e *authEnv) startPairing(name, kind string, hasScreen bool) *fakePlayer {
	e.t.Helper()
	code, body := e.call(&http.Client{}, "POST", "/pair", map[string]any{"name": name, "kind": kind, "hasScreen": hasScreen})
	if code != 201 {
		e.t.Fatalf("start pairing: %d %v", code, body)
	}
	if body["interval"] != float64(5) || body["expiresIn"] != float64(600) ||
		body["verificationUriComplete"] != "/pair?code="+body["userCode"].(string) {
		e.t.Fatalf("pairing reply: %v", body)
	}
	return &fakePlayer{e: e, deviceCode: body["deviceCode"].(string), userCode: body["userCode"].(string)}
}

// poll asks once whether the Pairing was confirmed, and keeps the token if so.
func (p *fakePlayer) poll() int {
	p.e.t.Helper()
	code, body := p.e.call(&http.Client{}, "POST", "/pair/token", map[string]string{"deviceCode": p.deviceCode})
	if code == 200 {
		p.token = body["token"].(string)
	}
	return code
}

// get calls the API with the Player's token.
func (p *fakePlayer) get(path string) int {
	req, _ := http.NewRequest("GET", p.e.srv.URL+Prefix+path, nil)
	req.Header.Set("Authorization", "Bearer "+p.token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		p.e.t.Fatal(err)
	}
	res.Body.Close()
	return res.StatusCode
}

func (p *fakePlayer) post(path string, body any) int {
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", p.e.srv.URL+Prefix+path, bytes.NewReader(b))
	req.Header.Set("Authorization", "Bearer "+p.token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		p.e.t.Fatal(err)
	}
	res.Body.Close()
	return res.StatusCode
}

func (e *authEnv) players(c *http.Client) []map[string]any {
	e.t.Helper()
	_, body := e.call(c, "GET", "/players", nil)
	var out []map[string]any
	for _, p := range body["players"].([]any) {
		out = append(out, p.(map[string]any))
	}
	return out
}

func TestPairAppWithCode(t *testing.T) {
	e := newAuthEnv(t)
	rudy := e.client()
	e.call(rudy, "POST", "/setup", credentials{"Rudy", "correct horse"})

	app := e.startPairing("Rudy's phone", "app", true)
	if code := app.poll(); code != 202 {
		t.Fatalf("poll before confirming: %d", code)
	}
	if code, _ := e.call(e.client(), "POST", "/pair/confirm", map[string]string{"userCode": app.userCode}); code != 401 {
		t.Fatalf("confirm without signing in: %d", code)
	}
	if code, _ := e.call(rudy, "POST", "/pair/confirm", map[string]string{"userCode": "BCDF-GHJK"}); code != 404 {
		t.Fatalf("wrong code: %d", code)
	}
	// Typed in lower case without the dash still works.
	typed := strings.ToLower(strings.ReplaceAll(app.userCode, "-", " "))
	if code, body := e.call(rudy, "POST", "/pair/confirm", map[string]string{"userCode": typed}); code != 200 || body["name"] != "Rudy's phone" {
		t.Fatalf("confirm: %d %v", code, body)
	}
	if code, _ := e.call(rudy, "POST", "/pair/confirm", map[string]string{"userCode": app.userCode}); code != 404 {
		t.Fatalf("confirm twice: %d", code)
	}

	// Polling too fast is refused; after the interval the App gets its token.
	if code := app.poll(); code != 429 {
		t.Fatalf("fast poll: %d", code)
	}
	e.clock = e.clock.Add(5 * time.Second)
	if code := app.poll(); code != 200 || app.token == "" {
		t.Fatalf("poll after confirming: %d", code)
	}
	if code := app.get("/me"); code != 200 {
		t.Fatalf("App token on /me: %d", code)
	}
	if code := app.get("/libraries"); code != 200 {
		t.Fatalf("App token on /libraries: %d", code)
	}
	// The token is handed out once.
	e.clock = e.clock.Add(5 * time.Second)
	if code := app.poll(); code != 410 {
		t.Fatalf("poll after pairing: %d", code)
	}
	// A Paired Player can't confirm other Players.
	other := e.startPairing("Tablet", "app", true)
	if code := app.post("/pair/confirm", map[string]string{"userCode": other.userCode}); code != 403 {
		t.Fatalf("App confirming: %d", code)
	}

	// Your Players: the App and this browser.
	ps := e.players(rudy)
	if len(ps) != 2 {
		t.Fatalf("players: %v", ps)
	}
	var appID, browserID string
	for _, p := range ps {
		switch p["kind"] {
		case "app":
			appID = p["id"].(string)
		case "browser":
			browserID = p["id"].(string)
			if p["current"] != true {
				t.Fatalf("this browser not marked current: %v", p)
			}
		}
	}
	if code, _ := e.call(rudy, "PATCH", "/players/"+appID, map[string]string{"name": "Phone"}); code != 204 {
		t.Fatalf("rename: %d", code)
	}
	if code, _ := e.call(rudy, "PATCH", "/players/"+browserID, map[string]string{"name": "x"}); code != 404 {
		t.Fatalf("rename a browser: %d", code)
	}

	// Another Listener can't see or Unpair Rudy's Players.
	e.call(rudy, "POST", "/listeners", map[string]any{"name": "Kid", "password": "kid-password"})
	kid := e.client()
	e.call(kid, "POST", "/session", credentials{"Kid", "kid-password"})
	if len(e.players(kid)) != 1 {
		t.Fatalf("Kid sees: %v", e.players(kid))
	}
	if code, _ := e.call(kid, "DELETE", "/players/"+appID, nil); code != 404 {
		t.Fatalf("Kid unpairing Rudy's App: %d", code)
	}

	// Unpairing cancels only the App's access.
	if code, _ := e.call(rudy, "DELETE", "/players/"+appID, nil); code != 204 {
		t.Fatalf("unpair: %d", code)
	}
	if code := app.get("/me"); code != 401 {
		t.Fatalf("App after Unpairing: %d", code)
	}
	if code, _ := e.call(rudy, "GET", "/me", nil); code != 200 {
		t.Fatalf("browser after Unpairing the App: %d", code)
	}
}

func TestPairDeviceWithoutScreen(t *testing.T) {
	e := newAuthEnv(t)
	rudy := e.client()
	e.call(rudy, "POST", "/setup", credentials{"Rudy", "correct horse"})

	e.startPairing("Phone", "app", true) // has a screen: never listed as waiting nearby
	dev := e.startPairing("Auboo e-paper 3F2A", "device", false)

	_, body := e.call(rudy, "GET", "/pair/waiting", nil)
	waiting := body["waiting"].([]any)
	if len(waiting) != 1 || waiting[0].(map[string]any)["name"] != "Auboo e-paper 3F2A" {
		t.Fatalf("waiting: %v", body)
	}
	id := waiting[0].(map[string]any)["id"].(string)
	if code, _ := e.call(e.client(), "GET", "/pair/waiting", nil); code != 401 {
		t.Fatalf("waiting list without signing in: %d", code)
	}

	if code, _ := e.call(rudy, "POST", "/pair/confirm", map[string]string{"requestId": id, "name": "Kitchen"}); code != 200 {
		t.Fatalf("confirm: %d", code)
	}
	if _, body := e.call(rudy, "GET", "/pair/waiting", nil); len(body["waiting"].([]any)) != 0 {
		t.Fatalf("still waiting after confirm: %v", body)
	}
	if code := dev.poll(); code != 200 {
		t.Fatalf("device poll: %d", code)
	}
	ps := e.players(rudy)
	found := false
	for _, p := range ps {
		found = found || (p["kind"] == "device" && p["name"] == "Kitchen")
	}
	if !found {
		t.Fatalf("players: %v", ps)
	}

	// A Device signing out Unpairs itself.
	req, _ := http.NewRequest("DELETE", e.srv.URL+Prefix+"/session", nil)
	req.Header.Set("Authorization", "Bearer "+dev.token)
	res, _ := http.DefaultClient.Do(req)
	res.Body.Close()
	if code := dev.get("/me"); res.StatusCode != 204 || code != 401 {
		t.Fatalf("device sign out: %d, then %d", res.StatusCode, code)
	}
}

func TestPairingExpires(t *testing.T) {
	e := newAuthEnv(t)
	rudy := e.client()
	e.call(rudy, "POST", "/setup", credentials{"Rudy", "correct horse"})
	dev := e.startPairing("Old device", "device", false)

	// After 5 minutes it is no longer waiting nearby, but its code still works.
	e.clock = e.clock.Add(5*time.Minute + time.Second)
	if _, body := e.call(rudy, "GET", "/pair/waiting", nil); len(body["waiting"].([]any)) != 0 {
		t.Fatalf("waiting after 5 min: %v", body)
	}
	// After 10 minutes the request is gone.
	e.clock = e.clock.Add(5 * time.Minute)
	if code, _ := e.call(rudy, "POST", "/pair/confirm", map[string]string{"userCode": dev.userCode}); code != 404 {
		t.Fatalf("confirm expired: %d", code)
	}
	if code := dev.poll(); code != 410 {
		t.Fatalf("poll expired: %d", code)
	}
}

func TestPairingInput(t *testing.T) {
	e := newAuthEnv(t)
	c := &http.Client{}
	for _, body := range []map[string]any{
		{"name": "", "kind": "app"},
		{"name": "Phone", "kind": "toaster"},
		{"name": strings.Repeat("x", 41), "kind": "app"},
	} {
		if code, _ := e.call(c, "POST", "/pair", body); code != 400 {
			t.Errorf("POST /pair %v: %d", body, code)
		}
	}
	if code, _ := e.call(c, "POST", "/pair/token", map[string]string{"deviceCode": "nope"}); code != 410 {
		t.Errorf("unknown device code: %d", code)
	}
}

func TestSignOutAnotherBrowser(t *testing.T) {
	e := newAuthEnv(t)
	laptop, phone := e.client(), e.client()
	e.call(laptop, "POST", "/setup", credentials{"Rudy", "correct horse"})
	e.call(phone, "POST", "/session", credentials{"Rudy", "correct horse"})
	var phoneID string
	for _, p := range e.players(laptop) {
		if p["current"] != true {
			phoneID = p["id"].(string)
		}
	}
	if code, _ := e.call(laptop, "DELETE", "/players/"+phoneID, nil); code != 204 {
		t.Fatalf("sign out phone: %d", code)
	}
	if code, _ := e.call(phone, "GET", "/me", nil); code != 401 {
		t.Fatalf("phone still signed in: %d", code)
	}
	if code, _ := e.call(laptop, "GET", "/me", nil); code != 200 {
		t.Fatalf("laptop signed out: %d", code)
	}
}

func TestBrowserName(t *testing.T) {
	for ua, want := range map[string]string{
		"Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1": "Safari on iPhone",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36 Edg/131.0":                   "Edge on Windows",
		"Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Mobile Safari/537.36":                                "Chrome on Android",
		"curl/8.0": "Browser",
	} {
		if got := browserName(ua); got != want {
			t.Errorf("%q: %q, want %q", ua, got, want)
		}
	}
}
