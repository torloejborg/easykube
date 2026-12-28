package jsutils

import (
	"github.com/dop251/goja"
)

var GetSecretDoc = []DocumentedFunction{{
	Name: GetSecret, Returns: "Map<string, string>", Description: "Reads a secret by name in a given namespace",
	ReturnsDoc: "The secret returned as a map or undefined if not found",
	Params: []DocumentedParam{
		{Name: "namespace", Type: "string", Optional: false, Description: "where to read the secret from"},
		{Name: "name", Type: "string", Optional: false, Description: "name of secret"},
	},
}}

func (ctx *Easykube) GetSecret(noop bool) func(goja.FunctionCall) goja.Value {
	if noop {
		return NoopFunc()
	}
	return ctx.getSecret()
}

func (ctx *Easykube) getSecret() func(goja.FunctionCall) goja.Value {
	return func(call goja.FunctionCall) goja.Value {
		ctx.checkArgs(call, GetSecret)

		namespace := call.Argument(0).String()
		name := call.Argument(1).String()

		res, err := ctx.ek.Kubernetes.GetSecret(name, namespace)

		m := make(map[string]string)

		for k, v := range res {
			m[k] = string(v)
		}

		if err != nil {
			return goja.Undefined()
		} else {
			return ctx.AddonCtx.vm.ToValue(m)
		}
	}
}
