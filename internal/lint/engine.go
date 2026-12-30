package lint

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/legendnero/openapi-to-agent-tools/pkg/tooldef"
)

var nameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9._]*$`)

type Rule interface {
	ID() string
	Check(tool *tooldef.ToolDraft) []tooldef.Finding
}

func DefaultRules() []Rule {
	return []Rule{
		ruleMissingDescription{},
		ruleWeakSchema{},
		ruleWriteWithoutConfirmation{},
		ruleDeleteHighRisk{},
		ruleEmptyOutput{},
		ruleNameTooLong{},
		ruleNameInvalid{},
		ruleWriteOperation{},
	}
}

func Run(tools []*tooldef.ToolDraft, rules []Rule) *tooldef.LintReport {
	if rules == nil {
		rules = DefaultRules()
	}
	report := &tooldef.LintReport{
		Summary: tooldef.LintSummary{Tools: len(tools)},
	}
	for _, tool := range tools {
		if tool.Spec.RiskLevel == tooldef.RiskHigh || tool.Spec.RiskLevel == tooldef.RiskCritical {
			report.Summary.HighRisk++
		}
		for _, rule := range rules {
			findings := rule.Check(tool)
			for _, f := range findings {
				report.Findings = append(report.Findings, f)
				switch f.Severity {
				case tooldef.SeverityError:
					report.Summary.Errors++
				case tooldef.SeverityWarning:
					report.Summary.Warnings++
				default:
					report.Summary.Infos++
				}
			}
		}
	}
	return report
}

func pathOf(tool *tooldef.ToolDraft) string {
	return fmt.Sprintf("%s %s", tool.Metadata.Source.Method, tool.Metadata.Source.Path)
}

// MissingOperationID is an opt-in hint for OpenAPI tools named from the method and path.
type MissingOperationID struct{}

func (MissingOperationID) ID() string { return "MISSING_OPERATION_ID" }
func (r MissingOperationID) Check(tool *tooldef.ToolDraft) []tooldef.Finding {
	source := tool.Metadata.Source
	if source.Type != "openapi" || strings.TrimSpace(source.OperationID) != "" {
		return nil
	}
	return []tooldef.Finding{{
		Tool:     tool.Metadata.Name,
		Code:     r.ID(),
		Severity: tooldef.SeverityInfo,
		Message:  "缺少 operationId，工具名由 HTTP 方法和路径生成；建议为操作设置明确的 operationId",
		Path:     pathOf(tool),
	}}
}

type ruleMissingDescription struct{}

func (ruleMissingDescription) ID() string { return "MISSING_DESCRIPTION" }
func (ruleMissingDescription) Check(tool *tooldef.ToolDraft) []tooldef.Finding {
	d := strings.TrimSpace(tool.Spec.Description)
	fallback := fmt.Sprintf("%s %s", tool.Metadata.Source.Method, tool.Metadata.Source.Path)
	if d == "" || d == fallback {
		return []tooldef.Finding{{
			Tool:     tool.Metadata.Name,
			Code:     "MISSING_DESCRIPTION",
			Severity: tooldef.SeverityWarning,
			Message:  "缺少有意义的 description/summary，Agent 难以理解工具用途",
			Path:     pathOf(tool),
		}}
	}
	return nil
}

type ruleWeakSchema struct{}

func (ruleWeakSchema) ID() string { return "WEAK_SCHEMA" }
func (ruleWeakSchema) Check(tool *tooldef.ToolDraft) []tooldef.Finding {
	var out []tooldef.Finding
	if isWeak(tool.Spec.InputSchema) {
		out = append(out, tooldef.Finding{
			Tool:     tool.Metadata.Name,
			Code:     "WEAK_SCHEMA",
			Severity: tooldef.SeverityWarning,
			Message:  "input_schema 弱类型或缺少 properties",
			Path:     pathOf(tool),
		})
	}
	if isWeak(tool.Spec.OutputSchema) {
		out = append(out, tooldef.Finding{
			Tool:     tool.Metadata.Name,
			Code:     "WEAK_SCHEMA",
			Severity: tooldef.SeverityWarning,
			Message:  "output_schema 弱类型或缺少 properties",
			Path:     pathOf(tool),
		})
	}
	return out
}

func isWeak(schema map[string]any) bool {
	if schema == nil {
		return true
	}
	if _, ok := schema["type"]; !ok {
		// allOf/oneOf may omit type
		if _, hasAll := schema["allOf"]; hasAll {
			return false
		}
		if _, hasOne := schema["oneOf"]; hasOne {
			return false
		}
		return true
	}
	t, _ := schema["type"].(string)
	if t == "object" {
		props, _ := schema["properties"].(map[string]any)
		if len(props) == 0 {
			// only additionalProperties?
			if _, ok := schema["additionalProperties"]; ok {
				return true
			}
			// empty object is weak for tool IO
			return true
		}
	}
	return false
}

type ruleWriteWithoutConfirmation struct{}

func (ruleWriteWithoutConfirmation) ID() string { return "WRITE_WITHOUT_CONFIRMATION" }
func (ruleWriteWithoutConfirmation) Check(tool *tooldef.ToolDraft) []tooldef.Finding {
	se := tool.Spec.SideEffect
	if se == tooldef.SideWrite || se == tooldef.SideDelete || se == tooldef.SideExecute {
		if tool.Spec.Confirmation == tooldef.ConfirmNever {
			return []tooldef.Finding{{
				Tool:     tool.Metadata.Name,
				Code:     "WRITE_WITHOUT_CONFIRMATION",
				Severity: tooldef.SeverityWarning,
				Message:  "写操作建议 confirmation=recommended 或 required",
				Path:     pathOf(tool),
			}}
		}
	}
	return nil
}

type ruleDeleteHighRisk struct{}

func (ruleDeleteHighRisk) ID() string { return "DELETE_HIGH_RISK" }
func (ruleDeleteHighRisk) Check(tool *tooldef.ToolDraft) []tooldef.Finding {
	if tool.Spec.SideEffect == tooldef.SideDelete {
		if tool.Spec.RiskLevel != tooldef.RiskHigh && tool.Spec.RiskLevel != tooldef.RiskCritical {
			return []tooldef.Finding{{
				Tool:     tool.Metadata.Name,
				Code:     "DELETE_HIGH_RISK",
				Severity: tooldef.SeverityWarning,
				Message:  "DELETE 操作 risk_level 应至少为 high",
				Path:     pathOf(tool),
			}}
		}
	}
	return nil
}

type ruleEmptyOutput struct{}

func (ruleEmptyOutput) ID() string { return "EMPTY_OUTPUT_SCHEMA" }
func (ruleEmptyOutput) Check(tool *tooldef.ToolDraft) []tooldef.Finding {
	for _, w := range tool.Spec.Annotations.Warnings {
		if strings.Contains(w, "no 2xx") || strings.Contains(w, "no JSON schema") {
			return []tooldef.Finding{{
				Tool:     tool.Metadata.Name,
				Code:     "EMPTY_OUTPUT_SCHEMA",
				Severity: tooldef.SeverityWarning,
				Message:  "output_schema 为占位 object，建议在 OpenAPI 中补充响应模型",
				Path:     pathOf(tool),
			}}
		}
	}
	return nil
}

type ruleNameTooLong struct{}

func (ruleNameTooLong) ID() string { return "NAME_TOO_LONG" }
func (ruleNameTooLong) Check(tool *tooldef.ToolDraft) []tooldef.Finding {
	if len(tool.Metadata.Name) > 64 {
		return []tooldef.Finding{{
			Tool:     tool.Metadata.Name,
			Code:     "NAME_TOO_LONG",
			Severity: tooldef.SeverityError,
			Message:  "name 长度超过 64",
			Path:     pathOf(tool),
		}}
	}
	return nil
}

type ruleNameInvalid struct{}

func (ruleNameInvalid) ID() string { return "NAME_INVALID" }
func (ruleNameInvalid) Check(tool *tooldef.ToolDraft) []tooldef.Finding {
	if !nameRe.MatchString(tool.Metadata.Name) {
		return []tooldef.Finding{{
			Tool:     tool.Metadata.Name,
			Code:     "NAME_INVALID",
			Severity: tooldef.SeverityError,
			Message:  "name 仅允许小写字母、数字、点、下划线，且以字母或数字开头",
			Path:     pathOf(tool),
		}}
	}
	return nil
}

type ruleWriteOperation struct{}

func (ruleWriteOperation) ID() string { return "WRITE_OPERATION" }
func (ruleWriteOperation) Check(tool *tooldef.ToolDraft) []tooldef.Finding {
	se := tool.Spec.SideEffect
	if se == tooldef.SideWrite || se == tooldef.SideDelete || se == tooldef.SideExecute {
		return []tooldef.Finding{{
			Tool:     tool.Metadata.Name,
			Code:     "WRITE_OPERATION",
			Severity: tooldef.SeverityInfo,
			Message:  "该工具具有写/删除/执行副作用，接入 Agent 前请复核权限与确认策略",
			Path:     pathOf(tool),
		}}
	}
	return nil
}
