package reference

import (
	"fmt"
	"math"
	"testing"
)

// TestBudget includes the agreed boundaries and rejects directional asymmetry.
func TestBudget(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name      string
		low, high float64
	}{{"wan1", 900, 1100}, {"wan2", 90, 110}} {
		for _, tc := range []struct {
			a, b float64
			ok   bool
		}{
			{c.low, c.high, true}, {c.high, c.low, true}, {c.low - 1, c.high, false}, {c.high + 1, c.low, false}, {c.low, c.low - 1, false}, {c.high, c.high + 1, false}, {math.NaN(), c.low, false},
		} {
			t.Run(fmt.Sprintf("%s/%.2f-%.2f/accept=%t", c.name, tc.a, tc.b, tc.ok), func(t *testing.T) {
				t.Parallel()
				if withinBudget(c.name, tc.a, tc.b) != tc.ok {
					t.Fatal(tc)
				}
			})
		}
	}
	if withinBudget("unknown", 100, 100) {
		t.Fatal("unrecognized circuit accepted")
	}
}
