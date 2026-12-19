package main

import (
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
			if err != nil || !slices.Equal(ref.links, g.links) {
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
