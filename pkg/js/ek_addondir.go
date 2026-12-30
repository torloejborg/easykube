package jsutils

import (
	"path/filepath"

	"github.com/dop251/goja"
)

var AddonDirDoc = []DocumentedFunction{
	{Name: AddonDir, Description: "Gets the directory of the current addon being evaluated.",
		Returns: "string", ReturnsDoc: "absolute path to the addon directory",
	},
}

func (ctx *Easykube) AddonDir(noop bool) func(goja.FunctionCall) goja.Value {
	if noop {
		return NoopFunc()
	}
	return ctx.addonDir()
}

func (ctx *Easykube) addonDir() func(goja.FunctionCall) goja.Value {
	return func(call goja.FunctionCall) goja.Value {
		base := filepath.Dir(ctx.AddonCtx.addon.GetAddonFile())
		return ctx.AddonCtx.vm.ToValue(base)
	}
}
