//go:build darwin

package fsread

import (
	"fmt"
	"runtime"
	"testing"
)

func TestBackgroundPriorityChangesAndRestoresDarwinThread(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if !loadBackgroundAPI() {
		t.Fatal("libSystem priority APIs are unavailable")
	}
	setQOS, setIO := backgroundAPI.setQOS, backgroundAPI.setIO
	var qosCalls, ioCalls int
	backgroundAPI.setQOS = func(qos uint32, relative int32) int32 {
		qosCalls++
		return setQOS(qos, relative)
	}
	backgroundAPI.setIO = func(kind, scope, policy int32) int32 {
		ioCalls++
		return setIO(kind, scope, policy)
	}
	defer func() { backgroundAPI.setQOS, backgroundAPI.setIO = setQOS, setIO }()
	read := func() (uint32, int32, int32) {
		var qos uint32
		var relative int32
		if code := backgroundAPI.getQOS(backgroundAPI.self(), &qos, &relative); code != 0 {
			t.Fatalf("get QoS: %d", code)
		}
		return qos, relative, backgroundAPI.getIO(iopolDisk, iopolThread)
	}
	qos, relative, io := read()
	check := func() {
		actual, _, actualIO := read()
		if actual != qosBackground || actualIO != iopolPassive {
			t.Fatalf("background priority = %x/%d", actual, actualIO)
		}
	}
	WithBackgroundPriority(func() {
		check()
		qosBefore, ioBefore := qosCalls, ioCalls
		WithBackgroundPriority(check)
		if qosCalls != qosBefore || ioCalls != ioBefore {
			t.Fatal("nested background priority made redundant native setter calls")
		}
		check()
	})
	assertRestored := func() {
		actual, actualRelative, actualIO := read()
		if actual != qos || actualRelative != relative || actualIO != io {
			t.Fatalf("thread priority was not restored: %x/%d/%d, want %x/%d/%d", actual, actualRelative, actualIO, qos, relative, io)
		}
	}
	assertRestored()
	func() {
		defer func() {
			if recover() != "priority unwind" {
				t.Error("panic was lost")
			}
		}()
		WithBackgroundPriority(func() { check(); panic("priority unwind") })
	}()
	assertRestored()
}

func TestDarwinExplicitThrottleOptsOutOfQOS(t *testing.T) {
	if !loadBackgroundAPI() {
		t.Fatal("libSystem priority APIs are unavailable")
	}
	result := make(chan error, 1)
	go func() {
		// A QoS opt-out is permanent: retire this thread when the goroutine exits.
		runtime.LockOSThread()
		io := backgroundAPI.getIO(iopolDisk, iopolThread)
		if code := backgroundAPI.setQOS(qosBackground, 0); code != 0 {
			result <- fmt.Errorf("set QoS: %d", code)
			return
		}
		if code := backgroundAPI.setIO(iopolDisk, iopolThread, iopolThrottle); code != 0 {
			result <- fmt.Errorf("set throttle: %d", code)
			return
		}
		var qos uint32
		var relative int32
		if code := backgroundAPI.getQOS(backgroundAPI.self(), &qos, &relative); code != 0 || qos != 0 {
			result <- fmt.Errorf("explicit throttle did not opt out: %x/%d", qos, code)
			return
		}
		if backgroundAPI.getIO(iopolDisk, iopolThread) != iopolThrottle || backgroundAPI.setQOS(qosBackground, 0) == 0 {
			result <- fmt.Errorf("unexpected QoS/throttle compatibility")
			return
		}
		if code := backgroundAPI.setIO(iopolDisk, iopolThread, io); code != 0 || backgroundAPI.getIO(iopolDisk, iopolThread) != io {
			result <- fmt.Errorf("restore I/O: %d", code)
			return
		}
		result <- nil
	}()
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}
