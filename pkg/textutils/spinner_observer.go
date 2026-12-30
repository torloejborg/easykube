package textutils

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/briandowns/spinner"
	"github.com/gookit/color"
	"github.com/mattn/go-runewidth"
	"github.com/torloejborg/easykube/pkg/core"
	"golang.org/x/term"
)

// Glyph vocabulary shared by the task observer, the printer and the console
// layers
const (
	GlyphSuccess = "✓"
	GlyphSkipped = "✔"
	GlyphFailed  = "✗"
	GlyphWarning = "⚠"
	GlyphRunning = "→"
)

// elapsedField is the width the duration column is right-aligned into
const elapsedField = 7

// SpinnerObserver renders core.TaskEvents to the terminal; a spinner animates
// while a task runs and a single aligned line is printed once it settles:
// glyph, description padded to the widest task, then the duration right
// aligned. Failures get the error indented below the task line, which is
// also where multi-line SourceError excerpts render. The tasks handed to the
// constructor only size the description column; the writer is the shared
// console writer so the lines serialize with any spinner manager.
//
// Tasks run one at a time, which is why this observer animates with
// briandowns/spinner while the parallel addon spinners (preload, skopeo) use
// ysmrr: briandowns erases its line on Stop, leaving room for the settled
// line with the duration column and the error block, and it carries a Suffix.
// ysmrr persists final frames instead of erasing, which is exactly right for
// a block of concurrent spinners but would duplicate the settled lines here.
type SpinnerObserver struct {
	lw        *LockedWriter
	descWidth int
	current   *spinner.Spinner
	noSpinner bool
	startedAt time.Time
	succeeded int
	skipped   int
	failed    int
}

func NewSpinnerObserver(tasks []core.Task, w ...io.Writer) *SpinnerObserver {
	lw := NewLockedWriter(os.Stdout)
	if len(w) > 0 && w[0] != nil {
		// reuse the printer's locked writer when handed one, so the task
		// lines and any spinner manager share the same lock
		if locked, ok := w[0].(*LockedWriter); ok {
			lw = locked
		} else {
			lw = NewLockedWriter(w[0])
		}
	}

	o := &SpinnerObserver{lw: lw}
	for _, t := range tasks {
		if width := runewidth.StringWidth(t.Description); width > o.descWidth {
			o.descWidth = width
		}
	}
	return o
}

func (o *SpinnerObserver) OnTaskEvent(e core.TaskEvent) {
	switch e.State {

	case core.TaskRunning:
		if o.startedAt.IsZero() {
			o.startedAt = time.Now()
		}
		o.start(e.Description)

	case core.TaskSkipped:
		o.finishSpinner()
		o.skipped++
		o.line(color.FgDarkGray.Sprint(GlyphSkipped), e.Description, "-")

	case core.TaskSucceeded:
		o.finishSpinner()
		o.succeeded++
		o.line(color.FgGreen.Sprint(GlyphSuccess), e.Description, formatDuration(e.Elapsed))

	case core.TaskFailed:
		o.finishSpinner()
		o.failed++
		o.line(color.FgRed.Sprint(GlyphFailed), e.Description, formatDuration(e.Elapsed))
		o.printError(e.Err)
	}
}

func (o *SpinnerObserver) start(description string) {
	if o.static() {
		// no animation: a marker line per task start, the settled line still
		// follows once the task completes
		fmt.Fprintf(o.lw, "  %s %s\n", GlyphRunning, TruncateToTerminalWidth(description))
		return
	}

	s := spinner.New(spinner.CharSets[9], 100*time.Millisecond,
		spinner.WithWriter(o.lw),
		spinner.WithSuffix(" "+TruncateToTerminalWidth(description)))
	s.Prefix = "  "
	s.Start()
	o.current = s
}

// static reports whether the observer settles to lines instead of animating:
// the --no-spinner flag, or output that is not a terminal in the first place
// (piped logs and CI), where a render loop would only produce escape noise
func (o *SpinnerObserver) static() bool {
	return o.noSpinner || !term.IsTerminal(int(os.Stdout.Fd()))
}

// DisableSpinner switches the observer to static output: a marker line per
// task start, settled lines only, no animation
func (o *SpinnerObserver) DisableSpinner() {
	o.noSpinner = true
}

func (o *SpinnerObserver) finishSpinner() {
	if o.current != nil {
		o.current.Stop()
		o.current = nil
	}
}

// line prints a settled task line; the description is padded to the widest
// task so the duration column aligns down the run
func (o *SpinnerObserver) line(glyph, description, elapsed string) {
	pad := o.descWidth - runewidth.StringWidth(description)
	if pad < 0 {
		pad = 0
	}
	fmt.Fprintf(o.lw, "\r  %s %s%s%*s\n", glyph, description, strings.Repeat(" ", pad), elapsedField, elapsed)
}

// printError renders the failure indented below the task line, one block per
// line so multi-line errors and SourceError excerpts stay readable
func (o *SpinnerObserver) printError(err error) {
	if err == nil {
		return
	}

	lines := strings.Split(err.Error(), "\n")
	for i, l := range lines {
		if i == 0 {
			fmt.Fprintf(o.lw, "    └─ %s\n", l)
		} else {
			fmt.Fprintf(o.lw, "       %s\n", l)
		}
	}
}

// Finish prints the closing summary line; call it after ExecuteTasks
// returns, on both the success and the failure path
func (o *SpinnerObserver) Finish() {
	total := o.succeeded + o.skipped + o.failed

	notes := make([]string, 0, 2)
	if o.skipped > 0 {
		notes = append(notes, fmt.Sprintf("%d skipped", o.skipped))
	}
	if o.failed > 0 {
		notes = append(notes, fmt.Sprintf("%d failed", o.failed))
	}
	suffix := ""
	if len(notes) > 0 {
		suffix = " (" + strings.Join(notes, ", ") + ")"
	}

	elapsed := time.Since(o.startedAt)
	fmt.Fprintf(o.lw, "  %d tasks in %s%s\n", total, formatDuration(elapsed), suffix)
}

// formatDuration renders sub-minute durations as "8.2s" and longer ones as
// "1m04.2s"
func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	minutes := int(d.Minutes())
	return fmt.Sprintf("%dm%.1fs", minutes, d.Seconds()-60*float64(minutes))
}
