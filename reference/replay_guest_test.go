//go:build kvm

package reference

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// namespace maps customer identifiers to safe guest-local names.
func (p replayPlan) namespace(id string) string {
	switch id {
	case p.Test.Source:
		return "plant"
	case p.Test.Destination:
		return "service"
	}
	return fmt.Sprintf("r%d", slices.Index(p.Network.Nodes, id))
}

type port struct{ ns, dev, addr string }

// ports preserves interface identities when traversing an edge backwards.
func (p replayPlan) ports(edge circuitLink) (port, port) {
	i := slices.IndexFunc(p.Network.Links, func(l circuitLink) bool { return l.ID == edge.ID })
	link := p.Network.Links[i]
	a := port{p.namespace(link.From), fmt.Sprintf("a%d", i), fmt.Sprintf("10.0.%d.1", i)}
	b := port{p.namespace(link.To), fmt.Sprintf("b%d", i), fmt.Sprintf("10.0.%d.2", i)}
	if edge.From == link.From {
		return a, b
	}
	return b, a
}

// wire creates every declared node and applies the specified egress rate at both ends.
func (p replayPlan) wire(t *testing.T) {
	for _, node := range p.Network.Nodes {
		ns := p.namespace(node)
		command(t, "ip", "netns", "add", ns)
		command(t, "ip", "-n", ns, "link", "set", "lo", "up")
		command(t, "ip", "netns", "exec", ns, "sysctl", "-w", "net.ipv4.ip_forward=1", "net.ipv4.conf.all.rp_filter=0", "net.ipv4.conf.default.rp_filter=0")
	}
	for _, edge := range p.Network.Links {
		a, b := p.ports(edge)
		command(t, "ip", "link", "add", a.dev, "netns", a.ns, "type", "veth", "peer", "name", b.dev, "netns", b.ns)
		for _, end := range []port{a, b} {
			command(t, "ip", "-n", end.ns, "addr", "add", end.addr+"/30", "dev", end.dev)
			command(t, "ip", "-n", end.ns, "link", "set", end.dev, "up")
			const bytesPerWindow = 2500 // Twenty milliseconds per megabit per second.
			command(t, "ip", "netns", "exec", end.ns, "tc", "qdisc", "replace", "dev", end.dev, "root", "tbf", "rate", strconv.Itoa(edge.Mbps)+"mbit", "burst", strconv.Itoa(edge.Mbps*bytesPerWindow), "latency", "50ms")
		}
	}
	command(t, "ip", "-n", "plant", "addr", "add", source+"/32", "dev", "lo")
	command(t, "ip", "-n", "service", "addr", "add", destination+"/32", "dev", "lo")
	command(t, "ip", "-n", "service", "addr", "add", "192.0.2.101/32", "dev", "lo")
	command(t, "ip", "-n", "plant", "route", "add", "prohibit", "192.0.2.101/32")
}

// install programs both directions and checks each kernel next hop.
func (p replayPlan) install(t *testing.T, path routePlan) {
	for _, edge := range path.Hops {
		a, b := p.ports(edge)
		for _, hop := range []struct {
			local, peer port
			target      string
		}{{a, b, destination}, {b, a, source}} {
			command(t, "ip", "-n", hop.local.ns, "route", "replace", hop.target+"/32", "via", hop.peer.addr, "dev", hop.local.dev)
			got := command(t, "ip", "-n", hop.local.ns, "route", "get", hop.target)
			if !strings.Contains(got, "via "+hop.peer.addr+" dev "+hop.local.dev+" ") {
				t.Fatal(got)
			}
		}
	}
	checkManagement(t)
}

// changeLink verifies the administrative state before selecting the modeled path.
func (p replayPlan) changeLink(t *testing.T, state, _ string) (time.Time, float64) {
	start := time.Now()
	edge := p.Network.Links[slices.IndexFunc(p.Network.Links, func(l circuitLink) bool { return l.ID == p.Test.Cut })]
	a, _ := p.ports(edge)
	command(t, "ip", "-n", a.ns, "link", "set", a.dev, state)
	info := command(t, "ip", "-n", a.ns, "-j", "link", "show", a.dev)
	var status []struct{ Flags []string }
	if json.Unmarshal([]byte(info), &status) != nil || len(status) != 1 || slices.Contains(status[0].Flags, "UP") != (state == "up") {
		t.Fatal(info)
	}
	path := p.Primary
	if state == "down" {
		path = p.Backup
	}
	p.install(t, path)
	fmt.Println("LINK", state, edge.ID)
	return start, milliseconds(time.Since(start))
}

// TestReplayGuest runs only inside the disposable guest image.
func TestReplayGuest(t *testing.T) {
	t.Parallel()
	if os.Args[0] != "/usr/local/bin/observer" {
		return
	}
	var p replayPlan
	data, err := os.ReadFile("/mnt/graph")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &p); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("LAB_PLANT") != "1" {
		p.wire(t)
		fmt.Print(command(t, "ip", "netns", "exec", "plant", "env", "LAB_PLANT=1", os.Args[0], "-test.run", "^TestReplayGuest$", "-test.v"))
		return
	}
	p.install(t, p.Primary)
	restored := true
	defer func() {
		if !restored {
			p.changeLink(t, "up", "")
		}
	}()
	streamTelemetry(t, func(t *testing.T, state, path string) (time.Time, float64) {
		if state == "down" {
			restored = false
		}
		start, elapsed := p.changeLink(t, state, path)
		restored = state == "up"
		return start, elapsed
	})
}
