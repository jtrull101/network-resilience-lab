package reference

import "testing"

// TestWANSelection prevents incomplete evidence from masquerading as an internal test.
func TestWANSelection(t *testing.T) {
	t.Parallel()
	closed := circuitEvidence{Intent: inspectLabels, Topology: true, Policy: true, Labels: true}
	for _, tc := range []struct {
		name   string
		input  circuitEvidence
		model  wanModel
		reason string
	}{
		{"default", circuitEvidence{}, opaque, "service boundary"},
		{"service with evidence", circuitEvidence{Topology: true, Policy: true, Labels: true}, opaque, "service boundary"},
		{"known", closed, fixedLabels, "verified fixed bindings"},
		{"missing topology", circuitEvidence{Intent: inspectLabels, Policy: true, Labels: true}, unknown, "topology"},
		{"missing policy", circuitEvidence{Intent: inspectLabels, Topology: true, Labels: true}, unknown, "policy"},
		{"missing labels", circuitEvidence{Intent: inspectLabels, Topology: true, Policy: true}, unknown, "bindings"},
		{"all missing", circuitEvidence{Intent: inspectLabels}, unknown, "topology,policy,bindings"},
		{"conflict", circuitEvidence{Conflicting: true}, unknown, "conflicting evidence"},
		{"unsupported", circuitEvidence{Intent: "ldp"}, unknown, "unsupported intent"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := tc.input.selectModel()
			if got.Model != tc.model || got.Reason != tc.reason || got.Evidence != tc.input {
				t.Fatal(got)
			}
		})
	}
}

// TestWANPlan verifies that either unresolved circuit blocks deployment.
func TestWANPlan(t *testing.T) {
	t.Parallel()
	var boundary circuitEvidence
	explicit := circuitEvidence{Intent: inspectLabels, Topology: true, Policy: true, Labels: true}
	absent := circuitEvidence{Intent: inspectLabels}
	for _, tc := range []struct {
		name, source string
		a, b         circuitEvidence
		valid        bool
	}{
		{"no source", "  ", boundary, boundary, false}, {"primary missing", "v1", absent, boundary, false}, {"backup missing", "v1", boundary, absent, false}, {"mixed", "v1", explicit, boundary, true}, {"reversed", "v1", boundary, explicit, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p, err := compileWAN(tc.source, tc.a, tc.b)
			if (err == nil) != tc.valid || p.Snapshot != tc.source || p.Primary != tc.a.selectModel() || p.Backup != tc.b.selectModel() {
				t.Fatal(p, err)
			}
		})
	}
}

// TestWANObservations rejects replay against a different path or selection.
func TestWANObservations(t *testing.T) {
	t.Parallel()
	p, err := compileWAN("fixture", circuitEvidence{}, circuitEvidence{Intent: inspectLabels, Topology: true, Policy: true, Labels: true})
	if err != nil {
		t.Fatal(err)
	}
	const baseline = "WAN baseline wan1 opaque\n"
	const outage = "WAN outage wan2 mpls\n"
	const recovery = "WAN recovery wan1 opaque\n"
	for _, tc := range []struct {
		name, log string
		ok        bool
	}{
		{"valid", "boot\n" + baseline + outage + recovery, true}, {"absent", "", false}, {"wrong order", outage + baseline + recovery, false}, {"missing", baseline + outage, false}, {"duplicate", baseline + outage + outage + recovery, false}, {"substitution", baseline + "WAN outage wan2 opaque\n" + recovery, false}, {"wrong path", baseline + "WAN outage wan1 mpls\n" + recovery, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if (p.verifyReplay(tc.log) == nil) != tc.ok {
				t.Fatal(tc.log)
			}
		})
	}
}

// TestWANScale checks deterministic decisions beyond the target estate size.
func TestWANScale(t *testing.T) {
	t.Parallel()
	const domains = 1_000_001
	explicit := circuitEvidence{Intent: inspectLabels, Topology: true, Policy: true, Labels: true}
	for i := range domains {
		p, err := compileWAN("shared", explicit, circuitEvidence{})
		if err != nil || p.Primary.Model != fixedLabels || p.Backup.Model != opaque {
			t.Fatal(i, p, err)
		}
	}
}
