package reference

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// circuitResult records rates in Mbps and observed MPLS forwarding evidence.
type circuitResult struct {
	Path                                    string
	ForwardMbps, ReverseMbps                float64
	IncomingLabel, OutgoingLabel, Delivered int
}

// admission requires both directions on both paths and independent label evidence.
func admission(log string) ([2]circuitResult, error) {
	var links [2]circuitResult
	rates, labels := 0, 0
	for raw := range strings.Lines(log) {
		line := strings.TrimSpace(raw)
		switch {
		case strings.HasPrefix(line, "RATE "):
			if rates == len(links) {
				return links, fmt.Errorf("extra rate record")
			}
			link := &links[rates]
			if _, err := fmt.Sscanf(line, "RATE %s %f %f", &link.Path, &link.ForwardMbps, &link.ReverseMbps); err != nil {
				return links, err
			}
			if link.Path != fmt.Sprintf("wan%d", rates+1) || !withinBudget(link.Path, link.ForwardMbps, link.ReverseMbps) {
				return links, fmt.Errorf("rate gate: %s", line)
			}
			rates++
		case strings.HasPrefix(line, "LABEL "):
			if rates != len(links) || labels == len(links) {
				return links, fmt.Errorf("unexpected label record")
			}
			link := &links[labels]
			var path string
			if _, err := fmt.Sscanf(line, "LABEL %s %d %d %d", &path, &link.IncomingLabel, &link.OutgoingLabel, &link.Delivered); err != nil {
				return links, err
			}
			if path != link.Path || link.IncomingLabel != 101+labels || link.OutgoingLabel != 201+labels || link.Delivered != 3 {
				return links, fmt.Errorf("label gate: %s", line)
			}
			labels++
		}
	}
	if labels != len(links) {
		return links, fmt.Errorf("incomplete label evidence")
	}
	return links, nil
}

// TestAdmission rejects partial proof, mislabeling, mixed paths and directional misses.
func TestAdmission(t *testing.T) {
	t.Parallel()
	const rates = "RATE wan1 980 960\nRATE wan2 98 96\n"
	const labels = "LABEL wan1 101 201 3\nLABEL wan2 102 202 3\n"
	for _, tc := range []struct {
		name, log string
		valid     bool
	}{
		{"complete", rates + labels, true}, {"no rates", labels, false}, {"no labels", rates, false}, {"duplicate", rates + labels + labels, false},
		{"unidirectional miss", strings.Replace(rates, "960", "870", 1) + labels, false}, {"no swap", rates + strings.Replace(labels, "201", "101", 1), false},
		{"lost reply", rates + strings.Replace(labels, "202 3", "202 2", 1), false}, {"wrong link", rates + strings.Replace(labels, "wan2", "wan1", 1), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := admission(tc.log)
			if (err == nil) != tc.valid {
				t.Fatal(err)
			}
		})
	}
}

// TestUbuntuSnapshot keeps the guest libraries and kernel modules on the same dated archive.
func TestUbuntuSnapshot(t *testing.T) {
	t.Parallel()
	manifest, err := os.ReadFile("routing.packages")
	if err != nil {
		t.Fatal(err)
	}
	const snapshot = "https://snapshot.ubuntu.com/ubuntu/20261017T000000Z/pool/"
	for _, file := range []string{"libcares2.deb", "libjson-c5.deb", "libpcre2-posix3.deb", "modules.deb"} {
		t.Run(file, func(t *testing.T) {
			t.Parallel()
			matches := 0
			for line := range strings.Lines(string(manifest)) {
				fields := strings.Fields(line)
				if len(fields) != 3 {
					t.Fatalf("bad manifest row %q", line)
				}
				if fields[2] == file {
					matches++
					if !strings.HasPrefix(fields[1], snapshot) {
						t.Errorf("outside pinned Ubuntu snapshot: %s", fields[1])
					}
				}
			}
			if matches != 1 {
				t.Fatalf("expected one source, got %d", matches)
			}
		})
	}
}
