package cmd

import (
	"errors"

	"github.com/spf13/cobra"
	"github.com/torloejborg/easykube/pkg/constants"
	"github.com/torloejborg/easykube/pkg/core"
)

// configCmd represents the config command
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "edits your easykube configuration file",
	Long:  "editor is chosen via the VISUAL environment variable",
	RunE: func(cmd *cobra.Command, args []string) error {

		ek, err := CreateEasykube(core.CommandHelper(cmd),
			WithKubernetes(false),
			WithContainerRuntime(false),
			WithAddonReader(false),
			WithClusterUtils(false),
			WithRequiresConfigurationCreated(false),
		)
		if err != nil {
			return err
		}

		cmdhelper := ek.CommandContext

		if cmdhelper.GetBoolFlag(constants.FlagUseDefaults) {
			if err := ek.Config.MakeConfig(); err != nil {
				return err
			}
			ek.Printer.Success("configuration written to %s", ek.Config.PathToConfigFile())
			return nil
		}

		if cmdhelper.GetBoolFlag(constants.FlagEdit) {
			return ek.Config.EditConfig()
		}

		if err := runConfigActualInteractive(ek); err != nil {
			if errors.Is(err, errPromptInterrupted) {
				// ctrl-c at a prompt abandons the session quietly
				return nil
			}
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.Flags().BoolP("edit", "e", false, "edit config file with editor")
	configCmd.Flags().BoolP("use-defaults", "u", false, "create a configuration with default values")
}
