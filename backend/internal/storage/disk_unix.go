//go:build !windows

package storage

import "golang.org/x/sys/unix"

// FreeBytes implements Store.
func (l *Local) FreeBytes() (uint64, error) {
	var stat unix.Statfs_t
	if err := unix.Statfs(l.root, &stat); err != nil {
		return 0, err
	}
	return stat.Bavail * uint64(stat.Bsize), nil //nolint:gosec // block size is positive
}
