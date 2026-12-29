package repl

import (
	"reflect"
	"testing"

	"github.com/torloejborg/easykube/pkg/constants"
)

func TestCompleter(t *testing.T) {
	h := newTestRepl(t, "")
	c := &completer{session: h.session}

	apiLine := constants.EasykubeReplName + ".kus"
	utilsLine := constants.UtilsReplName + ".u"

	cases := []struct {
		name   string
		line   string
		want   [][]rune
		shared int
	}{
		{"api function", apiLine, [][]rune{[]rune("tomize")}, len([]rune(apiLine))},
		{"utils function", utilsLine, [][]rune{[]rune("uid")}, len([]rune(utilsLine))},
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

	// every api function completes from the bare namespace
	line := constants.EasykubeReplName + "."
	suffixes, shared := c.Do([]rune(line), len([]rune(line)))
	if shared != len([]rune(line)) {
		t.Errorf("shared = %d, want %d", shared, len([]rune(line)))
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
		{"easykube.kus", "easykube.", "kus"},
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