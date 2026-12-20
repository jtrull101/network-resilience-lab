package reference

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"regexp"
	"slices"
)

const (
	maxNodes  = 32
	maxLinks  = 64
	maxRate   = 1000
	minRate   = 10
	maxBudget = 1000
)

type circuitLink struct {
	ID   string `json:"id"`
	From string `json:"from"`
	To   string `json:"to"`
	Mbps int    `json:"mbps"`
}
type topology struct {
	Nodes []string      `json:"nodes"`
	Links []circuitLink `json:"links"`
}
type serviceTest struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Cut         string `json:"cut"`
	Budget      int    `json:"p95ms"`
}
type routePlan struct {
	Hops     []circuitLink
	Capacity int
}
type replayPlan struct {
	Network         topology
	Test            serviceTest
	Primary, Backup routePlan
	Risks           []string
}

// validate rejects unsupported assets before any guest can be started.
func (n topology) validate() error {
	if len(n.Nodes) > maxNodes || len(n.Links) > maxLinks {
		return errors.New("topology exceeds guest limits")
	}
	valid := regexp.MustCompile("^[a-z][a-z0-9-]{0,30}$")
	nodes, ids := map[string]bool{}, map[string]bool{}
	for _, id := range n.Nodes {
		if !valid.MatchString(id) || nodes[id] {
			return fmt.Errorf("invalid or duplicate node %q", id)
		}
		nodes[id] = true
	}
	for _, link := range n.Links {
		if !valid.MatchString(link.ID) || ids[link.ID] || !nodes[link.From] || !nodes[link.To] || link.From == link.To || link.Mbps < minRate || link.Mbps > maxRate {
			return fmt.Errorf("invalid link %q", link.ID)
		}
		ids[link.ID] = true
	}
	return nil
}

// path finds the first shortest bidirectional route using declaration order for ties.
func (n topology) path(s serviceTest, cut string) routePlan {
	queue := []string{s.Source}
	seen := map[string]bool{s.Source: true}
	paths := map[string]routePlan{s.Source: {Capacity: maxRate}}
	// Each vertex may be expanded at most once, even in a disconnected cycle.
	for i := range n.Nodes {
		if i >= len(queue) {
			break
		}
		here := queue[i]
		for _, edge := range n.Links {
			if edge.To == here {
				edge.From, edge.To = edge.To, edge.From
			}
			if edge.From != here || edge.ID == cut || seen[edge.To] {
				continue
			}
			prior := paths[here]
			paths[edge.To] = routePlan{Hops: append(slices.Clone(prior.Hops), edge), Capacity: min(prior.Capacity, edge.Mbps)}
			seen[edge.To] = true
			queue = append(queue, edge.To)
		}
	}
	return paths[s.Destination]
}

// compileTopology identifies every loss of connectivity or capacity on the selected service.
func compileTopology(network, scenario []byte) (replayPlan, error) {
	var n topology
	var s serviceTest
	if err := json.Unmarshal(network, &n, json.RejectUnknownMembers(true)); err != nil {
		return replayPlan{}, err
	}
	if err := json.Unmarshal(scenario, &s, json.RejectUnknownMembers(true)); err != nil {
		return replayPlan{}, err
	}
	if err := n.validate(); err != nil {
		return replayPlan{}, err
	}
	if s.Source == s.Destination || s.Budget < 1 || s.Budget > maxBudget {
		return replayPlan{}, errors.New("invalid service or budget")
	}
	p := replayPlan{Network: n, Test: s, Primary: n.path(s, "")}
	if p.Primary.Capacity == 0 {
		return replayPlan{}, errors.New("service unreachable before fault")
	}
	for _, edge := range p.Primary.Hops {
		alternative := n.path(s, edge.ID)
		if alternative.Capacity < p.Primary.Capacity {
			p.Risks = append(p.Risks, fmt.Sprintf("%s -> %d Mbps", edge.ID, alternative.Capacity))
		}
		if edge.ID == s.Cut {
			p.Backup = alternative
		}
	}
	if p.Backup.Capacity == 0 {
		return p, fmt.Errorf("fault %q outside active path or partitions service", s.Cut)
	}
	return p, nil
}
