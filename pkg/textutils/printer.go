package textutils

import (
	"fmt"
	"io"
	"os"

	"github.com/gookit/color"
	"github.com/mattn/go-runewidth"
	"github.com/torloejborg/easykube/pkg/core"
	"golang.org/x/term"
)

// NewPrinter builds the console printer. All console output funnels through
// a LockedWriter and the OutputGate, so spinner managers and the printer can
// share the writer and never paint over each other. An optional writer
// redirects the console, which the tests use to capture output.
func NewPrinter(w ...io.Writer) core.IPrinter {
	target := io.Writer(os.Stdout)
	if len(w) > 0 && w[0] != nil {
		target = w[0]
	}

	lw := NewLockedWriter(target)
	return &PrinterImpl{
		lw:   lw,
		gate: NewOutputGate(lw),
	}
}

type PrinterImpl struct {
	lw   *LockedWriter
	gate *OutputGate
}

func (p *PrinterImpl) FmtGreen(out string, args ...any) {
	p.colorize(color.Green, fmt.Sprintf(out, args...))
}

func (p *PrinterImpl) FmtRed(out string, args ...any) {
	p.colorize(color.Red, fmt.Sprintf(out, args...))
}

func (p *PrinterImpl) FmtYellow(out string, args ...any) {
	p.colorize(color.Yellow, fmt.Sprintf(GlyphWarning+" "+out, args...))
}

func (p *PrinterImpl) FmtVerbose(out string, args ...any) {
	p.colorize(color.LightBlue, fmt.Sprintf("(ver) "+out, args...))
}

func (p *PrinterImpl) FmtDryRun(out string, args ...any) {
	p.colorize(color.LightMagenta, fmt.Sprintf("(dry) "+out, args...))
}

// Success, Error and Warn are the semantic face of the printer - use these
// for confirmations, failures and warnings; the Fmt* methods are the raw
// color primitives underneath them.

// Success prints a confirmation in green
func (p *PrinterImpl) Success(out string, args ...any) {
	p.colorize(color.Green, fmt.Sprintf(out, args...))
}

// Error prints a failure in red
func (p *PrinterImpl) Error(out string, args ...any) {
	p.colorize(color.Red, fmt.Sprintf(out, args...))
}

// Warn prints a warning in yellow with a warning glyph
func (p *PrinterImpl) Warn(out string, args ...any) {
	p.colorize(color.Yellow, fmt.Sprintf(GlyphWarning+" "+out, args...))
}

// Info prints a neutral line without color; the javascript console maps log
// and info onto it
func (p *PrinterImpl) Info(out string, args ...any) {
	p.gate.Print(fmt.Sprintf(out, args...) + "\n")
}

// ConsoleWriter exposes the shared console writer. Spinner managers render
// through it (ysmrr.WithWriter) so their frames and console lines serialize
// on the same lock.
func (p *PrinterImpl) ConsoleWriter() io.Writer {
	return p.lw
}

// BeginSpinner opens a spinner section: console output queues until the
// matching EndSpinner
func (p *PrinterImpl) BeginSpinner() {
	p.gate.Begin()
}

// EndSpinner closes a spinner section and flushes the queued console output
func (p *PrinterImpl) EndSpinner() {
	p.gate.End()
}

func (p *PrinterImpl) colorize(col color.Color, line string) {
	p.gate.Print(col.Sprint(line) + "\n")
}

// SpinnerMessageReserve is the number of terminal columns reserved for the
// spinner character, its separating space and a column of slack, so that
// the spinner glyph plus its message always fit on a single terminal line.
const SpinnerMessageReserve = 4

// TruncateToTerminalWidth shortens msg so that it fits on a single terminal
// line, measured in display width rather than runes - wide glyphs count
// twice - with an ellipsis marking the cut. It falls back to a width of 80
// columns when the terminal size cannot be determined (for example when
// output is piped or in tests).
//
// A single-line spinner message is a hard requirement of the render loops:
// ysmrr counts every spinner as exactly one line, so a message that wraps
// makes the rendered block taller than its bookkeeping expects and the
// cursor-up sequence under-counts. Once the block scrolls off-screen the
// cursor clamps to the top of the terminal and every frame paints top-down
// over existing output.
func TruncateToTerminalWidth(msg string) string {
	width := 0
	if w, _, err := term.GetSize(int(os.Stdout.Fd())); err == nil {
		width = w
	}
	if width <= 0 {
		width = 80
	}

	maxWidth := max(width-SpinnerMessageReserve, 10)

	used := 0
	for i, r := range msg {
		rw := runewidth.RuneWidth(r)
		if used+rw > maxWidth-1 {
			return msg[:i] + "…"
		}
		used += rw
	}
	return msg
}
