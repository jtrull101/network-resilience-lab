package reference

import "testing"

// TestEvidence rejects partial guest reports even if QEMU powers off normally.
func TestEvidence(t *testing.T) {
	t.Parallel()
	const phases = "LAB-BEGIN\nLAB-PASS baseline\nLAB-PASS outage\nLAB-PASS recovery\n"
	for _, tc := range []struct {
		name, output string
		valid        bool
	}{
		{"complete", phases + "LAB-END\n", true}, {"missing shutdown marker", phases, false},
		{"early end", "LAB-END\n" + phases, false}, {"wrong order", "LAB-BEGIN\nLAB-PASS outage\nLAB-PASS baseline\nLAB-PASS recovery\nLAB-END\n", false},
		{"partial token", phases + "LAB-ENDLESS\n", false},
		{"logging failed", phases + "Unable to set log file: /run/frr/plant/zebra.log\nLAB-END\n", false},
		{"deprecated command", phases + "This command is deprecated, because it is not VRF-aware.\nLAB-END\n", false},
		{"missing config", phases + "vty_open_config: failed to open configuration file\nLAB-END\n", false},
		{"write error", phases + "buffer_flush_available: write error on fd 2\nLAB-END\n", false},
		{"BGP collision", phases + "BGP OPEN receipt failed\nLAB-END\n", false},
		{"invalid config", phases + "No such command on config line 1: log syslog informational\nLAB-END\n", false},
		{"management offline", phases + "BE-client: msg_conn_send_msg: can't send message on closed connection\nLAB-END\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if complete(tc.output) != tc.valid {
				t.Fatal(tc.name)
			}
		})
	}
}
