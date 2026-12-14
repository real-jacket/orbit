package power

import (
	"math/rand/v2"
	"strconv"
	"testing"
)

func TestPropertyChargeAndHealthPercentInRange(t *testing.T) {
	rng := rand.New(rand.NewPCG(11, 22))
	for range 300 {
		cur := rng.IntN(2000) - 500
		maxCap := rng.IntN(2000) - 500
		props := map[string]string{
			"CurrentCapacity":       strconv.Itoa(cur),
			"MaxCapacity":           strconv.Itoa(maxCap),
			"DesignCapacity":        strconv.Itoa(maxCap),
			"NominalChargeCapacity": strconv.Itoa(cur),
		}
		if p := chargePercent(props); p != nil {
			if *p < 0 || *p > 100 {
				t.Fatalf("INV-15 counterexample: chargePercent(%d/%d) = %d out of [0,100]", cur, maxCap, *p)
			}
		}
		if h := healthPercent(props); h != nil {
			if *h < 0 || *h > 100 {
				t.Fatalf("INV-15 counterexample: healthPercent(%d/%d) = %d out of [0,100]", cur, maxCap, *h)
			}
		}
	}
}

func TestPropertyNestedNumberIgnoresStringValuesMatchingKey(t *testing.T) {
	// INV-15: nestedNumber must only match "key"=val, never a string value that equals "key".
	dict := `{"Description"="Watts","Other"=123,"Watts"=65}`
	got := nestedNumber(dict, "Watts")
	if got == nil || *got != 65 {
		t.Fatalf("INV-15 counterexample: nestedNumber(%q, \"Watts\") = %v, want 65", dict, got)
	}
	if nestedNumber(dict, "") != nil {
		t.Fatalf("nestedNumber with empty key should return nil")
	}
}
