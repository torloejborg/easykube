package jsutils

import (
	"fmt"
	"reflect"

	"github.com/dop251/goja"
	"github.com/torloejborg/easykube/pkg/constants"
	"github.com/torloejborg/easykube/pkg/core"
)

type Easykube struct {
	AddonCtx *AddonContext
	ek       *core.Ek
}

func ConfigureEasykubeScript(ek *core.Ek, addon *AddonContext) {
	check := func(e error) {
		if e != nil {
			panic(e)
		}
	}

	// tag::export[]
	e := &Easykube{ek: ek, AddonCtx: addon}
	isNoop := addon.IsNoop
	easykubeObj := addon.NewObject()
	check(easykubeObj.Set(Kustomize, e.Kustomize(isNoop)))
	check(easykubeObj.Set(WaitForDeployment, e.WaitForDeployment(isNoop)))
	check(easykubeObj.Set(AndThenApply, e.AndThenApply(isNoop)))

	// TODO: runCommand and execInContainer is the same thing. Figure out how to migrate API changes into live addon repos
	check(easykubeObj.Set(RunCommand, e.RunCommand(isNoop)))
	check(easykubeObj.Set(ExecInContainer, e.RunCommand(isNoop)))

	check(easykubeObj.Set(Preload, e.PreloadImages(isNoop)))
	check(easykubeObj.Set(WaitForCrd, e.WaitForCRD(isNoop)))
	check(easykubeObj.Set(CopyFile, e.CopyFile(isNoop)))
	check(easykubeObj.Set(CreateSecret, e.CreateSecret(isNoop)))
	check(easykubeObj.Set(GetSecret, e.GetSecret(isNoop)))
	check(easykubeObj.Set(GitSparseCheckout, e.GitSparseCheckout(isNoop)))
	check(easykubeObj.Set(GitCheckout, e.GitCheckout(isNoop)))
	check(easykubeObj.Set(HelmTemplate, e.HelmTemplate(isNoop)))
	check(easykubeObj.Set(ProcessSecrets, e.ProcessExternalSecrets(isNoop)))
	check(easykubeObj.Set(KeyValue, e.KeyValue(isNoop)))
	check(easykubeObj.Set(KeyEnv, e.Env(isNoop)))
	check(easykubeObj.Set(Http, e.Http(isNoop)))
	check(easykubeObj.Set(Exec, e.Exec(isNoop)))
	check(easykubeObj.Set(AddonDir, e.AddonDir(isNoop)))
	check(easykubeObj.Set(AddonDirForName, e.AddonDirForName(isNoop)))
	check(easykubeObj.Set(Config, e.Config(isNoop)))
	check(easykubeObj.Set(RestartDeployment, e.RestartDeployment(isNoop)))
	check(easykubeObj.Set(SkopeoPreload, e.SkopeoPreload(isNoop)))

	addon.ExportFunction(constants.EasykubeReplName, easykubeObj)

	utilsObj := addon.NewObject()
	check(utilsObj.Set(UUID, e.NewUUID(isNoop)))
	addon.ExportFunction(constants.UtilsReplName, utilsObj)

	gitobj := addon.NewObject()
	check(gitobj.Set(GitCheckout, e.GitCheckout(isNoop)))
	addon.ExportFunction("git", gitobj)

	// end::export[]
}

func (e *Easykube) checkArgs(f goja.FunctionCall, jsName string) {
	argLen := len(f.Arguments)
	var undef = 0
	for v := range f.Arguments {
		if f.Arguments[v] == goja.Undefined() {
			undef = undef + 1
		}
	}

	if undef != 0 {
		// panic rather than os.Exit so a missing argument is recoverable by the
		// addon executor (and the REPL) instead of tearing down the process
		panic(fmt.Sprintf("call to %s in addon %s expected %d arguments, %d is missing",
			jsName, e.AddonCtx.addon.GetName(), argLen, undef))
	}
}

func (e *Easykube) extractStringSliceFromArgument(arg goja.Value) []string {

	// Ensure it's an array
	if arg.ExportType().Kind() != reflect.Slice {
		panic(e.AddonCtx.vm.ToValue("Expected an array"))
	}

	// Convert to []interface{} first
	ifaceArray := arg.Export().([]any)
	strings := make([]string, len(ifaceArray))

	for i, v := range ifaceArray {
		if s, ok := v.(string); ok {
			strings[i] = s
		} else {
			panic(e.AddonCtx.vm.ToValue(fmt.Sprintf("Element at index %d is not a string", i)))
		}
	}

	return strings
}

func NoopFunc() func(call goja.FunctionCall) goja.Value {
	return func(call goja.FunctionCall) goja.Value {
		return goja.Undefined()
	}
}
