package telemetry

import (
	"math"
	"math/rand/v2"
	"testing"
	"time"
)

func TestPropertyNetDeltaWraparoundAndFiltering(t *testing.T) {
	rng := rand.New(rand.NewPCG(77, 88))
	ifaces := []string{"en0", "en1", "utun0", "lo0", "awdl0", "llw0"}

	for range 300 {
		prev := netCounters{}
		curr := netCounters{}
		var wantRx, wantTx uint64
		for _, name := range ifaces {
			pRx, pTx := rng.Uint64(), rng.Uint64()
			cRx, cTx := rng.Uint64(), rng.Uint64()
			prev[name] = netPair{rx: pRx, tx: pTx}
			curr[name] = netPair{rx: cRx, tx: cTx}
			if countsForNet(name) {
				if cRx >= pRx {
					wantRx += cRx - pRx
				}
				if cTx >= pTx {
					wantTx += cTx - pTx
				}
			}
		}
		gotRx, gotTx := netDelta(prev, curr)
		if gotRx != wantRx || gotTx != wantTx {
			t.Fatalf("netDelta mismatch: got (%d,%d), want (%d,%d)", gotRx, gotTx, wantRx, wantTx)
		}
	}
}

func TestPropertyRateNonNegativeAndFinite(t *testing.T) {
	rng := rand.New(rand.NewPCG(31, 41))
	for range 500 {
		prev := rng.Uint64()
		curr := rng.Uint64()
		dt := time.Duration(rng.Int64N(int64(10*time.Second)) - int64(2*time.Second))
		r := rate(prev, curr, dt)
		if r < 0 || math.IsNaN(r) || math.IsInf(r, 0) {
			t.Fatalf("rate(%d, %d, %v) = %v (must be finite and >= 0)", prev, curr, dt, r)
		}
		if dt <= 0 && r != 0 {
			t.Fatalf("rate with non-positive elapsed %v returned %v, want 0", dt, r)
		}
		if curr < prev && r != 0 {
			t.Fatalf("rate on wrapped counter (%d -> %d) returned %v, want 0", prev, curr, r)
		}
	}
}

func TestPropertyDueBackoff(t *testing.T) {
	now := time.Now()
	if !due(time.Time{}, false, 3*time.Second, now) {
		t.Fatalf("zero time must always be due")
	}
	// Successful read retries after every
	if due(now.Add(-2*time.Second), true, 3*time.Second, now) {
		t.Fatalf("should not be due before interval")
	}
	if !due(now.Add(-3*time.Second), true, 3*time.Second, now) {
		t.Fatalf("should be due at interval")
	}
	// Failed read backs off to noSensorRetry (30s)
	if due(now.Add(-10*time.Second), false, 3*time.Second, now) {
		t.Fatalf("failed sensor should back off for %v", noSensorRetry)
	}
	if !due(now.Add(-noSensorRetry), false, 3*time.Second, now) {
		t.Fatalf("failed sensor should retry after %v", noSensorRetry)
	}
}
