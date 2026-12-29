package repl

import (
	"strings"
	"testing"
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