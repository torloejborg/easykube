package jsutils

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/dop251/goja"
	"github.com/torloejborg/easykube/pkg/constants"
)

var KeyValueDoc = []DocumentedFunction{{
	Name: KeyValue, Description: "Use in conjunction with the commandline -kv argument(s)",
	Returns: "string", ReturnsDoc: "the value of the key, or undefined when the key is not present in the -kv input",
	Params: []DocumentedParam{{
		Name: "key", Description: "The key specified on the commandline", Type: "string",
	}},
}}

func (ctx *Easykube) KeyValue(noop bool) func(goja.FunctionCall) goja.Value {
	if noop {
		return NoopFunc()
	}
	return ctx.keyValue()
}

func (ctx *Easykube) keyValue() func(goja.FunctionCall) goja.Value {
	return func(call goja.FunctionCall) goja.Value {
		ctx.checkArgs(call, KeyValue)
		inputStr := ctx.ek.CommandContext.GetStringFlag(constants.FlagKeyValue)
		if inputStr == "" {
			return goja.Undefined()
		}

		key := call.Argument(0).String()
		kvmap, err := parseKVPairs(inputStr)

		if err != nil {
			ctx.ek.Printer.FmtYellow("Failed to parse key-value pairs: %s ,input was %s", err.Error(), inputStr)
			return goja.Undefined()
		}

		if kvmap[key] == "" {
			return goja.Undefined()
		} else {
			return ctx.AddonCtx.vm.ToValue(kvmap[key])
		}
	}
}

func parseKVPairs(input string) (map[string]string, error) {
	kvMap := make(map[string]string)

	// Remove extra spaces around commas
	input = strings.TrimSpace(input)
	input = regexp.MustCompile(`\s*,\s*`).ReplaceAllString(input, ",")

	// Split by comma to get individual key-value pairs
	pairs := strings.SplitSeq(input, ",")

	for pair := range pairs {
		// Split each pair by the first '=' found (ignoring spaces)
		keyValue := strings.FieldsFunc(pair, func(r rune) bool {
			return r == '=' && !strings.ContainsRune(strings.TrimSpace(string([]rune(pair)[0:strings.IndexRune(pair, r)])), ' ')
		})

		if len(keyValue) != 2 {
			return nil, fmt.Errorf("invalid key-value pair format: %s", pair)
		}

		key := strings.TrimSpace(keyValue[0])
		value := strings.TrimSpace(strings.Join(keyValue[1:], "="))

		kvMap[key] = value
	}

	return kvMap, nil
}
