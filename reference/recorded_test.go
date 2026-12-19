package reference

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

const wanSnapshot = "synthetic-dual-wan-v1"

type wanCase struct {
	name            string
	primary, backup circuitEvidence
}

// wanCases holds the same handoff requests for the live and recorded suites.
func wanCases() [4]wanCase {
	var boundary circuitEvidence
	labeled := circuitEvidence{Intent: inspectLabels, Topology: true, Policy: true, Labels: true}
	return [4]wanCase{
		{"opaque", boundary, boundary},
		{"mpls", labeled, labeled},
		{"mixed", labeled, boundary},
		{"reverse", boundary, labeled},
	}
}

// TestRecordedWAN rechecks real guest observations on CI workers without nested KVM.
func TestRecordedWAN(t *testing.T) {
	t.Parallel()
	for _, tc := range wanCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			plan, err := compileWAN(wanSnapshot, tc.primary, tc.backup)
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(fmt.Sprintf("testdata/wan/%s-%s.txt", plan.Primary.Model, plan.Backup.Model))
			if err != nil {
				t.Fatal(err)
			}
			log := string(data)
			if err := plan.verifyReplay(log); err != nil {
				t.Fatal(err)
			}
			if _, err := admission(log); err != nil {
				t.Fatal(err)
			}
			result, err := summarize(log)
			if err != nil || result.Endpoints != 2 {
				t.Fatal(result, err)
			}
			_, remaining, found := strings.Cut(log, "LABEL wan2 102 202 3\n")
			if !found {
				t.Fatal("missing preflight")
			}
			for i, step := range []struct {
				phase         string
				path, packets int
				model         wanModel
			}{
				{"baseline", 1, 100, plan.Primary.Model},
				{"outage", 2, 100, plan.Backup.Model},
				{"recovery", 1, 200, plan.Primary.Model},
			} {
				var phase string
				phase, remaining, found = strings.Cut(remaining, "LAB-PASS "+step.phase+"\n")
				if !found || result.MaxRTTMillis[i] <= 0 || result.MaxRTTMillis[i] >= 100 {
					t.Fatal(step.phase, result.MaxRTTMillis)
				}
				checkRecordedPhase(t, phase, step.path, step.packets, step.model)
			}
			if remaining != "" {
				t.Fatal("unexpected trailing evidence")
			}
		})
	}
}

// checkRecordedPhase checks delivery, policy denial and forwarding counters independently of verdict markers.
func checkRecordedPhase(t *testing.T, phase string, path, packets int, model wanModel) {
	t.Helper()
	required := []string{
		fmt.Sprintf("via 10.0.%d.2 dev wan%d ", path, path),
		"100 packets transmitted, 100 received, 0% packet loss,",
		"prohibit 192.0.2.101\nRTNETLINK answers: Permission denied",
	}
	counters := 1
	if model == fixedLabels {
		packets += 3
		counters = 2
		required = append(required, fmt.Sprintf("mpls_label %d\n", 100+path), fmt.Sprintf("mpls_label %d\n", 200+path))
	} else {
		required = append(required, "dst_ip 192.0.2.100\n")
	}
	for _, term := range required {
		if strings.Count(phase, term) != 1 {
			t.Fatalf("expected once %q in %s", term, phase)
		}
	}
	// Each tc output appears once in full and once as the guest's matched counter line.
	if strings.Count(phase, fmt.Sprintf(" %d pkt (dropped 0,", packets)) != 2*counters {
		t.Fatal(phase)
	}
}
