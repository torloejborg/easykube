package repl

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"

	"github.com/dop251/goja"
)

// formatValue renders the result of an evaluation the way a javascript console
// would: undefined prints nothing, primitives print as themselves (strings
// quoted), objects and arrays as indented json, functions as ƒ name()
func formatValue(v goja.Value) string {
	if v == nil || v == goja.Undefined() {
		return ""
	}
	if v == goja.Null() {
		return "null"
	}

	if _, ok := goja.AssertFunction(v); ok {
		name := "anonymous"
		if obj := v.ToObject(nil); obj != nil {
			if n := obj.Get("name"); n != nil && n.String() != "" {
				name = n.String()
			}
		}
		return "ƒ " + name + "()"
	}

	switch v.ExportType().Kind() {
	case reflect.String:
		return strconv.Quote(v.String())
	case reflect.Bool:
		return strconv.FormatBool(v.ToBoolean())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return v.String()
	}

	exported := v.Export()
	if exported == nil {
		return ""
	}
	if data, err := json.MarshalIndent(exported, "", "  "); err == nil {
		return string(data)
	}
	return fmt.Sprintf("%v", exported)
}