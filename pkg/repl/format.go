package repl

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/dop251/goja"
)

// maxRenderDepth bounds recursive object rendering so cyclic structures
// cannot loop forever
const maxRenderDepth = 6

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
		return "ƒ " + functionName(v) + "()"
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

	// objects and arrays: walk the enumerable properties into a json friendly
	// tree - v.Export alone would leak *goja.Object pointers for the functions
	// an object like _ek carries
	data, err := json.MarshalIndent(renderValue(v, 0), "", "  ")
	if err != nil {
		return fmt.Sprintf("%v", v.Export())
	}
	return string(data)
}

// renderValue converts a value into a json marshalable tree: functions collapse
// to ƒ name(), arrays to slices and plain objects to maps. Functions reached
// through a property are named by the property key, since goja native functions
// report their go reflection name otherwise.
func renderValue(v goja.Value, depth int) any {
	if depth > maxRenderDepth {
		return "..."
	}

	if _, ok := goja.AssertFunction(v); ok {
		return "ƒ " + functionName(v) + "()"
	}

	// a type assertion, not ToObject: boxing a primitive through a nil runtime
	// panics, and primitives only reach here via exotic kinds
	obj, isObject := v.(*goja.Object)
	if !isObject {
		return renderPrimitive(v)
	}

	if v.ExportType() != nil && v.ExportType().Kind() == reflect.Slice {
		length := int(obj.Get("length").ToInteger())
		items := make([]any, 0, length)
		for i := 0; i < length; i++ {
			items = append(items, renderValue(obj.Get(strconv.Itoa(i)), depth+1))
		}
		return items
	}

	keys := obj.Keys()
	if len(keys) == 0 {
		// exotic objects such as Date carry their rendering in the primitive
		// value; a plain empty object renders as {}
		if s := v.ToString().String(); s != "[object Object]" {
			return s
		}
		return map[string]any{}
	}

	out := make(map[string]any, len(keys))
	for _, key := range keys {
		val := obj.Get(key)
		if _, ok := goja.AssertFunction(val); ok {
			out[key] = "ƒ " + key + "()"
			continue
		}
		out[key] = renderValue(val, depth+1)
	}
	return out
}

// renderPrimitive converts a primitive value into its json friendly counterpart
func renderPrimitive(v goja.Value) any {
	if v == nil || v == goja.Undefined() || v == goja.Null() {
		return nil
	}

	switch v.ExportType().Kind() {
	case reflect.Bool:
		return v.ToBoolean()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return v.Export()
	}

	return v.String()
}

func functionName(v goja.Value) string {
	if obj, ok := v.(*goja.Object); ok {
		if n := obj.Get("name"); n != nil {
			if s := n.String(); s != "" {
				return cleanFunctionName(s)
			}
		}
	}
	return "anonymous"
}

// cleanFunctionName shortens the go reflection name goja reports for native
// functions, e.g.
//
//	github.com/torloejborg/easykube/pkg/js.(*Easykube).keyValue.func1 -> keyValue
func cleanFunctionName(name string) string {
	if !strings.Contains(name, "/") {
		return name // already a plain javascript name
	}

	parts := strings.Split(name, ".")
	for i := len(parts) - 1; i > 0; i-- {
		if strings.HasPrefix(parts[i], "func") {
			return parts[i-1]
		}
	}
	return name
}
