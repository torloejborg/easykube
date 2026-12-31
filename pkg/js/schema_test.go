package jsutils_test

import (
	"strings"
	"testing"

	jsutils "github.com/torloejborg/easykube/pkg/js"
)

func TestNormalizeType(t *testing.T) {
	// normalizeType is exercised through RenderTypeScript, so the assertions
	// below check the signatures that end up in the generated file
	fns := []jsutils.DocumentedFunction{
		{Name: "arrayArg", Returns: "this", Params: []jsutils.DocumentedParam{
			{Name: "items", Type: "Array<string>", Description: "items"},
		}},
		{Name: "mapArg", Returns: "this", Params: []jsutils.DocumentedParam{
			{Name: "m", Type: "Map<string,string>", Description: "a map"},
		}},
		{Name: "noType", Returns: "", Params: []jsutils.DocumentedParam{
			{Name: "anything", Description: "untyped"},
		}},
	}

	out, err := jsutils.RenderTypeScript(fns)
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		"arrayArg(items: string[]): this;",
		"mapArg(m: Record<string, string>): this;",
		"noType(anything: any): void;",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in output, got:\n%s", want, out)
		}
	}
}

func TestRenderTypeScript_Structure(t *testing.T) {
	fns := []jsutils.DocumentedFunction{
		{Name: "kustomize", Description: "builds", Returns: "this"},
		{Name: "uuid", Self: "utils", Description: "a uuid", Returns: "string"},
	}

	out, err := jsutils.RenderTypeScript(fns)
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		"interface Easykube {",
		"interface Utils {",
		"interface Result {",
		"declare const easykube: Easykube;",
		"declare const utils: Utils;",
		"kustomize(): this;",
		"uuid(): string;",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in output, got:\n%s", want, out)
		}
	}
}

func TestRenderTypeScript_Validation(t *testing.T) {
	tests := []struct {
		name    string
		fn      jsutils.DocumentedFunction
		wantErr string
	}{
		{
			name:    "unnamed function",
			fn:      jsutils.DocumentedFunction{},
			wantErr: "without a name",
		},
		{
			name:    "invalid identifier",
			fn:      jsutils.DocumentedFunction{Name: "not valid"},
			wantErr: "not a valid identifier",
		},
		{
			name: "unnamed parameter",
			fn: jsutils.DocumentedFunction{Name: "f", Params: []jsutils.DocumentedParam{
				{Type: "string"},
			}},
			wantErr: "parameter without a name",
		},
		{
			name: "duplicate parameter",
			fn: jsutils.DocumentedFunction{Name: "f", Params: []jsutils.DocumentedParam{
				{Name: "a", Type: "string"},
				{Name: "a", Type: "number"},
			}},
			wantErr: "duplicate parameter",
		},
		{
			name: "required after optional",
			fn: jsutils.DocumentedFunction{Name: "f", Params: []jsutils.DocumentedParam{
				{Name: "a", Type: "string", Optional: true},
				{Name: "b", Type: "string"},
			}},
			wantErr: "optional parameters last",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := jsutils.RenderTypeScript([]jsutils.DocumentedFunction{tt.fn})
			if err == nil {
				t.Fatalf("expected an error containing %q, got nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestRenderTypeScript_OptionalParameters(t *testing.T) {
	fns := []jsutils.DocumentedFunction{
		{Name: "f", Description: "d", Returns: "string", Params: []jsutils.DocumentedParam{
			{Name: "url", Type: "string", Description: "the url"},
			{Name: "method", Type: "string", Optional: true, Description: "the method"},
		}},
	}

	out, err := jsutils.RenderTypeScript(fns)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out, "f(url: string, method?: string): string;") {
		t.Errorf("expected optional parameter marker in output, got:\n%s", out)
	}

	if !strings.Contains(out, "@param {string} method the method") {
		t.Errorf("expected @param doc line in output, got:\n%s", out)
	}
}

func TestRenderMarkdown(t *testing.T) {
	fns := []jsutils.DocumentedFunction{
		{
			Name: "preload", Description: "preloads images", Returns: "this",
			ReturnsDoc: "this",
			Params: []jsutils.DocumentedParam{
				{Name: "map", Type: "Map<string,string>", Description: "key is source image"},
				{Name: "force", Type: "boolean", Optional: true, Description: "force reload"},
			},
		},
		{Name: "uuid", Self: "utils", Description: "a uuid", Returns: "string"},
	}

	out, err := jsutils.RenderMarkdown(fns, "Easykube API Reference", "the easykube addon API")
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		"---\ntitle: \"Easykube API Reference\"\ndescription: \"the easykube addon API\"\nweight: 51\n---",
		"## Easykube",
		"## Utils",
		"<a id=\"preload\"></a>",
		"<a id=\"uuid\"></a>",
		"### preload",
		"```typescript\npreload(map: Record<string, string>, force?: boolean): this\n```",
		"| `map` | `Record<string, string>` | key is source image |",
		"| `force` (optional) | `boolean` | force reload |",
		"**Returns** — this",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in output, got:\n%s", want, out)
		}
	}
}

func TestRenderTypeScript_AllDocumentedFunctions(t *testing.T) {
	// smoke test over the real doc variables, this is what 'easykube schema' renders
	fns := []jsutils.DocumentedFunction{}
	fns = append(fns,
		jsutils.AddonDirDoc...)
	fns = append(fns,
		jsutils.AndThenApplyDoc...)
	fns = append(fns,
		jsutils.ConfigDoc...)
	fns = append(fns,
		jsutils.CopyFileDoc...)
	fns = append(fns,
		jsutils.CreateSecretDoc...)
	fns = append(fns,
		jsutils.ExecDoc...)
	fns = append(fns,
		jsutils.EkDocEnv...)
	fns = append(fns,
		jsutils.EkDocKustomize...)
	fns = append(fns,
		jsutils.GetSecretDoc...)
	fns = append(fns,
		jsutils.GitCheckoutDoc...)
	fns = append(fns,
		jsutils.GitSparseCheckoutDoc...)
	fns = append(fns,
		jsutils.HelmTemplateDoc...)
	fns = append(fns,
		jsutils.HttpDoc...)
	fns = append(fns,
		jsutils.KeyValueDoc...)
	fns = append(fns,
		jsutils.NewUuidDoc...)
	fns = append(fns,
		jsutils.PreloadImagesDoc...)
	fns = append(fns,
		jsutils.ProcessExternalSecretsDoc...)
	fns = append(fns,
		jsutils.RestartDeploymentDoc...)
	fns = append(fns,
		jsutils.RunCommandDoc...)
	fns = append(fns,
		jsutils.SkopeoPreloadDoc...)
	fns = append(fns,
		jsutils.WaitForCRDDoc...)
	fns = append(fns,
		jsutils.WaitForDeploymentDoc...)

	out, err := jsutils.RenderTypeScript(fns)
	if err != nil {
		t.Fatalf("rendering the real doc variables failed: %v", err)
	}

	for _, want := range []string{
		"declare const easykube: Easykube;",
		"declare const utils: Utils;",
		"processExternalSecrets(source: Record<string, Record<string, string>>, namespace: string, manifest: string): this;",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in output", want)
		}
	}
}
