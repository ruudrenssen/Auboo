package main

import (
	"context"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/ruudrenssen/auboo/backend/internal/api"
	"github.com/ruudrenssen/auboo/backend/internal/store"
)

func TestResetPassword(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "auboo.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	hash, _ := api.HashPassword("forgotten-password")
	if _, err := db.CreateFirstAdmin(ctx, "Rudy", hash); err != nil {
		t.Fatal(err)
	}
	if _, err := resetPassword(ctx, db, "nobody"); err == nil {
		t.Fatal("reset for an unknown name should fail")
	}
	pw, err := resetPassword(ctx, db, "rudy")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[a-z2-9]{4}-[a-z2-9]{4}-[a-z2-9]{4}$`).MatchString(pw) {
		t.Fatalf("password %q", pw)
	}
	l, _ := db.ListenerByName(ctx, "Rudy")
	if l.PasswordHash == hash {
		t.Fatal("hash unchanged")
	}
}
