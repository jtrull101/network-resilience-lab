package reference

import (
	"slices"
	"strings"
)

// complete accepts exactly one ordered run, including its terminal marker.
func complete(log string) bool {
	expected := []string{"LAB-BEGIN", "LAB-PASS baseline", "LAB-PASS outage", "LAB-PASS recovery", "LAB-END"}
	var got []string
	for line := range strings.Lines(log) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "LAB-") {
			got = append(got, line)
		}
	}
	return slices.Equal(got, expected)
}
