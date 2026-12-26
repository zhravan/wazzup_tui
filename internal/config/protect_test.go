package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSessionSealRoundTripAndPermissions(t *testing.T) {
	dir := t.TempDir()
	if err := EnsurePrivateDir(dir); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0700 {
		t.Fatalf("expected data dir mode 0700, got %o", info.Mode().Perm())
	}
	key, err := SessionKey(dir)
	if err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dir, "whatsapp-session.db")
	if err = os.WriteFile(dbPath, []byte("sqlite-session"), 0644); err != nil {
		t.Fatal(err)
	}
	if err = SealSession(dbPath, key); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(dbPath); !os.IsNotExist(err) {
		t.Fatal("expected the plaintext session database to be removed after sealing")
	}
	encInfo, err := os.Stat(dbPath + ".enc")
	if err != nil {
		t.Fatal(err)
	}
	if encInfo.Mode().Perm() != 0600 {
		t.Fatalf("expected encrypted session mode 0600, got %o", encInfo.Mode().Perm())
	}
	if err = UnsealSession(dbPath, key); err != nil {
		t.Fatal(err)
	}
	plain, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(plain) != "sqlite-session" {
		t.Fatalf("expected decrypted session contents, got %q", plain)
	}
	dbInfo, err := os.Stat(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if dbInfo.Mode().Perm() != 0600 {
		t.Fatalf("expected unsealed session mode 0600, got %o", dbInfo.Mode().Perm())
	}
}
