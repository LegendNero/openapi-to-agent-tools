package lint

import (
	"testing"

	"github.com/legendnero/openapi-to-agent-tools/pkg/tooldef"
)

func sample(name string, se tooldef.SideEffect, conf tooldef.Confirmation, risk tooldef.RiskLevel, desc string) *tooldef.ToolDraft {
	return &tooldef.ToolDraft{
		Metadata: tooldef.Metadata{
			Name: name,
			Source: tooldef.Source{
				Method: "POST",
				Path:   "/x",
			},
		},
		Spec: tooldef.Spec{
			Description:  desc,
			SideEffect:   se,
			Confirmation: conf,
			RiskLevel:    risk,
			InputSchema:  map[string]any{"type": "object", "properties": map[string]any{"a": map[string]any{"type": "string"}}},
			OutputSchema: map[string]any{"type": "object", "properties": map[string]any{"b": map[string]any{"type": "string"}}},
		},
	}
}

func TestWriteWithoutConfirmation(t *testing.T) {
	tool := sample("orders.create", tooldef.SideWrite, tooldef.ConfirmNever, tooldef.RiskMedium, "create order")
	r := Run([]*tooldef.ToolDraft{tool}, DefaultRules())
	found := false
	for _, f := range r.Findings {
		if f.Code == "WRITE_WITHOUT_CONFIRMATION" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected WRITE_WITHOUT_CONFIRMATION, got %+v", r.Findings)
	}
}

func TestMissingDescription(t *testing.T) {
	tool := sample("x", tooldef.SideRead, tooldef.ConfirmNever, tooldef.RiskLow, "POST /x")
	tool.Metadata.Source.Method = "POST"
	tool.Metadata.Source.Path = "/x"
	r := Run([]*tooldef.ToolDraft{tool}, DefaultRules())
	found := false
	for _, f := range r.Findings {
		if f.Code == "MISSING_DESCRIPTION" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected MISSING_DESCRIPTION")
	}
}

func TestMissingOperationID(t *testing.T) {
	tool := sample("get.x", tooldef.SideRead, tooldef.ConfirmNever, tooldef.RiskLow, "Read x")
	tool.Metadata.Source.Type = "openapi"
	tool.Metadata.Source.Method = "GET"
	tools := []*tooldef.ToolDraft{tool}
	if r := Run(tools, nil); len(r.Findings) != 0 {
		t.Fatalf("check should be opt-in, got %+v", r.Findings)
	}

	rules := append(DefaultRules(), MissingOperationID{})
	for _, id := range []string{"", " \t "} {
		tool.Metadata.Source.OperationID = id
		r := Run(tools, rules)
		if len(r.Findings) != 1 || r.Summary.Infos != 1 {
			t.Fatalf("operationId %q: expected one info, got %+v", id, r)
		}
		f := r.Findings[0]
		if f.Code != "MISSING_OPERATION_ID" || f.Severity != tooldef.SeverityInfo || f.Tool != "get.x" || f.Path != "GET /x" {
			t.Fatalf("unexpected finding: %+v", f)
		}
	}
	tool.Metadata.Source.OperationID = " readX "
	if r := Run(tools, rules); len(r.Findings) != 0 {
		t.Fatalf("non-empty operationId: %+v", r.Findings)
	}
	tool.Metadata.Source.Type = "manual"
	tool.Metadata.Source.OperationID = ""
	if r := Run(tools, rules); len(r.Findings) != 0 {
		t.Fatalf("not an OpenAPI tool: %+v", r.Findings)
	}
}

func TestNameInvalid(t *testing.T) {
	tool := sample("Bad Name!", tooldef.SideRead, tooldef.ConfirmNever, tooldef.RiskLow, "ok description here")
	r := Run([]*tooldef.ToolDraft{tool}, DefaultRules())
	found := false
	for _, f := range r.Findings {
		if f.Code == "NAME_INVALID" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected NAME_INVALID")
	}
}
