//go:build kvm

// Package reference runs a disposable, disconnected Linux reference lab.
package reference

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

const (
	image    = "/var/lib/ci-vm/images/cloud-04e8f2461a16.img"
	digest   = "04e8f2461a16a44e78a370284471f29616cdd9baf1893df25807b71f985b6c94"
	deadline = 2 * time.Minute
)

// TestReference requires ordered phase evidence because QEMU exits cleanly even on guest failure.
func TestReference(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), deadline)
	defer cancel()
	dir := t.TempDir()
	check := exec.CommandContext(ctx, "sha256sum", "-c", "-")
	check.Stdin = bytes.NewBufferString(digest + "  " + image + "\n")
	if out, err := check.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	meta := filepath.Join(dir, "meta-data")
	if err := os.WriteFile(meta, []byte("instance-id: lab-reference\n"), 0600); err != nil {
		t.Fatal(err)
	}
	iso := filepath.Join(dir, "seed.iso")
	if out, err := exec.CommandContext(ctx, "xorriso", "-as", "mkisofs", "-quiet", "-V", "cidata", "-J", "-r", "-o", iso, meta, "user-data", "network-config").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	vm := exec.CommandContext(ctx, "qemu-system-x86_64", "-enable-kvm", "-cpu", "host", "-m", "1536", "-netdev", "hubport,id=isolated,hubid=0", "-device", "virtio-net-pci,netdev=isolated,mac=52:54:00:12:34:56", "-display", "none", "-serial", "stdio", "-no-reboot", "-drive", "if=virtio,format=qcow2,snapshot=on,file="+image, "-cdrom", iso)
	out, err := vm.CombinedOutput()
	if err != nil {
		t.Errorf("guest: %v", err)
	}
	_, log, ok := bytes.Cut(out, []byte("LAB-BEGIN"))
	if !ok {
		t.Fatalf("guest setup failed: %s", out[max(0, len(out)-1500):])
	}
	evidence, _, _ := bytes.Cut(log, []byte("LAB-END"))
	t.Log(string(evidence))
	for _, phase := range []string{"baseline", "outage", "recovery"} {
		_, log, ok = bytes.Cut(log, []byte("LAB-PASS "+phase))
		if !ok {
			t.Fatalf("missing phase %s", phase)
		}
	}
}
