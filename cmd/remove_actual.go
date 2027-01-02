package cmd

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/torloejborg/easykube/pkg/constants"
	"github.com/torloejborg/easykube/pkg/core"
)

type RemoveOpts struct {
	AddonsToRemove []string
}

func removeActual(opts RemoveOpts, ek *core.Ek) error {

	// switch to the easykube context
	if err := ek.ExternalTools.EnsureLocalContext(); err != nil {
		return err
	}

	allAddons, err := ek.AddonReader.GetAddons()
	if err != nil {
		return fmt.Errorf("could not read addons: %w", err)
	}

	installedAddons, err := ek.Kubernetes.GetInstalledAddons()
	if err != nil {
		return fmt.Errorf("cannot get installed addons: %w (was the configmap deleted by accident?)", err)
	}

	if len(opts.AddonsToRemove) == 0 {
		ek.Printer.FmtRed("Please specify one or more addons to remove, usage below\n")
	}

	for i := range opts.AddonsToRemove {
		// is args[i] installed
		if slices.Contains(installedAddons, opts.AddonsToRemove[i]) {
			if err := remove(allAddons[opts.AddonsToRemove[i]], ek); err != nil {
				return err
			}
		} else {
			ek.Printer.FmtYellow("%s is not installed", opts.AddonsToRemove[i])
		}
	}

	return nil
}

func remove(addon core.IAddon, ek *core.Ek) error {
	addonDir := filepath.Dir(addon.GetAddonFile())

	outYaml := filepath.Join(addonDir, constants.KustomizeTargetOutput)

	if err := ek.ExternalTools.DeleteYaml(outYaml); err != nil {
		return err
	}
	if ek.CommandContext.IsDryRun() {
		ek.Printer.FmtDryRun("rm %s", outYaml)
		return nil
	}

	if err := ek.Kubernetes.DeleteKeyFromConfigmap(constants.AddonCm, constants.DefaultNs, addon.GetShortName()); err != nil {
		return err
	}

	if ek.CommandContext.IsVerbose() {
		ek.Printer.FmtVerbose("rm %s", outYaml)
	}
	if err := ek.Fs.Remove(outYaml); err != nil {
		ek.Printer.FmtYellow("%s could not be deleted", constants.KustomizeTargetOutput)
	}

	return nil
}
