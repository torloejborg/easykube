package textutils

import (
	"io"
	"sync"
)

// LockedWriter serializes writes from the concurrent producers of console
// output - spinner render loops, the printer and addon console output - onto
// a single underlying writer. A ysmrr spinner manager is constructed with
// the same LockedWriter (ysmrr.WithWriter), so its frames and any console
// line can never interleave mid-frame, which is what corrupts the terminal.
type LockedWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func NewLockedWriter(w io.Writer) *LockedWriter {
	return &LockedWriter{w: w}
}

func (l *LockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}

// Mutex exposes the underlying lock so producers that format and write in
// multiple steps can hold it across the whole operation
func (l *LockedWriter) Mutex() *sync.Mutex {
	return &l.mu
}

// OutputGate is the spinner interlock: while a spinner manager owns the
// terminal (Begin), console output is queued instead of written, and flushed
// in order when the manager stops (End). This generalizes the deferred
// verbose logging the skopeo preload used to hand-roll - anything printed
// during a spinner section surfaces after the final frames are persisted,
// never painted over them.
type OutputGate struct {
	lw     *LockedWriter
	mu     sync.Mutex
	active bool
	queued []string
}

func NewOutputGate(lw *LockedWriter) *OutputGate {
	return &OutputGate{lw: lw}
}

// Begin marks the start of a spinner section; subsequent Print calls queue
func (g *OutputGate) Begin() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.active = true
}

// End closes a spinner section and flushes the queued lines in order
func (g *OutputGate) End() {
	g.mu.Lock()
	queued := g.queued
	g.queued = nil
	g.active = false
	g.mu.Unlock()

	for _, line := range queued {
		_, _ = io.WriteString(g.lw, line)
	}
}

// Print writes a complete line, queueing it while a spinner section is active
func (g *OutputGate) Print(line string) {
	g.mu.Lock()
	if g.active {
		g.queued = append(g.queued, line)
		g.mu.Unlock()
		return
	}
	g.mu.Unlock()

	_, _ = io.WriteString(g.lw, line)
}
