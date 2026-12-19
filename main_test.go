package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"slices"
	"testing"
)

// TestPlacement checks that partitioning never rewrites the reference topology.
func TestPlacement(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		n     int
		cross int
	}{
		{"one site", 8, 3}, {"two sites", 12, 6}, {"million devices", 1000000, 749997},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ref, err := build(tc.n, 1)
			if err != nil {
				t.Fatal(err)
			}
			g, err := build(tc.n, workers)
			if cap(g.links) != len(g.links) || err != nil || !slices.Equal(ref.links, g.links) {
				t.Fatal("changed links", err)
			}
			r, err := measure(tc.n)
			if err != nil || r.CrossWorker != tc.cross || r.Links != (tc.n-shared)/siteSize*7 {
				t.Fatal(r, err)
			}
			for base := shared; base < tc.n; base += siteSize {
				for j := range siteSize {
					if g.placement[base+j] != g.placement[base] {
						t.Fatal("split site")
					}
				}
			}
		})
	}
}

// TestInvalid rejects partial sites and impossible placements.
func TestInvalid(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		n, w int
	}{{"empty", 0, 1}, {"partial", 9, 1}, {"zero workers", 8, 0}, {"excess workers", 8, 9}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := build(tc.n, tc.w); err == nil {
				t.Fatal("accepted invalid input")
			}
		})
	}
}

// TestReferenceSites checks physical placement, exact dependencies and allocation bounds.
func TestReferenceSites(t *testing.T) {
	t.Parallel()
	g, err := build(12, 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []edge{{4, 0}, {4, 1}, {5, 4}, {6, 5}, {7, 4}, {7, 2}, {5, 3}, {8, 0}, {8, 1}, {9, 8}, {10, 9}, {11, 8}, {11, 2}, {9, 3}}
	if !slices.Equal(g.links, want) || cap(g.links) != len(want) {
		t.Fatalf("links=%v capacity=%d", g.links, cap(g.links))
	}
	if !slices.Equal(g.placement, []int{0, 1, 2, 0, 0, 0, 0, 0, 1, 1, 1, 1}) {
		t.Fatal(g.placement)
	}
}

// TestBoundaries distinguishes a full worker allocation from a topology without sites.
func TestBoundaries(t *testing.T) {
	t.Parallel()
	if _, err := build(8, 8); err != nil {
		t.Fatal(err)
	}
	if _, err := measure(shared); err == nil {
		t.Fatal("missing site accepted")
	}
}

// TestBenchmarkCLI verifies every emitted size through a separate process.
func TestBenchmarkCLI(t *testing.T) {
	t.Parallel()
	if os.Getenv("LAB_CLI_TEST") == "child" {
		main()
		return
	}
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestBenchmarkCLI$")
	cmd.Env = append(os.Environ(), "LAB_CLI_TEST=child")
	data, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	for _, n := range []int{100, 1000, 10000, 100000, 1000000} {
		var r report
		if err := decoder.Decode(&r); err != nil || r.Devices != n {
			t.Fatalf("%v %v", r, err)
		}
	}
}

// TestBenchmarkExit checks that the default benchmark returns normally under the test runner.
func TestBenchmarkExit(t *testing.T) {
	t.Parallel()
	main()
}
