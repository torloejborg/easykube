package jsutils

import (
	"errors"
	"strings"
	"sync"

	"github.com/chelnak/ysmrr"
	"github.com/dop251/goja"
	"github.com/torloejborg/easykube/pkg/constants"
	"github.com/torloejborg/easykube/pkg/core"
)

var PreloadImagesDoc = []DocumentedFunction{
	{
		Description: "preloads images",
		Name:        Preload,
		Returns:     "this",
		Params: []DocumentedParam{
			{Name: "map", Type: "Map<string, string>", Description: "key is source image, value is destination to push to the local registry"},
		},
	},
}

func (ctx *Easykube) PreloadImages(noop bool) func(goja.FunctionCall) goja.Value {
	if noop {
		return NoopFunc()
	}

	return ctx.preloadImages()
}

func (ctx *Easykube) preloadImages() func(goja.FunctionCall) goja.Value {

	pullAndTag := func(source, destination string,
		config *core.EasykubeConfigData,
		group *sync.WaitGroup,
		sm ysmrr.SpinnerManager,
		rendering bool,
		sem chan struct{}) error {

		defer group.Done()
		registryCredentials := getPrivateRegistryCredentials(source, config.MirrorRegistries)
		mustPull := ctx.ek.CommandContext.GetBoolFlag(constants.FlagPull)

		if hasImage, err := ctx.ek.ContainerRuntime.HasImageInKindRegistry(destination); err != nil {
			panic(err)
		} else if !hasImage || mustPull {
			spinner := newWorkSpinner(ctx.ek.Printer, sm, rendering, "")
			if registryCredentials != nil {
				spinner.update(spinnerMessage("pull %s from private registry using credentials (%s,%s)", source,
					registryCredentials.Username,
					"[redacted]"))

				if err := ctx.ek.ContainerRuntime.PullImage(source, registryCredentials); err != nil {
					spinner.fail(spinnerMessage("pull %s from private registry failed: %s", source, err))
					<-sem
					return err
				}

			} else {
				spinner.update(spinnerMessage("pull %s", source))
				if err := ctx.ek.ContainerRuntime.PullImage(source, nil); err != nil {
					spinner.fail(spinnerMessage("pull %s failed: %s", source, err))
					<-sem
					return err
				}
			}

			if err := ctx.ek.ContainerRuntime.TagImage(source, destination); err != nil {
				spinner.fail(spinnerMessage("tag %s to %s failed: %s", source, destination, err))
				<-sem
				return err
			}

			if err := ctx.ek.ContainerRuntime.PushImage(source, destination); err != nil {
				spinner.fail(spinnerMessage("push %s to %s failed: %s", source, destination, err))
				<-sem
				return err
			}
			spinner.complete(spinnerMessage("pushed %s", destination))
		}

		<-sem
		return nil
	}

	return func(call goja.FunctionCall) goja.Value {

		ctx.checkArgs(call, Preload)
		config, _ := ctx.ek.Config.LoadConfig()

		var arg = call.Argument(0)
		result := make(map[string]string)

		err := ctx.AddonCtx.vm.ExportTo(arg, &result)
		if err != nil {
			panic(err)
		}

		var wg sync.WaitGroup
		sem := make(chan struct{}, 3)

		// the spinner manager renders through the shared console writer and
		// opens a spinner section, so console output from the workers queues
		// instead of painting over the frames; dry-run and --no-spinner keep
		// the manager stopped and settle to static lines
		rendering := !ctx.ek.CommandContext.IsDryRun() && !noSpinner(ctx.ek)

		sm := newAddonSpinnerManager(ctx.ek)
		if rendering {
			ctx.ek.Printer.BeginSpinner()
			sm.Start()
			defer func() {
				sm.Stop()
				ctx.ek.Printer.EndSpinner()
			}()
		}

		errs := make([]error, 0, len(result))
		var errsMu sync.Mutex

		for source, dest := range result {
			wg.Add(1)
			sem <- struct{}{}
			wg.Go(func() {
				if err := pullAndTag(source, dest, config, &wg, sm, rendering, sem); err != nil {
					errsMu.Lock()
					errs = append(errs, err)
					errsMu.Unlock()
				}
			})
		}
		wg.Wait()

		// the deferred Stop/EndSpinner runs while this panic unwinds, so the
		// error frames are persisted and the queued console output flushed
		// before the addon executor sees it
		if len(errs) > 0 {
			panic(errors.Join(errs...))
		}
		return call.This
	}
}

func getPrivateRegistryCredentials(registry string, config []core.MirrorRegistry) *core.PrivateRegistryCredentials {

	for i := range config {

		if config[i].UserKey != "" {
			x := strings.ReplaceAll(config[i].RegistryUrl, "https://", "")
			x = strings.ReplaceAll(x, "http://", "")

			if strings.Contains(registry, x) {
				return &core.PrivateRegistryCredentials{
					Username: config[i].UserKey,
					Password: config[i].PasswordKey,
				}
			}
		}
	}

	return nil
}
