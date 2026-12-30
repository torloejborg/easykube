package jsutils

import "testing"

func TestJoinSource(t *testing.T) {
	cases := []struct {
		includes string
		script   string
		offset   int
		source   string
	}{
		{"", "a\nb", 0, "a\nb"},
		{"a\nb\n", "c", 2, "a\nb\nc"},
		// a missing trailing newline in the library gets a separator so the
		// addon script's first line stays on its own line
		{"a\nb", "c", 2, "a\nb\nc"},
	}
	for _, tc := range cases {
		source, offset := JoinSource(tc.includes, tc.script)
		if source != tc.source || offset != tc.offset {
			t.Errorf("JoinSource(%q, %q) = (%q, %d), want (%q, %d)",
				tc.includes, tc.script, source, offset, tc.source, tc.offset)
		}
	}
}

func TestCaretAt(t *testing.T) {
	cases := []struct {
		line   string
		column int
		indent int
		width  int
	}{
		{"  const x = obj.missing;", 13, 12, 3}, // under "obj" of obj.missing
		{"  x()", 3, 2, 1},                      // single character identifier
		{"  x = 1;", 5, 4, 1},                   // punctuation: one caret
		{"  obj", 99, 5, 1},                     // column past the end clamps
		{"  åäö = 1;", 4, 3, 1},                 // multi rune prefix counts runes
	}
	for _, tc := range cases {
		indent, width := caretAt(tc.line, tc.column)
		if indent != tc.indent || width != tc.width {
			t.Errorf("caretAt(%q, %d) = (%d, %d), want (%d, %d)",
				tc.line, tc.column, indent, width, tc.indent, tc.width)
		}
	}
}
