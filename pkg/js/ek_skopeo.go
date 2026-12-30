package jsutils

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/chelnak/ysmrr"
	"github.com/dop251/goja"
	"github.com/torloejborg/easykube/pkg/constants"
)

var SkopeoPreloadDoc = []DocumentedFunction{
	{
		Name: SkopeoPreload,
		Self: "",
		Description: "Runs the skopeo tool to copy an image from source to destination, typically to the local registry\n" +
			"this saves bandwidth, and will make subsequent installations faster, unlike preload, source images\n" +
			"are not stored in your docker context, thus saving disk-space",
		Params: []DocumentedParam{
			{Name: "images", Type: "Map<string,string>", Optional: false, Description: "map of images"},
		},
		Returns: "this",
	},
}

func (ctx *Easykube) SkopeoPreload(noop bool) func(goja.FunctionCall) goja.Value {
	if noop {
		return NoopFunc()
	}
	return ctx.skopeoPreload()
}

func (ctx *Easykube) skopeoPreload() func(goja.FunctionCall) goja.Value {
	// skopeoExec runs concurrently with the spinner manager's render loop.
	// The manager renders through the shared console writer and opens a
	// spinner section on the output gate, so anything a worker prints to the
	// console - verbose command logging included - queues and is flushed
	// after the final frames instead of breaking the manager's cursor
	// bookkeeping. Workers report failures by returning them; the collected
	// errors panic once the section is closed, where the addon executor (or
	// the REPL) renders them.
	skopeoExec := func(src, dest string,
		wg *sync.WaitGroup,
		sem chan struct{},
		sm ysmrr.SpinnerManager,
		rendering bool,
		errs *[]error,
		errsMu *sync.Mutex) {

		defer wg.Done()
		var args = []string{"copy", "docker://" + src, "docker://" + dest}

		cmdStr := fmt.Sprintf("%s %s", constants.SkopeoBinary, strings.Join(args, " "))

		if ctx.ek.CommandContext.IsDryRun() {
			ctx.ek.Printer.FmtDryRun(cmdStr)
		} else {
			spinner := newWorkSpinner(ctx.ek.Printer, sm, rendering, dest)

			_, stderr, err := ctx.ek.ExternalTools.RunCommand(constants.SkopeoBinary, args...)
			if err != nil {
				spinner.fail(spinnerMessage("skopeo copy failed: %s", stderr))
				errsMu.Lock()
				*errs = append(*errs, err)
				errsMu.Unlock()
			} else {
				if ctx.ek.CommandContext.IsVerbose() {
					ctx.ek.Printer.FmtVerbose("%s", cmdStr)
				}
				spinner.complete(dest)
			}
		}

		<-sem
	}

	return func(call goja.FunctionCall) goja.Value {

		mustPull := ctx.ek.CommandContext.GetBoolFlag(constants.FlagPull)
		input := make(map[string]string)
		arg := call.Argument(0)
		err := ctx.AddonCtx.vm.ExportTo(arg, &input)

		if err != nil {
			panic(err)
		}
		wg := sync.WaitGroup{}
		sem := make(chan struct{}, 3)

		errs := make([]error, 0, len(input))
		var errsMu sync.Mutex

		// in dry-run mode every worker prints to stdout, and --no-spinner
		// settles to static lines, so the manager must not render at all
		rendering := !ctx.ek.CommandContext.IsDryRun() && !noSpinner(ctx.ek)

		sm := newAddonSpinnerManager(ctx.ek)
		if rendering {
			ctx.ek.Printer.BeginSpinner()
			sm.Start()
		}

		for src, dest := range input {

			exists, err := ctx.ek.ContainerRuntime.HasImageInKindRegistry(dest)

			if err != nil {
				panic(err)
			}

			if !exists || mustPull {
				wg.Add(1)
				sem <- struct{}{}
				wg.Go(func() { skopeoExec(src, dest, &wg, sem, sm, rendering, &errs, &errsMu) })
			}
		}

		wg.Wait()

		if rendering {
			sm.Stop()
			ctx.ek.Printer.EndSpinner()
		}

		if len(errs) > 0 {
			panic(errors.Join(errs...))
		}

		return call.This
	}
}
