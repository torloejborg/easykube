package jsutils

import (
	"path/filepath"
	"time"

	"github.com/dop251/goja"
	"github.com/torloejborg/easykube/pkg/constants"
)

var EkDocKustomize = []DocumentedFunction{
	{
		Name:        Kustomize,
		Description: "Runs kustomize build for this addon, its output is saved to .out.yaml in the addon directory",
		Params:      []DocumentedParam{},
		Returns:     "this",
		ReturnsDoc:  "",
	},
}

func (ctx *Easykube) Kustomize(noop bool) func(goja.FunctionCall) goja.Value {
	if noop {
		return NoopFunc()
	}

	return ctx.kustomize()
}

func (ctx *Easykube) kustomize() func(goja.FunctionCall) goja.Value {
	return func(call goja.FunctionCall) goja.Value {
		yamlFile, err := ctx.ek.ExternalTools.KustomizeBuild(filepath.Dir(ctx.AddonCtx.addon.GetAddonFile()))
		if err != nil {
			panic(err)
		}

		if err := ctx.ek.ExternalTools.ApplyYaml(yamlFile); err != nil {
			panic(err)
		}

		if ctx.ek.CommandContext.IsDryRun() {
			return call.This
		} else {
			if err := ctx.ek.Kubernetes.UpdateConfigMap(constants.AddonCm,
				constants.DefaultNs,
				ctx.AddonCtx.addon.GetShortName(),
				[]byte(time.Now().String())); err != nil {
				panic(err)
			}

			ctx.ek.Printer.FmtGreen("kustomize applied for %s", ctx.AddonCtx.addon.GetShortName())
		}

		return call.This
	}
}
