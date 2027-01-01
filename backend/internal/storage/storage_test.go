package storage

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestKeysCannotLeaveTheFolder(t *testing.T) {
	store, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"../x", "a/../../x", "/etc/passwd", ""} {
		if _, _, err := store.Open(context.Background(), key); err == nil || err == ErrNotFound {
			t.Errorf("%q was accepted: %v", key, err)
		}
	}
}

func TestOldTemporaryFilesAreRemoved(t *testing.T) {
	root := t.TempDir()
	store, err := NewLocal(root)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for range 2 {
		f, err := store.TempFile()
		if err != nil {
			t.Fatal(err)
		}
		_ = f.Close()
		names = append(names, f.Name())
	}
	old := time.Now().Add(-25 * time.Hour)
	if err := os.Chtimes(names[0], old, old); err != nil {
		t.Fatal(err)
	}
	if _, err := NewLocal(root); err != nil {
		t.Fatal(err)
	}
	left, err := filepath.Glob(filepath.Join(root, "tmp", "*"))
	if err != nil || len(left) != 1 || left[0] != names[1] {
		t.Errorf("left: %v %v", left, err)
	}
}
