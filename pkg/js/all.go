package jsutils

import "slices"

// AllDocumentedFunctions returns every documented function of the addon scripting
// API in a stable order. This is the single source of truth for the schema
// generator (easykube schema) and the interactive REPL help - a new ek_* function
// only needs its doc entry listed here.
func AllDocumentedFunctions() []DocumentedFunction {
	return slices.Concat(
		AddonDirDoc,
		AddonDirForNameDoc,
		AndThenApplyDoc,
		ConfigDoc,
		CopyFileDoc,
		CreateSecretDoc,
		ExecDoc,
		EkDocEnv,
		EkDocKustomize,
		GetSecretDoc,
		GitCheckoutDoc,
		GitSparseCheckoutDoc,
		HelmTemplateDoc,
		HttpDoc,
		KeyValueDoc,
		NewUuidDoc,
		PreloadImagesDoc,
		ProcessExternalSecretsDoc,
		RestartDeploymentDoc,
		RunCommandDoc,
		SkopeoPreloadDoc,
		KeyValueDoc,
		WaitForCRDDoc,
		WaitForDeploymentDoc)
}
