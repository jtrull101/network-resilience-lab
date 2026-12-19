//go:build kvm

package reference

import (
	"os"
	"testing"
)

// TestLiveComparison qualifies the reference before any engine is admitted.
func TestLiveComparison(t *testing.T) {
	t.Parallel()
	rows := comparisonRows()
	t.Cleanup(func() {
		report := comparisonReport(rows)
		t.Log("\n" + report)
		if path := os.Getenv("GITHUB_STEP_SUMMARY"); path != "" {
			if err := os.WriteFile(path, []byte(report), 0600); err != nil {
				t.Error(err)
			}
		}
	})
	if !t.Run("admission", func(t *testing.T) { runGroup(t, rows, true) }) {
		t.Fatal("reference failed, candidate measurements blocked")
	}
	t.Run("candidates", func(t *testing.T) { runGroup(t, rows, false) })
}

// runGroup waits for the parallel children before publishing any phase results.
func runGroup(t *testing.T, rows []comparisonRow, reference bool) {
	t.Helper()
	for i := range rows {
		row := &rows[i]
		if (row.engine == "reference") != reference {
			continue
		}
		t.Run(row.name(), func(t *testing.T) {
			t.Parallel()
			row.started = true
			result := executeTrial(t, row.engine, nil, row.pairs, trialOptions{protocol: row.protocol, telemetry: row.protocol == "ospf"})
			if !t.Failed() {
				row.result = &result
			}
		})
	}
}
