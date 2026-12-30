package jsutils

import (
	"bytes"
	"strings"
	"testing"

	"github.com/chelnak/ysmrr"
	"github.com/torloejborg/easykube/pkg/textutils"
)

// static mode: progress updates are noise and only the settle messages are
// printed, with the glyph vocabulary
func TestWorkSpinnerStatic(t *testing.T) {
	var buf bytes.Buffer
	printer := textutils.NewPrinter(&buf)

	sp := newWorkSpinner(printer, nil, false, "pull foo")
	sp.update("pull foo from private registry")
	sp.complete("pushed foo")

	out := buf.String()
	if !strings.Contains(out, "✓ pushed foo") {
		t.Errorf("missing the settled complete line:\n%s", out)
	}
	if strings.Contains(out, "pull foo") {
		t.Errorf("static mode should not print progress updates:\n%s", out)
	}

	fail := newWorkSpinner(printer, nil, false, "push bar")
	fail.fail("push bar failed: boom")
	if !strings.Contains(buf.String(), "✗ push bar failed: boom") {
		t.Errorf("missing the settled fail line:\n%s", buf.String())
	}
}

// animated mode: the work spinner drives the ysmrr spinner, settle messages
// land on it and the manager never sees stdout directly
func TestWorkSpinnerAnimated(t *testing.T) {
	var buf bytes.Buffer
	printer := textutils.NewPrinter(&buf)
	sm := ysmrr.NewSpinnerManager(ysmrr.WithWriter(printer.ConsoleWriter()))

	sp := newWorkSpinner(printer, sm, true, "pull foo")
	sp.update("pull foo from private registry")
	sp.complete("pushed foo")

	spinners := sm.GetSpinners()
	if len(spinners) != 1 {
		t.Fatalf("expected one managed spinner, got %d", len(spinners))
	}
	if !spinners[0].IsComplete() {
		t.Errorf("spinner should be complete")
	}
	if msg := spinners[0].GetMessage(); msg != "pushed foo" {
		t.Errorf("message = %q, want %q", msg, "pushed foo")
	}
	if buf.String() != "" {
		t.Errorf("animated mode should not print settle lines:\n%s", buf.String())
	}
}
