//go:build darwin

package scanner

import (
	"os"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
)

var appRootlessProbe struct {
	sync.Once
	call uintptr
}

// Check every descendant; a protected entry can make the whole Trash impossible to empty.
func appEntrySystemProtected(path string, info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Flags&(0x16|0x1e0000) != 0 {
		return true
	}
	appRootlessProbe.Do(func() {
		library, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_NOW|purego.RTLD_LOCAL)
		if err == nil {
			appRootlessProbe.call, _ = purego.Dlsym(library, "getxattr")
		}
	})
	if appRootlessProbe.call == 0 {
		return true
	}
	pathPointer, err := syscall.BytePtrFromString(path)
	if err != nil {
		return true
	}
	attribute, _ := syscall.BytePtrFromString("com.apple.rootless")
	result, _, errno := purego.SyscallN(appRootlessProbe.call, uintptr(unsafe.Pointer(pathPointer)), uintptr(unsafe.Pointer(attribute)), 0, 0, 0, 1)
	runtime.KeepAlive(pathPointer)
	runtime.KeepAlive(attribute)
	return int64(result) >= 0 || syscall.Errno(uint32(errno)) != syscall.ENOATTR && syscall.Errno(uint32(errno)) != syscall.ENOTSUP
}
