package config

import (
	"testing"
	"time"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestDefaults(t *testing.T) {
	c, err := FromEnv(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{Listen: ":8080", LibraryDir: "/library", DataDir: "/data", ScanInterval: 30 * time.Minute}
	if c != want {
		t.Fatalf("got %+v, want %+v", c, want)
	}
}

func TestOverrides(t *testing.T) {
	c, err := FromEnv(env(map[string]string{
		"AUBOO_LISTEN": ":9000", "AUBOO_LIBRARY_DIR": "/books", "AUBOO_DATA_DIR": "/var/auboo",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if c.Listen != ":9000" || c.LibraryDir != "/books" || c.DataDir != "/var/auboo" {
		t.Fatalf("overrides not applied: %+v", c)
	}
}

func TestSameDirsRejected(t *testing.T) {
	_, err := FromEnv(env(map[string]string{"AUBOO_LIBRARY_DIR": "/x", "AUBOO_DATA_DIR": "/x"}))
	if err == nil {
		t.Fatal("expected an error when library and data dirs are the same")
	}
}

func TestScanInterval(t *testing.T) {
	c, err := FromEnv(env(map[string]string{"AUBOO_SCAN_INTERVAL": "0"}))
	if err != nil || c.ScanInterval != 0 {
		t.Fatalf("got %v, %v", c.ScanInterval, err)
	}
	if _, err := FromEnv(env(map[string]string{"AUBOO_SCAN_INTERVAL": "often"})); err == nil {
		t.Fatal("expected an error for a bad interval")
	}
}
