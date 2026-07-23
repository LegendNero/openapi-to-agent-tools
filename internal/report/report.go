package report

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/legendnero/openapi-to-agent-tools/pkg/tooldef"
)

func tipsEnabled() bool {
	if os.Getenv("O2T_NO_TIPS") == "1" {
		return false
	}
	return true
}

func PrintImport(w io.Writer, title, oasVer string, tools []*tooldef.ToolDraft, outDir string, noTips bool) {
	risks := map[tooldef.RiskLevel]int{}
	var warnings int
	for _, t := range tools {
		risks[t.Spec.RiskLevel]++
		warnings += len(t.Spec.Annotations.Warnings)
	}
	fmt.Fprintf(w, "Imported OpenAPI: %s (%s)\n", title, oasVer)
	fmt.Fprintf(w, "Generated: %d tools → %s\n", len(tools), outDir)
	fmt.Fprintf(w, "Risk: %d low · %d medium · %d high · %d critical\n",
		risks[tooldef.RiskLow], risks[tooldef.RiskMedium], risks[tooldef.RiskHigh], risks[tooldef.RiskCritical])
	if warnings > 0 {
		fmt.Fprintf(w, "Conversion warnings: %d (see annotations.warnings in tool files)\n", warnings)
	}
	fmt.Fprintf(w, "Next: o2t lint %s && o2t export --in %s --format openai --out ./export\n", outDir, outDir)
	if !noTips && tipsEnabled() {
		high := risks[tooldef.RiskHigh] + risks[tooldef.RiskCritical]
		if high > 0 {
			fmt.Fprintf(w, "Tip: %d high/critical tools — review confirmation & permissions before Agent use.\n", high)
		}
		if len(tools) >= 20 {
			fmt.Fprintf(w, "Tip: large tool sets benefit from publish review & ACL (commercial control plane).\n")
		}
		if u := strings.TrimSpace(os.Getenv("O2T_UPGRADE_URL")); u != "" {
			fmt.Fprintf(w, "Tip: need publish approval / budgets? → %s\n", u)
		}
	}
}

func PrintLintText(w io.Writer, report *tooldef.LintReport) {
	s := report.Summary
	fmt.Fprintf(w, "Lint: %d tools · %d errors · %d warnings · %d info · %d high_risk\n",
		s.Tools, s.Errors, s.Warnings, s.Infos, s.HighRisk)
	for _, f := range report.Findings {
		fmt.Fprintf(w, "  [%s] %s %s — %s", strings.ToUpper(string(f.Severity)), f.Code, f.Tool, f.Message)
		if f.Path != "" {
			fmt.Fprintf(w, " (%s)", f.Path)
		}
		fmt.Fprintln(w)
	}
}

func PrintLintJSON(w io.Writer, report *tooldef.LintReport) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(report)
}

func PrintExport(w io.Writer, format, outDir string, n int) {
	fmt.Fprintf(w, "Exported %d tools as %s → %s\n", n, format, outDir)
}
