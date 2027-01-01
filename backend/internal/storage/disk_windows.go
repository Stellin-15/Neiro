package storage

import "golang.org/x/sys/windows"

// FreeBytes implements Store.
func (l *Local) FreeBytes() (uint64, error) {
	root, err := windows.UTF16PtrFromString(l.root)
	if err != nil {
		return 0, err
	}
	var free uint64
	err = windows.GetDiskFreeSpaceEx(root, &free, nil, nil)
	return free, err
}
