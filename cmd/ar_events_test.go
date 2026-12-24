// SPDX-License-Identifier: MIT

package cmd

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// failingStdout fails every write.
type failingStdout struct{}

func (failingStdout) Write([]byte) (int, error) { return 0, errors.New("broken pipe") }

// AR events that do not fit in the queue are counted, and the stream
// reports them with an events-dropped event before its next record; a
// stream that cannot write it exits 10. Not parallel: it changes
// arEventQueue.
func TestARStreamReportsDroppedEvents(t *testing.T) {
	synctest.Test(t, testARStreamReportsDroppedEvents)
}

func testARStreamReportsDroppedEvents(t *testing.T) {
	old := arEventQueue
	arEventQueue = 1 // the state changes up to Running do not fit
	t.Cleanup(func() { arEventQueue = old })
	n := newTestNet(t)
	n.device("dev-a", "192.168.0.10")
	gf := gsdmlFile(t)
	out := n.ok("-i", "pn0", "connect", "-s", "dev-a", "--gsdml", gf, "--duration", "300ms", "--format", "json")
	evs := jsonLines(t, out)
	if len(evs) < 2 || evs[0]["event"] != "events-dropped" || evs[0]["dropped"].(float64) < 1 {
		t.Fatalf("events:\n%s", out)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var errOut strings.Builder
	if code := Run(ctx, n, []string{"-i", "pn0", "connect", "-s", "dev-a", "--gsdml", gf, "--duration", "300ms"}, failingStdout{}, &errOut); code != 10 {
		t.Fatalf("exit %d, want 10: %s", code, errOut.String())
	}
}
