package jsutils

// DocumentedParam Describes one callable exposed to addon JS.
type DocumentedParam struct {
	Name        string
	Type        string // "string", "number", "object", "any", "string[]", ...
	Optional    bool
	Description string
}

type DocumentedFunction struct {
	Name        string // qualified name, e.g. "ek.http.get"
	Self        string // "" for the _ek API, "utils" for the _utils API
	Description string // becomes the JSDoc header
	Params      []DocumentedParam
	Returns     string
	ReturnsDoc  string
}
