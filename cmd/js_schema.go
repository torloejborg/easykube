package cmd

import (
	"fmt"
	"os"
	"slices"

	"github.com/spf13/cobra"
	jsutils "github.com/torloejborg/easykube/pkg/js"
)

// jsDocCmd generates the typescript definitions of the addon scripting API
var jsDocCmd = &cobra.Command{
	Use:   "schema",
	Short: "generate a typescript schema",
	Long:  `generate a typescript schema which documents scriptable easykube functions`,
	RunE: func(cmd *cobra.Command, args []string) error {

		name, _ := cmd.Flags().GetString("name")

		definitions, err := jsutils.RenderTypeScript(slices.Concat(
			jsutils.AddonDirDoc,
			jsutils.AndThenApplyDoc,
			jsutils.ConfigDoc,
			jsutils.CopyFileDoc,
			jsutils.CreateSecretDoc,
			jsutils.ExecDoc,
			jsutils.EkDocEnv,
			jsutils.EkDocKustomize,
			jsutils.GetSecretDoc,
			jsutils.GitCheckoutDoc,
			jsutils.GitSparseCheckoutDoc,
			jsutils.HelmTemplateDoc,
			jsutils.HttpDoc,
			jsutils.KeyValueDoc,
			jsutils.NewUuidDoc,
			jsutils.PreloadImagesDoc,
			jsutils.ProcessExternalSecretsDoc,
			jsutils.RestartDeploymentDoc,
			jsutils.RunCommandDoc,
			jsutils.SkopeoPreloadDoc,
			jsutils.WaitForCRDDoc,
			jsutils.WaitForDeploymentDoc))
		if err != nil {
			return err
		}

		if err := os.WriteFile(name, []byte(definitions), 0o644); err != nil {
			return err
		}

		fmt.Printf("wrote %s\n", name)
		return nil
	},
}

func init() {
	jsDocCmd.Flags().StringP("name", "n", "easykube.d.ts", "specify output filename")
	rootCmd.AddCommand(jsDocCmd)
}