//go:build !darwin

package fsread

import "syscall"

// ReadDirBulk is unsupported on non-darwin platforms; callers fall back to ReadDir.
func ReadDirBulk(dir string) ([]BulkEntry, error) {
	return nil, syscall.ENOSYS
}
