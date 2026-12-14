//go:build darwin

package fsread

import (
	"encoding/binary"
	"io/fs"
	"sync"
	"syscall"
	"unsafe"
)

// getattrlistbulk(2) returns names, types, logical sizes and allocated sizes
// of many directory entries per call, eliminating per-file lstat(2) syscalls.
const sysGetattrlistbulk = 461

type attrList struct {
	bitmapCount uint16
	reserved    uint16
	common      uint32
	volume      uint32
	dir         uint32
	file        uint32
	fork        uint32
}

// Attribute bits from <sys/attr.h>, in the order the kernel packs each record.
const (
	attrReturned   = 0x80000000 // ATTR_CMN_RETURNED_ATTRS; first in every record
	attrName       = 0x00000001 // ATTR_CMN_NAME
	attrDevID      = 0x00000002 // ATTR_CMN_DEVID
	attrObjType    = 0x00000008 // ATTR_CMN_OBJTYPE
	attrModTime    = 0x00000400 // ATTR_CMN_MODTIME
	attrFileID     = 0x02000000 // ATTR_CMN_FILEID
	attrLinkCount  = 0x00000001 // ATTR_FILE_LINKCOUNT
	attrAllocSize  = 0x00000004 // ATTR_FILE_ALLOCSIZE
	attrDataLength = 0x00000200 // ATTR_FILE_DATALENGTH
)

var bulkBuffers = sync.Pool{New: func() any { b := make([]byte, 128<<10); return &b }}

// ReadDirBulk lists dir using macOS getattrlistbulk(2). On filesystems that do
// not support it, it returns syscall.ENOTSUP/EINVAL/ENOSYS so callers can fall
// back to ReadDir + Lstat.
func ReadDirBulk(dir string) ([]BulkEntry, error) {
	var fd int
	var err error
	for {
		if fd, err = syscall.Open(dir, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_CLOEXEC, 0); err != syscall.EINTR {
			break
		}
	}
	if err != nil {
		return nil, &fs.PathError{Op: "open", Path: dir, Err: err}
	}
	defer syscall.Close(fd)

	bufp := bulkBuffers.Get().(*[]byte)
	defer bulkBuffers.Put(bufp)
	buf := *bufp

	al := attrList{
		bitmapCount: 5,
		common:      attrReturned | attrName | attrDevID | attrObjType | attrModTime | attrFileID,
		file:        attrLinkCount | attrAllocSize | attrDataLength,
	}

	var entries []BulkEntry
	for {
		n, _, errno := syscall.Syscall6(sysGetattrlistbulk, uintptr(fd), uintptr(unsafe.Pointer(&al)), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0, 0)
		if errno == syscall.EINTR {
			continue
		}
		if errno != 0 {
			return entries, &fs.PathError{Op: "getattrlistbulk", Path: dir, Err: errno}
		}
		if n == 0 {
			return entries, nil
		}
		if entries == nil {
			entries = make([]BulkEntry, 0, int(n))
		}
		off := 0
		for i := 0; i < int(n); i++ {
			entry, length, ok := parseBulkRecord(buf[off:])
			if !ok {
				return entries, &fs.PathError{Op: "getattrlistbulk", Path: dir, Err: syscall.EIO}
			}
			entries = append(entries, entry)
			off += length
		}
	}
}

func parseBulkRecord(rec []byte) (entry BulkEntry, length int, ok bool) {
	if len(rec) < 24 {
		return entry, 0, false
	}
	length = int(binary.LittleEndian.Uint32(rec))
	if length < 24 || length > len(rec) {
		return entry, 0, false
	}
	rec = rec[:length]
	common := binary.LittleEndian.Uint32(rec[4:])
	file := binary.LittleEndian.Uint32(rec[16:])
	p := 24
	take := func(n int) []byte {
		if p+n > len(rec) {
			ok = false
			return make([]byte, n)
		}
		b := rec[p : p+n]
		p += n
		return b
	}
	ok = true
	var objType uint32
	if common&attrName != 0 {
		ref := p
		b := take(8)
		off, size := int(int32(binary.LittleEndian.Uint32(b))), int(binary.LittleEndian.Uint32(b[4:]))
		if start := ref + off; size > 0 && start >= 0 && start+size <= len(rec) {
			entry.Name = string(rec[start : start+size-1]) // drop trailing NUL
		} else {
			ok = false
		}
	}
	if common&attrDevID != 0 {
		entry.Dev = uint64(binary.LittleEndian.Uint32(take(4)))
	}
	if common&attrObjType != 0 {
		objType = binary.LittleEndian.Uint32(take(4))
	}
	if common&attrModTime != 0 {
		entry.Mtime = int64(binary.LittleEndian.Uint64(take(16)))
	}
	if common&attrFileID != 0 {
		entry.Ino = binary.LittleEndian.Uint64(take(8))
	}
	if file&attrLinkCount != 0 {
		entry.Nlink = binary.LittleEndian.Uint32(take(4))
	}
	if file&attrAllocSize != 0 {
		entry.DiskBytes = max(0, int64(binary.LittleEndian.Uint64(take(8))))
	}
	if file&attrDataLength != 0 {
		entry.LogBytes = max(0, int64(binary.LittleEndian.Uint64(take(8))))
	}
	switch objType {
	case 1: // VREG
		entry.Kind = KindFile
	case 2: // VDIR
		entry.Kind = KindDir
	case 5: // VLNK
		entry.Kind = KindSymlink
	}
	if entry.Kind != KindFile {
		entry.DiskBytes, entry.LogBytes = 0, 0
	}
	return entry, length, ok && entry.Name != ""
}
