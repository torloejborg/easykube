package core

import (
	"github.com/spf13/cobra"
)

// defined guards the flag getters below: pflag panics with "flag accessed but
// not defined" when a flag is missing, and these helpers run on behalf of
// addon scripts that may execute under any command - a flag the command does
// not define simply means it was not set.
func defined(cmd *cobra.Command, name string) bool {
	return cmd != nil && cmd.Flags().Lookup(name) != nil
}

func (e CobraCommandHelperImpl) GetBoolFlag(name string) bool {
	if !defined(e.Command, name) {
		return false
	}
	val, err := e.Command.Flags().GetBool(name)
	if err != nil {
		panic(err)
	}
	return val
}

func (e CobraCommandHelperImpl) GetIntFlag(name string) int {
	if !defined(e.Command, name) {
		return 0
	}
	val, err := e.Command.Flags().GetInt(name)
	if err != nil {
		panic(err)
	}
	return val
}

func (e CobraCommandHelperImpl) IsVerbose() bool {
	if !defined(e.Command, "verbose") {
		return false
	}
	val, err := e.Command.Flags().GetBool("verbose")
	if err != nil {
		panic(err)
	}
	return val
}

func (e CobraCommandHelperImpl) IsDryRun() bool {
	if !defined(e.Command, "dry-run") {
		return false
	}
	val, err := e.Command.Flags().GetBool("dry-run")
	if err != nil {
		panic(err)
	}
	return val
}

func (e CobraCommandHelperImpl) GetStringFlag(name string) string {
	if !defined(e.Command, name) {
		return ""
	}
	val, err := e.Command.Flags().GetString(name)
	if err != nil {
		panic(err)
	}
	return val
}

type ContextKey string

const AppCtxKey = ContextKey("appContext")

func CommandHelper(cmd *cobra.Command) *CobraCommandHelperImpl {
	val := cmd.Context().Value(AppCtxKey)
	if appCtx, ok := val.(*CobraCommandHelperImpl); ok {
		appCtx.Command = cmd
		return appCtx
	}
	return nil
}
