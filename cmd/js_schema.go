package cmd

import (
	"fmt"
	"os"
	"slices"

	"github.com/spf13/cobra"
	jsutils "github.com/torloejborg/easykube/pkg/js"
)

// jsDocCmd generates the typescript definitions or the markdown API reference
// of the addon scripting API
var jsDocCmd = &cobra.Command{
	Use:   "schema",
	Short: "generate a typescript schema or a markdown API reference",
	Long:  `generate a typescript schema or a markdown API reference which documents scriptable easykube functions`,
	RunE: func(cmd *cobra.Command, args []string) error {

		name, _ := cmd.Flags().GetString("name")
		format, _ := cmd.Flags().GetString("format")

		documented := slices.Concat(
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
			jsutils.WaitForDeploymentDoc)

		var definitions string
		var err error

		switch format {
		case "md", "markdown":
			definitions, err = jsutils.RenderMarkdown(documented, "Easykube API Reference")
		case "ts", "typescript":
			definitions, err = jsutils.RenderTypeScript(documented)
		default:
			return fmt.Errorf("unknown format %q, expected ts or md", format)
		}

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
	jsDocCmd.Flags().StringP("format", "f", "ts", "output format, ts or md")
	rootCmd.AddCommand(jsDocCmd)
}
