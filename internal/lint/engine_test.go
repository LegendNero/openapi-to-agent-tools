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
