package api

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestProgressFollowsTheListener(t *testing.T) {
	s, _ := newTestAPI(t)
	e := &authEnv{t: t, db: s.Store, clock: time.Now()}
	s.Now = func() time.Time { return e.clock }
	e.srv = httptest.NewServer(s.Handler())
	t.Cleanup(e.srv.Close)

	laptop, phone := e.client(), e.client()
	e.call(laptop, "POST", "/setup", credentials{"Rudy", "correct horse"})
	e.call(phone, "POST", "/session", credentials{"Rudy", "correct horse"})

	_, body := e.call(laptop, "GET", "/libraries", nil)
	var fiction string
	for _, l := range body["libraries"].([]any) {
		if m := l.(map[string]any); m["name"] == "Fiction" {
			fiction = m["id"].(string)
		}
	}
	_, page := e.call(laptop, "GET", "/libraries/"+fiction+"/audiobooks?q=dune", nil)
	dune := page["audiobooks"].([]any)[0].(map[string]any)["id"].(string)
	_, page = e.call(laptop, "GET", "/libraries/"+fiction+"/audiobooks?q=colour", nil)
	colour := page["audiobooks"].([]any)[0].(map[string]any)["id"].(string)
	path := "/audiobooks/" + dune + "/progress"

	if _, body := e.call(laptop, "GET", path, nil); body["progress"] != nil {
		t.Fatalf("before any save: %v", body)
	}
	if _, body := e.call(laptop, "GET", "/me/continue", nil); len(body["audiobooks"].([]any)) != 0 {
		t.Fatalf("continue before any save: %v", body)
	}

	// Saved on the laptop, read on the phone.
	t1 := e.clock.Add(-time.Minute).UTC().Truncate(time.Millisecond)
	if code, body := e.call(laptop, "PUT", path, map[string]any{"track": 1, "position": 0.5, "savedAt": t1}); code != 200 {
		t.Fatalf("save: %d %v", code, body)
	}
	_, body = e.call(phone, "GET", path, nil)
	p := body["progress"].(map[string]any)
	if p["track"] != float64(1) || p["position"] != 0.5 || p["savedAt"] != t1.Format(time.RFC3339Nano) {
		t.Fatalf("on the phone: %v", p)
	}

	// An older save from a Player that was offline doesn't win.
	_, body = e.call(phone, "PUT", path, map[string]any{"track": 0, "position": 0.2, "savedAt": t1.Add(-time.Second)})
	if p := body["progress"].(map[string]any); p["track"] != float64(1) {
		t.Fatalf("older save won: %v", p)
	}
	// A save from the future counts as now.
	_, body = e.call(phone, "PUT", path, map[string]any{"track": 0, "position": 0.7, "savedAt": e.clock.Add(time.Hour)})
	if p := body["progress"].(map[string]any); p["position"] != 0.7 || p["savedAt"] != e.clock.UTC().Truncate(time.Millisecond).Format(time.RFC3339Nano) {
		t.Fatalf("future save: %v", p)
	}

	for _, bad := range []map[string]any{{"track": 9, "position": 0}, {"track": 0, "position": -1}} {
		if code, _ := e.call(phone, "PUT", path, bad); code != 400 {
			t.Errorf("save %v: %d", bad, code)
		}
	}

	// Continue listening: most recent first; finished Audiobooks drop out.
	e.clock = e.clock.Add(time.Second)
	e.call(phone, "PUT", "/audiobooks/"+colour+"/progress", map[string]any{"track": 0, "position": 0.5})
	_, body = e.call(laptop, "GET", "/me/continue", nil)
	list := body["audiobooks"].([]any)
	if len(list) != 2 || list[0].(map[string]any)["audiobook"].(map[string]any)["id"] != colour {
		t.Fatalf("continue: %v", body)
	}
	e.clock = e.clock.Add(time.Second)
	e.call(phone, "PUT", "/audiobooks/"+colour+"/progress", map[string]any{"track": 0, "position": 99})
	if _, body := e.call(laptop, "GET", "/me/continue", nil); len(body["audiobooks"].([]any)) != 1 {
		t.Fatalf("finished book still listed: %v", body)
	}

	// Each Listener has their own position, and needs Library Access.
	_, kid := e.call(laptop, "POST", "/listeners", map[string]any{"name": "Kid", "password": "kid-password"})
	kc := e.client()
	e.call(kc, "POST", "/session", credentials{"Kid", "kid-password"})
	if code, _ := e.call(kc, "GET", path, nil); code != 404 {
		t.Fatalf("without Library Access: %d", code)
	}
	e.call(laptop, "PUT", "/listeners/"+kid["id"].(string)+"/access", map[string]any{"allLibraries": true})
	if _, body := e.call(kc, "GET", path, nil); body["progress"] != nil {
		t.Fatalf("Kid sees Rudy's position: %v", body)
	}
	if _, body := e.call(kc, "GET", "/me/continue", nil); len(body["audiobooks"].([]any)) != 0 {
		t.Fatalf("Kid's continue: %v", body)
	}
}
