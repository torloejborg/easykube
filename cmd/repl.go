package cmd

import (
	"github.com/spf13/cobra"
	"github.com/torloejborg/easykube/pkg/constants"
	"github.com/torloejborg/easykube/pkg/core"
)

func NewReplCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "repl",
		Short: "interactive javascript session for the addon api",
		Long: `starts an interactive goja session preloaded with the easykube addon api

explore the api surface with :help or help(), invoke functions directly through
the _ek global, and run whole addons with :load <addon>.

the session reuses the loaded easykube configuration; tab completion suggests
api functions, meta commands and addon names.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cmdhelper := core.CommandHelper(cmd)

			ek, err := CreateEasykube(cmdhelper,
				WithAddonReader(true),
				WithKubernetes(true),
				WithContainerRuntime(true),
				WithRequiresConfigurationCreated(true),
			)
			if err != nil {
				return err
			}

			return replActual(ek)
		},
	}

	cmd.Flags().String(constants.FlagKeyValue, "", "pass key/value pairs into script context")
	cmd.Flags().BoolP(constants.FlagPull, "p", false, "Download newer local images")

	rootCmd.AddCommand(cmd)
	return cmd
}

func init() {
	NewReplCmd()
}
