// Package storage keeps audio files. The rest of the program knows files only
// by key, so local disk can later be swapped for object storage.
package storage

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// ErrNotFound means there is no file under that key.
var ErrNotFound = errors.New("file not found")

// Info describes a stored file.
type Info struct {
	Size    int64
	ModTime time.Time
}

// Store is where files live.
type Store interface {
	// TempFile is somewhere to write before the file is checked and kept.
	TempFile() (*os.File, error)
	// Put keeps the finished local file under key. The local file is gone after.
	Put(ctx context.Context, key, localPath string) error
	// Open returns a file that can be read from any position.
	Open(ctx context.Context, key string) (io.ReadSeekCloser, Info, error)
	// Delete removes a file. A missing file is not an error.
	Delete(ctx context.Context, key string) error
	// FreeBytes is the space left.
	FreeBytes() (uint64, error)
}

// Local stores files in a folder on this machine.
type Local struct{ root string }

// NewLocal creates the folders if needed. Temporary files live inside root, on
// the same disk, so keeping one is a rename: it happens completely or not at all.
func NewLocal(root string) (*Local, error) {
	if err := os.MkdirAll(filepath.Join(root, "tmp"), 0o750); err != nil {
		return nil, err
	}
	// An upload cut off by a crash leaves a file behind. Anything a day old is
	// certainly not still arriving.
	stale, err := filepath.Glob(filepath.Join(root, "tmp", "up-*"))
	if err != nil {
		return nil, err
	}
	for _, name := range stale {
		if info, err := os.Stat(name); err == nil && time.Since(info.ModTime()) > 24*time.Hour {
			if err := os.Remove(name); err != nil {
				return nil, err
			}
		}
	}
	return &Local{root: root}, nil
}

// TempFile implements Store.
func (l *Local) TempFile() (*os.File, error) {
	return os.CreateTemp(filepath.Join(l.root, "tmp"), "up-*")
}

// path refuses keys that would leave the root folder.
func (l *Local) path(key string) (string, error) {
	local := filepath.FromSlash(key)
	if !filepath.IsLocal(local) {
		return "", errors.New("invalid storage key")
	}
	return filepath.Join(l.root, local), nil
}

// Put implements Store.
func (l *Local) Put(_ context.Context, key, localPath string) error {
	target, err := l.path(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
		return err
	}
	return os.Rename(localPath, target)
}

// Open implements Store.
func (l *Local) Open(_ context.Context, key string) (io.ReadSeekCloser, Info, error) {
	target, err := l.path(key)
	if err != nil {
		return nil, Info{}, err
	}
	file, err := os.Open(target)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, Info{}, ErrNotFound
	}
	if err != nil {
		return nil, Info{}, err
	}
	stat, err := file.Stat()
	if err != nil {
		return nil, Info{}, errors.Join(err, file.Close())
	}
	return file, Info{Size: stat.Size(), ModTime: stat.ModTime()}, nil
}

// Delete implements Store.
func (l *Local) Delete(_ context.Context, key string) error {
	target, err := l.path(key)
	if err != nil {
		return err
	}
	if err := os.Remove(target); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
