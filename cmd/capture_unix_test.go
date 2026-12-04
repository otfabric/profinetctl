// SPDX-License-Identifier: MIT

//go:build !windows

package cmd

import (
	"context"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// TestCyclicPathIndependentOfCapture: connect with --pcap to a FIFO whose
// reader (a live Wireshark) stops reading. The tap is on the l2 reader and
// on every sender, the cyclic output included; the cyclic exchange must not
// wait for the file. The AR runs to the end with its inputs and without a
// watchdog expiry, the command ends within its bounds, the frames that did
// not fit are reported on stderr, and what the reader then gets is a valid
// pcap file: whole records only.
func TestCyclicPathIndependentOfCapture(t *testing.T) {
	n := newTestNet(t)
	n.device("dev-a", "192.168.0.10")
	gf := gsdmlFile(t)
	fifo := filepath.Join(t.TempDir(), "capture.pcap")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Skipf("no FIFO: %v", err)
	}
	// The reader opens the FIFO and reads nothing until the command ends.
	r, err := os.OpenFile(fifo, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()

	var out, errOut syncBuffer
	done := make(chan int, 1)
	go func() {
		done <- Run(context.Background(), n, []string{"-i", "pn0", "--pcap", fifo, "connect", "-s", "dev-a", "--gsdml", gf,
			"--duration", "3s", "--format", "json"}, &out, &errOut)
	}()
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("exit %d\n%s\n%s", code, out.String(), errOut.String())
		}
	case <-time.After(20 * time.Second):
		t.Fatalf("connect did not end while the capture file takes nothing\n%s", errOut.String())
	}
	var sum map[string]any
	for _, e := range jsonLines(t, out.String()) {
		if e["event"] == "summary" {
			sum = e
		}
	}
	if sum == nil || sum["state"] != "Running" {
		t.Fatalf("the AR did not run to the end:\n%s\n%s", out.String(), errOut.String())
	}
	stats := sum["stats"].(map[string]any)
	if stats["frames_received"].(float64) < 50 || stats["watchdog_expiries"] != 0.0 {
		t.Fatalf("the cyclic exchange waited for the capture: stats %v", stats)
	}
	if !strings.Contains(errOut.String(), "frames not captured: the file did not keep up") {
		t.Errorf("stderr does not report the frames not captured: %q", errOut.String())
	}

	// The reader gets the header and whole records.
	if err := syscall.SetNonblock(int(r.Fd()), false); err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) < 24 || binary.LittleEndian.Uint32(b) != 0xa1b2c3d4 {
		t.Fatalf("no pcap header in %d octets", len(b))
	}
	records := 0
	for p := b[24:]; len(p) > 0; records++ {
		if len(p) < 16 {
			t.Fatalf("record %d: a partial record header (%d octets)", records, len(p))
		}
		incl := int(binary.LittleEndian.Uint32(p[8:]))
		if len(p) < 16+incl {
			t.Fatalf("record %d: %d of %d octets", records, len(p)-16, incl)
		}
		p = p[16+incl:]
	}
	if records == 0 {
		t.Error("no frame was captured")
	}
}

// syncBuffer is a strings.Builder that several goroutines may write.
type syncBuffer struct {
	mu sync.Mutex
	b  strings.Builder
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}
