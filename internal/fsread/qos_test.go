package fsread

import (
	"testing"
	"time"
)

func TestBackgroundPriorityRunsAndUnwinds(t *testing.T) {
	called := false
	WithBackgroundPriority(func() { called = true })
	if !called {
		t.Fatal("worker was not called")
	}
	func() {
		defer func() {
			if recover() != "worker panic" {
				t.Error("panic was lost")
			}
		}()
		WithBackgroundPriority(func() { panic("worker panic") })
	}()
	WithBackgroundPriority(func() { called = false })
	if called {
		t.Fatal("worker did not run after unwind")
	}
}

func TestScanPacerYieldsOnlyAfterItsDirectoryAndTimeBudget(t *testing.T) {
	started := time.Now().Add(-time.Second)
	pacer := ScanPacer{started: started}
	for i := 0; i < 31; i++ {
		pacer.Pace()
	}
	if pacer.started != started {
		t.Fatal("yielded before 32 directories")
	}
	pacer.Pace()
	if !pacer.started.After(started) {
		t.Fatal("did not yield after the work slice")
	}
	started = pacer.started
	pacer.Pace()
	if pacer.started != started {
		t.Fatal("yielded again without a new slice")
	}
}
