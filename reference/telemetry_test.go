//go:build kvm

package reference

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"testing"
	"time"
)

const brokerAddress = destination + ":20100"

// TestTelemetry runs a second OSPF failure under application demand after normal admission.
func TestTelemetry(t *testing.T) {
	t.Parallel()
	for _, engine := range []string{"reference", "mininet", "core", "containerlab"} {
		t.Run(engine, func(t *testing.T) {
			t.Parallel()
			executeTrial(t, engine, nil, 1, trialOptions{protocol: "ospf", telemetry: true})
		})
	}
}

// serveTelemetry acknowledges only complete ordered frames matching an independent tank replay.
func serveTelemetry(t *testing.T) {
	addr, err := net.ResolveTCPAddr("tcp4", brokerAddress)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.ListenTCP("tcp4", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer closeFlow(t, listener)
	limit := time.Now().Add(convergenceBudget)
	if err := listener.SetDeadline(limit); err != nil {
		t.Fatal(err)
	}
	fmt.Println("READY")
	conn, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer closeFlow(t, conn)
	if err := conn.SetDeadline(limit); err != nil {
		t.Fatal(err)
	}
	frame := make([]byte, frameBytes)
	expected := tank{current: reading{Level: lowWater}}
	for range frameCount {
		if _, err := io.ReadFull(conn, frame); err != nil {
			t.Fatal(err)
		}
		expected, _ = expected.step(true)
		var header [6]byte
		encodeReading(header[:], expected.current)
		if header != [6]byte(frame[:6]) {
			t.Fatal("invalid control state or sequence", expected.current)
		}
		if _, err := conn.Write(header[:4]); err != nil {
			t.Fatal(err)
		}
	}
}

type production struct {
	sent     [frameCount]time.Time
	maxDelay time.Duration
}

// produce drives a scheduled stream of local control events without waiting on delivery.
func produce(queue chan<- reading, events chan<- int) production {
	defer close(queue)
	var trace production
	local := tank{current: reading{Level: lowWater}}
	start := time.Now()
	for i := range trace.sent {
		due := start.Add(time.Duration(i) * framePeriod)
		// Each timer releases one frame at its absolute issue time, even if another frame was delayed.
		timer := time.NewTimer(time.Until(due))
		<-timer.C
		local, _ = local.step(true)
		trace.sent[i] = time.Now()
		trace.maxDelay = max(trace.maxDelay, trace.sent[i].Sub(due))
		queue <- local.current
		if i == cutFrame || i == restoreFrame {
			events <- i
		}
	}
	return trace
}

// loadedTransition measures route installation while the producer continues independently.
func loadedTransition(t *testing.T, protocol, state, path string) (time.Time, float64) {
	t.Helper()
	start := time.Now()
	command(t, "ip", "-n", "service", "link", "set", "peer1", state)
	waitRoute(t, protocol, path)
	elapsed := time.Since(start)
	checkManagement(t)
	return start, milliseconds(elapsed)
}

// exerciseTelemetry drains the bounded queue and requires all receiver acknowledgements.
func exerciseTelemetry(t *testing.T, conn net.Conn, change trafficTransition) deliveryStats {
	t.Helper()
	frames := make(chan reading, frameCount)
	events := make(chan int, 2)
	done := make(chan production, 1)
	writes, reads := make(chan error, 1), make(chan error, 1)
	acks := make([]time.Time, frameCount)
	go func() { writes <- sendTelemetry(conn, frames) }()
	go func() { reads <- receiveAcks(conn, acks) }()
	go func() { done <- produce(frames, events) }()
	if <-events != cutFrame {
		t.Fatal("missing fault event")
	}
	_, backup := change(t, "down", "wan2")
	if <-events != restoreFrame {
		t.Fatal("missing restoration event")
	}
	restored, primary := change(t, "up", "wan1")
	trace := <-done
	if err := <-writes; err != nil {
		t.Fatal(err)
	}
	if err := <-reads; err != nil {
		t.Fatal(err)
	}
	result, err := measureDelivery(trace.sent[:], acks, restored)
	if err != nil {
		t.Fatal(err)
	}
	result.BackupRouteMS = backup
	result.PrimaryRouteMS = primary
	result.MaxControlDelayMS = milliseconds(trace.maxDelay)
	return result
}

// runTelemetry binds to the advertised plant loopback so the TCP session survives a path change.
func runTelemetry(t *testing.T, protocol string) {
	streamTelemetry(t, func(t *testing.T, state, path string) (time.Time, float64) {
		return loadedTransition(t, protocol, state, path)
	})
}

type trafficTransition func(*testing.T, string, string) (time.Time, float64)

// streamTelemetry runs the same load for dynamic and compiled routing.
func streamTelemetry(t *testing.T, change trafficTransition) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), convergenceBudget)
	defer cancel()
	server := exec.CommandContext(ctx, "ip", "netns", "exec", "service", "/usr/local/bin/observer", "-test.run", "^TestRouting$")
	server.Env = append(os.Environ(), "LAB_BROKER=1")
	server.Stderr = os.Stderr
	pipe, err := server.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := server.Wait(); err != nil {
			t.Error(err)
		}
	}()
	stream := bufio.NewReader(pipe)
	if line, err := stream.ReadString('\n'); err != nil || line != "READY\n" {
		t.Fatalf("broker readiness %q %v", line, err)
	}
	dialer := net.Dialer{LocalAddr: &net.TCPAddr{IP: net.ParseIP(source)}}
	conn, err := dialer.DialContext(ctx, "tcp4", brokerAddress)
	if err != nil {
		t.Fatal(err)
	}
	defer closeFlow(t, conn)
	if err := conn.SetDeadline(time.Now().Add(convergenceBudget)); err != nil {
		t.Fatal(err)
	}
	stats := exerciseTelemetry(t, conn, change)
	out, err := io.ReadAll(stream)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Print(string(out))
	encoded, err := json.Marshal(stats)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("DELIVERY %s\n", encoded)
}
