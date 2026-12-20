//go:build kvm

package reference

import (
	"fmt"
	"testing"
)

// TestProfile measures each size in fresh guests and declines to summarize incomplete cohorts.
func TestProfile(t *testing.T) {
	t.Parallel()
	const repetitions = 3
	for _, size := range []int{10, 50, 100, 150} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			engines := [...]string{"mininet", "core", "containerlab"}
			var samples [len(engines)][repetitions]trialSummary
			t.Cleanup(func() {
				for i, engine := range engines {
					var setup, cpu, memory []float64
					for _, s := range samples[i] {
						if s.Engine != engine || s.Endpoints != size {
							continue
						}
						setup = append(setup, s.SetupSeconds)
						cpu = append(cpu, float64(s.HostCPUMillis)/1000)
						memory = append(memory, float64(s.PeakRSSKiB)/1024)
					}
					if len(setup) != repetitions {
						t.Errorf("incomplete %s/%d: %d of %d", engine, size, len(setup), repetitions)
						continue
					}
					t.Logf("PROFILE %s/%d n=%d P50/P95(max) setup_s=%.3f/%.3f cpu_s=%.3f/%.3f peak_MiB=%.1f/%.1f", engine, size, repetitions, percentile(setup, 50), percentile(setup, 95), percentile(cpu, 50), percentile(cpu, 95), percentile(memory, 50), percentile(memory, 95))
				}
			})
			for rep := range repetitions {
				for i, engine := range engines {
					t.Run(fmt.Sprintf("%s/%d", engine, rep+1), func(t *testing.T) {
						t.Parallel()
						s := executeTrial(t, engine, nil, size/2, trialOptions{})
						if !t.Failed() {
							samples[i][rep] = s
						}
					})
				}
			}
		})
	}
}
