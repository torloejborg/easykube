package jsutils_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/dop251/goja"
	jsutils "github.com/torloejborg/easykube/pkg/js"
	"github.com/torloejborg/easykube/pkg/textutils"
	"go.uber.org/mock/gomock"
)

// the javascript console maps onto the semantic printer: log and info are
// neutral, warn carries the warning glyph, error is red
func TestConsoleMapsToPrinter(t *testing.T) {
	ctl := gomock.NewController(t)
	ek := SetUpJsTestEnvironment(t, ctl)

	var buf bytes.Buffer
	ek.Printer = textutils.NewPrinter(&buf)

	cons := jsutils.NewCons(ek)
	vm := goja.New()
	consoleObj := vm.NewObject()
	for name, fn := range cons.Console(false) {
		if err := consoleObj.Set(name, fn); err != nil {
			t.Fatal(err)
		}
	}
	if err := vm.Set("console", consoleObj); err != nil {
		t.Fatal(err)
	}

	if _, err := vm.RunString(`
		console.log("a log")
		console.info("an info")
		console.warn("a warn")
		console.error("an error")
	`); err != nil {
		t.Fatal(err)
	}

	out := buf.String()
	for _, want := range []string{"a log", "an info", "⚠ a warn", "an error"} {
		if !strings.Contains(out, want) {
			t.Errorf("console output missing %q:\n%s", want, out)
		}
	}
}
