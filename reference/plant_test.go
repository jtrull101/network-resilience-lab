package reference

import (
	"slices"
	"testing"
)

// TestDisconnectedControl checks control boundaries and replay against the always-connected trace.
func TestDisconnectedControl(t *testing.T) {
	t.Parallel()
	for _, scenario := range []struct {
		name       string
		start, end int
	}{
		{"connected", 0, 0}, {"lost during fill", 1, 4}, {"lost during drain", 5, 8}, {"offline across cycles", 0, 16},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()
			initial := tank{current: reading{Level: lowWater}}
			actual, baseline := initial, initial
			var delivered, expected []reading
			for tick := range 18 {
				online := tick < scenario.start || tick >= scenario.end
				var batch, want []reading
				actual, batch = actual.step(online)
				baseline, want = baseline.step(true)
				expected = append(expected, want...)
				delivered = append(delivered, batch...)
				if !online && len(batch) != 0 {
					t.Fatal("delivery during partition")
				}
				if actual.current != baseline.current || actual.current.Step != tick+1 || actual.current.Level < lowWater || actual.current.Level > highWater {
					t.Fatal(actual.current)
				}
				if online && (!slices.Equal(delivered, expected) || len(actual.queued) != 0) {
					t.Fatal("lost or duplicate data", delivered)
				}
			}
			if len(delivered) != 18 || delivered[0] != (reading{1, 4, true}) || delivered[4] != (reading{5, 6, false}) {
				t.Fatal(delivered)
			}
		})
	}
}
