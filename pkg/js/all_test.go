package jsutils_test

import (
	"slices"
	"testing"

	jsutils "github.com/torloejborg/easykube/pkg/js"
)

// the javascript names addon scripts actually call, one per documented function.
// kept as literals on purpose: this is the contract between the go doc entries
// and the addon API surface, not a mirror of the implementation.
var expectedApiNames = []string{
	"addonDir",
	"addonDirForName",
	"thenApply",
	"config",
	"copyFile",
	"createSecret",
	"exec",
	"env",
	"kustomize",
	"getSecret",
	"checkout",
	"sparseCheckout",
	"helmTemplate",
	"http",
	"keyValue",
	"uuid",
	"preload",
	"processExternalSecrets",
	"restartDeployment",
	"runCommand",
	"skopeoPreload",
	"waitForCRD",
	"waitForDeployment",
}

func TestAllDocumentedFunctions(t *testing.T) {

	documented := jsutils.AllDocumentedFunctions()

	if len(documented) != len(expectedApiNames) {
		t.Fatalf("expected %d documented functions, got %d", len(expectedApiNames), len(documented))
	}

	names := make([]string, 0, len(documented))
	for _, fn := range documented {
		if fn.Name == "" {
			t.Errorf("documented function without a name: %+v", fn)
		}
		if fn.Description == "" {
			t.Errorf("documented function %s without a description", fn.Name)
		}
		names = append(names, fn.Name)
	}

	slices.Sort(names)
	expected := slices.Clone(expectedApiNames)
	slices.Sort(expected)

	if !slices.Equal(names, expected) {
		t.Errorf("documented function names drifted\n  got:  %v\n  want: %v", names, expected)
	}
}
