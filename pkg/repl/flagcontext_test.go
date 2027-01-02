package repl

import (
	"testing"

	"github.com/spf13/cobra"
	mock "github.com/torloejborg/easykube/mock"
	"github.com/torloejborg/easykube/pkg/core"
)

// regression: :load of an addon calling easykube.preload panicked with
// "flag accessed but not defined: pull" - preload reads the pull flag from
// the command context, but the flag is only defined on the add command, and
// the read happens inside a waitgroup goroutine the session recover can
// never catch. A command context without the flag defined must behave like
// an unset flag.
func TestLoadAddonReadingUndefinedFlags(t *testing.T) {
	h := newTestRepl(t, "")
	s := h.session

	// a real command context like the one the repl command wires up,
	// stripped of every flag definition
	h.ek.CommandContext = &core.CobraCommandHelperImpl{Command: &cobra.Command{Use: "repl"}}

	cri := mock.NewMockIContainerRuntime(h.ctl)
	cri.EXPECT().
		HasImageInKindRegistry("registry.localtest.me:5001/postgres:16").
		Return(true, nil).
		Times(1)
	h.ek.ContainerRuntime = cri

	writeAddonFile(t, h.ek, "preloady", `let configuration = { description: "preloads stuff" }
easykube.preload({"docker.io/library/postgres:16": "registry.localtest.me:5001/postgres:16"})`)

	if err := s.dispatch("load", []string{"preloady"}); err != nil {
		t.Fatal(err)
	}
}
