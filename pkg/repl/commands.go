package repl

import (
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/spf13/afero"
	"github.com/torloejborg/easykube/pkg/constants"
	"github.com/torloejborg/easykube/pkg/core"
	jsutils "github.com/torloejborg/easykube/pkg/js"
	"gopkg.in/yaml.v3"
)

// Command is a meta command of the REPL, intercepted before the javascript
// runtime sees the line. The _repl global exposes the same dispatcher to js.
type Command struct {
	Name   string
	Syntax string
	Help   string
	Run    func(s *Session, args []string) error
}

func buildCommands() []*Command {
	quit := func(s *Session, args []string) error {
		s.quitting = true
		return nil
	}

	return []*Command{
		{
			Name:   "help",
			Syntax: "help [name]",
			Help:   "list commands and api functions, or document one function",
			Run: func(s *Session, args []string) error {
				if len(args) == 1 {
					return documentFunction(s.out, args[0])
				}
				fmt.Fprintln(s.out, "meta commands")
				for _, c := range s.commands {
					fmt.Fprintf(s.out, "  :%-24s %s\n", c.Syntax, c.Help)
				}
				fmt.Fprintf(s.out, "\nthe %s api, help <name> for details\n", constants.EasykubeReplName)
				for _, fn := range jsutils.AllDocumentedFunctions() {
					fmt.Fprintf(s.out, "  %s.%-22s %s\n", namespaceOf(fn), fn.Name, firstLine(fn.Description))
				}
				fmt.Fprintln(s.out, "\nthe _repl global mirrors the meta commands, e.g. _repl.load(\"addon\")")
				return nil
			},
		},
		{
			Name:   "load",
			Syntax: "load <addon>",
			Help:   "run an addon script against the live cluster (dependencies are not applied)",
			Run: func(s *Session, args []string) error {
				if len(args) != 1 {
					return errors.New("usage: :load <addon>")
				}
				addons, err := s.ek.AddonReader.GetAddons()
				if err != nil {
					return err
				}
				addon, ok := pickAddon(addons, args[0])
				if !ok {
					return fmt.Errorf("unknown addon %q, try :addons", args[0])
				}

				// same path as `easykube add` - a fresh js context per addon
				if err := jsutils.NewJsUtils(s.ek, addon, false).ExecAddonScript(addon); err != nil {
					return err
				}

				cfg := addon.GetConfig()
				if cfg.Description != "" {
					fmt.Fprintf(s.out, "  %s\n", firstLine(cfg.Description))
				}
				if len(cfg.DependsOn) > 0 {
					fmt.Fprintf(s.out, "  depends on: %s\n", strings.Join(cfg.DependsOn, ", "))
				}
				return nil
			},
		},
		{
			Name:   "addons",
			Syntax: "addons",
			Help:   "list addons discovered in the addon root",
			Run: func(s *Session, args []string) error {
				addons, err := s.ek.AddonReader.GetAddons()
				if err != nil {
					return err
				}

				names := make([]string, 0, len(addons))
				for name := range addons {
					names = append(names, name)
				}
				sort.Strings(names)

				for _, name := range names {
					cfg := addons[name].GetConfig()
					line := fmt.Sprintf("  %-20s %s", name, firstLine(cfg.Description))
					if len(cfg.DependsOn) > 0 {
						line += fmt.Sprintf(" (depends on: %s)", strings.Join(cfg.DependsOn, ", "))
					}
					fmt.Fprintln(s.out, line)
				}
				return nil
			},
		},
		{
			Name:   "config",
			Syntax: "config",
			Help:   "print the loaded easykube configuration",
			Run: func(s *Session, args []string) error {
				cfg, err := s.ek.Config.LoadConfig()
				if err != nil {
					return err
				}
				out, err := yaml.Marshal(cfg)
				if err != nil {
					return err
				}
				fmt.Fprint(s.out, string(out))
				return nil
			},
		},
		{
			Name:   "clear",
			Syntax: "clear",
			Help:   "reset the session to a fresh javascript context",
			Run: func(s *Session, args []string) error {
				if err := s.setup(); err != nil {
					return err
				}
				fmt.Fprintln(s.out, "session reset")
				return nil
			},
		},
		{
			Name:   "run",
			Syntax: "run <file>",
			Help:   "evaluate a javascript file in the session",
			Run: func(s *Session, args []string) error {
				if len(args) != 1 {
					return errors.New("usage: :run <file>")
				}
				data, err := afero.ReadFile(s.ek.Fs, args[0])
				if err != nil {
					return err
				}
				s.printEval(string(data))
				return nil
			},
		},
		{Name: "quit", Syntax: "quit", Help: "leave the session", Run: quit},
		{Name: "exit", Syntax: "exit", Help: "alias for quit", Run: quit},
	}
}

// dispatch runs a meta command by name
func (s *Session) dispatch(name string, args []string) error {
	for _, c := range s.commands {
		if c.Name == name {
			return c.Run(s, args)
		}
	}
	return fmt.Errorf("unknown command :%s, try :help", name)
}

// documentFunction renders the full doc entry of one api function
func documentFunction(out io.Writer, name string) error {
	for _, fn := range jsutils.AllDocumentedFunctions() {
		if fn.Name != name {
			continue
		}

		ns := namespaceOf(fn)
		fmt.Fprintf(out, "%s\n\n", signatureOf(fn))
		for _, l := range strings.Split(fn.Description, "\n") {
			if l = strings.TrimSpace(l); l != "" {
				fmt.Fprintf(out, "  %s\n", l)
			}
		}
		fmt.Fprintf(out, "\n  namespace: %s\n", ns)
		if len(fn.Params) > 0 {
			fmt.Fprintf(out, "  parameters:\n")
			for _, p := range fn.Params {
				optional := ""
				if p.Optional {
					optional = " (optional)"
				}
				fmt.Fprintf(out, "    %-12s %s%s %s\n", p.Name, p.Type, optional, p.Description)
			}
		}
		if fn.Returns != "" {
			returns := fn.Returns
			if fn.ReturnsDoc != "" {
				returns += " — " + fn.ReturnsDoc
			}
			fmt.Fprintf(out, "  returns: %s\n", returns)
		}
		return nil
	}
	return fmt.Errorf("no documented function %q, try :help", name)
}

// signatureOf renders "namespace.name(param: type, other?: type)"
func signatureOf(fn jsutils.DocumentedFunction) string {
	params := make([]string, 0, len(fn.Params))
	for _, p := range fn.Params {
		suffix := ""
		if p.Optional {
			suffix = "?"
		}
		params = append(params, fmt.Sprintf("%s%s: %s", p.Name, suffix, p.Type))
	}
	return fmt.Sprintf("%s.%s(%s)", namespaceOf(fn), fn.Name, strings.Join(params, ", "))
}

func namespaceOf(fn jsutils.DocumentedFunction) string {
	if strings.EqualFold(fn.Self, "utils") {
		return constants.UtilsReplName
	}
	return constants.EasykubeReplName
}

func firstLine(s string) string {
	if i := strings.IndexAny(s, "\n."); i > 0 {
		return strings.TrimSpace(s[:i])
	}
	return strings.TrimSpace(s)
}

// pickAddon resolves an addon by short or full name, mirroring the resolution
// of the add command
func pickAddon(addons map[string]core.IAddon, name string) (core.IAddon, bool) {
	for _, a := range addons {
		if a.GetShortName() == name || a.GetName() == name {
			return a, true
		}
	}
	return nil, false
}
