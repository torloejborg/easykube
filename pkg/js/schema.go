package jsutils

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"text/template"

	"github.com/torloejborg/easykube/pkg/resources"
)

// namespaceMeta maps a DocumentedFunction.Self prefix onto a generated typescript
// interface and the global variable addon scripts use to reach it
type namespaceMeta struct {
	Name        string
	Description string
	Global      string
}

var namespaces = []namespaceMeta{
	{Name: "Ek", Description: "the easykube addon API, available to addon scripts as the global _ek", Global: "_ek"},
	{Name: "Utils", Description: "the easykube utility API, available to addon scripts as the global _utils", Global: "_utils"},
}

func metaFor(self string) namespaceMeta {
	if self == "" {
		return namespaces[0]
	}
	for _, m := range namespaces {
		if strings.EqualFold(m.Global, self) || strings.EqualFold(m.Name, self) {
			return m
		}
	}
	return namespaceMeta{Name: self}
}

// tsParam is a normalized parameter of a documented function
type tsParam struct {
	Name     string
	Type     string
	Optional bool
	Doc      string
}

func (p tsParam) signature() string {
	if p.Optional {
		return fmt.Sprintf("%s?: %s", p.Name, p.Type)
	}
	return fmt.Sprintf("%s: %s", p.Name, p.Type)
}

func (p tsParam) docLine() string {
	line := fmt.Sprintf("@param {%s} %s", p.Type, p.Name)
	if p.Doc != "" {
		line += " " + p.Doc
	}
	return line
}

// tsFunction is a normalized, validated documented function ready to render
type tsFunction struct {
	Name       string
	Params     []tsParam
	Returns    string
	ReturnsDoc string
	DocLines   []string
}

// ParamSig renders the parameter list of the typescript signature
func (f tsFunction) ParamSig() string {
	sigs := make([]string, 0, len(f.Params))
	for _, p := range f.Params {
		sigs = append(sigs, p.signature())
	}
	return strings.Join(sigs, ", ")
}

// FullDoc assembles the JSDoc body; description, params and returns
func (f tsFunction) FullDoc() []string {
	lines := make([]string, 0, len(f.DocLines)+len(f.Params)+2)
	lines = append(lines, f.DocLines...)

	if len(f.Params) > 0 {
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		for _, p := range f.Params {
			lines = append(lines, p.docLine())
		}
	}

	if f.ReturnsDoc != "" {
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, "@returns "+f.ReturnsDoc)
	}

	return lines
}

type tsNamespace struct {
	Name        string
	Description string
	Global      string
	Functions   []tsFunction
}

type tsGlobal struct {
	Var  string
	Type string
}

type tsSchema struct {
	Namespaces []tsNamespace
	Globals    []tsGlobal
}

var (
	identifierRe = regexp.MustCompile(`^[a-zA-Z_$][a-zA-Z0-9_$]*$`)
	arrayTypeRe  = regexp.MustCompile(`^Array<(.+)>$`)
	spaceRe      = regexp.MustCompile(`[ \t]+`)
)

// normalizeType tidies a typescript type annotation; Array<string> becomes string[],
// Map<string,string> gets its comma spaced and stray whitespace is collapsed
func normalizeType(t string) string {
	t = spaceRe.ReplaceAllString(strings.TrimSpace(t), " ")
	t = strings.ReplaceAll(t, ",", ", ")
	t = spaceRe.ReplaceAllString(t, " ")
	if m := arrayTypeRe.FindStringSubmatch(t); m != nil {
		return normalizeType(m[1]) + "[]"
	}
	return t
}

func descriptionLines(description string) []string {
	lines := make([]string, 0)
	for _, l := range strings.Split(description, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	return lines
}

func validateParams(fn DocumentedFunction) error {
	seen := make(map[string]bool)
	optionalSeen := false

	for _, p := range fn.Params {
		if p.Name == "" {
			return fmt.Errorf("function %s has a parameter without a name", fn.Name)
		}
		if !identifierRe.MatchString(p.Name) {
			return fmt.Errorf("parameter %q of function %s is not a valid identifier", p.Name, fn.Name)
		}
		if seen[p.Name] {
			return fmt.Errorf("duplicate parameter %q in function %s", p.Name, fn.Name)
		}
		seen[p.Name] = true

		if p.Optional {
			optionalSeen = true
		} else if optionalSeen {
			return fmt.Errorf("required parameter %q of function %s follows an optional parameter, "+
				"typescript requires optional parameters last", p.Name, fn.Name)
		}
	}
	return nil
}

// RenderTypeScript turns the documented functions into a typescript definition file
func RenderTypeScript(functions []DocumentedFunction) (string, error) {

	bySelf := make(map[string][]tsFunction)
	order := make([]string, 0)

	for _, fn := range functions {

		if fn.Name == "" {
			return "", fmt.Errorf("documented function without a name")
		}
		if !identifierRe.MatchString(fn.Name) {
			return "", fmt.Errorf("documented function %q is not a valid identifier", fn.Name)
		}
		if err := validateParams(fn); err != nil {
			return "", err
		}

		params := make([]tsParam, 0, len(fn.Params))
		for _, p := range fn.Params {
			t := normalizeType(p.Type)
			if t == "" {
				t = "any"
			}
			params = append(params, tsParam{
				Name:     p.Name,
				Type:     t,
				Optional: p.Optional,
				Doc:      strings.TrimSpace(p.Description),
			})
		}

		returns := normalizeType(fn.Returns)
		if returns == "" {
			returns = "void"
		}

		tsFn := tsFunction{
			Name:       fn.Name,
			Params:     params,
			Returns:    returns,
			ReturnsDoc: strings.TrimSpace(fn.ReturnsDoc),
			DocLines:   descriptionLines(fn.Description),
		}

		if _, exists := bySelf[fn.Self]; !exists {
			order = append(order, fn.Self)
		}
		bySelf[fn.Self] = append(bySelf[fn.Self], tsFn)
	}

	schema := tsSchema{}
	for _, self := range order {
		meta := metaFor(self)
		schema.Namespaces = append(schema.Namespaces, tsNamespace{
			Name:        meta.Name,
			Description: meta.Description,
			Global:      meta.Global,
			Functions:   bySelf[self],
		})
		if meta.Global != "" {
			schema.Globals = append(schema.Globals, tsGlobal{Var: meta.Global, Type: meta.Name})
		}
	}

	tmpl, err := template.New("schema").Parse(mustReadTemplate())
	if err != nil {
		return "", err
	}

	buf := &bytes.Buffer{}
	if err := tmpl.Execute(buf, schema); err != nil {
		return "", err
	}

	return buf.String(), nil
}

func mustReadTemplate() string {
	data, err := resources.AppResources.ReadFile("data/schema.template")
	if err != nil {
		panic(err)
	}
	return string(data)
}