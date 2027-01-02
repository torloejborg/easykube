package jsutils

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dop251/goja"
	"github.com/torloejborg/easykube/pkg/constants"
)

var GitCheckoutDoc = []DocumentedFunction{
	{Name: GitCheckout, Description: "Runs git operations; clone, check out and pull", Returns: "this",
		Params: []DocumentedParam{
			{Name: "repo", Type: "string", Optional: false, Description: "source or remote repository"},
			{Name: "branch", Type: "string", Optional: false, Description: "which branch to checkout"},
			{Name: "destination", Type: "string", Optional: false, Description: "target directory for checkout, relative to the current addon"},
		}},
}

func (ctx *Easykube) GitCheckout(noop bool) func(goja.FunctionCall) goja.Value {
	if noop {
		return NoopFunc()
	}
	return ctx.gitCheckout()
}

func (ctx *Easykube) gitCheckout() func(goja.FunctionCall) goja.Value {

	return func(call goja.FunctionCall) goja.Value {
		ctx.checkArgs(call, GitCheckout)

		currentDir, _ := os.Getwd()
		defer func() {
			if !ctx.ek.CommandContext.IsDryRun() {
				err := os.Chdir(currentDir)
				if err != nil {
					panic(err)
				}
			}
			if ctx.ek.CommandContext.IsVerbose() {
				ctx.ek.Printer.FmtVerbose("cd %s", currentDir)
			}
		}()

		repo := call.Argument(0).String()
		branch := call.Argument(1).String()
		addonDir := filepath.Dir(ctx.AddonCtx.addon.GetAddonFile())
		destination := filepath.Join(addonDir, call.Argument(2).String())

		if ctx.ek.Utils.FileOrDirExists(destination) {
			ctx.ek.Printer.FmtYellow("%s already exists, skipping checkout", destination)
			return call.This
		}

		if !ctx.ek.CommandContext.IsDryRun() {
			err := ctx.ek.Fs.MkdirAll(destination, 0777)
			if err != nil {
				panic(err)
			}
			err = os.Chdir(destination)
			if err != nil {
				panic(err)
			}
		} else {
			ctx.ek.Printer.FmtDryRun("mkdir -p %s", destination)
			ctx.ek.Printer.FmtDryRun("cd %s", destination)
		}

		if ctx.ek.CommandContext.IsVerbose() {
			ctx.ek.Printer.FmtVerbose("cd %s", destination)
		}

		gitCmd := func(args []string) {

			cmdStr := fmt.Sprintf("%s %s", constants.GitBinary, strings.Join(args, " "))

			if ctx.ek.CommandContext.IsVerbose() {
				ctx.ek.Printer.FmtVerbose(cmdStr)
			}
			if ctx.ek.CommandContext.IsDryRun() {
				ctx.ek.Printer.FmtDryRun(cmdStr)
			} else {

				_, stderr, err := ctx.ek.ExternalTools.RunCommand(constants.GitBinary, args...)

				if err != nil {
					panic(fmt.Sprintf("git %s failed: %s", strings.Join(args, " "), strings.TrimSpace(stderr)))
				}
			}
		}

		gitCmd([]string{"clone", repo, destination})
		gitCmd([]string{"checkout", branch})
		gitCmd([]string{"pull"})

		return call.This
	}

}
