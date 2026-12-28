package jsutils

import (
	"bytes"
	"os/exec"
	"strings"

	"github.com/dop251/goja"
)

type ExecResult struct {
	runtime *goja.Runtime
	self    goja.Value // the JS "this" object for chaining
	success bool
	output  string
}

func (er *ExecResult) OnSuccess(call goja.FunctionCall) goja.Value {
	if er.success && len(call.Arguments) == 1 {
		if fn, ok := goja.AssertFunction(call.Arguments[0]); ok {
			_, _ = fn(nil, er.runtime.ToValue(er.output))
		}
	}
	return er.self
}

func (er *ExecResult) OnFail(call goja.FunctionCall) goja.Value {
	if !er.success && len(call.Arguments) == 1 {
		if fn, ok := goja.AssertFunction(call.Arguments[0]); ok {
			_, _ = fn(nil, er.runtime.ToValue(er.output))
		}
	}
	return er.self
}

var ExecDoc = []DocumentedFunction{
	{
		Name: Exec,
		Description: "Runs a command on the host OS and returns a result object with onSuccess and onFail callbacks. " +
			"The command must be resolvable on the PATH",
		Returns:    "this",
		ReturnsDoc: "the result object with onSuccess(fn) and onFail(fn) callbacks, the combined stdout and stderr is passed to the callback",
		Params: []DocumentedParam{
			{Name: "command", Type: "string", Optional: false, Description: "the command to execute"},
			{Name: "args", Type: "Array<string>", Optional: false, Description: "arguments passed to the command"},
		},
	},
}

func (ctx *Easykube) Exec(noop bool) func(goja.FunctionCall) goja.Value {
	if noop {
		return NoopFunc()
	}
	return ctx.exec()
}

func (ctx *Easykube) exec() func(goja.FunctionCall) goja.Value {
	return func(call goja.FunctionCall) goja.Value {
		er := &ExecResult{runtime: ctx.AddonCtx.vm}
		obj := ctx.AddonCtx.NewObject()
		er.self = obj

		// bind methods
		_ = obj.Set("onSuccess", er.OnSuccess)
		_ = obj.Set("onFail", er.OnFail)

		osCommand := call.Argument(0).String()
		args := ctx.extractStringSliceFromArgument(call.Argument(1))

		if ctx.ek.CommandContext.IsDryRun() {
			ctx.ek.Printer.FmtDryRun("%s %s", osCommand, strings.Join(args, " "))
			er.success = true
			return obj
		} else {

			_, notfoundErr := exec.LookPath(osCommand)

			if notfoundErr != nil {
				er.output = notfoundErr.Error()
				er.success = false
				return obj
			} else {

				var outBuf, errBuf bytes.Buffer
				cmd := exec.Command(osCommand, args...)
				cmd.Stdout = &outBuf
				cmd.Stderr = &errBuf

				_ = cmd.Run()

				er.output = outBuf.String() + errBuf.String()
				er.success = cmd.ProcessState.Success()

				return obj
			}
		}
	}
}
