package reference

import (
	"fmt"
	"strings"
	"testing"
)

type comparisonRow struct {
	engine, protocol string
	pairs            int
	started          bool
	result           *trialSummary
}

// comparisonRows fixes run order before guests start so completion order cannot reorder the report.
func comparisonRows() []comparisonRow {
	var rows []comparisonRow
	for _, engine := range []string{"reference", "mininet", "core", "containerlab"} {
		for _, protocol := range []string{"ospf", "bgp"} {
			rows = append(rows, comparisonRow{engine: engine, protocol: protocol, pairs: 1})
		}
		if engine != "reference" {
			for _, pairs := range []int{5, 50} {
				rows = append(rows, comparisonRow{engine: engine, pairs: pairs})
			}
		}
	}
	return rows
}

// name identifies one test and its diagnostic log.
func (r comparisonRow) name() string {
	if r.protocol != "" {
		return r.engine + "/" + r.protocol
	}
	return fmt.Sprintf("%s/%d", r.engine, r.pairs*2)
}

// comparisonReport shows missing measurements explicitly and keeps failed trials out of comparisons.
func comparisonReport(rows []comparisonRow) string {
	var b strings.Builder
	b.WriteString("## Live network trials\n\nOne guest per row. Setup excludes boot. Memory is the drop in guest MemAvailable during setup, not process RSS. RTT is the maximum of 100 probes per steady phase.\n\n")
	b.WriteString("| Trial | Status | Endpoints | Setup s | Memory Δ MiB | Baseline ms | Backup ms | Restored ms |\n|---|---|---:|---:|---:|---:|---:|---:|\n")
	for _, r := range rows {
		s := r.result
		if s == nil {
			status := "Blocked"
			if r.started {
				status = "Failed"
			}
			fmt.Fprintf(&b, "| %s | %s | %d | — | — | — | — | — |\n", r.name(), status, r.pairs*2)
			continue
		}
		fmt.Fprintf(&b, "| %s | Pass | %d | %.3f | %.2f | %.3f | %.3f | %.3f |\n", r.name(), s.Endpoints, s.SetupSeconds, float64(s.AvailableKiBBefore-s.AvailableKiBAfter)/1024, s.MaxRTTMillis[0], s.MaxRTTMillis[1], s.MaxRTTMillis[2])
	}
	b.WriteString("\n### Host resource cost\n\nMeasured for the QEMU process from boot through shutdown, including the guest OS. CPU time sums user and system time.\n\n")
	b.WriteString("| Trial | CPU seconds | Peak RSS MiB |\n|---|---:|---:|\n")
	for _, r := range rows {
		if s := r.result; s != nil {
			fmt.Fprintf(&b, "| %s | %.2f | %.1f |\n", r.name(), float64(s.HostCPUMillis)/1000, float64(s.PeakRSSKiB)/1024)
		}
	}
	b.WriteString("\n### Routing and forwarding\n\nRates are forward / reverse TCP Mbps. MPLS counts are fixed-label requests delivered per path before the IPv4 routing trial.\n\n")
	b.WriteString("| Trial | Primary Mbps | Backup Mbps | MPLS primary / backup |\n|---|---:|---:|---:|\n")
	for _, r := range rows {
		if r.result == nil || r.protocol == "" {
			continue
		}
		c := r.result.Circuits
		fmt.Fprintf(&b, "| %s | %.1f / %.1f | %.1f / %.1f | %d / %d |\n", r.name(), c[0].ForwardMbps, c[0].ReverseMbps, c[1].ForwardMbps, c[1].ReverseMbps, c[0].Delivered, c[1].Delivered)
	}
	b.WriteString("\n| Trial | Switch to | Route ms | Reply ms | Longest gap ms | Missing probes |\n|---|---|---:|---:|---:|---:|\n")
	for _, r := range rows {
		if r.result == nil || r.protocol == "" {
			continue
		}
		for _, o := range r.result.Transitions {
			fmt.Fprintf(&b, "| %s | %s | %.2f | %.2f | %.2f | %d |\n", r.name(), o.Path, float64(o.RouteMicros)/1000, float64(o.ReplyMicros)/1000, float64(o.LongestGapMicros)/1000, o.MissingSequences)
		}
	}
	b.WriteString("\n### Telemetry under load\n\nA separate OSPF outage with 160 Mbps offered to the 100 Mbps backup. A late acknowledgement exceeds 100 ms. Drain starts at the restore command and ends when the last outstanding update from that point is acknowledged.\n\n")
	b.WriteString("| Backend | ACKs | Late | P50 ms | P95 ms | Peak pending | Pending at restore | Drain ms | Backup route ms | Max control scheduling delay ms |\n|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, r := range rows {
		if r.result == nil || r.result.Telemetry == nil {
			continue
		}
		s := r.result.Telemetry
		fmt.Fprintf(&b, "| %s | %d | %d | %.1f | %.1f | %d | %d | %.1f | %.1f | %.1f |\n", r.engine, s.Frames, s.Late, s.P50MS, s.P95MS, s.PeakPending, s.PendingAtRestore, s.DrainMS, s.BackupRouteMS, s.MaxControlDelayMS)
	}
	b.WriteString("\nSee TestLiveComparison logs for raw counters, diagnostics and RESULT JSON. All engines use Linux forwarding and FRR. Density uses static routes. One sample per case cannot establish a capacity ceiling or rank performance.\n")
	return b.String()
}

// TestComparisonReport checks matrix coverage, conversions and distinct failure states without KVM.
func TestComparisonReport(t *testing.T) {
	t.Parallel()
	rows := comparisonRows()
	if len(rows) != 14 {
		t.Fatal(len(rows))
	}
	rows[0].started = true
	rows[1].result = &trialSummary{Endpoints: 2, SetupSeconds: 1.5, AvailableKiBBefore: 2048, AvailableKiBAfter: 512, MaxRTTMillis: [3]float64{1, 2, 3}, Circuits: &[2]circuitResult{{ForwardMbps: 958, ReverseMbps: 957, Delivered: 3}, {ForwardMbps: 97, ReverseMbps: 96, Delivered: 3}}, Transitions: &[2]observation{{"wan2", 1000, 4000, 5000, 2}, {"wan1", 2000, 3000, 6000, 0}}}
	rows[1].result.HostCPUMillis = 12500
	rows[1].result.PeakRSSKiB = 4096
	rows[1].result.Telemetry = &deliveryStats{Frames: 450, Late: 120, P95MS: 510, PendingAtRestore: 55, PeakPending: 60}
	report := comparisonReport(rows)
	for _, want := range []string{"reference/bgp | 12.50 | 4.0", "reference | 450 | 120 | 0.0 | 510.0 | 60 | 55", "reference/ospf | Failed", "reference/bgp | Pass | 2 | 1.500 | 1.50 | 1.000 | 2.000 | 3.000", "958.0 / 957.0 | 97.0 / 96.0 | 3 / 3", "wan2 | 1.00 | 4.00 | 5.00 | 2", "wan1 | 2.00 | 3.00 | 6.00 | 0"} {
		if !strings.Contains(report, want) {
			t.Fatal(want, report)
		}
	}
	for _, name := range []string{"core", "mininet", "containerlab"} {
		for _, trial := range []string{"ospf", "bgp", "10", "100"} {
			if strings.Count(report, name+"/"+trial+" | Blocked") != 1 {
				t.Fatal(name, trial, report)
			}
		}
	}
}
