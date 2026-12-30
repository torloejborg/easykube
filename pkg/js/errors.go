package jsutils

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/dop251/goja"
	"github.com/dop251/goja/file"
)

// SourceError decorates an error raised while running javascript with the
// source it was raised from, so the failure can be rendered with an excerpt
// of the offending statement and carets under the position goja reported.
type SourceError struct {
	// Err is the underlying error, usually a *goja.Exception
	Err error
	// Source is the full program that was executed
	Source string
	// Offset is the number of source lines that precede the user visible
	// origin, e.g. the _jslib script library prepended to an addon script
	Offset int
	// Origin labels the source in the frame line, e.g. the addon name
	Origin string
}

func (e *SourceError) Error() string {
	return RenderJsError(e.Err, e.Source, e.Offset, e.Origin)
}

func (e *SourceError) Unwrap() error {
	return e.Err
}

// shortStackRe matches the " at <func> (<eval>:2:13(1))" suffix that
// goja.Exception.Error() appends to the message; the position is re-rendered
// from the stack frames instead
var shortStackRe = regexp.MustCompile(` at [^\n]*(:\d+:\d+|native)[^\n]*$`)

// RenderJsError renders err with an excerpt of source around the failing
// statement when the error carries a javascript stack position:
//
//	ReferenceError: obj is not defined
//	  at boom (repl.ek.js:2:13)
//
//	  1 | function boom() {
//	  2 |   const x = obj.missing;
//	    |             ~~~
//	  3 |   return x;
//
// lineOffset shifts positions reported against source back into the
// user visible origin (the script library is prepended to addon scripts).
// Errors without a position - syntax errors, recovered native panics - fall
// back to the plain error message.
func RenderJsError(err error, source string, lineOffset int, origin string) string {
	var ex *goja.Exception
	if !errors.As(err, &ex) {
		return err.Error()
	}

	msg := messageOf(ex)
	frame, pos := jsFrameOf(ex)
	if pos.Line == 0 {
		// syntax errors carry no stack; the message already names line and column
		return msg
	}

	line := pos.Line - lineOffset
	if line < 1 || line > strings.Count(source, "\n")+1 {
		// the failure is inside the prepended script library; point at the
		// raw position in the combined source
		line = pos.Line
	}

	var b strings.Builder
	b.WriteString(msg)

	if frame != nil {
		name := origin
		if name == "" {
			name = frame.SrcName()
		}
		if name == "" {
			name = "<eval>"
		}
		b.WriteString(fmt.Sprintf("\n  at %s (%s:%d:%d)", frame.FuncName(), name, line, pos.Column))
	}

	// the excerpt is cut from the user visible origin, not the library lines
	// that precede it in the combined source
	lines := strings.Split(source, "\n")
	if lineOffset > 0 && line >= 1 {
		lines = lines[lineOffset:]
	}

	if excerpt := renderExcerpt(lines, line, pos.Column); excerpt != "" {
		b.WriteString("\n\n")
		b.WriteString(excerpt)
	}

	return b.String()
}

// messageOf extracts the error message from a goja exception, dropping the
// short stack suffix so the frame can be rendered with source mapping
func messageOf(ex *goja.Exception) string {
	full := ex.Error()
	if loc := shortStackRe.FindStringIndex(full); loc != nil {
		return strings.TrimSpace(full[:loc[0]])
	}
	return full
}

// jsFrameOf returns the innermost frame that maps to javascript source,
// skipping the native frames of the go functions a panic passed through
func jsFrameOf(ex *goja.Exception) (*goja.StackFrame, file.Position) {
	frames := ex.Stack()
	for i := range frames {
		f := &frames[i]
		if p := f.Position(); p.Line > 0 {
			return f, p
		}
	}
	return nil, file.Position{}
}

// excerptContext is the number of source lines shown around the failing one
const excerptContext = 1

// renderExcerpt prints the failing line of source with a gutter and carets
// under the reported column; the caret spans the identifier token at the
// position when there is one
func renderExcerpt(lines []string, line, column int) string {
	idx := line - 1
	if idx < 0 || idx >= len(lines) {
		return ""
	}

	first := idx - excerptContext
	if first < 0 {
		first = 0
	}
	last := idx + excerptContext
	if last > len(lines)-1 {
		last = len(lines) - 1
	}

	gutter := fmt.Sprintf("%d", last+1)
	var b strings.Builder
	for i := first; i <= last; i++ {
		marker := " "
		if i == idx {
			marker = ">"
		}
		fmt.Fprintf(&b, "%s%*d | %s\n", marker, len(gutter), i+1, lines[i])
		if i == idx {
			indent, width := caretAt(lines[i], column)
			fmt.Fprintf(&b, "%s%s| %s%s\n", marker, strings.Repeat(" ", len(gutter)),
				strings.Repeat(" ", indent), strings.Repeat("~", width))
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// caretAt maps a goja column (1-based character count) onto a source line and
// returns the caret indent in runes and the caret width: the length of the
// identifier token at the position, or one character when the position sits
// on punctuation or the end of the line
func caretAt(line string, column int) (indent int, width int) {
	start := column - 1
	if start < 0 {
		start = 0
	}
	if start > len(line) {
		start = len(line)
	}
	indent = utf8.RuneCountInString(line[:start])

	for _, r := range line[start:] {
		if !isIdentRune(r) {
			break
		}
		width++
	}
	if width == 0 {
		width = 1
	}
	return indent, width
}

func isIdentRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '$'
}

// JoinSource concatenates the script library and an addon script into one
// program and reports how many lines the script library occupies, so error
// positions can be mapped back into the addon script. A missing trailing
// newline in the library is compensated with a separator, keeping the addon
// script's first line on its own line.
func JoinSource(includes, script string) (source string, offset int) {
	if includes == "" {
		return script, 0
	}

	offset = strings.Count(includes, "\n")
	sep := ""
	if !strings.HasSuffix(includes, "\n") {
		offset++
		sep = "\n"
	}
	return includes + sep + script, offset
}

// AsError converts a recovered panic value into an error. The native addon
// functions panic with plain errors, formatted strings and goja Values, so
// the concrete type is preserved for the renderer instead of being stringified
func AsError(r any) error {
	switch v := r.(type) {
	case error:
		return v
	case goja.Value:
		return errors.New(v.String())
	default:
		return fmt.Errorf("%v", v)
	}
}
