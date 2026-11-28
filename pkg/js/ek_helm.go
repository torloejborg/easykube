package jsutils

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dop251/goja"
	"github.com/torloejborg/easykube/pkg/constants"
)

var HelmTemplateDoc = []DocumentedFunction{
	{Name: HelmTemplate, Description: "Renders a Helm chart to file ", Returns: "this",
		Params: []DocumentedParam{
			{Name: "chart", Type: "string", Description: "chart relative path to the chart directory", Optional: false},
			{Name: "values", Type: "string", Description: "a values file to use", Optional: false},
			{Name: "destination", Type: "string", Description: "output for rendered manifests, if not specified defaults to .out", Optional: false},
			{Name: "namespace", Type: "string", Description: "destination namespace in the cluster", Optional: false},
			{Name: "releaseName", Type: "string", Description: "sets release name in templated output", Optional: false},
		}},
}

func (ctx *Easykube) HelmTemplate(noop bool) func(goja.FunctionCall) goja.Value {
	if noop {
		return NoopFunc()
	}
	return ctx.helmTemplate()
}

func (ctx *Easykube) helmTemplate() func(goja.FunctionCall) goja.Value {
	return func(call goja.FunctionCall) goja.Value {

		addonDir := filepath.Dir(ctx.AddonCtx.addon.GetAddonFile())
		chart := filepath.Clean(call.Argument(0).String())

		if !filepath.IsAbs(chart) {
			chart = filepath.Join(addonDir, call.Argument(0).String())
		}

		values := filepath.Join(addonDir, call.Argument(1).String())
		destination := filepath.Join(addonDir, call.Argument(2).String())
		namespace := call.Argument(3).String()
		releasename := call.Argument(4).String()

		if !ctx.ek.Utils.FileOrDirExists(chart) {
			ctx.ek.Printer.FmtRed("specified chart %s does not exist", chart)
			os.Exit(-1)
		}

		if !ctx.ek.Utils.FileOrDirExists(values) {
			ctx.ek.Printer.FmtRed("the value file %s does not exist", values)
			os.Exit(-1)
		}

		if namespace == "" {
			namespace = "default"
		}

		var args = []string{}
		if len(releasename) > 0 {
			args = append(args, "template", chart,
				"--name-template", releasename,
				"--values", values,
				"--namespace", namespace)

		} else {
			args = append(args, "template", chart,
				"--values", values,
				"--namespace", namespace)

		}

		cmdStr := fmt.Sprintf("%s %s", constants.HelmBinary, strings.Join(args, " "))
		if ctx.ek.CommandContext.IsVerbose() {
			ctx.ek.Printer.FmtVerbose(cmdStr)
		}

		if ctx.ek.CommandContext.IsDryRun() {
			ctx.ek.Printer.FmtDryRun(cmdStr)
		} else {
			stdout, stderr, err := ctx.ek.ExternalTools.RunCommand(constants.HelmBinary, args...)

			if err != nil {
				ctx.ek.Printer.FmtRed("helm failed %s", stderr)
				os.Exit(-1)
			}

			ctx.ek.Utils.SaveFile(stdout, destination)
		}
		return call.This
	}
}
