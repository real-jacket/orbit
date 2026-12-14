//go:build darwin

package smc

import (
	"math"
	"math/rand/v2"
	"testing"
)

func TestPropertySMCDecodeNeverPanicsAndRespectsBounds(t *testing.T) {
	if StructSize() != 80 {
		t.Fatalf("KeyData ABI size changed: got %d, want 80", StructSize())
	}
	types := []string{"flt ", "sp78", "fpe2", "ui8 ", "ui16", "ui32", "xxxx", ""}
	rng := rand.New(rand.NewPCG(707, 808))
	for range 500 {
		dt := types[rng.IntN(len(types))]
		raw := make([]byte, rng.IntN(8))
		for i := range raw {
			raw[i] = byte(rng.Uint32())
		}
		v, ok := decode(dt, raw)
		if ok && (math.IsNaN(v) || math.IsInf(v, 0)) {
			t.Fatalf("decode(%q, %x) returned non-finite %v with ok=true", dt, raw, v)
		}
	}
	// sp78 two's-complement equivalence check across all 65,536 2-byte patterns
	for hi := range 256 {
		for lo := range 256 {
			v, ok := decode("sp78", []byte{byte(hi), byte(lo)})
			want := float64(int16(uint16(hi)<<8|uint16(lo))) / 256.0
			if !ok || v != want {
				t.Fatalf("sp78 mismatch for [%02x %02x]: got %v, want %v", hi, lo, v, want)
			}
		}
	}
}
