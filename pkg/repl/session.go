package repl

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/dop251/goja"
	"github.com/ergochat/readline"
	"github.com/gookit/color"
	"github.com/torloejborg/easykube/pkg/constants"
	"github.com/torloejborg/easykube/pkg/core"
	jsutils "github.com/torloejborg/easykube/pkg/js"
	"github.com/torloejborg/easykube/pkg/textutils"
	"github.com/torloejborg/easykube/pkg/vars"
	"golang.org/x/term"
)

const (
	// DefaultPrompt is the primary prompt of the session
	DefaultPrompt = "ek> "
	// continuationPrompt is shown while a multi-line buffer accumulates
	continuationPrompt = "... "
	// historyFileName is the persistent history file inside the easykube config dir
	historyFileName = "repl_history"
)

// Options tunes a Session; zero values fall back to sensible defaults
type Options struct {
	In  io.Reader
	Out io.Writer
	// Printer routes the session console; by default the session builds one
	// over Out, so addon output, console.log and spinner sections from :load
	// land in the session instead of raw stdout
	Printer     core.IPrinter
	HistoryFile string
	Prompt      string
}

// Session is an interactive goja session preloaded with the easykube addon api.
// It owns a long-lived runtime for exploring and invoking the api; :load runs
// whole addons through their own fresh contexts, exactly like the add command.
type Session struct {
	ek          *core.Ek
	jsu         *jsutils.JsUtils
	vm          *goja.Runtime
	in          io.Reader
	out         io.Writer
	printer     core.IPrinter
	historyFile string
	prompt      string
	commands    []*Command
	quitting    bool
	buffer      []string
}

func New(ek *core.Ek, opts Options) (*Session, error) {
	s := &Session{
		ek:       ek,
		in:       opts.In,
		out:      opts.Out,
		commands: buildCommands(),
	}

	if s.in == nil {
		s.in = os.Stdin
	}
	if s.out == nil {
		s.out = os.Stdout
	}

	// the session owns the console from here on: swapping the ek printer
	// routes everything addon code emits - the processing line, console.log,
	// verbose output and spinner sections - into the session output
	if opts.Printer != nil {
		s.printer = opts.Printer
	} else {
		s.printer = textutils.NewPrinter(s.out)
	}
	ek.Printer = s.printer

	if opts.Prompt != "" {
		s.prompt = opts.Prompt
	} else {
		s.prompt = DefaultPrompt
	}

	s.historyFile = opts.HistoryFile
	if s.historyFile == "" {
		if dir, err := ek.OsDetails.GetEasykubeConfigDir(); err == nil {
			s.historyFile = filepath.Join(dir, historyFileName)
		}
	}

	if err := s.setup(); err != nil {
		return nil, err
	}
	return s, nil
}

// setup (re)builds the javascript context: a fresh runtime configured with the
// easykube addon api, the addon repository's script library and the _repl bridge
func (s *Session) setup() error {
	cfg, err := s.ek.Config.LoadConfig()
	if err != nil {
		return err
	}

	// the session context borrows the addon repository as its root so the
	// __jslib script library loads, giving scripts the easykube wrapper
	synthetic := &core.Addon{
		Name:      "repl.ek.js",
		ShortName: "repl",
		File:      filepath.Join(cfg.AddonDir, "repl.ek.js"),
		RootDir:   cfg.AddonDir,
	}

	s.jsu = jsutils.NewJsUtils(s.ek, synthetic, false)
	s.vm = s.jsu.Runtime()

	includes, err := s.jsu.GetPseudoJsIncludes()
	if err != nil {
		return err
	}
	if includes != "" {
		if _, err := s.vm.RunString(includes); err != nil {
			return fmt.Errorf("failed to load the addon script library: %w", err)
		}
	}

	_ = s.vm.Set("_repl", s.bridge())
	return nil
}

// bridge exposes the meta command dispatcher to javascript as the _repl global
func (s *Session) bridge() *goja.Object {
	obj := s.vm.NewObject()

	bridgeArgs := func(call goja.FunctionCall) []string {
		args := make([]string, 0, len(call.Arguments))
		for _, a := range call.Arguments {
			if a == goja.Undefined() {
				continue
			}
			args = append(args, a.String())
		}
		return args
	}

	invoke := func(name string) func(goja.FunctionCall) goja.Value {
		return func(call goja.FunctionCall) goja.Value {
			s.invoke(name, bridgeArgs(call))
			return goja.Undefined()
		}
	}

	for _, name := range []string{"help", "load", "addons", "config", "clear", "run", "quit"} {
		if err := obj.Set(name, invoke(name)); err != nil {
			return obj
		}
	}
	return obj
}

// invoke runs a meta command and reports its error to the session output
func (s *Session) invoke(name string, args []string) {
	if err := s.dispatch(name, args); err != nil {
		s.printError(err.Error())
	}
}

// Eval evaluates a javascript program in the session context, recovering panics
// raised by the native addon functions so the session survives a bad call
func (s *Session) Eval(src string) (string, error) {
	out := ""
	err := func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = jsutils.AsError(r)
			}
		}()

		v, runErr := s.vm.RunString(src)
		if runErr != nil {
			return runErr
		}
		out = formatValue(v)
		return nil
	}()
	return out, err
}

func (s *Session) printEval(src string) {
	out, err := s.Eval(src)
	if out != "" {
		fmt.Fprintln(s.out, out)
	}
	if err != nil {
		// render the failure with an excerpt of the evaluated source and
		// carets under the offending position when goja reported one
		s.printError(jsutils.RenderJsError(err, src, 0, ""))
	}
}

// tint applies a gookit color only when the session output can be trusted to
// render ansi escapes. gookit's own detection is process-global (it inspects
// the environment and os.Stdout), which leaks escapes into buffers and pipes -
// the session decides per writer instead: an *os.File is colorized when it is
// a terminal, anything else (test buffers, redirected output) is not.
func (s *Session) tint(styles color.Style, txt string) string {
	if f, ok := s.out.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		return styles.Sprint(txt)
	}
	return txt
}

// printError marks a session failure with a red ✗ glyph: the header - the
// message and the frame line, everything before the first blank line - is
// tinted red while a source excerpt below stays plain
func (s *Session) printError(rendered string) {
	glyph := s.tint(color.Style{color.FgRed}, textutils.GlyphFailed)

	header, excerpt, hasExcerpt := strings.Cut(rendered, "\n\n")
	if hasExcerpt {
		fmt.Fprintf(s.out, "%s %s\n\n%s\n", glyph, s.tint(color.Style{color.FgRed}, header), excerpt)
	} else {
		fmt.Fprintf(s.out, "%s %s\n", glyph, rendered)
	}
}

// Run shows the banner and reads eval prints until eof or :quit
func (s *Session) Run() error {
	s.banner()

	rl, err := readline.NewFromConfig(&readline.Config{
		Prompt:       s.prompt,
		HistoryFile:  s.historyFile,
		AutoComplete: &completer{session: s},
		Stdin:        s.in,
		Stdout:       s.out,
		Stderr:       s.out,
	})
	if err != nil {
		return err
	}
	defer rl.Close()

	for {
		prompt := s.prompt
		if len(s.buffer) > 0 {
			prompt = continuationPrompt
		}
		rl.SetPrompt(s.stylePrompt(prompt))

		line, err := rl.ReadLine()
		switch {
		case errors.Is(err, io.EOF):
			return nil
		//nolint:errorlint // older readline releases report a bare "Interrupt" error
		case errors.Is(err, readline.ErrInterrupt), err != nil && err.Error() == "Interrupt":
			// ctrl-c at the prompt drops the pending buffer
			s.buffer = nil
			continue
		case err != nil:
			return err
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		if strings.HasPrefix(trimmed, ":") {
			name, args := parseCommand(trimmed)
			s.buffer = nil
			s.invoke(name, args)
			if s.quitting {
				return nil
			}
			continue
		}

		s.buffer = append(s.buffer, line)
		src := strings.Join(s.buffer, "\n")
		if !complete(src) {
			continue
		}
		s.buffer = nil

		s.printEval(src)
	}
}

func (s *Session) banner() {
	addonRoot := "?"
	if cfg, err := s.ek.Config.LoadConfig(); err == nil && cfg != nil {
		addonRoot = cfg.AddonDir
	}

	// labels are padded before coloring so the escape sequences never count
	// toward the alignment
	dimLabel := func(label string) string {
		return s.tint(color.Style{color.FgDarkGray}, fmt.Sprintf("%-12s", label))
	}

	fmt.Fprintf(s.out, "%s\n", s.tint(color.Style{color.Bold}, "easykube repl v"+vars.Version))
	fmt.Fprintf(s.out, "%s %s\n", dimLabel("addon root"), addonRoot)
	fmt.Fprintf(s.out, "%s %s\n", dimLabel("cluster"),
		fmt.Sprintf("%s (context %s)", constants.ClusterName, constants.ClusterContext))
	fmt.Fprintf(s.out, "\n%s\n\n", s.tint(color.Style{color.FgDarkGray},
		":help commands · _repl.help() in js · tab completes · ctrl-r history · ctrl-d exits"))
}

// stylePrompt colors the primary prompt and dims the continuation prompt;
// tint is a no-op for non-terminal output, and readline measures the prompt
// by display width, so the styling is cursor-safe
func (s *Session) stylePrompt(prompt string) string {
	if prompt == continuationPrompt {
		return s.tint(color.Style{color.FgDarkGray}, prompt)
	}
	return s.tint(color.Style{color.Bold, color.FgBlue}, prompt)
}

// parseCommand splits ":load greet" into ("load", ["greet"])
func parseCommand(line string) (string, []string) {
	fields := strings.Fields(line)
	name := strings.TrimPrefix(fields[0], ":")
	return name, fields[1:]
}
