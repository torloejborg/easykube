package repl

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/torloejborg/easykube/pkg/constants"
)

func TestHelpCommand(t *testing.T) {
	h := newTestRepl(t, "")

	if err := h.session.dispatch("help", nil); err != nil {
		t.Fatal(err)
	}

	out := h.out.String()
	for _, want := range []string{":help", ":load", ":addons", "kustomize", "_repl"} {
		if !strings.Contains(out, want) {
			t.Errorf("help output missing %q:\n%s", want, out)
		}
	}
}

func TestHelpFunctionCommand(t *testing.T) {
	h := newTestRepl(t, "")

	if err := h.session.dispatch("help", []string{"kustomize"}); err != nil {
		t.Fatal(err)
	}

	out := h.out.String()
	if !strings.Contains(out, "kustomize(") {
		t.Errorf("missing signature:\n%s", out)
	}
	if !strings.Contains(out, "namespace: "+constants.EasykubeReplName) {
		t.Errorf("missing namespace:\n%s", out)
	}

	if err := h.session.dispatch("help", []string{"nope"}); err == nil {
		t.Error("expected an error for an unknown function")
	}
}

func TestAddonsCommand(t *testing.T) {
	h := newTestRepl(t, "")

	if err := h.session.dispatch("addons", nil); err != nil {
		t.Fatal(err)
	}

	out := h.out.String()
	for _, want := range []string{"a", "b", "c", "d"} {
		if !strings.Contains(out, want) {
			t.Errorf("addons output missing %q:\n%s", want, out)
		}
	}
}

func TestConfigCommand(t *testing.T) {
	h := newTestRepl(t, "")

	if err := h.session.dispatch("config", nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(h.out.String(), "addondir") {
		t.Errorf("config output missing the addon dir:\n%s", h.out.String())
	}
}

func TestLoadCommand(t *testing.T) {
	h := newTestRepl(t, "")
	s := h.session

	writeAddonFile(t, h.ek, "greet", `let configuration = { description: "greets things" }
console.info("hello from greet")`)

	h.out.Reset()
	if err := s.dispatch("load", []string{"greet"}); err != nil {
		t.Fatal(err)
	}
	out := h.out.String()
	if !strings.Contains(out, "greets things") {
		t.Errorf("load output missing the addon description:\n%s", out)
	}
	// the session owns the console: the processing line and the addon's own
	// console.info land in the session output instead of raw stdout
	if !strings.Contains(out, "Processing greet") {
		t.Errorf("load output missing the routed processing line:\n%s", out)
	}
	if !strings.Contains(out, "hello from greet") {
		t.Errorf("load output missing the routed console.info:\n%s", out)
	}

	// unknown addon
	if err := s.dispatch("load", []string{"nope"}); err == nil {
		t.Error("expected an error for an unknown addon")
	}

	// a throwing addon surfaces the script error
	writeAddonFile(t, h.ek, "boom", `throw new Error("boom")`)
	if err := s.dispatch("load", []string{"boom"}); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("expected the script error, got: %v", err)
	}
}

func TestClearCommand(t *testing.T) {
	h := newTestRepl(t, "")
	s := h.session

	if _, err := s.Eval("var x = 41"); err != nil {
		t.Fatal(err)
	}
	if err := s.dispatch("clear", nil); err != nil {
		t.Fatal(err)
	}

	out, err := s.Eval("typeof x")
	if err != nil {
		t.Fatal(err)
	}
	if out != `"undefined"` {
		t.Errorf("after clear, typeof x = %q, want \"undefined\"", out)
	}
}

func TestRunCommand(t *testing.T) {
	h := newTestRepl(t, "")
	s := h.session

	path := filepath.Join(addonDir, "snippet.js")
	f, err := h.ek.Fs.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("var ran = 7")
	_ = f.Close()

	if err := s.dispatch("run", []string{path}); err != nil {
		t.Fatal(err)
	}

	out, err := s.Eval("ran")
	if err != nil {
		t.Fatal(err)
	}
	if out != "7" {
		t.Errorf("ran = %q, want 7", out)
	}
}

func TestQuitCommand(t *testing.T) {
	h := newTestRepl(t, "")

	if err := h.session.dispatch("quit", nil); err != nil {
		t.Fatal(err)
	}
	if !h.session.quitting {
		t.Error("expected the session to be quitting")
	}
}

// the _repl global mirrors the meta commands
func TestReplBridge(t *testing.T) {
	h := newTestRepl(t, "")
	s := h.session

	writeAddonFile(t, h.ek, "greet", `let configuration = { description: "greets things" }`)

	h.out.Reset()
	if _, err := s.Eval(`_repl.load("greet")`); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(h.out.String(), "greets things") {
		t.Errorf("_repl.load output missing description:\n%s", h.out.String())
	}

	if _, err := s.Eval(`_repl.nope`); err != nil {
		// property access on the bridge object must not explode the session
		t.Fatalf("bridge access: %v", err)
	}
	out, err := s.Eval("2 + 2")
	if err != nil || out != "4" {
		t.Fatalf("session should survive bridge use: %q / %v", out, err)
	}
}
