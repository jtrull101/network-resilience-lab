//go:build kvm

package reference

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
)

// replayEvidence requires observed actuation and complete delivery before scoring.
func replayEvidence(t *testing.T, out string, p replayPlan) trialSummary {
	t.Helper()
	for _, marker := range []string{"LAB-BEGIN", "LINK down " + p.Test.Cut, "LINK up " + p.Test.Cut, "LAB-END"} {
		if strings.Count(out, marker) != 1 {
			t.Fatal("missing or duplicate", marker)
		}
	}
	stats, err := parseDelivery(out, false)
	if err != nil {
		t.Fatal(err)
	}
	return trialSummary{Telemetry: &stats, Endpoints: len(p.Network.Nodes), Engine: "linux"}
}

// replayInputs pins expectations to the base revision and permits only topology changes.
func replayInputs(t *testing.T) (string, string, string) {
	t.Helper()
	base, head := os.Getenv("LAB_BASE"), os.Getenv("LAB_HEAD")
	if base == "" && head == "" {
		return fixture(t, "baseline"), fixture(t, "topology"), fixture(t, "scenario")
	}
	sha := regexp.MustCompile("^[0-9a-f]{40}$")
	if !sha.MatchString(base) || !sha.MatchString(head) {
		t.Fatal("require both full Git commit IDs")
	}
	read := func(ref, file string) string { return command(t, "git", "show", ref+":networks/factory/"+file+".json") }
	scenario := read(base, "scenario")
	if scenario != read(head, "scenario") {
		t.Fatal("scenario changes require independent review")
	}
	return read(base, "topology"), read(head, "topology"), scenario
}

// TestReplay rebuilds each revision and applies an identical service-level gate.
func TestReplay(t *testing.T) {
	t.Parallel()
	base, head, scenario := replayInputs(t)
	var plans [2]replayPlan
	var results [2]*deliveryStats
	for i, data := range []string{base, head} {
		plan, err := compileTopology([]byte(data), []byte(scenario))
		if err != nil {
			t.Fatal(i, err, plan.Risks)
		}
		plans[i] = plan
		t.Logf("network=%x scenario=%x primary=%v backup=%v risks=%v", sha256.Sum256([]byte(data)), sha256.Sum256([]byte(scenario)), plan.Primary, plan.Backup, plan.Risks)
	}
	labels := [2]string{"baseline", "candidate"}
	if !t.Run("guests", func(t *testing.T) {
		for i, p := range plans {
			t.Run(labels[i], func(t *testing.T) {
				t.Parallel()
				results[i] = executeTrial(t, "reference", nil, 1, trialOptions{replay: &p}).Telemetry
			})
		}
	}) {
		t.Fatal("incomplete evidence")
	}
	var report strings.Builder
	fmt.Fprintln(&report, "## Topology replay\n\n| Revision | Backup Mbps | P95 ms | Late over 100 ms | Pending at restore | Verdict |\n|---|---:|---:|---:|---:|---|")
	for i, r := range results {
		verdict := "PASS"
		if r.P95MS > float64(plans[i].Test.Budget) {
			verdict = "FAIL"
		}
		fmt.Fprintf(&report, "| %s | %d | %.2f | %d | %d | %s |\n", labels[i], plans[i].Backup.Capacity, r.P95MS, r.Late, r.PendingAtRestore, verdict)
		encoded, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("REPLAY %s %s", labels[i], encoded)
	}
	t.Log("\n" + report.String())
	if path := os.Getenv("GITHUB_STEP_SUMMARY"); path != "" {
		if err := os.WriteFile(path, []byte(report.String()), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if os.Getenv("LAB_BASE") == "" && results[0].P95MS <= float64(plans[0].Test.Budget) {
		t.Error("fixture did not reproduce stale delivery")
	}
	if results[1].P95MS > float64(plans[1].Test.Budget) {
		t.Error("candidate failed freshness budget")
	}
}
