package repl

import (
	"reflect"
	"testing"
)

func TestCompleter(t *testing.T) {
	h := newTestRepl(t, "")
	c := &completer{session: h.session}

	cases := []struct {
		name   string
		line   string
		want   [][]rune
		shared int
	}{
		{"api function", "_ek.kus", [][]rune{[]rune("tomize")}, 7},
		{"utils function", "_utils.u", [][]rune{[]rune("uid")}, 8},
		{"meta command", ":loa", [][]rune{[]rune("d")}, 4},
		{"no match", "zzz", nil, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			suffixes, shared := c.Do([]rune(tc.line), len([]rune(tc.line)))
			if shared != tc.shared {
				t.Errorf("shared = %d, want %d", shared, tc.shared)
			}
			if !reflect.DeepEqual(suffixes, tc.want) {
				t.Errorf("suffixes = %q, want %q", suffixes, tc.want)
			}
		})
	}
}

func TestCompleterMultipleCandidates(t *testing.T) {
	h := newTestRepl(t, "")
	c := &completer{session: h.session}

	// every _ek function completes from the bare namespace
	suffixes, shared := c.Do([]rune("_ek."), 4)
	if shared != 4 {
		t.Errorf("shared = %d, want 4", shared)
	}
	if len(suffixes) < 20 {
		t.Errorf("expected most of the api surface, got %d candidates", len(suffixes))
	}
}

func TestSplitToken(t *testing.T) {
	cases := []struct {
		buf      string
		head     string
		word     string
	}{
		{"_ek.kus", "_ek.", "kus"},
		{":loa", "", ":loa"},
		{"f(", "f(", ""},
		{"x = [1,", "x = [1,", ""},
		{"", "", ""},
	}

	for _, tc := range cases {
		head, word := splitToken(tc.buf)
		if head != tc.head || word != tc.word {
			t.Errorf("splitToken(%q) = (%q, %q), want (%q, %q)", tc.buf, head, word, tc.head, tc.word)
		}
	}
}