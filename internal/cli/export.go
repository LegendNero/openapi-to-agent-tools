package cli

import (
	"github.com/legendnero/openapi-to-agent-tools/internal/export"
	"github.com/legendnero/openapi-to-agent-tools/internal/report"
	"github.com/spf13/cobra"
)

func newExportCmd() *cobra.Command {
	var (
		in     string
		format string
		out    string
	)
	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export ToolDrafts to platform|openai|langchain|mcp",
		RunE: func(cmd *cobra.Command, args []string) error {
			if in == "" || out == "" || format == "" {
				return exitError{Code: 1, Msg: "--in, --format, and --out are required"}
			}
			tools, err := export.LoadTools(in)
			if err != nil {
				return exitError{Code: 1, Msg: err.Error()}
			}
			if err := export.Export(tools, format, out); err != nil {
				return exitError{Code: 4, Msg: err.Error()}
			}
			report.PrintExport(cmd.OutOrStdout(), format, out, len(tools))
			return nil
		},
	}
	cmd.Flags().StringVar(&in, "in", "", "input tools directory")
	cmd.Flags().StringVar(&format, "format", "platform", "platform|openai|langchain|mcp")
	cmd.Flags().StringVar(&out, "out", "", "output directory")
	_ = cmd.MarkFlagRequired("in")
	_ = cmd.MarkFlagRequired("out")
	return cmd
}
