package reference

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestBurstWindow captures both egress commands without changing host interfaces.
func TestBurstWindow(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("routing")
	if err != nil {
		t.Fatal(err)
	}
	_, body, ok := strings.Cut(string(data), "# Virtual Ethernet ")
	block, _, end := strings.Cut(body, "LAB_CALIBRATE=")
	if !ok || !end {
		t.Fatal("missing shaping stage")
	}
	script := "ip() { echo \"$@\"; }\n# Virtual Ethernet " + block
	out, err := exec.Command("bash", "-eu", "-c", script).CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v", out, err)
	}
	for _, tc := range []struct{ device, rate, burst string }{
		{"wan1", "1000", "2500000"}, {"peer1", "1000", "2500000"},
		{"wan2", "100", "250000"}, {"peer2", "100", "250000"},
	} {
		t.Run(tc.device, func(t *testing.T) {
			t.Parallel()
			want := "dev " + tc.device + " root tbf rate " + tc.rate + "mbit burst " + tc.burst + " latency 50ms"
			if strings.Count(string(out), want) != 1 {
				t.Fatalf("expected one 20 ms bucket: %s, got %s", want, out)
			}
		})
	}
}
