package jsutils_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/dop251/goja"
	jsutils "github.com/torloejborg/easykube/pkg/js"
	"go.uber.org/mock/gomock"
)

const excerptSource = "function boom() {\n  const x = obj.missing;\n  return x;\n}\n\nboom();\n"

// runString evaluates src and returns the error, mirroring how the runner and
// the repl execute programs
func runString(t *testing.T, src string) error {
	t.Helper()
	vm := goja.New()
	_, err := vm.RunString(src)
	return err
}

func TestRenderJsErrorExcerpt(t *testing.T) {
	err := runString(t, excerptSource)
	if err == nil {
		t.Fatal("expected a runtime error")
	}

	rendered := jsutils.RenderJsError(err, excerptSource, 0, "boom.ek.js")

	for _, want := range []string{
		"ReferenceError: obj is not defined",
		"at boom (boom.ek.js:2:13)",
		" 1 | function boom() {",
		">2 |   const x = obj.missing;",
		" 3 |   return x;",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("render missing %q:\n%s", want, rendered)
		}
	}

	// the carets sit under "obj" on line 2
	lines := strings.Split(rendered, "\n")
	for i, l := range lines {
		if strings.Contains(l, "obj.missing") {
			if i+1 >= len(lines) || !strings.Contains(lines[i+1], "~~~") {
				t.Errorf("caret line missing under obj:\n%s", rendered)
			}
			if strings.Index(lines[i+1], "~~~") != strings.Index(l, "obj")-1 {
				t.Errorf("carets not aligned under obj:\n%s", rendered)
			}
			break
		}
	}
}

// the script library is prepended to addon scripts; positions must be mapped
// back into the addon script
func TestRenderJsErrorLineOffset(t *testing.T) {
	includes := "function helper() {\n  return 1;\n}\n"
	script := "helper();\nobj.missing\n"
	source, offset := jsutils.JoinSource(includes, script)

	if offset != 3 {
		t.Fatalf("offset = %d, want 3", offset)
	}

	err := runString(t, source)
	if err == nil {
		t.Fatal("expected a runtime error")
	}

	rendered := jsutils.RenderJsError(err, source, offset, "addon.ek.js")

	// line 4 of the combined source is line 2 of the addon script
	if !strings.Contains(rendered, "addon.ek.js:2:") {
		t.Errorf("position not mapped into the addon script:\n%s", rendered)
	}
	if !strings.Contains(rendered, "obj.missing") {
		t.Errorf("excerpt missing the failing script line:\n%s", rendered)
	}
	if strings.Contains(rendered, "return 1;") {
		t.Errorf("excerpt leaked into the script library:\n%s", rendered)
	}
}

// a failure inside the prepended script library falls back to the raw
// position in the combined source
func TestRenderJsErrorInScriptLibrary(t *testing.T) {
	includes := "function helper() {\n  return libraryThing.missing;\n}\nhelper();\n"
	script := "helper();\n"
	source, offset := jsutils.JoinSource(includes, script)

	err := runString(t, source)
	if err == nil {
		t.Fatal("expected a runtime error")
	}

	rendered := jsutils.RenderJsError(err, source, offset, "addon.ek.js")

	if !strings.Contains(rendered, "libraryThing") {
		t.Errorf("excerpt missing the library line:\n%s", rendered)
	}
}

// syntax errors carry no stack, so the renderer must fall back to the message
func TestRenderJsErrorSyntaxError(t *testing.T) {
	src := "var a = 1;\nfoo(;\n"
	err := runString(t, src)
	if err == nil {
		t.Fatal("expected a syntax error")
	}

	rendered := jsutils.RenderJsError(err, src, 0, "")
	if !strings.Contains(rendered, "SyntaxError") {
		t.Errorf("syntax error message lost:\n%s", rendered)
	}
	if strings.Contains(rendered, "~~~") {
		t.Errorf("syntax error should not render carets:\n%s", rendered)
	}
}

// recovered native panics carry no position; the plain message is rendered
func TestRenderJsErrorPlainError(t *testing.T) {
	rendered := jsutils.RenderJsError(plainErr("plain failure"), "whatever", 0, "")
	if rendered != "plain failure" {
		t.Errorf("plain error = %q", rendered)
	}
}

type plainErr string

func (p plainErr) Error() string { return string(p) }

// the native addon functions panic with errors, strings and goja Values; all
// must survive recovery as errors
func TestAsError(t *testing.T) {
	vm := goja.New()

	if err := jsutils.AsError(plainErr("boom")); err == nil || err.Error() != "boom" {
		t.Errorf("error panic = %v", err)
	}
	if err := jsutils.AsError("string panic"); err == nil || err.Error() != "string panic" {
		t.Errorf("string panic = %v", err)
	}
	if err := jsutils.AsError(vm.ToValue("value panic")); err == nil || err.Error() != "value panic" {
		t.Errorf("goja value panic = %v", err)
	}
}

// end to end: ExecAddonScript must surface a SourceError whose rendering
// points into the addon script, past the prepended script library
func TestExecAddonScriptErrorExcerpt(t *testing.T) {
	ctl := gomock.NewController(t)
	ek := SetUpJsTestEnvironment(t, ctl)

	script := "function boom() {\n  const x = obj.missing;\n  return x;\n}\n\nboom();\n"
	addon := CreateSyntheticAddon(script, ctl)

	err := jsutils.NewJsUtils(ek, addon, false).ExecAddonScript(addon)
	if err == nil {
		t.Fatal("expected an error from the failing addon script")
	}

	var srcErr *jsutils.SourceError
	if !errors.As(err, &srcErr) {
		t.Fatalf("error is %T, want *jsutils.SourceError", err)
	}

	rendered := srcErr.Error()
	for _, want := range []string{
		"ReferenceError: obj is not defined",
		"at boom (synthetic:2:13)",
		"obj.missing",
		"~~~",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("render missing %q:\n%s", want, rendered)
		}
	}
}
