//go:build kvm

package reference

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

const probeInterval = 20 * time.Millisecond

type reply struct {
	sequence int
	at       time.Time
}

// transition brackets the carrier change with real replies from fixed loopback addresses.
func transition(t *testing.T, protocol, state, path string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 2*convergenceBudget)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ping", "-n", "-i", strconv.FormatFloat(probeInterval.Seconds(), 'f', -1, 64), "-I", source, destination)
	cmd.Stderr = os.Stderr
	stream, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	replies := make(chan reply, 2*convergenceBudget/probeInterval)
	finished := make(chan error, 1)
	go func() {
		defer close(replies)
		scanner := bufio.NewScanner(stream)
		for scanner.Scan() {
			line := scanner.Text()
			if !strings.Contains(line, "bytes from "+destination+":") {
				continue
			}
			_, tail, ok := strings.Cut(line, "icmp_seq=")
			if !ok {
				continue
			}
			number, _, _ := strings.Cut(tail, " ")
			seq, err := strconv.Atoi(number)
			if err != nil {
				finished <- err
				return
			}
			replies <- reply{seq, time.Now()}
		}
		finished <- scanner.Err()
	}()
	defer func() {
		if err := cmd.Process.Signal(os.Interrupt); err != nil {
			t.Error(err)
		}
		if err := <-finished; err != nil {
			t.Error(err)
		}
		if err := cmd.Wait(); err != nil {
			t.Error(err)
		}
	}()
	first, ok := <-replies
	if !ok {
		t.Fatal("no reply before injection")
	}
	start := time.Now()
	command(t, "ip", "-n", "service", "link", "set", "peer1", state)
	waitRoute(t, protocol, path)
	installed := time.Now()
	previous := first
	var longest time.Duration
	missing := 0
	for current := range replies {
		if current.sequence <= previous.sequence {
			t.Fatal("duplicate or reordered reply")
		}
		missing += current.sequence - previous.sequence - 1
		longest = max(longest, current.at.Sub(previous.at))
		previous = current
		if current.at.After(installed) {
			fmt.Printf("TRANSITION %s %s %s %d %d %d %d\n", protocol, state, path, installed.Sub(start).Microseconds(), current.at.Sub(start).Microseconds(), longest.Microseconds(), missing)
			return
		}
	}
	t.Fatal("missing post-route reply")
}
