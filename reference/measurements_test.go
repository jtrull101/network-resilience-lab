package reference

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// deliveryStats records application acknowledgements during a second, loaded failover.
type deliveryStats struct {
	Frames, Late, BeforeLate, FinalLate, PeakPending, PendingAtRestore      int
	BackupRouteMS, PrimaryRouteMS, DrainMS, P50MS, P95MS, MaxControlDelayMS float64
}

const (
	frameBytes   = 400_000
	framePeriod  = 20 * time.Millisecond
	frameCount   = 450
	cutFrame     = 100
	restoreFrame = 250
	steadyFrames = 50
	freshness    = 100 * time.Millisecond
)

// percentile uses nearest rank on a private copy of a nonempty sample.
func percentile(sample []float64, rank int) float64 {
	ordered := slices.Clone(sample)
	slices.Sort(ordered)
	return ordered[(rank*len(ordered)-1)/100]
}

// milliseconds retains sub-millisecond timing in reports.
func milliseconds(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }

// measureDelivery matches every issue to one in-order application acknowledgement.
func measureDelivery(sent, acks []time.Time, restore time.Time) (deliveryStats, error) {
	var result deliveryStats
	if len(sent) != frameCount || len(acks) != len(sent) {
		return result, errors.New("incomplete delivery trace")
	}
	var delays []float64
	delivered := 0
	for i, start := range sent {
		if acks[i].Before(start) || (i > 0 && (acks[i].Before(acks[i-1]) || start.Before(sent[i-1]))) {
			return result, errors.New("unordered trace")
		}
		for delivered < i && !acks[delivered].After(start) {
			delivered++
		}
		result.PeakPending = max(result.PeakPending, i+1-delivered)
		if !start.After(restore) && acks[i].After(restore) {
			result.PendingAtRestore++
			result.DrainMS = milliseconds(acks[i].Sub(restore))
		}
		latency := acks[i].Sub(start)
		if latency > freshness {
			result.Late++
			if i < steadyFrames {
				result.BeforeLate++
			}
			if i >= frameCount-steadyFrames {
				result.FinalLate++
			}
		}
		delays = append(delays, milliseconds(latency))
	}
	result.Frames = len(sent)
	result.P50MS = percentile(delays, 50)
	result.P95MS = percentile(delays, 95)
	return result, nil
}

// readTelemetry rejects a missing demonstration of overload or incomplete recovery.
func readTelemetry(log string) (deliveryStats, error) {
	return parseDelivery(log, true)
}

// parseDelivery separates evidence integrity from the expected overload demonstration.
func parseDelivery(log string, overload bool) (deliveryStats, error) {
	var stats deliveryStats
	records := 0
	for line := range strings.Lines(log) {
		if data, ok := strings.CutPrefix(strings.TrimSpace(line), "DELIVERY "); ok {
			records++
			if err := json.Unmarshal([]byte(data), &stats); err != nil {
				return stats, err
			}
		}
	}
	if records != 1 || stats.Frames != frameCount || stats.Late < 0 || stats.Late > frameCount || stats.BeforeLate != 0 || stats.FinalLate != 0 || stats.PeakPending < stats.PendingAtRestore || stats.BackupRouteMS <= 0 || stats.PrimaryRouteMS <= 0 || stats.P95MS <= 0 || (overload && (stats.Late == 0 || stats.PendingAtRestore <= 0 || stats.DrainMS <= 0 || stats.P95MS <= milliseconds(freshness))) {
		return stats, fmt.Errorf("invalid overload or recovery evidence: %+v", stats)
	}
	return stats, nil
}

// TestPercentile exercises interpolation boundaries and retains original sample order.
func TestPercentile(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		values  []float64
		p, want int
	}{
		{"three median", []float64{4, 1, 3}, 50, 3}, {"three tail", []float64{4, 1, 3}, 95, 4}, {"even median", []float64{4, 1, 3, 2}, 50, 2}, {"single", []float64{7}, 95, 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			initial := slices.Clone(tc.values)
			if percentile(tc.values, tc.p) != float64(tc.want) || !slices.Equal(initial, tc.values) {
				t.Fatal(tc)
			}
		})
	}
}

// TestDeliveryTrace simulates a queue that drains after restoration.
func TestDeliveryTrace(t *testing.T) {
	t.Parallel()
	origin := time.Unix(0, 0)
	sent := make([]time.Time, frameCount)
	ack := make([]time.Time, frameCount)
	for i := range sent {
		sent[i] = origin.Add(time.Duration(i) * framePeriod)
		ack[i] = sent[i].Add(time.Millisecond)
		if i >= cutFrame && i < restoreFrame {
			ack[i] = sent[i].Add(200 * time.Millisecond)
		}
		if i > 0 && ack[i].Before(ack[i-1]) {
			ack[i] = ack[i-1]
		}
	}
	result, err := measureDelivery(sent, ack, sent[restoreFrame])
	if err != nil || result.P50MS != 1 || result.P95MS != 200 || result.PendingAtRestore != 10 || result.DrainMS != 180 || result.PeakPending != 10 || result.Late != 154 {
		t.Fatal(result, err)
	}
	result.BackupRouteMS = 30
	result.PrimaryRouteMS = 1000
	record, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	line := "DELIVERY " + string(record) + "\n"
	for _, tc := range []struct {
		name, input string
		ok          bool
	}{
		{"valid", line, true}, {"duplicate", line + line, false}, {"missing", "", false}, {"malformed", "DELIVERY {", false}, {"stale after restoration", strings.Replace(line, "\"FinalLate\":0", "\"FinalLate\":1", 1), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := readTelemetry(tc.input); (err == nil) != tc.ok {
				t.Fatal(err)
			}
		})
	}
	if _, err := measureDelivery(sent, ack[1:], sent[restoreFrame]); err == nil {
		t.Fatal("missing ack accepted")
	}
	ack[1] = origin
	if _, err := measureDelivery(sent, ack, sent[restoreFrame]); err == nil {
		t.Fatal("reordered ack accepted")
	}
}
