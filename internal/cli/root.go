package cli

import (
	"fmt"
	"os"

	"github.com/legendnero/openapi-to-agent-tools/internal/model"
	"github.com/spf13/cobra"
)

func NewRoot() *cobra.Command {
	var noTips bool
	root := &cobra.Command{
		Use:           "o2t",
		Short:         "OpenAPI → Agent Tool Definitions with governance lint",
		Long:          "o2t converts OpenAPI 3.x specs into Agent-ready ToolDrafts, lints risk, and exports to platform/openai/langchain/mcp formats.",
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.PersistentFlags().BoolVar(&noTips, "no-tips", false, "disable upgrade/governance tips")
	root.PersistentPreRun = func(cmd *cobra.Command, args []string) {
		if noTips {
			_ = os.Setenv("O2T_NO_TIPS", "1")
		}
	}

	root.AddCommand(newVersionCmd())
	root.AddCommand(newImportCmd())
	root.AddCommand(newLintCmd())
	root.AddCommand(newExportCmd())
	root.AddCommand(newDoctorCmd())
	root.AddCommand(newPushCmd())
	return root
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintf(cmd.OutOrStdout(), "o2t version %s\n", model.Version)
		},
	}
}

func newDoctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check local environment",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintln(cmd.OutOrStdout(), "o2t doctor")
			fmt.Fprintf(cmd.OutOrStdout(), "  version: %s\n", model.Version)
			fmt.Fprintln(cmd.OutOrStdout(), "  network: not required for import/lint/export of local files")
			fmt.Fprintln(cmd.OutOrStdout(), "  telemetry: off (default)")
			fmt.Fprintln(cmd.OutOrStdout(), "OK")
			return nil
		},
	}
}

func newPushCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "push",
		Short: "Push tools to commercial control plane (not enabled in OSS v0.1)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return fmt.Errorf("push is not enabled in open-source v0.1; see docs for commercial control plane")
		},
	}
}

func Execute() int {
	root := NewRoot()
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		if code, ok := err.(exitError); ok {
			return code.Code
		}
		return 1
	}
	return 0
}

type exitError struct {
	Code int
	Msg  string
}

func (e exitError) Error() string { return e.Msg }
