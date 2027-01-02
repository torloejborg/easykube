package repl

import "testing"

func TestComplete(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want bool
	}{
		{"empty", "", true},
		{"expression", "1 + 1", true},
		{"open object", "x = {", false},
		{"closed object", "x = {}", true},
		{"multi line structure", "x = {\n\ta: [\n1,\n2,\n]\n}", true},
		{"open array", "x = [1,", false},
		{"open paren", "f(", false},
		{"function body", "function f() {\n\treturn 1\n}", true},
		{"brace in string", `console.log("a{b")`, true},
		{"open template", "console.log(`a", false},
		{"escaped quote", `x = "a\""`, true},
		{"template braces", "x = `a{b`", true},
		{"template expression", "x = `a${ 1 + 2 }b`", true},
		{"open template expression", "x = `a${", false},
		{"nested template", "x = `a${`b${1}c`}d`", true},
		{"template expr with object", "x = `a${ {k: 1} }b`", true},
		{"line comment", "// hello {\nx = 1", true},
		{"block comment", "/* {\n*/ x = 1", true},
		{"open block comment", "/* {", false},
		{"regex with brace", "x = /a{/", true},
		{"division", "x = 10 / 2", true},
		{"stray close brace", "}", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := complete(tc.src); got != tc.want {
				t.Fatalf("complete(%q) = %v, want %v", tc.src, got, tc.want)
			}
		})
	}
}
