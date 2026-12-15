package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"math/big"
	"path/filepath"
	"strings"

	"github.com/ruudrenssen/auboo/backend/internal/api"
	"github.com/ruudrenssen/auboo/backend/internal/config"
	"github.com/ruudrenssen/auboo/backend/internal/store"
)

const usage = `Usage:
  auboo                        run the service
  auboo reset-password <name>  give a Listener a new random password and sign them out everywhere`

// command runs a one-off command such as
// docker compose exec service auboo reset-password Rudy (ADR 0005).
func command(args []string, out io.Writer) error {
	switch args[0] {
	case "reset-password":
		if len(args) != 2 {
			return errors.New("reset-password needs the Listener's name\n" + usage)
		}
		cfg, err := config.FromEnv(nil)
		if err != nil {
			return err
		}
		db, err := store.Open(filepath.Join(cfg.DataDir, "auboo.db"))
		if err != nil {
			return err
		}
		defer db.Close()
		password, err := resetPassword(context.Background(), db, args[1])
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "New password for %s: %s\nSign in with it and change it on your account page.\n", args[1], password)
		return nil
	case "help", "-h", "--help":
		fmt.Fprintln(out, usage)
		return nil
	default:
		return fmt.Errorf("unknown command %q\n%s", args[0], usage)
	}
}

func resetPassword(ctx context.Context, db *store.Store, name string) (string, error) {
	l, err := db.ListenerByName(ctx, name)
	if errors.Is(err, store.ErrNotFound) {
		return "", fmt.Errorf("no Listener named %q", name)
	}
	if err != nil {
		return "", err
	}
	password := randomPassword()
	hash, err := api.HashPassword(password)
	if err != nil {
		return "", err
	}
	return password, db.SetPassword(ctx, l.ID, hash, "")
}

// randomPassword returns an easy-to-type password such as "kq7m-x2dp-9vhr".
func randomPassword() string {
	const alphabet = "abcdefghjkmnpqrstuvwxyz23456789" // no look-alikes such as l, 1, o, 0
	var sb strings.Builder
	for i := range 12 {
		if i > 0 && i%4 == 0 {
			sb.WriteByte('-')
		}
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			panic(err)
		}
		sb.WriteByte(alphabet[n.Int64()])
	}
	return sb.String()
}
