//go:build kvm

package reference

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// guestFile writes a private cloud-init payload.
func guestFile(t *testing.T, dir, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

// pair creates a private link with no host interface or listening socket.
func pair(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	a, b := os.NewFile(uintptr(fds[0]), "first"), os.NewFile(uintptr(fds[1]), "second")
	for _, file := range []*os.File{a, b} {
		t.Cleanup(func() {
			if err := file.Close(); err != nil {
				t.Error(err)
			}
		})
	}
	return a, b
}

// attach passes the wire as the first inherited descriptor in each QEMU process.
func attach(vm *exec.Cmd, wire *os.File, suffix string) {
	vm.ExtraFiles = []*os.File{wire}
	vm.Args = append(vm.Args, "-netdev", "socket,id=data,fd=3", "-device", "virtio-net-pci,netdev=data,mac=52:54:00:00:00:"+suffix)
}

// TestSplit verifies failover with the destination on an independent Linux kernel.
func TestSplit(t *testing.T) {
	t.Parallel()
	for _, engine := range []string{"reference", "mininet", "core", "containerlab"} {
		t.Run(engine, func(t *testing.T) { t.Parallel(); splitTrial(t, engine) })
	}
}

// splitTrial starts the remote service before the worker and closes both private links.
func splitTrial(t *testing.T, engine string) {
	t.Helper()
	plant, remote := pair(t)

	ctx, cancel := context.WithTimeout(t.Context(), 2*deadline)
	defer cancel()
	verifyImage(t, ctx)
	dir := t.TempDir()
	seed := filepath.Join(dir, "remote.iso")
	script := readAsset(t, "remote")
	args := []string{"-as", "mkisofs", "-quiet", "-V", "cidata", "-J", "-r", "-o", seed, guestFile(t, dir, "meta-data", []byte("instance-id: remote\n")), guestFile(t, dir, "user-data", script), guestFile(t, dir, "network-config", readAsset(t, "network-config"))}
	if out, err := exec.CommandContext(ctx, "xorriso", args...).CombinedOutput(); err != nil {
		t.Fatalf("%s %v", out, err)
	}
	// Keep kernel output separate from the bidirectional protocol.
	boot := filepath.Join(dir, "boot.log")
	vm := guestCommand(ctx, seed, "file:"+boot, "stdio")
	attach(vm, remote, "02")
	control, err := vm.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	var diagnostics bytes.Buffer
	vm.Stderr = &diagnostics
	stdout, err := vm.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	ready, finished := false, false
	if err := vm.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if !finished {
			cancel()
			if data, readErr := os.ReadFile(boot); readErr == nil {
				t.Logf("boot tail: %s", data[max(0, len(data)-800):])
			} else {
				t.Error(readErr)
			}
		}
		if err := vm.Wait(); err != nil {
			t.Errorf("%v %s", err, diagnostics.String())
		}
	}()
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		switch line {
		case "REMOTE-READY":
			ready = true
			runGuest(t, engine, plant, 1)
			if _, err := io.WriteString(control, "finish\n"); err != nil {
				t.Fatal(err)
			}
		case "REMOTE-END":
			finished = true
		default:
			t.Errorf("unexpected guest status %q", line)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if !ready || !finished {
		t.Fatal("remote did not complete")
	}
}
