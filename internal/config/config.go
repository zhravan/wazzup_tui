package config

import (
	"os"
	"path/filepath"
)

type Config struct {
	DataDir   string
	SessionDB string
}

func Load() (Config, error) {
	root, err := os.UserConfigDir()
	if err != nil {
		return Config{}, err
	}
	dir := filepath.Join(root, "wazzup")
	if v := os.Getenv("WAZZUP_DATA_DIR"); v != "" {
		dir = v
	}
	return Config{DataDir: dir, SessionDB: filepath.Join(dir, "whatsapp-session.db")}, nil
}
