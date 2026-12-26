package config

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const sessionMagic = "WZENC1"

func EnsurePrivateDir(dir string) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	return os.Chmod(dir, 0700)
}

func RestrictFile(path string) error {
	if path == "" {
		return nil
	}
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return os.Chmod(path, 0600)
}

func RestrictSQLite(path string) error {
	for _, candidate := range []string{path, path + "-wal", path + "-shm"} {
		if err := RestrictFile(candidate); err != nil {
			return err
		}
	}
	return nil
}

func SessionKey(dir string) ([]byte, error) {
	path := filepath.Join(dir, "session.key")
	if data, err := os.ReadFile(path); err == nil {
		if len(data) != 32 {
			return nil, fmt.Errorf("session key is invalid")
		}
		_ = os.Chmod(path, 0600)
		return data, nil
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, key, 0600); err != nil {
		return nil, err
	}
	return key, nil
}

func UnsealSession(dbPath string, key []byte) error {
	if _, err := os.Stat(dbPath); err == nil {
		return RestrictSQLite(dbPath)
	} else if !os.IsNotExist(err) {
		return err
	}
	encPath := dbPath + ".enc"
	blob, err := os.ReadFile(encPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	plain, err := decryptSession(blob, key)
	if err != nil {
		return err
	}
	if err = os.WriteFile(dbPath, plain, 0600); err != nil {
		return err
	}
	return nil
}

func SealSession(dbPath string, key []byte) error {
	plain, err := os.ReadFile(dbPath)
	if err != nil {
		if os.IsNotExist(err) {
			return RestrictFile(dbPath + ".enc")
		}
		return err
	}
	blob, err := encryptSession(plain, key)
	if err != nil {
		return err
	}
	encPath := dbPath + ".enc"
	if err = os.WriteFile(encPath, blob, 0600); err != nil {
		return err
	}
	for _, path := range []string{dbPath, dbPath + "-wal", dbPath + "-shm"} {
		_ = os.Remove(path)
	}
	return RestrictFile(encPath)
}

func encryptSession(plain, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	out := append([]byte(sessionMagic), nonce...)
	return gcm.Seal(out, nonce, plain, nil), nil
}

func decryptSession(blob, key []byte) ([]byte, error) {
	if len(blob) < len(sessionMagic) || string(blob[:len(sessionMagic)]) != sessionMagic {
		return nil, fmt.Errorf("session database is not a Wazzup encrypted store")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonceSize := gcm.NonceSize()
	rest := blob[len(sessionMagic):]
	if len(rest) < nonceSize {
		return nil, fmt.Errorf("encrypted session is truncated")
	}
	return gcm.Open(nil, rest[:nonceSize], rest[nonceSize:], nil)
}
