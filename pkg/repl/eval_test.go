package repl

import (
	"strings"
	"testing"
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

	out, err := h.session.Eval("({a: 1, b: [true]})")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"a": 1`, `"b"`, "true"} {
		if !strings.Contains(out, want) {
			t.Errorf("object rendering missing %q:\n%s", want, out)
		}
	}
}

// a missing argument panics inside the native function; the session must
// recover and survive
func TestEvalRecoversNativePanics(t *testing.T) {
	h := newTestRepl(t, "")
	s := h.session

	_, err := s.Eval("_ek.keyValue(undefined)")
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
		"typeof _ek !== 'undefined'",
		"typeof _utils !== 'undefined'",
		"typeof easykube !== 'undefined'", // from __jslib
		"typeof registry_host !== 'undefined'",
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