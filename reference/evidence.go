package reference

import (
	"slices"
	"strings"
)

// complete accepts exactly one ordered run, including its terminal marker.
func complete(log string) bool {
	expected := []string{"LAB-BEGIN", "LAB-PASS baseline", "LAB-PASS outage", "LAB-PASS recovery", "LAB-END"}
	for _, diagnostic := range [...]string{
		"Unable to set log file:", "No such command on config line",
		"can't send message on closed connection", "vty_open_config: failed to open configuration file",
		"This command is deprecated", "write error on fd", "BGP OPEN receipt failed",
	} {
		if strings.Contains(log, diagnostic) {
			return false
		}
	}
	var got []string
	for line := range strings.Lines(log) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "LAB-") {
			got = append(got, line)
		}
	}
	return slices.Equal(got, expected)
}
