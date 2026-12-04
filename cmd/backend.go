// SPDX-License-Identifier: MIT

package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/otfabric/go-profinet"
	"github.com/otfabric/go-profinet/controller"
	"github.com/otfabric/go-profinet/ethernet"
	"github.com/otfabric/go-profinet/l2"
	"github.com/otfabric/go-profinet/l2/osport"
	"github.com/otfabric/go-profinet/pcap"

	"github.com/otfabric/profinetctl/internal/errs"
	"github.com/otfabric/profinetctl/internal/format"
)

// Backend opens the network: the interfaces of the host and a Layer 2 link
// on one of them. The real one uses the operating system (raw Ethernet
// sockets and its UDP stack); the tests use a virtual network.
type Backend interface {
	// Name names the Layer 2 backend (afpacket, bpf, npcap).
	Name() string
	Interfaces() ([]osport.Interface, error)
	// Open opens a link on iface; wrap, when not nil, wraps the port
	// before the link's mux reads from it (the --pcap tap).
	Open(iface string, wrap func(l2.Port) l2.Port) (*Link, error)
}

// Link is an open interface: its Layer 2 mux and the UDP sockets of its
// host, for DCE/RPC.
type Link struct {
	Mux *l2.Mux
	// ListenPacket opens UDP sockets; nil uses the operating system's
	// stack.
	ListenPacket controller.ListenPacketFunc
	close        func()
}

// MAC returns the MAC address of the link.
func (l *Link) MAC() ethernet.MAC { return l.Mux.HardwareAddr() }

// Listen opens a UDP socket on the link's host.
func (l *Link) Listen(ctx context.Context, addr string) (net.PacketConn, error) {
	if l.ListenPacket != nil {
		return l.ListenPacket(ctx, "udp4", addr)
	}
	var lc net.ListenConfig
	return lc.ListenPacket(ctx, "udp4", addr)
}

// Close releases the link.
func (l *Link) Close() {
	if l.close != nil {
		l.close()
	}
}

// NewLink wraps a port into a link; close runs after the mux is closed.
// Backends of tests use it.
func NewLink(p l2.Port, listen controller.ListenPacketFunc, close func()) *Link {
	mux := l2.NewMux(p)
	return &Link{Mux: mux, ListenPacket: listen, close: func() {
		_ = mux.Close()
		if close != nil {
			close()
		}
	}}
}

// osBackend is the backend of the operating system.
type osBackend struct{}

func (osBackend) Name() string                            { return osport.Backend() }
func (osBackend) Interfaces() ([]osport.Interface, error) { return osport.Interfaces() }

func (osBackend) Open(iface string, wrap func(l2.Port) l2.Port) (*Link, error) {
	p, err := osport.Open(iface, osport.Options{})
	if err != nil {
		return nil, err
	}
	port := p
	if wrap != nil {
		port = wrap(p)
	}
	return NewLink(port, nil, func() { _ = p.Close() }), nil
}

// openLink opens the interface of the invocation, with the --pcap tap.
func (a *app) openLink() (*Link, error) {
	if a.iface == "" {
		return nil, errs.New(errs.KindUsage, errs.CodeInvalidInput, "no interface: give --interface (or set PROFINETCTL_INTERFACE); profinetctl interfaces lists them", nil)
	}
	if a.pcapFile == "" {
		l, err := a.backend.Open(a.iface, nil)
		if err != nil {
			return nil, openError(a.iface, a.backend.Name(), err)
		}
		return l, nil
	}
	// The file is opened (created) first, so a bad path fails before the
	// interface is touched, but only emptied once the interface is open:
	// a failed open leaves an existing capture alone. It may be a FIFO
	// (live Wireshark) or a device, which are not truncated.
	_, statErr := os.Lstat(a.pcapFile)
	created := errors.Is(statErr, os.ErrNotExist)
	f, err := openOutputFile(a.pcapFile)
	if err != nil {
		return nil, errs.New(errs.KindInvalidInput, errs.CodeOutputFileCreateFailed, fmt.Sprintf("pcap file: %v", err), err)
	}
	tap := &pcapTap{}
	l, err := a.backend.Open(a.iface, func(p l2.Port) l2.Port { return &tappedPort{Port: p, tap: tap} })
	if err != nil {
		_ = f.Close()
		if created {
			_ = os.Remove(a.pcapFile)
		}
		return nil, openError(a.iface, a.backend.Name(), err)
	}
	w, err := beginCapture(f)
	if err != nil {
		l.close()
		_ = f.Close()
		return nil, errs.Output(errs.CodeOutputFileWriteFailed, fmt.Errorf("pcap file: %w", err))
	}
	tap.start(w)
	inner := l.close
	l.close = func() {
		inner()
		endCapture(a.stderr, a.pcapFile, tap, f)
	}
	return l, nil
}

// beginCapture empties f when it is a regular file (not a FIFO or a
// device) and writes the pcap file header.
func beginCapture(f *os.File) (*pcap.Writer, error) {
	if fi, err := f.Stat(); err == nil && fi.Mode().IsRegular() {
		if err := f.Truncate(0); err != nil {
			return nil, err
		}
	}
	return pcap.NewWriter(f)
}

// endCapture stops the tap, closes f and warns on stderr when the
// capture could not be written completely: a write error, or frames that
// did not fit in the queue or were still in it when the wait ended.
func endCapture(stderr io.Writer, path string, tap *pcapTap, f io.Closer) {
	err := tap.stop()
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "warning: pcap file %s is incomplete: %s\n", path, format.SafeText(err.Error()))
	}
}

// The frames of the --pcap tap wait for the file in a queue of
// captureQueue frames; when the link closes, the tap waits at most
// captureDrainTimeout for the queue to be written. Variables for the tests.
var (
	captureQueue        = 4096
	captureDrainTimeout = 2 * time.Second
)

// pcapTap writes the frames of every tapped port of a link to one pcap
// file; frames before start (the interface opening) are not recorded.
//
// record runs on the l2 reader and on every sender, the cyclic output
// included, which must not wait for the file: it may be a FIFO that a
// live Wireshark reads, and stops reading. record only copies the frame
// into a queue, which one goroutine writes; a frame that finds the queue
// full is dropped and counted, and every frame is written whole, so the
// file stays a valid pcap file without it; endCapture reports the count.
// The first write error stops the capture and is reported at the end.
type pcapTap struct {
	mu     sync.Mutex // guards frames; held to queue a frame, never across a write
	frames chan capturedFrame
	stopc  chan struct{} // closed by stop: write what is queued, then end
	done   chan struct{} // closed when the writer has ended
	w      *pcap.Writer

	errMu sync.Mutex
	err   error // the first write error

	lost      atomic.Int64 // dropped in all
	queued    atomic.Int64
	written   atomic.Int64
	abandoned atomic.Bool // stop gave up waiting: write nothing more
}

// capturedFrame is a frame and the time the tap saw it.
type capturedFrame struct {
	at time.Time
	b  []byte
}

func (t *pcapTap) start(w *pcap.Writer) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.w = w
	t.frames = make(chan capturedFrame, captureQueue)
	t.stopc, t.done = make(chan struct{}), make(chan struct{})
	go t.run(t.frames, t.stopc, t.done)
}

// record queues a copy of b without blocking.
func (t *pcapTap) record(b []byte) {
	f := capturedFrame{at: time.Now(), b: append([]byte(nil), b...)}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.frames == nil {
		return
	}
	select {
	case t.frames <- f:
		t.queued.Add(1)
	default:
		t.lost.Add(1)
	}
}

func (t *pcapTap) run(frames <-chan capturedFrame, stopc <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	for {
		select {
		case f := <-frames:
			t.write(f)
		case <-stopc:
			for {
				select {
				case f := <-frames:
					t.write(f)
				default:
					return
				}
			}
		}
	}
}

// write writes f, unless the capture has failed or was abandoned.
func (t *pcapTap) write(f capturedFrame) {
	if t.abandoned.Load() {
		return
	}
	if t.firstErr() == nil {
		if err := t.w.WriteFrame(f.at, f.b); err != nil {
			t.errMu.Lock()
			t.err = err
			t.errMu.Unlock()
		}
	}
	t.written.Add(1)
}

func (t *pcapTap) firstErr() error {
	t.errMu.Lock()
	defer t.errMu.Unlock()
	return t.err
}

// stop ends the capture, waiting at most captureDrainTimeout for the
// queued frames to be written, and returns its first write error, or the
// number of frames not captured.
func (t *pcapTap) stop() error {
	t.mu.Lock()
	frames := t.frames
	t.frames = nil
	t.mu.Unlock()
	if frames == nil {
		return t.firstErr()
	}
	close(t.stopc)
	timer := time.NewTimer(captureDrainTimeout)
	defer timer.Stop()
	select {
	case <-t.done:
	case <-timer.C:
		t.abandoned.Store(true)
	}
	err := t.firstErr()
	if n := t.lost.Load() + t.queued.Load() - t.written.Load(); n > 0 {
		lost := fmt.Errorf("%d frames not captured: the file did not keep up", n)
		if err == nil {
			return lost
		}
		return fmt.Errorf("%w; %w", err, lost)
	}
	return err
}

// openError classifies a failure to open an interface.
func openError(iface, backend string, err error) error {
	msg := fmt.Sprintf("cannot open interface %q (%s): %v", iface, backend, err)
	if errors.Is(err, os.ErrPermission) || errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EACCES) {
		return errs.New(errs.KindPermission, errs.CodePermissionDenied, msg+": raw Ethernet access needs root, CAP_NET_RAW (Linux), access to /dev/bpf* (macOS) or Npcap (Windows)", err)
	}
	if errors.Is(err, profinet.ErrNotFound) {
		return errs.New(errs.KindInvalidInput, errs.CodeInterfaceOpenFailed, msg, err)
	}
	return errs.New(errs.KindTransport, errs.CodeInterfaceOpenFailed, msg, err)
}

// tappedPort records every frame sent and received into a pcap file.
type tappedPort struct {
	l2.Port
	tap *pcapTap
}

func (p *tappedPort) record(b []byte) { p.tap.record(b) }

func (p *tappedPort) ReadFrame(ctx context.Context, b []byte) (int, error) {
	n, err := p.Port.ReadFrame(ctx, b)
	if err == nil {
		p.record(b[:n])
	}
	return n, err
}

func (p *tappedPort) WriteFrame(ctx context.Context, b []byte) error {
	err := p.Port.WriteFrame(ctx, b)
	if err == nil {
		p.record(ethernet.Pad(append([]byte(nil), b...), 0))
	}
	return err
}

// JoinMulticast and LeaveMulticast pass the multicast groups to the inner
// port, which the tap would otherwise hide.
func (p *tappedPort) JoinMulticast(group ethernet.MAC) error {
	return l2.JoinMulticast(p.Port, group)
}

func (p *tappedPort) LeaveMulticast(group ethernet.MAC) error {
	if mp, ok := p.Port.(l2.MulticastPort); ok {
		return mp.LeaveMulticast(group)
	}
	return nil
}
