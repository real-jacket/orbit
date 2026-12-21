//go:build darwin

package fsread

import (
	"runtime"
	"sync"

	"github.com/ebitengine/purego"
)

const (
	qosBackground = 0x09
	qosUtility    = 0x11
	iopolDisk     = 0
	iopolThread   = 1
	iopolPassive  = 2
	iopolThrottle = 3
)

var backgroundAPI struct {
	once   sync.Once
	ready  bool
	self   func() uintptr
	getQOS func(uintptr, *uint32, *int32) int32
	setQOS func(uint32, int32) int32
	getIO  func(int32, int32) int32
	setIO  func(int32, int32, int32) int32
}

func loadBackgroundAPI() bool {
	backgroundAPI.once.Do(func() {
		lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_LAZY|purego.RTLD_LOCAL)
		if err != nil {
			return
		}
		functions := []struct {
			name string
			fn   any
		}{
			{"pthread_self", &backgroundAPI.self},
			{"pthread_get_qos_class_np", &backgroundAPI.getQOS},
			{"pthread_set_qos_class_self_np", &backgroundAPI.setQOS},
			{"getiopolicy_np", &backgroundAPI.getIO},
			{"setiopolicy_np", &backgroundAPI.setIO},
		}
		for _, function := range functions {
			address, err := purego.Dlsym(lib, function.name)
			if err != nil {
				return
			}
			purego.RegisterFunc(function.fn, address)
		}
		backgroundAPI.ready = true
	})
	return backgroundAPI.ready
}

// WithBackgroundPriority changes only this worker thread, then restores it even on panic.
func WithBackgroundPriority(fn func()) {
	withThreadPriority(qosBackground, fn)
}

// WithUtilityPriority runs user-initiated long analysis at QOS_CLASS_UTILITY + IOPOL_PASSIVE,
// yielding CPU and disk I/O to foreground apps without background-tier cold-cache throttling.
func WithUtilityPriority(fn func()) {
	withThreadPriority(qosUtility, fn)
}

func withThreadPriority(targetQOS uint32, fn func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if !loadBackgroundAPI() {
		fn()
		return
	}
	var qos uint32
	var relative int32
	qosKnown := backgroundAPI.getQOS(backgroundAPI.self(), &qos, &relative) == 0
	io := backgroundAPI.getIO(iopolDisk, iopolThread)
	qosChanged := qosKnown && (qos != targetQOS || relative != 0) && backgroundAPI.setQOS(targetQOS, 0) == 0
	// XNU permanently opts out of QoS for explicit THROTTLE; PASSIVE still yields disk I/O to foreground apps.
	ioChanged := io >= 0 && io != iopolPassive && backgroundAPI.setIO(iopolDisk, iopolThread, iopolPassive) == 0
	defer func() {
		if ioChanged {
			backgroundAPI.setIO(iopolDisk, iopolThread, io)
		}
		if qosChanged {
			backgroundAPI.setQOS(qos, relative)
		}
	}()
	fn()
}
