package repl

import (
	"sort"
	"strings"

	"github.com/torloejborg/easykube/pkg/constants"
	jsutils "github.com/torloejborg/easykube/pkg/js"
)

// completer implements readline.AutoCompleter. Candidates are returned as the
// suffix to append after the shared prefix of the typed word, per the readline
// contract:
//
//	Do("g", 1) => ["o", "it", "it-shell", "rep"], 1
type completer struct {
	session *Session
}

func (c *completer) Do(line []rune, pos int) ([][]rune, int) {
	if pos > len(line) {
		pos = len(line)
	}

	head, word := splitToken(string(line[:pos]))

	pool := c.pool(head, word)

	folded := strings.ToLower(word)
	cands := make([]string, 0, len(pool))
	for _, candidate := range pool {
		if strings.HasPrefix(strings.ToLower(candidate), folded) {
			cands = append(cands, candidate)
		}
	}
	if len(cands) == 0 {
		return nil, 0
	}

	prefix := word
	for _, candidate := range cands {
		prefix = commonPrefix(prefix, candidate)
	}

	shared := len([]rune(head)) + len([]rune(prefix))
	suffixes := make([][]rune, 0, len(cands))
	for _, candidate := range cands {
		suffixes = append(suffixes, []rune(candidate[len(prefix):]))
	}
	return suffixes, shared
}

// pool returns the completion candidates for the context around the token.
// head is everything before the token including its delimiter, e.g. "easykube."
func (c *completer) pool(head, word string) []string {
	switch {
	case strings.HasSuffix(head, constants.EasykubeReplName+"."):
		names := make([]string, 0)
		for _, fn := range jsutils.AllDocumentedFunctions() {
			if namespaceOf(fn) == constants.EasykubeReplName {
				names = append(names, fn.Name)
			}
		}
		return names

	case strings.HasSuffix(head, constants.UtilsReplName+"."):
		names := make([]string, 0)
		for _, fn := range jsutils.AllDocumentedFunctions() {
			if namespaceOf(fn) == constants.UtilsReplName {
				names = append(names, fn.Name)
			}
		}
		return names

	case head == "" && strings.HasPrefix(word, ":"):
		names := make([]string, 0, len(c.session.commands))
		for _, cmd := range c.session.commands {
			names = append(names, ":"+cmd.Name)
		}
		return names

	case head == "":
		names := []string{constants.EasykubeReplName, constants.UtilsReplName}
		if addons, err := c.session.ek.AddonReader.GetAddons(); err == nil {
			for name := range addons {
				names = append(names, name)
			}
		}
		sort.Strings(names)
		return names
	}

	return nil
}

// splitToken splits the buffer into the part before the token (including the
// delimiter, e.g. "easykube.") and the token itself
func splitToken(buf string) (string, string) {
	rs := []rune(buf)
	cut := 0
	for i, r := range rs {
		switch r {
		case ' ', '\t', '(', ',', ';', '[', '.':
			cut = i + 1
		}
	}
	if cut >= len(rs) {
		return string(rs), ""
	}
	return string(rs[:cut]), string(rs[cut:])
}

func commonPrefix(a, b string) string {
	ra, rb := []rune(a), []rune(b)
	n := min(len(ra), len(rb))
	i := 0
	for i < n && ra[i] == rb[i] {
		i++
	}
	return string(ra[:i])
}
