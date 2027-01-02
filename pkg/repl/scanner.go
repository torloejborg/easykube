package repl

import "unicode"

// Lexical states of the completeness scanner.
const (
	stateCode = iota
	stateTemplate
	stateSingle
	stateDouble
	stateRegex
	stateLineComment
	stateBlockComment
)

// frame is one level of template literal nesting: expr frames are opened with
// ${ inside a template body, body frames with a backtick in code context
type frame struct {
	expr bool
}

// complete reports whether src holds a complete javascript program: every
// bracket opened outside a string, comment, regex or template literal has been
// closed again, and no string, comment or template is left unterminated. The
// REPL accumulates lines until complete() returns true.
//
// An expression like "x = 1 +" reports complete - the REPL hands it to the
// runtime and shows the resulting syntax error, rather than waiting forever.
//
// Regex literals are detected with the classic heuristic that a "/" following
// an operator-ish or opening character starts a regex; the parser context
// needed to tell "/" (division) from "/re/" is not tracked here.
func complete(src string) bool {
	var stack []frame

	state := stateCode
	depth := 0
	prev := ' '

	rs := []rune(src)

	for i := 0; i < len(rs); i++ {
		r := rs[i]

		switch state {

		case stateCode:
			// "/" is deliberately not recorded: it is consumed by the comment
			// and regex checks below, which need the previous significant char
			if !unicode.IsSpace(r) && r != '/' {
				prev = r
			}
			switch r {
			case '\'', '"', '`':
				if r == '`' {
					stack = append(stack, frame{})
				}
				state = quoteState(r)
			case '/':
				if i+1 < len(rs) && rs[i+1] == '/' {
					state = stateLineComment
					continue
				}
				if i+1 < len(rs) && rs[i+1] == '*' {
					state = stateBlockComment
					i++
					continue
				}
				if regexAllowed(prev) {
					state = stateRegex
				}
			case '(', '[', '{':
				depth++
			case ')', ']', '}':
				if r == '}' && depth == 0 && len(stack) > 0 && stack[len(stack)-1].expr {
					// closes the ${ of a template literal
					stack = stack[:len(stack)-1]
					state = stateTemplate
					continue
				}
				depth--
			}

		case stateTemplate:
			switch r {
			case '\\':
				i++
			case '`':
				stack = stack[:len(stack)-1]
				state = stateCode
			case '$':
				if i+1 < len(rs) && rs[i+1] == '{' {
					stack = append(stack, frame{expr: true})
					state = stateCode
					i++
				}
			}

		case stateSingle, stateDouble:
			q := rune('\'')
			if state == stateDouble {
				q = '"'
			}
			switch r {
			case '\\':
				i++
			case q:
				state = stateCode
			}

		case stateRegex:
			switch r {
			case '\\':
				i++
			case '/':
				state = stateCode
			}

		case stateLineComment:
			if r == '\n' {
				state = stateCode
			}

		case stateBlockComment:
			if r == '*' && i+1 < len(rs) && rs[i+1] == '/' {
				state = stateCode
				i++
			}
		}
	}

	return depth <= 0 && len(stack) == 0 && state == stateCode
}

func quoteState(r rune) int {
	switch r {
	case '\'':
		return stateSingle
	case '"':
		return stateDouble
	default:
		return stateTemplate
	}
}

// regexAllowed is the previous-significant-character heuristic for deciding
// whether a "/" starts a regex literal or is a division
func regexAllowed(prev rune) bool {
	if prev == ' ' {
		return true // start of input
	}
	switch prev {
	case '(', ',', '=', ':', '[', '!', '&', '|', '?', '{', '}', ';', '+', '-', '*', '%', '~', '^', '<', '>':
		return true
	}
	return false
}
