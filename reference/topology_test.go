package reference

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// fixture loads the same inputs used by the guest acceptance test.
func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("../networks/factory/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestTopology proves the service follows real link endpoints in either direction.
func TestTopology(t *testing.T) {
	t.Parallel()
	base, s := fixture(t, "baseline"), fixture(t, "scenario")
	for _, tc := range []struct {
		name, network, scenario string
		capacity                int
	}{
		{"baseline", base, s, 100}, {"repair", fixture(t, "topology"), s, 500},
		{"duplicate", strings.Replace(base, "uplink", "standby", 1), s, 0},
		{"dangling", strings.Replace(base, "north", "missing", 1), s, 0},
		{"unknown", strings.Replace(base, "nodes", "assets", 1), s, 0},
		{"duplicate key", strings.Replace(base, "{", `{"nodes":[],`, 1), s, 0},
		{"partition", strings.Replace(base, `"to":"controller"`, `"to":"north"`, 1), s, 0},
		{"off path", base, strings.Replace(s, "uplink", "standby", 1), 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p, err := compileTopology([]byte(tc.network), []byte(tc.scenario))
			if tc.capacity == 0 {
				if err == nil {
					t.Fatal("accepted invalid graph")
				}
				return
			}
			if err != nil || p.Backup.Capacity != tc.capacity || p.Primary.Capacity != 1000 || len(p.Backup.Hops) != 2 || p.Backup.Hops[0].From != "controller" || p.Backup.Hops[1].To != "broker" {
				t.Fatal(p, err)
			}
		})
	}
}

// TestTopologyLimits exercises both sides of the guest resource caps.
func TestTopologyLimits(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name               string
		nodes, links, rate int
		ok                 bool
	}{
		{"full", 32, 64, 1000, true}, {"excess nodes", 33, 64, 1000, false}, {"excess links", 32, 65, 1000, false},
		{"minimum", 2, 2, 10, true}, {"below", 2, 2, 9, false}, {"above", 2, 2, 1001, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var n topology
			for i := range tc.nodes {
				n.Nodes = append(n.Nodes, fmt.Sprintf("r%d", i))
			}
			for i := range tc.links {
				n.Links = append(n.Links, circuitLink{fmt.Sprintf("e%d", i), "r0", "r1", tc.rate})
			}
			if (n.validate() == nil) != tc.ok {
				t.Fatal(tc)
			}
		})
	}
}

// TestServiceBounds covers invalid service requests and equal-cost capacity changes.
func TestServiceBounds(t *testing.T) {
	t.Parallel()
	base, s := fixture(t, "baseline"), fixture(t, "scenario")
	for _, tc := range []struct {
		name, network, scenario string
		ok                      bool
		risks                   int
	}{
		{"bad json", base, "{", false, 0},
		{"self", base, strings.Replace(s, "broker", "controller", 1), false, 0},
		{"unknown target", base, strings.Replace(s, "broker", "missing", 1), false, 0},
		{"zero", base, strings.Replace(s, "100", "0", 1), false, 0},
		{"one", base, strings.Replace(s, "100", "1", 1), true, 2},
		{"maximum", base, strings.Replace(s, "100", "1000", 1), true, 2},
		{"above", base, strings.Replace(s, "100", "1001", 1), false, 0},
		{"equal", strings.Replace(base, "100}", "1000}", 1), s, true, 0},
		{"invalid node", strings.Replace(base, "north", "!", 1), s, false, 0},
		{"duplicate node", strings.Replace(base, "north", "south", 1), s, false, 0},
		{"invalid link", strings.Replace(base, "uplink", "!", 1), s, false, 0},
		{"unknown from", strings.Replace(base, `"from":"north"`, `"from":"missing"`, 1), s, false, 0},
		{"unknown to", strings.Replace(base, `"to":"north"`, `"to":"missing"`, 1), s, false, 0},
		{"self link", strings.Replace(base, `"to":"north"`, `"to":"controller"`, 1), s, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p, err := compileTopology([]byte(tc.network), []byte(tc.scenario))
			if (err == nil) != tc.ok || len(p.Risks) != tc.risks {
				t.Fatal(p, err)
			}
		})
	}
}

// TestInvalidNode isolates name validation from unrelated reference checks.
func TestInvalidNode(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		nodes []string
	}{
		{"malformed", []string{"!"}}, {"duplicate", []string{"bridge", "bridge"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if (topology{Nodes: tc.nodes}).validate() == nil {
				t.Fatal(tc)
			}
		})
	}
}

// TestCyclicPartition requires traversal to terminate with no path through a disconnected cycle.
func TestCyclicPartition(t *testing.T) {
	t.Parallel()
	n := topology{Nodes: []string{"a", "b", "c", "d"}, Links: []circuitLink{{"ab", "a", "b", 100}, {"bc", "b", "c", 100}, {"ca", "c", "a", 100}}}
	if path := n.path(serviceTest{Source: "a", Destination: "d"}, ""); len(path.Hops) != 0 || path.Capacity != 0 {
		t.Fatal(path)
	}
}
