package reference

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestOfflineStartup simulates the guest service manager without touching host services.
func TestOfflineStartup(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("user-data")
	if err != nil {
		t.Fatal(err)
	}
	_, start, ok := strings.Cut(string(data), "echo LAB-BEGIN\n")
	setup, _, mounted := strings.Cut(start, "mount -o ro")
	if !ok || !mounted {
		t.Fatal("guest startup boundaries missing")
	}
	for _, tc := range []struct {
		name, status, want string
		success            bool
	}{
		{"offline", "0", "stop systemd-timesyncd.service\nready\n", true},
		{"stop failed", "1", "stop systemd-timesyncd.service\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			script := "systemctl() { echo \"$*\"; return " + tc.status + "; }\n" + setup + "echo ready"
			out, err := exec.Command("bash", "-eu", "-c", script).CombinedOutput()
			if (err == nil) != tc.success || string(out) != tc.want {
				t.Fatalf("startup %q, error %v", out, err)
			}
		})
	}
}
