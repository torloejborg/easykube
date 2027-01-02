package cmd

import (
	"fmt"

	"github.com/torloejborg/easykube/pkg/core"
	"github.com/torloejborg/easykube/pkg/ez"
)

type SkaffoldOpts struct {
	AddonName     string
	AddonLocation string
}

func skaffoldActual(opts SkaffoldOpts, ek *core.Ek) error {

	ekc, err := ek.Config.LoadConfig()
	if err != nil {
		return fmt.Errorf("cannot proceed without easykube configuration: %w", err)
	}

	skaf := ez.NewSkaffold(ek, ekc.AddonDir)
	if err := skaf.CreateNewAddon(opts.AddonName, opts.AddonLocation); err != nil {
		return err
	}

	ek.Printer.FmtGreen("addon '%s' created in '%s'", opts.AddonName, opts.AddonLocation)

	return nil
}
