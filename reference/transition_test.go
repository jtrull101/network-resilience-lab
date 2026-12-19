package reference

import (
	"strings"
	"testing"
)

// TestTransitionEvidence exercises the routing verdict without a VM.
func TestTransitionEvidence(t *testing.T) {
	t.Parallel()
	const down = "TRANSITION ospf down wan2 20100 43000 41000 1\n"
	const up = "TRANSITION ospf up wan1 1200000 1210000 24000 0\n"
	for _, tc := range []struct {
		name, input string
		valid       bool
	}{
		{"complete", down + up, true}, {"missing restoration", down, false}, {"reversed", up + down, false}, {"duplicate", down + up + up, false},
		{"wrong protocol", strings.Replace(down, "ospf", "bgp", 1) + up, false}, {"wrong next hop", strings.Replace(down, "wan2", "wan1", 1) + up, false},
		{"negative loss", strings.Replace(down, " 1\n", " -1\n", 1) + up, false}, {"premature reply", strings.Replace(down, "43000", "19000", 1) + up, false},
		{"non-event lines", "FIB route\n" + down + up, true},
		{"zero route time", strings.Replace(down, "20100", "0", 1) + up, false},
		{"zero gap", strings.Replace(down, "41000", "0", 1) + up, false},
		{"same microsecond", strings.Replace(down, "43000", "20100", 1) + up, true},
		{"truncated", down + "TRANSITION ospf up wan1", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := changes(tc.input, "ospf")
			if (err == nil) != tc.valid {
				t.Fatalf("%+v %v", got, err)
			}
			if tc.valid && (got[0].MissingSequences != 1 || got[1].RouteMicros != 1200000) {
				t.Fatal(got)
			}
		})
	}
}
