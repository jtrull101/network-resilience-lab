package reference

import (
	"fmt"
	"strings"
)

// observation records observer latency separately from the longest reply gap.
type observation struct {
	Path                                       string
	RouteMicros, ReplyMicros, LongestGapMicros int64
	MissingSequences                           int
}

// changes rejects a missing, duplicate or out-of-order link event.
func changes(log, protocol string) ([2]observation, error) {
	var result [2]observation
	expected := [...]string{"down wan2", "up wan1"}
	n := 0
	for line := range strings.Lines(log) {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "TRANSITION ") {
			continue
		}
		if n >= len(result) {
			return result, fmt.Errorf("unexpected extra transition")
		}
		var got, state string
		change := &result[n]
		if _, err := fmt.Sscanf(line, "TRANSITION %s %s %s %d %d %d %d", &got, &state, &change.Path, &change.RouteMicros, &change.ReplyMicros, &change.LongestGapMicros, &change.MissingSequences); err != nil {
			return result, err
		}
		if got != protocol || state+" "+change.Path != expected[n] || change.RouteMicros <= 0 || change.ReplyMicros < change.RouteMicros || change.LongestGapMicros <= 0 || change.MissingSequences < 0 {
			return result, fmt.Errorf("unexpected transition %q", line)
		}
		n++
	}
	if n != len(result) {
		return result, fmt.Errorf("expected both transitions, got %d", n)
	}
	return result, nil
}
