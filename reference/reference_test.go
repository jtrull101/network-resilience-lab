//go:build kvm

// Package reference runs a disposable, disconnected Linux reference lab.
package reference

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"
)

// Keep every guest in the matrix on the same version, even during concurrent edits.
//
//go:embed user-data remote network-config provision lab.clab.yml load density packages routing routing.packages mpls wan
var payload embed.FS

const (
	image    = "/var/lib/ci-vm/images/cloud-04e8f2461a16.img"
	digest   = "04e8f2461a16a44e78a370284471f29616cdd9baf1893df25807b71f985b6c94"
	deadline = 2 * time.Minute
)

// TestReference requires ordered phase evidence because QEMU exits cleanly even on guest failure.
func TestReference(t *testing.T) {
	t.Parallel()
	runGuest(t, "reference", nil, 1)
}

// TestEngines provisions each candidate from the offline cache.
func TestEngines(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"mininet", "core", "containerlab"} {
		t.Run(name, func(t *testing.T) { t.Parallel(); runGuest(t, name, nil, 1) })
	}
}

// runGuest boots a private overlay and requires explicit evidence from all phases.
func runGuest(t *testing.T, name string, wire *os.File, pairs int) {
	t.Helper()
	executeTrial(t, name, wire, pairs, trialOptions{})
}

type trialOptions struct {
	protocol  string
	plan      *wanPlan
	telemetry bool
	replay    *replayPlan
}

// executeTrial provisions an immutable guest and checks all required observations.
func executeTrial(t *testing.T, name string, wire *os.File, pairs int, options trialOptions) trialSummary {
	protocol, plan := options.protocol, options.plan
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), deadline)
	defer cancel()
	dir := t.TempDir()
	verifyImage(t, ctx)
	meta := filepath.Join(dir, "meta-data")
	if err := os.WriteFile(meta, []byte("instance-id: lab-reference\n"), 0600); err != nil {
		t.Fatal(err)
	}
	iso := filepath.Join(dir, "seed.iso")
	engine := filepath.Join(dir, "engine")
	if err := os.WriteFile(engine, []byte(name+" "+strconv.Itoa(pairs)+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"-as", "mkisofs", "-quiet", "-V", "cidata", "-J", "-r", "-o", iso, meta, engine}
	for _, file := range []string{"user-data", "network-config", "provision", "lab.clab.yml", "load", "density"} {
		args = append(args, guestFile(t, dir, file, readAsset(t, file)))
	}
	if options.replay != nil {
		encoded, err := json.Marshal(options.replay)
		if err != nil {
			t.Fatal(err)
		}
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		args = append(args, guestFile(t, dir, "graph", encoded))
		binary, err := os.ReadFile(exe)
		if err != nil {
			t.Fatal(err)
		}
		args = append(args, guestFile(t, dir, "observer", binary))
	}
	if options.telemetry {
		args = append(args, guestFile(t, dir, "telemetry", nil))
	}
	if wire != nil {
		args = append(args, guestFile(t, dir, "split", nil))
	}
	if protocol != "" || plan != nil {
		if plan != nil {
			models := string(plan.Primary.Model) + " " + string(plan.Backup.Model) + "\n"
			args = append(args, guestFile(t, dir, "models", []byte(models)), guestFile(t, dir, "wan", readAsset(t, "wan")))
		} else {
			args = append(args, guestFile(t, dir, "protocol", []byte(protocol)))
		}
		executable, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		binary, err := os.ReadFile(executable)
		if err != nil {
			t.Fatal(err)
		}
		args = append(args, guestFile(t, dir, "observer", binary), guestFile(t, dir, "routing", readAsset(t, "routing")), guestFile(t, dir, "mpls", readAsset(t, "mpls")))
		for line := range bytes.Lines(readAsset(t, "routing.packages")) {
			file := string(bytes.Fields(line)[2])
			if file == "modules.deb" {
				file = "mpls.tar"
			}
			args = append(args, filepath.Join("../.cache/engines", file))
		}
	}
	if name == "mininet" {
		args = append(args, "../.cache/engines/mnexec")
	} else if name != "reference" {
		prefixes := map[string][]string{"core": {"core_", "libev4_"}, "containerlab": {"docker-", "containerlab_"}}
		for line := range bytes.Lines(readAsset(t, "packages")) {
			fields := bytes.Fields(line)
			for _, prefix := range prefixes[name] {
				if bytes.HasPrefix(fields[2], []byte(prefix)) {
					args = append(args, filepath.Join("../.cache/engines", string(fields[2])))
				}
			}
		}
	}
	if out, err := exec.CommandContext(ctx, "xorriso", args...).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}

	// Keep the guest login prompt and boot output off the test evidence channel.
	evidenceFile := filepath.Join(dir, "trial.log")
	vm := guestCommand(ctx, iso, "stdio", "file:"+evidenceFile)
	if wire != nil {
		attach(vm, wire, "01")
	}
	boot, err := vm.CombinedOutput()
	if err != nil {
		t.Errorf("guest: %v, boot tail: %s", err, boot[max(0, len(boot)-1200):])
	}
	out, err := os.ReadFile(evidenceFile)
	if err != nil {
		t.Fatal(err)
	}
	_, log, ok := bytes.Cut(out, []byte("LAB-BEGIN"))
	if !ok {
		t.Fatalf("guest setup failed: %s %s", out, boot[max(0, len(boot)-1500):])
	}
	evidence, _, _ := bytes.Cut(log, []byte("LAB-END"))
	t.Log(string(evidence))

	if options.replay != nil {
		return replayEvidence(t, string(out), *options.replay)
	}
	if !complete(string(out)) {
		t.Fatal("incomplete or invalid evidence")
	}
	summary, err := summarize(string(evidence))
	if err != nil {
		t.Fatal(err)
	}
	if options.telemetry {
		value, err := readTelemetry(string(evidence))
		if err != nil {
			t.Fatal(err)
		}
		summary.Telemetry = &value
	}
	summary.Engine = name
	summary.HostCPUMillis = (vm.ProcessState.UserTime() + vm.ProcessState.SystemTime()).Milliseconds()
	usage, ok := vm.ProcessState.SysUsage().(*syscall.Rusage)
	if !ok || usage.Maxrss <= 0 || summary.HostCPUMillis <= 0 {
		t.Fatal("missing QEMU resource usage")
	}
	summary.PeakRSSKiB = usage.Maxrss
	if protocol != "" || plan != nil {
		gates, err := admission(string(evidence))
		if err != nil {
			t.Fatal(err)
		}
		summary.Circuits = &gates
	}
	if plan != nil {
		if err := plan.verifyReplay(string(evidence)); err != nil {
			t.Fatal(err)
		}
		summary.WAN = plan
	}
	if protocol != "" {
		observed, err := changes(string(evidence), protocol)
		if err != nil {
			t.Fatal(err)
		}
		summary.Protocol = protocol
		summary.Transitions = &observed
	}
	if summary.Endpoints != pairs*2 {
		t.Fatal("incorrect endpoint count")
	}
	summary.Split = wire != nil
	encoded, err := json.Marshal(summary)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("RESULT %s", encoded)
	return summary
}

// readAsset reads the payload captured when the test binary was built.
func readAsset(t *testing.T, name string) []byte {
	t.Helper()
	data, err := payload.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// guestCommand boots an immutable base with private writes and an isolated management NIC.
func guestCommand(ctx context.Context, iso, boot, trial string) *exec.Cmd {
	return exec.CommandContext(ctx, "qemu-system-x86_64", "-enable-kvm", "-cpu", "host", "-smp", "2", "-m", "1536", "-netdev", "hubport,id=isolated,hubid=0", "-device", "virtio-net-pci,netdev=isolated,mac=52:54:00:12:34:56", "-display", "none", "-serial", boot, "-serial", trial, "-no-reboot", "-drive", "if=virtio,format=qcow2,snapshot=on,file="+image, "-cdrom", iso)
}

// verifyImage rejects a guest image that differs from the pinned Ubuntu release.
func verifyImage(t *testing.T, ctx context.Context) {
	t.Helper()
	check := exec.CommandContext(ctx, "sha256sum", "-c", "-")
	check.Stdin = bytes.NewBufferString(digest + "  " + image + "\n")
	if out, err := check.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
}

// TestDensity checks every resident endpoint pair before the failover trial.
func TestDensity(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"mininet", "core", "containerlab"} {
		for _, pairs := range []int{5, 50} {
			t.Run(name+"/"+strconv.Itoa(pairs*2), func(t *testing.T) { t.Parallel(); runGuest(t, name, nil, pairs) })
		}
	}
}
