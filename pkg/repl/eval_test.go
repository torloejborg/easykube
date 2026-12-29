package repl

import (
	"strings"
	"testing"

	"github.com/torloejborg/easykube/pkg/constants"
)

func TestEvalPrimitives(t *testing.T) {
	h := newTestRepl(t, "")
	s := h.session

	cases := []struct {
		src  string
		want string
	}{
		{"1 + 1", "2"},
		{"'hi'", `"hi"`},
		{"true", "true"},
		{"null", "null"},
		{"var x = 41", ""}, // undefined prints nothing
		{"x + 1", "42"},
	}

	for _, tc := range cases {
		out, err := s.Eval(tc.src)
		if err != nil {
			t.Fatalf("Eval(%q): %v", tc.src, err)
		}
		if out != tc.want {
			t.Errorf("Eval(%q) = %q, want %q", tc.src, out, tc.want)
		}
	}
}

func TestEvalObject(t *testing.T) {
	h := newTestRepl(t, "")

	out, err := h.session.Eval("({a: 1, b: [true], c: {d: 'x'}})")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"a": 1`, `"b"`, "true", `"d": "x"`} {
		if !strings.Contains(out, want) {
			t.Errorf("object rendering missing %q:\n%s", want, out)
		}
	}
}

// the easykube api object is full of goja functions; rendering must collapse
// them to ƒ name() instead of leaking *goja.Object pointers (map[addonDir:0x...])
func TestEvalApiObjectRendering(t *testing.T) {
	h := newTestRepl(t, "")

	out, err := h.session.Eval(constants.EasykubeReplName)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"addonDir": "ƒ addonDir()"`, `"kustomize": "ƒ kustomize()"`} {
		if !strings.Contains(out, want) {
			t.Errorf("_ek rendering missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "0x") {
		t.Errorf("raw pointers leaked into the rendering:\n%s", out)
	}
}

func TestEvalArray(t *testing.T) {
	h := newTestRepl(t, "")

	out, err := h.session.Eval("[1, 'a', {b: 2}]")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"1,", `"a"`, `"b": 2`} {
		if !strings.Contains(out, want) {
			t.Errorf("array rendering missing %q:\n%s", want, out)
		}
	}
}

func TestEvalFunctionValue(t *testing.T) {
	h := newTestRepl(t, "")

	out, err := h.session.Eval(constants.EasykubeReplName + ".keyValue")
	if err != nil {
		t.Fatal(err)
	}
	if out != "ƒ keyValue()" {
		t.Errorf("function value = %q, want ƒ keyValue()", out)
	}
}

func TestCleanFunctionName(t *testing.T) {
	cases := map[string]string{
		"github.com/torloejborg/easykube/pkg/js.(*Easykube).keyValue.func1": "keyValue",
		"github.com/torloejborg/easykube/pkg/js.(*Easykube).preloadImages.func2": "preloadImages",
		"myJsFunction": "myJsFunction",
	}
	for in, want := range cases {
		if got := cleanFunctionName(in); got != want {
			t.Errorf("cleanFunctionName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEvalEmptyObject(t *testing.T) {
	h := newTestRepl(t, "")

	out, err := h.session.Eval("({})")
	if err != nil {
		t.Fatal(err)
	}
	if out != "{}" {
		t.Errorf("empty object = %q, want {}", out)
	}
}

// a missing argument panics inside the native function; the session must
// recover and survive
func TestEvalRecoversNativePanics(t *testing.T) {
	h := newTestRepl(t, "")
	s := h.session

	_, err := s.Eval(constants.EasykubeReplName + ".keyValue(undefined)")
	if err == nil {
		t.Fatal("expected a recovered panic error")
	}
	if !strings.Contains(err.Error(), "expected 1 arguments") {
		t.Fatalf("unexpected error: %v", err)
	}

	out, err := s.Eval("2 + 2")
	if err != nil || out != "4" {
		t.Fatalf("session should survive a bad call, got %q / %v", out, err)
	}
}

func TestEvalSyntaxError(t *testing.T) {
	h := newTestRepl(t, "")

	if _, err := h.session.Eval("x = ("); err == nil {
		t.Fatal("expected a syntax error")
	}
}

// the session context is preloaded with the addon script library and the api
func TestEvalSessionContext(t *testing.T) {
	h := newTestRepl(t, "")
	s := h.session

	for _, src := range []string{
		"typeof " + constants.EasykubeReplName + " !== 'undefined'",
		"typeof " + constants.UtilsReplName + " !== 'undefined'",
		"typeof registry_host !== 'undefined'", // from __jslib
		"typeof _repl !== 'undefined'",
		"typeof console !== 'undefined'",
	} {
		out, err := s.Eval(src)
		if err != nil {
			t.Fatalf("Eval(%q): %v", src, err)
		}
		if out != "true" {
			t.Errorf("Eval(%q) = %q, want true", src, out)
		}
	}
}