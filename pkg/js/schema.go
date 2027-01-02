package jsutils

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"text/template"

	"github.com/torloejborg/easykube/pkg/constants"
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
	{Name: "Easykube", Description: "the easykube addon API, available to addon scripts and the REPL as the global easykube", Global: constants.EasykubeReplName},
	{Name: "Utils", Description: "the easykube utility API, available to addon scripts and the REPL as the global utils", Global: constants.UtilsReplName},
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
// Map<string, string> becomes Record<string, string> and stray whitespace is collapsed
func normalizeType(t string) string {
	t = spaceRe.ReplaceAllString(strings.TrimSpace(t), " ")
	t = strings.ReplaceAll(t, ",", ", ")
	t = spaceRe.ReplaceAllString(t, " ")
	if m := arrayTypeRe.FindStringSubmatch(t); m != nil {
		return normalizeType(m[1]) + "[]"
	}
	if key, val, ok := splitMapType(t); ok {
		return "Record<" + normalizeType(key) + ", " + normalizeType(val) + ">"
	}
	return t
}

// splitMapType splits a Map<K, V> annotation into K and V, respecting nested generics
func splitMapType(t string) (string, string, bool) {
	const prefix = "Map<"
	if !strings.HasPrefix(t, prefix) || !strings.HasSuffix(t, ">") {
		return "", "", false
	}

	inner := t[len(prefix) : len(t)-1]
	depth := 0
	for i, r := range inner {
		switch r {
		case '<':
			depth++
		case '>':
			depth--
		case ',':
			if depth == 0 {
				return strings.TrimSpace(inner[:i]), strings.TrimSpace(inner[i+1:]), true
			}
		}
	}
	return "", "", false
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

// groupFunctions validates and normalizes the documented functions, grouping
// them into namespaces by their Self prefix. Shared by the typescript and
// markdown renderers.
func groupFunctions(functions []DocumentedFunction) ([]tsNamespace, error) {

	bySelf := make(map[string][]tsFunction)
	order := make([]string, 0)

	for _, fn := range functions {

		if fn.Name == "" {
			return nil, fmt.Errorf("documented function without a name")
		}
		if !identifierRe.MatchString(fn.Name) {
			return nil, fmt.Errorf("documented function %q is not a valid identifier", fn.Name)
		}
		if err := validateParams(fn); err != nil {
			return nil, err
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

	namespaces := make([]tsNamespace, 0, len(order))
	for _, self := range order {
		meta := metaFor(self)
		namespaces = append(namespaces, tsNamespace{
			Name:        meta.Name,
			Description: meta.Description,
			Global:      meta.Global,
			Functions:   bySelf[self],
		})
	}

	return namespaces, nil
}

// RenderTypeScript turns the documented functions into a typescript definition file
func RenderTypeScript(functions []DocumentedFunction) (string, error) {

	namespaces, err := groupFunctions(functions)
	if err != nil {
		return "", err
	}

	schema := tsSchema{Namespaces: namespaces}
	for _, ns := range namespaces {
		if ns.Global != "" {
			schema.Globals = append(schema.Globals, tsGlobal{Var: ns.Global, Type: ns.Name})
		}
	}

	templateSrc, err := mustReadTemplate()
	if err != nil {
		return "", err
	}

	tmpl, err := template.New("schema").Parse(templateSrc)
	if err != nil {
		return "", err
	}

	buf := &bytes.Buffer{}
	if err := tmpl.Execute(buf, schema); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// RenderMarkdown turns the documented functions into an asciidoc-free markdown
// API reference, one section per namespace. Method names double as anchors so
// that prose pages can link directly to a function, e.g. /js_reference/easykube/#preload.
// The output carries hugo frontmatter (title and description) since it is rendered
// directly into the documentation site.
func RenderMarkdown(functions []DocumentedFunction, title, description string) (string, error) {

	namespaces, err := groupFunctions(functions)
	if err != nil {
		return "", err
	}

	sb := &strings.Builder{}
	fmt.Fprintf(sb, "---\ntitle: %q\ndescription: %q\nweight: 51\n---\n", title, description)

	for _, ns := range namespaces {

		fmt.Fprintf(sb, "\n## %s\n", ns.Name)
		if ns.Description != "" {
			fmt.Fprintf(sb, "\n%s\n", ns.Description)
		}

		for _, fn := range ns.Functions {

			fmt.Fprintf(sb, "\n<a id=\"%s\"></a>\n\n### %s\n", fn.Name, fn.Name)

			for _, l := range fn.DocLines {
				fmt.Fprintf(sb, "\n%s\n", l)
			}

			fmt.Fprintf(sb, "\n```typescript\n%s(%s): %s\n```\n", fn.Name, fn.ParamSig(), fn.Returns)

			if len(fn.Params) > 0 {
				sb.WriteString("\n**Parameters**\n\n")
				sb.WriteString("| Name | Type | Description |\n")
				sb.WriteString("|---|---|---|\n")
				for _, p := range fn.Params {
					name := "`" + p.Name + "`"
					if p.Optional {
						name += " (optional)"
					}
					fmt.Fprintf(sb, "| %s | `%s` | %s |\n", name, p.Type, p.Doc)
				}
			}

			if fn.ReturnsDoc != "" {
				fmt.Fprintf(sb, "\n**Returns** — %s\n", fn.ReturnsDoc)
			}
		}
	}

	return sb.String(), nil
}

func mustReadTemplate() (string, error) {
	data, err := resources.AppResources.ReadFile("data/schema.template")
	if err != nil {
		return "", fmt.Errorf("failed to read the schema template: %w", err)
	}
	return string(data), nil
}
