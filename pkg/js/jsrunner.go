package jsutils

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/dop251/goja"
	"github.com/spf13/afero"
	"github.com/torloejborg/easykube/pkg/constants"
	"github.com/torloejborg/easykube/pkg/core"
)

type JsUtils struct {
	ek        *core.Ek
	vm        *goja.Runtime
	AddonRoot string
}

type AddonContext struct {
	addon  core.IAddon
	vm     *goja.Runtime
	IsNoop bool
	ek     *core.Ek
}

func (ac *AddonContext) ExportFunction(name string, action any) {
	err := ac.vm.Set(name, action)
	if err != nil {
		panic(err)
	}
}

func (ac *AddonContext) NewObject() *goja.Object {
	return ac.vm.NewObject()
}

func NewJsUtils(ek *core.Ek, source core.IAddon, isNoop bool) *JsUtils {
	vm := goja.New()

	ac := &AddonContext{
		addon:  source,
		vm:     vm,
		IsNoop: isNoop,
		ek:     ek,
	}

	export := func(name string, action any) {
		err := vm.Set(name, action)
		if err != nil {
			panic(err)
		}
	}

	ConfigureEasykubeScript(ek, ac)

	export("console", NewCons(ek).Console(isNoop))

	return &JsUtils{
		vm:        vm,
		AddonRoot: source.GetRootDir(),
		ek:        ek,
	}
}

// Runtime exposes the underlying goja runtime so long-lived consumers, such as
// the interactive REPL, can evaluate statements against a configured addon context
func (jsu *JsUtils) Runtime() *goja.Runtime {
	return jsu.vm
}

func (jsu *JsUtils) ExecAddonScript(a core.IAddon) error {
	script, err := a.ReadScriptFile(jsu.ek.Fs)
	if err != nil {
		return err
	}

	includes, err := jsu.GetPseudoJsIncludes()
	if err != nil {
		return err
	}

	jsu.ek.Printer.FmtGreen("🔧 Processing %s", a.GetName())

	// the script library is prepended so addon scripts see its helpers; the
	// line offset lets error rendering map positions back into the addon script
	source, offset := JoinSource(includes, script)

	// Wrap the JavaScript execution in a deferred function
	err = func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				// the native addon functions panic rather than throw, so the
				// concrete panic type is preserved for the renderer
				err = AsError(r)
			}
		}()

		_, err = jsu.vm.RunString(source)

		return
	}()

	if err != nil {
		return &SourceError{Err: err, Source: source, Offset: offset, Origin: a.GetName()}
	}

	return nil
}

// GetPseudoJsIncludes Concatenates all the library javascript functions found in the _jslib directory into
// one string and returns it for loading in the JS vm. Files are joined with a newline so a missing
// trailing newline in one file cannot swallow the first line of the next.
func (jsu *JsUtils) GetPseudoJsIncludes() (string, error) {
	jsScriptDir := filepath.Join(jsu.AddonRoot, constants.JsLib)
	data := make([]string, 0)
	exists, _ := afero.DirExists(jsu.ek.Fs, jsScriptDir)

	if !exists {
		return "", nil
	}

	walkFunc := func(path string, info fs.FileInfo, err error) error {
		if !info.IsDir() && strings.HasSuffix(info.Name(), ".js") {
			dat, err := afero.ReadFile(jsu.ek.Fs, filepath.Join(jsScriptDir, info.Name()))
			if err != nil {
				return fmt.Errorf("failed to read jslib file %s: %w", info.Name(), err)
			}
			data = append(data, string(dat))
			clear(dat)
		}
		return nil
	}

	if err := afero.Walk(jsu.ek.Fs, jsScriptDir, walkFunc); err != nil {
		return "", fmt.Errorf("failed to walk the jslib directory %s: %w", jsScriptDir, err)
	}

	return strings.Join(data, "\n"), nil
}

func (jsu *JsUtils) ExtractConfigurationObject(a core.IAddon) (*core.AddonConfig, error) {

	script, err := a.ReadScriptFile(jsu.ek.Fs)
	if err != nil {
		return nil, err
	}
	var cfg = &core.AddonConfig{}

	// for safety, the exposed go functions are swapped out with nop versions. Running the
	// script will cause errors, but the configuration object should be defined in the vm,
	// and we can extract it
	_, _ = jsu.vm.RunString(script)

	config := jsu.vm.Get("configuration")

	if config != nil {
		exported := config.Export()
		jsonData, err := json.Marshal(exported)
		if err != nil {
			return nil, err
		}

		err = json.Unmarshal(jsonData, &cfg)
		if err != nil {
			return nil, err
		}

		return cfg, nil
	}

	return nil, errors.New("failed to extract configuration object")

}
