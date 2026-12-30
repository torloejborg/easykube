package cmd

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/gookit/color"
	"github.com/spf13/cobra"
	"github.com/torloejborg/easykube/pkg/constants"
	"github.com/torloejborg/easykube/pkg/core"
	"github.com/torloejborg/easykube/pkg/textutils"
)

func WithAppContext(ctx context.Context, appCtx *core.CobraCommandHelperImpl) context.Context {
	return context.WithValue(ctx, core.AppCtxKey, appCtx)
}

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "easykube",
	Short: "applies yaml to a local cluster, batteries included.",
	Long: `
bootstrap a single node kubernetes cluster, install development platforms via addon-repositories

hint: start with 'easykube config'`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		ctx := core.CobraCommandHelperImpl{
			Command: cmd,
		}

		cmd.SetContext(WithAppContext(cmd.Context(), &ctx))

		// --no-color reaches the gookit printer, the observer and the REPL;
		// NO_COLOR does the same through the color libraries. ysmrr colors
		// through fatih/color and gets its NoColor options separately.
		if ctx.GetBoolFlag(constants.FlagNoColor) {
			color.Disable()
		}
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
//
// The root command silences cobra's error and usage printing: Execute is the
// single error printer, marking failures with the ✗ glyph. Task failures are
// the exception - the spinner observer reported them inline under the failed
// task line, so a TaskError is only counted for its exit status.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		reportRootError(err, textutils.NewPrinter(os.Stderr))
		os.Exit(1)
	}
}

func reportRootError(err error, printer core.IPrinter) {
	var taskErr *core.TaskError
	if errors.As(err, &taskErr) {
		return
	}
	printer.Error("%s", err.Error())
}

func init() {

	userConfDir, _ := os.UserConfigDir()
	configDir := filepath.Join(userConfDir, "easykube")

	rootCmd.SilenceErrors = true
	rootCmd.SilenceUsage = true
	// flag errors are user mistakes with the command line itself, they still
	// deserve the usage text
	rootCmd.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		_ = cmd.Usage()
		return err
	})

	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().BoolP("dry-run", "d", false, "dry-run")
	rootCmd.PersistentFlags().Bool(constants.FlagNoColor, false, "disable colored console output")
	rootCmd.PersistentFlags().Bool(constants.FlagNoSpinner, false, "disable spinner animation, static lines only")
	rootCmd.PersistentFlags().String("config-dir", configDir, "override the config dir")
}
