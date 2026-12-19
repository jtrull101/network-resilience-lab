// Package main measures placement of synthetic sites with shared services.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

const (
	primary = iota
	backup
	dns
	broker
	shared
)
const (
	_ = iota // A site starts at its gateway.
	controller
	sensor
	workstation
	siteSize
)
const workers = 4
const linksPerSite = 7

type edge struct{ from, to int }
type graph struct {
	placement []int
	links     []edge
}
type report struct {
	Devices, Links, CrossWorker, Workers int
	BuildAndCountMicros                  int64
}

// build places complete sites together and keeps shared services globally unique.
func build(size, count int) (graph, error) {
	if size <= shared || count < 1 || count > size {
		return graph{}, errors.New("expected sites and valid worker count")
	}
	nodes := size - shared
	if nodes%siteSize != 0 {
		return graph{}, errors.New("partial site")
	}
	sites := nodes / siteSize
	g := graph{make([]int, size), make([]edge, 0, sites*linksPerSite)}
	for i := range shared {
		g.placement[i] = i % count
	}
	for site := range sites {
		gateway := shared + site*siteSize
		for offset := range siteSize {
			g.placement[gateway+offset] = site % count
		}
		g.links = append(g.links,
			edge{gateway, primary}, edge{gateway, backup},
			edge{gateway + controller, gateway}, edge{gateway + sensor, gateway + controller},
			edge{gateway + workstation, gateway}, edge{gateway + workstation, dns},
			edge{gateway + controller, broker})
	}
	return g, nil
}

// measure counts relationships requiring a worker boundary crossing.
func measure(size int) (report, error) {
	start := time.Now()
	g, err := build(size, workers)
	if err != nil {
		return report{}, err
	}
	cross := 0
	for _, e := range g.links {
		if g.placement[e.from] != g.placement[e.to] {
			cross++
		}
	}
	return report{size, len(g.links), cross, workers, time.Since(start).Microseconds()}, nil
}

// main streams model measurements without provisioning live devices.
func main() {
	out := json.NewEncoder(os.Stdout)
	for _, n := range []int{100, 1000, 10000, 100000, 1000000} {
		r, err := measure(n)
		if err == nil {
			err = out.Encode(r)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
