package cli

import (
	"strings"

	"github.com/legendnero/openapi-to-agent-tools/internal/export"
	"github.com/legendnero/openapi-to-agent-tools/internal/lint"
	"github.com/legendnero/openapi-to-agent-tools/internal/report"
	"github.com/legendnero/openapi-to-agent-tools/pkg/tooldef"
	"github.com/spf13/cobra"
)

func newLintCmd() *cobra.Command {
	var (
		format string
		failOn string
	)
	cmd := &cobra.Command{
		Use:   "lint [tools-dir|file]",
		Short: "Lint ToolDraft files for risk and quality issues",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			tools, err := export.LoadTools(args[0])
			if err != nil {
				return exitError{Code: 1, Msg: err.Error()}
			}
			rep := lint.Run(tools, lint.DefaultRules())
			switch strings.ToLower(format) {
			case "json":
				if err := report.PrintLintJSON(cmd.OutOrStdout(), rep); err != nil {
					return err
				}
			default:
				report.PrintLintText(cmd.OutOrStdout(), rep)
			}
			if shouldFail(rep, failOn) {
				return exitError{Code: 3, Msg: "lint failed threshold: " + failOn}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&format, "format", "text", "text|json")
	cmd.Flags().StringVar(&failOn, "fail-on", "", "fail if severity reached: warning|error")
	return cmd
}

func shouldFail(rep *tooldef.LintReport, failOn string) bool {
	switch strings.ToLower(failOn) {
	case "error":
		return rep.Summary.Errors > 0
	case "warning":
		return rep.Summary.Errors > 0 || rep.Summary.Warnings > 0
	default:
		return false
	}
}
