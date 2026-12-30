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
	"github.com/torloejborg/easykube/pkg/constants"
	"github.com/torloejborg/easykube/pkg/core"
	jsutils "github.com/torloejborg/easykube/pkg/js"
	"github.com/torloejborg/easykube/pkg/vars"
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
	In          io.Reader
	Out         io.Writer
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

	if includes := s.jsu.GetPseudoJsIncludes(); includes != "" {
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
		fmt.Fprintf(s.out, "%v\n", err)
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
		fmt.Fprintln(s.out, jsutils.RenderJsError(err, src, 0, ""))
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
		rl.SetPrompt(prompt)

		line, err := rl.ReadLine()
		switch {
		case errors.Is(err, io.EOF):
			return nil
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

	fmt.Fprintf(s.out, "easykube repl v%s\n", vars.Version)
	fmt.Fprintf(s.out, "addon root %s, cluster %s (context %s)\n", addonRoot, constants.ClusterName, constants.ClusterContext)
	fmt.Fprintf(s.out, ":help for commands, _repl.help() in js, tab completes, ctrl-d exits\n\n")
}

// parseCommand splits ":load greet" into ("load", ["greet"])
func parseCommand(line string) (string, []string) {
	fields := strings.Fields(line)
	name := strings.TrimPrefix(fields[0], ":")
	return name, fields[1:]
}
