package repl

import (
	"strings"
	"testing"

	"github.com/torloejborg/easykube/pkg/constants"
)

func TestRunLoop(t *testing.T) {
	h := newTestRepl(t, "1 + 1\n99 * 99\n:quit\n99 * 99\n")

	if err := h.session.Run(); err != nil {
		t.Fatal(err)
	}

	out := h.out.String()
	if !strings.Contains(out, "easykube repl v") {
		t.Errorf("missing banner:\n%s", out)
	}
	if !strings.Contains(out, "2\n") {
		t.Errorf("missing the result of 1 + 1:\n%s", out)
	}
	if count := strings.Count(out, "9801"); count != 1 {
		t.Errorf(":quit should have stopped the loop, 9801 appears %d times:\n%s", count, out)
	}
}

func TestRunLoopMultiLine(t *testing.T) {
	h := newTestRepl(t, "x = {\n\ta: 7\n}\nx.a * 6\n")

	if err := h.session.Run(); err != nil {
		t.Fatal(err)
	}

	out := h.out.String()
	if !strings.Contains(out, "42") {
		t.Errorf("multi-line buffer was not accumulated:\n%s", out)
	}
}

func TestRunLoopMetaCommandAfterEval(t *testing.T) {
	h := newTestRepl(t, "var greeting = 'hello'\n_repl.addons()\n:help\n")

	if err := h.session.Run(); err != nil {
		t.Fatal(err)
	}

	out := h.out.String()
	if !strings.Contains(out, "meta commands") {
		t.Errorf("missing :help output:\n%s", out)
	}
}

// a failing statement must render with an excerpt of the evaluated source and
// carets under the offending position; the expression spans multiple lines so
// the whole thing is one program
func TestRunLoopErrorExcerpt(t *testing.T) {
	h := newTestRepl(t, "var x = [\n  1,\n  nope.missing\n];\n:quit\n")

	if err := h.session.Run(); err != nil {
		t.Fatal(err)
	}

	out := h.out.String()
	for _, want := range []string{
		"ReferenceError: nope is not defined",
		"at <anonymous> (<eval>:3:",
		"  nope.missing",
		"~~~",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("error rendering missing %q:\n%s", want, out)
		}
	}
}

// a recovered native panic carries no position; the plain message is printed
func TestRunLoopNativePanicMessage(t *testing.T) {
	h := newTestRepl(t, constants.EasykubeReplName+".kv(undefined)\n:quit\n")

	if err := h.session.Run(); err != nil {
		t.Fatal(err)
	}

	out := h.out.String()
	if !strings.Contains(out, "expected 1 arguments") {
		t.Errorf("missing the panic message:\n%s", out)
	}
	if strings.Contains(out, "~~~") {
		t.Errorf("a positionless panic should not render carets:\n%s", out)
	}
}

func TestRunLoopBanner(t *testing.T) {
	h := newTestRepl(t, ":quit\n")

	if err := h.session.Run(); err != nil {
		t.Fatal(err)
	}

	out := h.out.String()
	for _, want := range []string{"easykube repl v", "addon root", "cluster", "ctrl-r history"} {
		if !strings.Contains(out, want) {
			t.Errorf("banner missing %q:\n%s", want, out)
		}
	}
}

// session failures are marked with the ✗ glyph, meta command errors included
func TestRunLoopErrorGlyph(t *testing.T) {
	h := newTestRepl(t, "nope.missing\n:load nope\n:quit\n")

	if err := h.session.Run(); err != nil {
		t.Fatal(err)
	}

	out := h.out.String()
	for _, want := range []string{"✗ ReferenceError: nope is not defined", "✗ unknown addon"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
}

// gookit strips the escapes when color is disabled (not a terminal), which
// is the case under test; the prompts must survive that intact
func TestStylePrompt(t *testing.T) {
	h := newTestRepl(t, "")

	if got := h.session.stylePrompt(DefaultPrompt); got != DefaultPrompt {
		t.Errorf("primary prompt = %q, want %q", got, DefaultPrompt)
	}
	if got := h.session.stylePrompt(continuationPrompt); got != continuationPrompt {
		t.Errorf("continuation prompt = %q, want %q", got, continuationPrompt)
	}
}
