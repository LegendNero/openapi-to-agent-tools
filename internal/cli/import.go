package cli

import (
	"time"

	"github.com/legendnero/openapi-to-agent-tools/internal/export"
	"github.com/legendnero/openapi-to-agent-tools/internal/model"
	oapi "github.com/legendnero/openapi-to-agent-tools/internal/openapi"
	"github.com/legendnero/openapi-to-agent-tools/internal/report"
	"github.com/legendnero/openapi-to-agent-tools/internal/transform"
	"github.com/spf13/cobra"
)

func newImportCmd() *cobra.Command {
	var (
		spec              string
		out               string
		format            string
		includeDeprecated bool
		skipAuth          bool
		maxBytes          int64
	)
	cmd := &cobra.Command{
		Use:   "import",
		Short: "Import OpenAPI spec and write ToolDraft files",
		RunE: func(cmd *cobra.Command, args []string) error {
			if spec == "" {
				return exitError{Code: 1, Msg: "--spec is required"}
			}
			if out == "" {
				return exitError{Code: 1, Msg: "--out is required"}
			}
			loaded, err := oapi.Load(spec, maxBytes, 30*time.Second)
			if err != nil {
				return exitError{Code: 2, Msg: err.Error()}
			}
			ops := oapi.Enumerate(loaded.Doc, includeDeprecated)
			tools := transform.ConvertAll(loaded.Doc, ops, loaded.SpecHash, transform.Options{
				SkipAuthHeaders: skipAuth,
				GeneratedBy:     "o2t@" + model.Version,
			})
			if err := export.WriteImportArtifacts(tools, out, format); err != nil {
				return exitError{Code: 1, Msg: err.Error()}
			}
			noTips, _ := cmd.Root().PersistentFlags().GetBool("no-tips")
			report.PrintImport(cmd.OutOrStdout(), oapi.SpecTitle(loaded.Doc), oapi.OpenAPIVersion(loaded.Doc), tools, out, noTips)
			return nil
		},
	}
	cmd.Flags().StringVar(&spec, "spec", "", "OpenAPI file path or HTTPS URL")
	cmd.Flags().StringVar(&out, "out", "", "output directory for ToolDraft files")
	cmd.Flags().StringVar(&format, "format", "yaml", "output format: yaml|json")
	cmd.Flags().BoolVar(&includeDeprecated, "include-deprecated", false, "include deprecated operations")
	cmd.Flags().BoolVar(&skipAuth, "skip-auth-headers", true, "omit Authorization parameters from input_schema")
	cmd.Flags().Int64Var(&maxBytes, "max-bytes", oapi.DefaultMaxBytes, "max spec size in bytes")
	_ = cmd.MarkFlagRequired("spec")
	_ = cmd.MarkFlagRequired("out")
	return cmd
}
