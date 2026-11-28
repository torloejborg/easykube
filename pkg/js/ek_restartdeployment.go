package jsutils

import (
	"github.com/dop251/goja"
)

var RestartDeploymentDoc = []DocumentedFunction{{
	Name: RestartDeployment, Description: "restarts a given deployment", Returns: "this",
	Params: []DocumentedParam{
		{Name: "name", Type: "string", Description: "name of the deployment"},
		{Name: "namespace", Type: "string", Description: "namespace of the deployment"},
	},
}}

func (ctx *Easykube) RestartDeployment(noop bool) func(goja.FunctionCall) goja.Value {
	if noop {
		return NoopFunc()
	}

	return ctx.restartDeployment()

}

func (ctx *Easykube) restartDeployment() func(goja.FunctionCall) goja.Value {
	return func(call goja.FunctionCall) goja.Value {

		deployment := call.Argument(0).String()
		namespace := call.Argument(1).String()

		err := ctx.ek.Kubernetes.RestartDeployment(deployment, namespace)
		if err != nil {
			panic(err)
		}

		return call.This
	}
}
