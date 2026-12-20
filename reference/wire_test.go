package reference

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"testing"
	"time"
)

// encodeReading puts control state and sequence in a synthetic aggregate payload.
func encodeReading(frame []byte, r reading) {
	binary.BigEndian.PutUint32(frame[:4], uint32(r.Step))
	frame[4] = byte(r.Level)
	frame[5] = 0
	if r.Filling {
		frame[5] = 1
	}
}

// sendTelemetry decouples the local control loop from TCP backpressure.
func sendTelemetry(conn io.Writer, queue <-chan reading) error {
	frame := make([]byte, frameBytes)
	for r := range queue {
		encodeReading(frame, r)
		if _, err := conn.Write(frame); err != nil {
			return err
		}
	}
	return nil
}

// receiveAcks timestamps acknowledgements in the producer's clock domain.
func receiveAcks(conn io.Reader, acks []time.Time) error {
	var reply [4]byte
	for i := range acks {
		if _, err := io.ReadFull(conn, reply[:]); err != nil {
			return err
		}
		if int(binary.BigEndian.Uint32(reply[:])) != i+1 {
			return fmt.Errorf("expected ack %d", i+1)
		}
		acks[i] = time.Now()
	}
	return nil
}

// TestWire checks aggregate frame boundaries, acknowledgement order and truncated replies.
func TestWire(t *testing.T) {
	t.Parallel()
	var data bytes.Buffer
	queue := make(chan reading, 2)
	queue <- reading{1, 4, true}
	queue <- reading{2, 5, false}
	close(queue)
	if err := sendTelemetry(&data, queue); err != nil {
		t.Fatal(err)
	}
	if data.Len() != 2*frameBytes || !bytes.Equal(data.Bytes()[:6], []byte{0, 0, 0, 1, 4, 1}) || !bytes.Equal(data.Bytes()[frameBytes:frameBytes+6], []byte{0, 0, 0, 2, 5, 0}) {
		t.Fatal("frame boundaries")
	}
	for _, tc := range []struct {
		name  string
		wire  []byte
		valid bool
	}{
		{"ordered", []byte{0, 0, 0, 1, 0, 0, 0, 2}, true},
		{"duplicate", []byte{0, 0, 0, 1, 0, 0, 0, 1}, false},
		{"reordered", []byte{0, 0, 0, 2, 0, 0, 0, 1}, false},
		{"truncated", []byte{0, 0, 0, 1, 0}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			acks := make([]time.Time, 2)
			err := receiveAcks(bytes.NewReader(tc.wire), acks)
			if (err == nil) != tc.valid || (err == nil && (acks[0].IsZero() || acks[1].Before(acks[0]))) {
				t.Fatal(err, acks)
			}
		})
	}
}
