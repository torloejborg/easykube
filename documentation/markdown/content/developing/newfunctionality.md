---
title: "Adding New Stuff"
description: "How to add new functionality to Easykube"
weight: 42
---

<a id="internals-js"></a>

## The Script Runtime

Adding new core functionality is relatively straightforward.
Below is the listing of the Go file where all exported functions are declared.

```go
e := &Easykube{ek: ek, AddonCtx: addon}
isNoop := addon.IsNoop
easykubeObj := addon.NewObject()
check(easykubeObj.Set(Kustomize, e.Kustomize(isNoop)))
check(easykubeObj.Set(WaitForDeployment, e.WaitForDeployment(isNoop)))
check(easykubeObj.Set(AndThenApply, e.AndThenApply(isNoop)))
check(easykubeObj.Set(RunCommand, e.RunCommand(isNoop)))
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
check(easykubeObj.Set(Config, e.Config(isNoop)))
check(easykubeObj.Set(RestartDeployment, e.RestartDeployment(isNoop)))
check(easykubeObj.Set(SkopeoPreload, e.SkopeoPreload(isNoop)))

addon.ExportFunction("_ek", easykubeObj)

utilsObj := addon.NewObject()
check(utilsObj.Set(UUID, e.NewUUID(isNoop)))
addon.ExportFunction("_utils", utilsObj)
```

The **_ek** object is populated with a name and a function.
To add a function, simply copy/paste an existing file and adapt it.

Below is the **env** function:

```go
func (ctx *Easykube) Env(noop bool) func(goja.FunctionCall) goja.Value {
	if noop {
		return NoopFunc()
	}
	return ctx.env()
}

func (ctx *Easykube) env() func(goja.FunctionCall) goja.Value {
	return func(call goja.FunctionCall) goja.Value {
		ctx.checkArgs(call, KeyEnv)
		key := call.Argument(0).String()
		val := os.Getenv(key)

		if val == "" {
			return goja.Null()
		} else {
			return ctx.AddonCtx.vm.ToValue(val)
		}
	}
}
```

In a nutshell:
Define a method with a pointer receiver to `Easykube` that returns a function, which in turn returns a `goja.Value`.

## Mocks

`gomock` from Uber is used to generate mocks for most interfaces.
If an interface is changed, remember to regenerate the mocks.

Run:

`make mock`

## Keeping up-to-date

If you forked the repository, bought into the Nix philosophy, and think things
should be stable and reproducible, just remember: after each new dependency is added, you should run `make gomod2nix`. This will sync the Go packages to a known, reproducible state.