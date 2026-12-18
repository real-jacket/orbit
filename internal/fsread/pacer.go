package fsread

import (
	"runtime"
	"testing"
	"time"
)

// ScanPacer belongs to one worker; its zero value is ready to use.
type ScanPacer struct {
	dirs    uint32
	started time.Time
}

func (p *ScanPacer) Pace() {
	if p.started.IsZero() {
		p.started = time.Now()
	}
	p.dirs++
	if p.dirs%32 != 0 || time.Since(p.started) < 15*time.Millisecond {
		return
	}
	runtime.Gosched()
	if !testing.Testing() {
		time.Sleep(2 * time.Millisecond)
	}
	p.started = time.Now()
}
