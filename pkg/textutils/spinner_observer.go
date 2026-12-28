package textutils

import (
	"fmt"
	"time"

	"github.com/briandowns/spinner"
	"github.com/fatih/color"
	"github.com/torloejborg/easykube/pkg/core"
)

// SpinnerObserver renders core.TaskEvents to the terminal; a spinner animates
// while a task runs and a single line is printed once it settles. This is the
// classic easykube task output, it exists so that the CLI keeps its look and
// feel while the task executor itself only emits events.
type SpinnerObserver struct {
	current *spinner.Spinner
}

func NewSpinnerObserver() *SpinnerObserver {
	return &SpinnerObserver{}
}

func (o *SpinnerObserver) OnTaskEvent(e core.TaskEvent) {

	switch e.State {

	case core.TaskRunning:
		o.start(e.Description)

	case core.TaskSkipped:
		o.finish()
		fmt.Printf("\r%s\n", color.New(color.FgHiBlack).Sprintf("✔ %s", e.Description))

	case core.TaskSucceeded:
		o.finish()
		fmt.Printf("\r%s %s\n", color.GreenString("✓"), e.Description)

	case core.TaskFailed:
		o.finish()
		fmt.Printf("\r%s %s: %s\n", color.RedString("✗"), e.Description, e.Err.Error())
	}
}

func (o *SpinnerObserver) start(description string) {
	s := spinner.New(spinner.CharSets[9], 100*time.Millisecond)
	s.Prefix = description + " "
	s.Start()
	o.current = s
}

func (o *SpinnerObserver) finish() {
	if o.current != nil {
		o.current.Stop()
		o.current = nil
	}
}
