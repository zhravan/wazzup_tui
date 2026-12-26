package app

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestPruneDownloadDirRemovesOldAndExcessFiles(t *testing.T) {
	dir := t.TempDir()
	oldPath := filepath.Join(dir, "old.bin")
	if err := os.WriteFile(oldPath, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	oldTime := time.Now().Add(-15 * 24 * time.Hour)
	if err := os.Chtimes(oldPath, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < maxDownloadFiles+3; i++ {
		path := filepath.Join(dir, "file-"+strconv.Itoa(i)+".bin")
		if err := os.WriteFile(path, []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := pruneDownloadDir(dir, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Fatal("expected expired downloads to be removed")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) > maxDownloadFiles {
		t.Fatalf("expected at most %d downloads, got %d", maxDownloadFiles, len(entries))
	}
}
