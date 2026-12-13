// SPDX-License-Identifier: MIT

package cmd

import (
	"bytes"
	"context"
	"fmt"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

// The goroutine leak check (TEST-006, otfabric/engineering
// standards/concurrency.md#leaks). The package starts goroutines in three
// places: the writer of a capture (pcapTap.start), the PDRealData reads of
// topology, and the watcher of signalContext. TestMain compares the
// goroutines after every test of the package with those before the first,
// and the tests that start one of them check it per test. The check diffs
// goroutine stacks, not counts, so that a failure names the goroutine.

// leakWait is how long a goroutine that is ending may take to end before
// it counts as leaked.
const leakWait = 5 * time.Second

// leakIgnored are goroutines that the runtime or the standard library
// start once per process and keep: the signal loop of os/signal (started
// by the first signal.Notify, signalContext's included) and the test
// runner's own.
var leakIgnored = []string{
	"os/signal.signal_recv",
	"os/signal.loop",
	"runtime.ensureSigM",
	"testing.(*M).",
	"testing.tRunner",
	"testing.runTests",
}

// goroutineStacks returns the stack of every goroutine but the calling one,
// keyed by goroutine ID.
func goroutineStacks() map[string]string {
	buf := make([]byte, 1<<16)
	for {
		n := runtime.Stack(buf, true)
		if n < len(buf) {
			buf = buf[:n]
			break
		}
		buf = make([]byte, 2*len(buf))
	}
	out := map[string]string{}
	for i, g := range bytes.Split(buf, []byte("\n\n")) {
		if i == 0 {
			continue // the calling goroutine comes first
		}
		s := string(g)
		head, _, _ := strings.Cut(s, "\n")
		id, ok := strings.CutPrefix(head, "goroutine ")
		if !ok {
			continue
		}
		id, _, _ = strings.Cut(id, " ")
		out[id] = s
	}
	return out
}

func ignoredGoroutine(stack string) bool {
	for _, s := range leakIgnored {
		if strings.Contains(stack, s) {
			return true
		}
	}
	return false
}

// leakedSince returns the stacks of the goroutines that were not in before
// and are still running after wait, sorted.
func leakedSince(before map[string]string, wait time.Duration) []string {
	deadline := time.Now().Add(wait)
	for {
		var leaked []string
		for id, s := range goroutineStacks() {
			if _, ok := before[id]; !ok && !ignoredGoroutine(s) {
				leaked = append(leaked, s)
			}
		}
		if len(leaked) == 0 || time.Now().After(deadline) {
			sort.Strings(leaked)
			return leaked
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// checkGoroutines fails t when a goroutine that started during the test
// is still running leakWait after it. Call it first in a test that is not
// parallel (the goroutines of parallel tests would count), so that its
// cleanup runs after the others.
func checkGoroutines(t *testing.T) {
	t.Helper()
	before := goroutineStacks()
	t.Cleanup(func() {
		if leaked := leakedSince(before, leakWait); len(leaked) > 0 {
			t.Errorf("%d goroutine(s) leaked:\n\n%s", len(leaked), strings.Join(leaked, "\n\n"))
		}
	})
}

// runCheckingGoroutines runs the tests of the package and then fails, with
// the stacks, when a goroutine they started still runs.
func runCheckingGoroutines(m *testing.M) int {
	before := goroutineStacks()
	code := m.Run()
	if code != 0 {
		return code
	}
	if leaked := leakedSince(before, leakWait); len(leaked) > 0 {
		fmt.Printf("FAIL: %d goroutine(s) leaked by the tests:\n\n%s\n", len(leaked), strings.Join(leaked, "\n\n"))
		return 1
	}
	return 0
}

// leakyWorker is the goroutine that TestLeakCheckNamesALeakedGoroutine
// leaks on purpose.
func leakyWorker(release <-chan struct{}) { <-release }

// The check finds a goroutine that the test leaves running, names it by
// its stack, and no longer reports it once it has ended.
func TestLeakCheckNamesALeakedGoroutine(t *testing.T) {
	before := goroutineStacks()
	release := make(chan struct{})
	go leakyWorker(release)
	leaked := leakedSince(before, 50*time.Millisecond)
	if len(leaked) != 1 || !strings.Contains(leaked[0], "cmd.leakyWorker") {
		close(release)
		t.Fatalf("leaked %d goroutine(s), want leakyWorker:\n%s", len(leaked), strings.Join(leaked, "\n\n"))
	}
	close(release)
	if leaked := leakedSince(before, leakWait); len(leaked) != 0 {
		t.Fatalf("still reported after it ended:\n%s", strings.Join(leaked, "\n\n"))
	}
}

// The watcher goroutine of signalContext ends when the context ends, by
// stop or by the parent.
func TestSignalContextEndsItsGoroutine(t *testing.T) {
	checkGoroutines(t)
	_, stop := signalContext(context.Background())
	stop()
	parent, cancel := context.WithCancel(context.Background())
	ctx, stop := signalContext(parent)
	defer stop()
	cancel()
	<-ctx.Done()
}
