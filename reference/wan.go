package reference

import (
	"fmt"
	"slices"
	"strings"
)

type wanIntent string
type wanModel string

const (
	serviceBoundary wanIntent = ""
	inspectLabels   wanIntent = "fixed-label-forwarding"
	opaque          wanModel  = "opaque"
	fixedLabels     wanModel  = "mpls"
	unknown         wanModel  = "unknown"
)

type circuitEvidence struct {
	Intent                                wanIntent
	Topology, Policy, Labels, Conflicting bool
}

type decision struct {
	Evidence circuitEvidence
	Model    wanModel
	Reason   string
}

type wanPlan struct {
	Snapshot        string
	Primary, Backup decision
}

// selectModel keeps an internal claim unresolved until all inputs agree.
func (e circuitEvidence) selectModel() decision {
	if e.Conflicting {
		return decision{e, unknown, "conflicting evidence"}
	}
	switch e.Intent {
	case serviceBoundary:
		return decision{e, opaque, "service boundary"}
	case inspectLabels:
		var missing []string
		if !e.Topology {
			missing = append(missing, "topology")
		}
		if !e.Policy {
			missing = append(missing, "policy")
		}
		if !e.Labels {
			missing = append(missing, "bindings")
		}
		if len(missing) != 0 {
			return decision{e, unknown, strings.Join(missing, ",")}
		}
		return decision{e, fixedLabels, "verified fixed bindings"}
	default:
		return decision{e, unknown, "unsupported intent"}
	}
}

// compileWAN returns both decisions for audit even when execution is blocked.
func compileWAN(snapshot string, primary, backup circuitEvidence) (wanPlan, error) {
	p := wanPlan{snapshot, primary.selectModel(), backup.selectModel()}
	if strings.TrimSpace(snapshot) == "" || p.Primary.Model == unknown || p.Backup.Model == unknown {
		return p, fmt.Errorf("unresolved WAN plan %q: primary %s, backup %s", snapshot, p.Primary.Reason, p.Backup.Reason)
	}
	return p, nil
}

// verifyReplay binds all three ordered observations to the frozen model choices.
func (p wanPlan) verifyReplay(log string) error {
	var actual []string
	for line := range strings.Lines(log) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "WAN ") {
			actual = append(actual, line)
		}
	}
	expected := []string{"WAN baseline wan1 " + string(p.Primary.Model), "WAN outage wan2 " + string(p.Backup.Model), "WAN recovery wan1 " + string(p.Primary.Model)}
	if !slices.Equal(actual, expected) {
		return fmt.Errorf("WAN observations %q, expected %q", actual, expected)
	}
	return nil
}
