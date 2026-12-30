package jsutils

import (
	"github.com/chelnak/ysmrr"
	"github.com/chelnak/ysmrr/pkg/colors"
	"github.com/torloejborg/easykube/pkg/constants"
	"github.com/torloejborg/easykube/pkg/core"
	"github.com/torloejborg/easykube/pkg/textutils"
)

// newAddonSpinnerManager builds the ysmrr manager behind the parallel addon
// spinners (preload, skopeo): it renders through the shared console writer so
// its frames serialize with console output. In no-color mode the spinner,
// complete and error characters lose their colors - ysmrr colors through
// fatih/color, which gookit's Disable does not reach.
func newAddonSpinnerManager(ek *core.Ek) ysmrr.SpinnerManager {
	writer := ek.Printer.ConsoleWriter()

	if noColor(ek) {
		return ysmrr.NewSpinnerManager(
			ysmrr.WithWriter(writer),
			ysmrr.WithSpinnerColor(colors.NoColor),
			ysmrr.WithCompleteColor(colors.NoColor),
			ysmrr.WithErrorColor(colors.NoColor),
		)
	}
	return ysmrr.NewSpinnerManager(ysmrr.WithWriter(writer))
}

// workSpinner is one unit of work's spinner, in either of its two faces:
// animated, it drives a ysmrr spinner through the manager; static (dry-run or
// --no-spinner), only the settle messages are printed, because progress
// updates interleaving between concurrent units would just be noise.
type workSpinner struct {
	printer  core.IPrinter
	animated bool
	sp       *ysmrr.Spinner
}

func newWorkSpinner(printer core.IPrinter, sm ysmrr.SpinnerManager, animated bool, initial string) *workSpinner {
	w := &workSpinner{printer: printer, animated: animated}
	if animated {
		w.sp = sm.AddSpinner(initial)
	}
	return w
}

// update changes the in-flight message; static mode ignores it
func (w *workSpinner) update(msg string) {
	if w.animated && w.sp != nil {
		w.sp.UpdateMessage(msg)
	}
}

// complete settles the spinner with its success message
func (w *workSpinner) complete(msg string) {
	if w.animated && w.sp != nil {
		w.sp.CompleteWithMessage(msg)
		return
	}
	w.printer.Success("%s %s", textutils.GlyphSuccess, msg)
}

// fail settles the spinner with its failure message
func (w *workSpinner) fail(msg string) {
	if w.animated && w.sp != nil {
		w.sp.ErrorWithMessage(msg)
		return
	}
	w.printer.Error("%s %s", textutils.GlyphFailed, msg)
}

// noColor reports the --no-color flag; the flag helper tolerates a session
// without a command context
func noColor(ek *core.Ek) bool {
	return ek.CommandContext != nil && ek.CommandContext.GetBoolFlag(constants.FlagNoColor)
}

// noSpinner reports the --no-spinner flag
func noSpinner(ek *core.Ek) bool {
	return ek.CommandContext != nil && ek.CommandContext.GetBoolFlag(constants.FlagNoSpinner)
}
