//go:build darwin

package scanner

import (
	"errors"
	"syscall"

	"github.com/mymoles/mole-studio/internal/fsread"
)

// listDirItems lists dir with getattrlistbulk, falling back to ReadDir on a
// filesystem that does not support it.
func listDirItems(dir string) ([]dirItem, error) {
	bulk, err := fsread.ReadDirBulk(dir)
	if errors.Is(err, syscall.ENOTSUP) || errors.Is(err, syscall.EINVAL) || errors.Is(err, syscall.ENOSYS) {
		return listDirStd(dir)
	}
	if len(bulk) == 0 {
		return nil, err
	}
	items := make([]dirItem, len(bulk))
	for i, e := range bulk {
		kind := itemOther
		switch e.Kind {
		case fsread.KindFile:
			kind = itemFile
		case fsread.KindDir:
			kind = itemDir
		}
		mtime := e.Mtime
		if kind != itemFile {
			mtime = 0
		}
		items[i] = dirItem{
			name:  e.Name,
			kind:  kind,
			bytes: e.DiskBytes,
			mtime: mtime,
			dev:   e.Dev,
			ino:   e.Ino,
			nlink: e.Nlink,
		}
	}
	return items, err
}
