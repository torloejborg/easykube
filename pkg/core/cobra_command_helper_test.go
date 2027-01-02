package core

import (
	"testing"

	"github.com/spf13/cobra"
)

// addon scripts read command flags through these helpers under whatever
// command happens to run them; a flag the command does not define must
// behave like an unset flag instead of panicking
func TestCommandHelperUndefinedFlags(t *testing.T) {
	cmd := &cobra.Command{Use: "repl"}
	h := CobraCommandHelperImpl{Command: cmd}

	if h.GetBoolFlag("pull") {
		t.Error("GetBoolFlag on an undefined flag should be false")
	}
	if h.GetIntFlag("whatever") != 0 {
		t.Error("GetIntFlag on an undefined flag should be 0")
	}
	if h.GetStringFlag("kv") != "" {
		t.Error("GetStringFlag on an undefined flag should be empty")
	}
	if h.IsVerbose() {
		t.Error("IsVerbose without the flag should be false")
	}
	if h.IsDryRun() {
		t.Error("IsDryRun without the flag should be false")
	}
}

func TestCommandHelperDefinedFlags(t *testing.T) {
	cmd := &cobra.Command{Use: "repl"}
	cmd.Flags().BoolP("pull", "p", false, "")
	cmd.Flags().String("kv", "a=b", "")
	cmd.Flags().Bool("verbose", false, "")
	cmd.Flags().Bool("dry-run", false, "")

	h := CobraCommandHelperImpl{Command: cmd}

	if h.GetBoolFlag("pull") {
		t.Error("pull should default to false")
	}
	if err := cmd.Flags().Set("pull", "true"); err != nil {
		t.Fatal(err)
	}
	if !h.GetBoolFlag("pull") {
		t.Error("pull should be true after set")
	}
	if h.GetStringFlag("kv") != "a=b" {
		t.Error("kv should round-trip")
	}
	if h.IsVerbose() || h.IsDryRun() {
		t.Error("verbose/dry-run should be false")
	}
}
