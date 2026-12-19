//go:build kvm

package reference

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"testing"
	"time"
)

// circuit fixes the isolated test address and the number of payload bytes to transfer.
type circuit struct {
	name, address string
	size          int64
}

// circuits supplies enough traffic for over one second of payload per direction.
func circuits() [2]circuit {
	return [2]circuit{{"wan1", "10.0.1.2:20001", 128 << 20}, {"wan2", "10.0.2.2:20002", 16 << 20}}
}

// receiveFlow confirms delivery of every byte before returning the acknowledgement.
func receiveFlow(t *testing.T, conn net.Conn, size int64) {
	t.Helper()
	if _, err := io.CopyN(io.Discard, conn, size); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}
}

// sendFlow measures payload goodput through the remote acknowledgement on a private lab link.
func sendFlow(t *testing.T, conn net.Conn, size int64) float64 {
	t.Helper()
	block := make([]byte, 64<<10)
	start := time.Now()
	for remaining := size; remaining > 0; remaining -= int64(len(block)) {
		if _, err := conn.Write(block); err != nil {
			t.Fatal(err)
		}
	}
	var ack [1]byte
	if _, err := io.ReadFull(conn, ack[:]); err != nil || ack[0] != 1 {
		t.Fatalf("delivery confirmation: %v", err)
	}
	return float64(size) * 8 / time.Since(start).Seconds() / 1e6
}

// serveFlow handles a single fixed-size transfer on each of the isolated service addresses.
func serveFlow(t *testing.T, link circuit) {
	t.Helper()
	addr, err := net.ResolveTCPAddr("tcp4", link.address)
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
	if err = conn.SetDeadline(limit); err != nil {
		t.Fatal(err)
	}
	receiveFlow(t, conn, link.size)
	fmt.Printf("%.6f\n", sendFlow(t, conn, link.size))
}

// closeFlow propagates teardown errors to the test.
func closeFlow(t *testing.T, c io.Closer) {
	t.Helper()
	if err := c.Close(); err != nil {
		t.Error(err)
	}
}

// calibrate waits for the server's bound socket signal before sending any data.
func calibrate(t *testing.T, link circuit) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), convergenceBudget)
	defer cancel()
	server := exec.CommandContext(ctx, "ip", "netns", "exec", "service", "/usr/local/bin/observer", "-test.run", "^TestRouting$")
	server.Env = append(os.Environ(), "LAB_RECEIVER="+link.name)
	server.Stderr = os.Stderr
	output, err := server.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = server.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := server.Wait(); err != nil {
			t.Error(err)
		}
	}()
	stream := bufio.NewReader(output)
	ready, err := stream.ReadString('\n')
	if err != nil || ready != "READY\n" {
		t.Fatalf("receiver readiness %q %v", ready, err)
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp4", link.address)
	if err != nil {
		t.Fatal(err)
	}
	defer closeFlow(t, conn)
	if err = conn.SetDeadline(time.Now().Add(convergenceBudget)); err != nil {
		t.Fatal(err)
	}
	forward := sendFlow(t, conn, link.size)
	receiveFlow(t, conn, link.size)
	remaining, err := io.ReadAll(stream)
	if err != nil {
		t.Fatal(err)
	}
	var reverse float64
	if _, err = fmt.Fscan(bytes.NewReader(remaining), &reverse); err != nil {
		t.Fatalf("receiver returned %s: %v", remaining, err)
	}
	fmt.Printf("RATE %s %.6f %.6f\n", link.name, forward, reverse)
	if !withinBudget(link.name, forward, reverse) {
		t.Fatalf("%s failed bidirectional rate gate", link.name)
	}
}
