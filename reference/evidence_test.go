package reference

import "testing"

// TestEvidence rejects partial guest reports even if QEMU powers off normally.
func TestEvidence(t *testing.T) {
	t.Parallel()
	const phases = "LAB-BEGIN\nLAB-PASS baseline\nLAB-PASS outage\nLAB-PASS recovery\n"
	for _, tc := range []struct {
		name, output string
		valid        bool
	}{
		{"complete", phases + "LAB-END\n", true}, {"missing shutdown marker", phases, false},
		{"early end", "LAB-END\n" + phases, false}, {"wrong order", "LAB-BEGIN\nLAB-PASS outage\nLAB-PASS baseline\nLAB-PASS recovery\nLAB-END\n", false},
		{"partial token", phases + "LAB-ENDLESS\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if complete(tc.output) != tc.valid {
				t.Fatal(tc.name)
			}
		})
	}
}
