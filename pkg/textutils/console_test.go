package textutils

import (
	"bytes"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mattn/go-runewidth"
	"github.com/torloejborg/easykube/pkg/core"
)

func TestLockedWriter(t *testing.T) {
	var buf bytes.Buffer
	lw := NewLockedWriter(&buf)

	if _, err := lw.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "hello" {
		t.Errorf("buffer = %q", buf.String())
	}
}

// concurrent writers must not interleave partial writes on the underlying
// writer; every line arrives whole
func TestLockedWriterConcurrent(t *testing.T) {
	var buf bytes.Buffer
	lw := NewLockedWriter(&buf)

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 50 {
				_, _ = lw.Write([]byte("0123456789abcdef\n"))
			}
		}()
	}
	wg.Wait()

	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	if len(lines) != 8*50 {
		t.Fatalf("got %d lines, want %d", len(lines), 8*50)
	}
	for _, l := range lines {
		if l != "0123456789abcdef" {
			t.Fatalf("interleaved line %q", l)
		}
	}
}

func TestOutputGate(t *testing.T) {
	var buf bytes.Buffer
	gate := NewOutputGate(NewLockedWriter(&buf))

	gate.Print("before\n")

	gate.Begin()
	gate.Print("queued one\n")
	gate.Print("queued two\n")

	if buf.String() != "before\n" {
		t.Errorf("output leaked during the spinner section:\n%s", buf.String())
	}

	gate.End()
	gate.Print("after\n")

	want := "before\nqueued one\nqueued two\nafter\n"
	if buf.String() != want {
		t.Errorf("buffer = %q, want %q", buf.String(), want)
	}
}

// the printer funnels through the gate: a spinner section captures console
// output and the flush preserves order
func TestPrinterSpinnerSection(t *testing.T) {
	var buf bytes.Buffer
	printer := NewPrinter(&buf)

	printer.FmtGreen("direct")

	printer.BeginSpinner()
	printer.FmtVerbose("queued verbose")
	printer.FmtDryRun("queued dry")
	printer.EndSpinner()

	out := buf.String()
	if !strings.Contains(out, "direct") {
		t.Errorf("missing the direct line:\n%s", out)
	}

	verbose := strings.Index(out, "queued verbose")
	dry := strings.Index(out, "queued dry")
	if verbose < 0 || dry < 0 || verbose > dry {
		t.Errorf("queued output missing or out of order:\n%s", out)
	}
}

// the semantic methods map onto the color primitives: warn carries the
// warning glyph, info stays neutral
func TestPrinterSemanticMethods(t *testing.T) {
	var buf bytes.Buffer
	printer := NewPrinter(&buf)

	printer.Success("done %s", "x")
	printer.Error("bad %s", "y")
	printer.Warn("careful")
	printer.Info("just info")

	out := buf.String()
	for _, want := range []string{"done x", "bad y", "⚠ careful", "just info"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	if strings.Count(out, "\n") != 4 {
		t.Errorf("expected four lines:\n%s", out)
	}
}

func TestTruncateToTerminalWidth(t *testing.T) {
	cases := []struct {
		name string
		msg  string
	}{
		{"ascii", strings.Repeat("a", 200)},
		{"wide runes", strings.Repeat("漢", 100)},
		{"mixed", "pull " + strings.Repeat("x", 30) + " from private registry using credentials (user,[redacted])"},
	}
	for _, tc := range cases {
		got := TruncateToTerminalWidth(tc.msg)
		if width := runewidth.StringWidth(got); width > 76 {
			t.Errorf("%s: width %d exceeds the 76 column budget: %q", tc.name, width, got)
		}
		if !strings.HasSuffix(got, "…") {
			t.Errorf("%s: missing the ellipsis: %q", tc.name, got)
		}
	}

	if got := TruncateToTerminalWidth("short"); got != "short" {
		t.Errorf("short message was truncated: %q", got)
	}
}

// the observer renders settled task lines with the glyph, the description
// padded to the widest task and the duration right aligned, the failure gets
// an indented error block and Finish prints the summary
func TestSpinnerObserverRendering(t *testing.T) {
	var buf bytes.Buffer

	tasks := []core.Task{
		{Description: "check container runtime"},
		{Description: "create easykube-kind cluster"},
		{Description: "patch coreDNS"},
	}
	obs := NewSpinnerObserver(tasks, &buf)

	obs.OnTaskEvent(core.TaskEvent{Description: "check container runtime", State: core.TaskRunning})
	obs.OnTaskEvent(core.TaskEvent{Description: "check container runtime", State: core.TaskSucceeded, Elapsed: 400 * 1e6})

	obs.OnTaskEvent(core.TaskEvent{Description: "create easykube-kind cluster", State: core.TaskRunning})
	obs.OnTaskEvent(core.TaskEvent{Description: "create easykube-kind cluster", State: core.TaskSkipped, Elapsed: 1e6})

	obs.OnTaskEvent(core.TaskEvent{Description: "patch coreDNS", State: core.TaskRunning})
	obs.OnTaskEvent(core.TaskEvent{
		Description: "patch coreDNS",
		State:       core.TaskFailed,
		Elapsed:     2 * 1e9,
		Err:         errMultiLine("exit status 1\n    at boom (coredns.ek.js:2:13)"),
	})

	obs.Finish()

	out := buf.String()

	// static mode (non-terminal under test) emits a marker line per task
	// start before the settled line
	for _, want := range []string{
		"  → check container runtime",
		"  → create easykube-kind cluster",
		"  → patch coreDNS",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing the running marker %q:\n%s", want, out)
		}
	}

	succeeded := findLine(t, out, "check container runtime")
	if !strings.Contains(succeeded, "✓") || !strings.Contains(succeeded, "0.4s") {
		t.Errorf("succeeded line wrong:\n%s", succeeded)
	}

	skipped := findLine(t, out, "create easykube-kind cluster")
	if !strings.Contains(skipped, "✔") || !strings.Contains(skipped, " -") {
		t.Errorf("skipped line wrong:\n%s", skipped)
	}

	failed := findLine(t, out, "patch coreDNS")
	if !strings.Contains(failed, "✗") || !strings.Contains(failed, "2.0s") {
		t.Errorf("failed line wrong:\n%s", failed)
	}

	// the duration column aligns down the run
	if runewidth.StringWidth(succeeded) != runewidth.StringWidth(skipped) {
		t.Errorf("duration column not aligned:\n%q\n%q", succeeded, skipped)
	}

	if !strings.Contains(out, "    └─ exit status 1") {
		t.Errorf("missing the error block:\n%s", out)
	}
	if !strings.Contains(out, "       at boom (coredns.ek.js:2:13)") {
		t.Errorf("missing the indented error continuation:\n%s", out)
	}

	if !strings.Contains(out, "3 tasks in") || !strings.Contains(out, "1 skipped") || !strings.Contains(out, "1 failed") {
		t.Errorf("summary wrong:\n%s", out)
	}
}

func findLine(t *testing.T, out, contains string) string {
	t.Helper()
	for _, l := range strings.Split(out, "\n") {
		trimmed := strings.TrimSpace(l)
		// skip the running markers and the error block continuations
		if strings.HasPrefix(trimmed, GlyphRunning) || strings.HasPrefix(trimmed, "└") {
			continue
		}
		if strings.Contains(l, contains) {
			return l
		}
	}
	t.Fatalf("no settled line containing %q in:\n%s", contains, out)
	return ""
}

type errMultiLine string

func (e errMultiLine) Error() string { return string(e) }

func TestFormatDuration(t *testing.T) {
	cases := map[float64]string{
		0.4:   "0.4s",
		8.25:  "8.2s",
		65.25: "1m5.2s",
	}
	for seconds, want := range cases {
		if got := formatDuration(durationOf(seconds)); got != want {
			t.Errorf("formatDuration(%v) = %q, want %q", seconds, got, want)
		}
	}
}

func durationOf(seconds float64) time.Duration {
	return time.Duration(seconds * float64(time.Second))
}
