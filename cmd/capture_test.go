// SPDX-License-Identifier: MIT

package cmd

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/otfabric/go-profinet/pcap"
)

// blockingFile is a capture file whose writes after the header wait until
// release is closed; blocked is closed when the first one starts waiting.
type blockingFile struct {
	once    sync.Once
	blocked chan struct{}
	release chan struct{}
	mu      sync.Mutex
	writes  int
	fail    bool // fail every write after the header
}

func (f *blockingFile) Write(p []byte) (int, error) {
	f.mu.Lock()
	f.writes++
	first := f.writes == 1
	f.mu.Unlock()
	if first {
		return len(p), nil
	}
	f.once.Do(func() { close(f.blocked) })
	<-f.release
	if f.fail {
		return 0, errDiskFull
	}
	return len(p), nil
}

var errDiskFull = errors.New("disk full")

// The tap never waits for the file: frames that do not fit in the queue are
// dropped and counted, stop waits at most captureDrainTimeout for the rest,
// and its error names the frames not captured, after a write error if there
// was one. Not parallel: it changes captureQueue and captureDrainTimeout.
func TestPcapTapDropsAndBoundsStop(t *testing.T) {
	checkGoroutines(t) // the writer of each tap ends
	oldQ, oldD := captureQueue, captureDrainTimeout
	captureQueue, captureDrainTimeout = 2, 50*time.Millisecond
	t.Cleanup(func() { captureQueue, captureDrainTimeout = oldQ, oldD })

	for _, fail := range []bool{false, true} {
		f := &blockingFile{blocked: make(chan struct{}), release: make(chan struct{}), fail: fail}
		w, err := pcap.NewWriter(f)
		if err != nil {
			t.Fatal(err)
		}
		tap := &pcapTap{}
		tap.start(w)
		tap.record(make([]byte, 60)) // taken by the writer, which waits
		<-f.blocked
		start := time.Now()
		for range 5 { // 2 queued, 3 dropped
			tap.record(make([]byte, 60))
		}
		if d := time.Since(start); d > time.Second {
			t.Fatalf("record waited %s for the file", d)
		}
		if fail {
			close(f.release) // the waiting write fails; the queued ones are not written
			err = tap.stop()
			if err == nil || err.Error() != "disk full; 3 frames not captured: the file did not keep up" {
				t.Fatalf("stop after a write error: %v", err)
			}
			continue
		}
		err = tap.stop() // the writer still waits: stop gives up
		if err == nil || err.Error() != "6 frames not captured: the file did not keep up" {
			t.Fatalf("stop: %v", err)
		}
		if err := tap.stop(); err != nil {
			t.Fatalf("a second stop: %v", err)
		}
		close(f.release)
		<-tap.done
		f.mu.Lock()
		writes := f.writes
		f.mu.Unlock()
		if writes != 2 {
			t.Fatalf("%d writes after stop gave up, want the header and the one that waited", writes)
		}
	}
	var b strings.Builder
	endCapture(&b, "x.pcap", &pcapTap{}, closeErr{})
	if b.Len() != 0 {
		t.Fatalf("an unstarted tap: %q", b.String())
	}
}
