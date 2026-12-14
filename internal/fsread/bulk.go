package fsread

// EntryKind classifies a directory entry returned by ReadDirBulk.
type EntryKind uint8

const (
	KindOther EntryKind = iota
	KindFile
	KindDir
	KindSymlink
)

// BulkEntry is one directory entry returned by ReadDirBulk with metadata
// populated in a single kernel call (no per-entry lstat).
type BulkEntry struct {
	Name      string
	Kind      EntryKind
	Dev       uint64
	Ino       uint64
	Mtime     int64
	Nlink     uint32
	DiskBytes int64 // allocated bytes (ATTR_FILE_ALLOCSIZE / st_blocks*512)
	LogBytes  int64 // logical size (ATTR_FILE_DATALENGTH / st_size)
}
