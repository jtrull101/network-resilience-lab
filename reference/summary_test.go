package reference

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// trialSummary captures a single run without treating available memory as process RSS.
type trialSummary struct {
	Telemetry                             *deliveryStats `json:",omitempty"`
	HostCPUMillis, PeakRSSKiB             int64
	WAN                                   *wanPlan          `json:",omitempty"`
	Circuits                              *[2]circuitResult `json:",omitempty"`
	Protocol                              string            `json:",omitempty"`
	Transitions                           *[2]observation   `json:",omitempty"`
	Engine                                string
	Endpoints                             int
	Split                                 bool
	SetupSeconds                          float64
	AvailableKiBBefore, AvailableKiBAfter int
	MaxRTTMillis                          [3]float64
}

// summarize requires observations from the beginning and end of setup and each steady phase.
func summarize(log string) (trialSummary, error) {
	var result trialSummary
	var started, connected float64
	var memory, phase, preflight int
	labelProbe := false
	for line := range strings.Lines(log) {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "MemAvailable:"):
			var available int
			if _, err := fmt.Sscanf(line, "MemAvailable: %d kB", &available); err != nil {
				return result, err
			}
			if memory == 0 {
				result.AvailableKiBBefore = available
			} else {
				result.AvailableKiBAfter = available
			}
			memory++
		case strings.HasPrefix(line, "prepared="):
			var prepared float64
			if _, err := fmt.Sscanf(line, "prepared=%f start=%f", &prepared, &started); err != nil {
				return result, err
			}
		case strings.HasPrefix(line, "connected="):
			if _, err := fmt.Sscanf(line, "connected=%f", &connected); err != nil {
				return result, err
			}
		case strings.HasPrefix(line, "pairs="):
			var pairs int
			if _, err := fmt.Sscanf(line, "pairs=%d", &pairs); err != nil || pairs != preflight+1 {
				return result, fmt.Errorf("unexpected pair count")
			}
			result.Endpoints = pairs * 2
		case strings.HasPrefix(line, "PING 198.18.0."):
			labelProbe = true
		case strings.HasPrefix(line, "LABEL "):
			labelProbe = false
		case strings.HasPrefix(line, "rtt min/avg/max/mdev = "):
			if labelProbe {
				continue
			}
			if memory == 1 {
				preflight++
				continue
			}
			if phase >= len(result.MaxRTTMillis) {
				return result, fmt.Errorf("extra phase")
			}
			fields := strings.Split(strings.TrimPrefix(line, "rtt min/avg/max/mdev = "), "/")
			if len(fields) != 4 {
				return result, fmt.Errorf("invalid RTT summary")
			}
			value, err := strconv.ParseFloat(fields[2], 64)
			if err != nil {
				return result, err
			}
			result.MaxRTTMillis[phase] = value
			phase++
		}
	}
	if memory != 2 || phase != len(result.MaxRTTMillis) || connected <= started || started <= 0 {
		return result, fmt.Errorf("incomplete setup or phase measurements")
	}
	result.SetupSeconds = connected - started
	return result, nil
}

// TestSummary checks the measurement boundary independently of KVM.
func TestSummary(t *testing.T) {
	t.Parallel()
	const setup = "MemAvailable: 1000 kB\nprepared=3.1 start=2.5\nconnected=4.0\nMemAvailable: 900 kB\n"
	const rtt = "rtt min/avg/max/mdev = 0.1/0.2/0.4/0.05 ms\n"
	for _, tc := range []struct {
		name, log string
		ok        bool
	}{
		{"complete", setup + strings.Repeat(rtt, 3), true}, {"missing recovery", setup + strings.Repeat(rtt, 2), false}, {"no resources", strings.Repeat(rtt, 3), false}, {"extra phase", setup + strings.Repeat(rtt, 4), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := summarize(tc.log)
			if (err == nil) != tc.ok {
				t.Fatal(err)
			}
			if tc.ok && (got.SetupSeconds != 1.5 || got.AvailableKiBAfter != 900 || got.AvailableKiBBefore != 1000 || got.MaxRTTMillis != [3]float64{0.4, 0.4, 0.4}) {
				t.Fatal(got)
			}
		})
	}
}

// TestPairProbes keeps preflight probes separate from the three failover phases.
func TestPairProbes(t *testing.T) {
	t.Parallel()
	const preflight = "MemAvailable: 1000 kB\nprepared=2.6 start=2.5\nconnected=4.0\nrtt min/avg/max/mdev = 1/1/1/0 ms\npairs=2 validated=4.2\nMemAvailable: 900 kB\n"
	const phase = "rtt min/avg/max/mdev = 0.1/0.2/0.4/0.05 ms\n"
	got, err := summarize(preflight + strings.Repeat(phase, 3))
	if err != nil || got.MaxRTTMillis != [3]float64{0.4, 0.4, 0.4} {
		t.Fatal(got, err)
	}
}

// TestMPLSPreflight prevents labeled probe RTTs from shifting the three steady measurements.
func TestMPLSPreflight(t *testing.T) {
	t.Parallel()
	const setup = "MemAvailable: 1000 kB\nprepared=2.6 start=2.5\nconnected=4.0\npairs=1 validated=4.1\nMemAvailable: 900 kB\n"
	const probe = "PING 198.18.0.1 (198.18.0.1) 56(84) bytes of data.\nrtt min/avg/max/mdev = 1/1/1/0 ms\nLABEL wan1 101 201 3\n"
	const phase = "rtt min/avg/max/mdev = 0.1/0.2/0.4/0.05 ms\n"
	got, err := summarize(setup + probe + strings.Repeat(phase, 3))
	if err != nil || got.MaxRTTMillis != [3]float64{0.4, 0.4, 0.4} {
		t.Fatal(got, err)
	}
}
