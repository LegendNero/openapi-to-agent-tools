package transform

import (
	"fmt"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/legendnero/openapi-to-agent-tools/internal/governance"
	"github.com/legendnero/openapi-to-agent-tools/internal/model"
	oapi "github.com/legendnero/openapi-to-agent-tools/internal/openapi"
	"github.com/legendnero/openapi-to-agent-tools/pkg/tooldef"
)

type Options struct {
	SkipAuthHeaders bool
	GeneratedBy     string
}

func ConvertAll(doc *openapi3.T, ops []oapi.Operation, specHash string, opt Options) []*tooldef.ToolDraft {
	if opt.GeneratedBy == "" {
		opt.GeneratedBy = "o2t@" + model.Version
	}
	used := map[string]struct{}{}
	title := oapi.SpecTitle(doc)
	ver := oapi.SpecVersion(doc)
	var out []*tooldef.ToolDraft
	for _, op := range ops {
		out = append(out, ConvertOne(op, specHash, title, ver, used, opt))
	}
	return out
}

func ConvertOne(op oapi.Operation, specHash, title, ver string, used map[string]struct{}, opt Options) *tooldef.ToolDraft {
	name := NameFor(op.Method, op.Path, op.OperationID, used)
	gov := governance.Infer(op.Method, op.Path)
	input, inputWarnings := buildInputSchema(op, opt.SkipAuthHeaders)
	output, outputWarnings := buildOutputSchema(op)

	warnings := append([]string{}, inputWarnings...)
	warnings = append(warnings, outputWarnings...)
	if op.Deprecated {
		warnings = append(warnings, "operation is deprecated")
	}

	desc := oapi.DescribeOp(op)
	hadHumanDesc := strings.TrimSpace(op.Description) != "" || strings.TrimSpace(op.Summary) != ""

	tool := &tooldef.ToolDraft{
		APIVersion: tooldef.APIVersion,
		Kind:       tooldef.KindDraft,
		Metadata: tooldef.Metadata{
			Name:    name,
			Version: "0.1.0",
			Source: tooldef.Source{
				Type:        "openapi",
				SpecHash:    specHash,
				OperationID: op.OperationID,
				Method:      op.Method,
				Path:        op.Path,
				SpecTitle:   title,
				SpecVersion: ver,
			},
		},
		Spec: tooldef.Spec{
			Description:  desc,
			InputSchema:  input,
			OutputSchema: output,
			RiskLevel:    gov.RiskLevel,
			SideEffect:   gov.SideEffect,
			Idempotency:  gov.Idempotency,
			Confirmation: gov.Confirmation,
			TimeoutMs:    gov.TimeoutMs,
			RetryPolicy: tooldef.RetryPolicy{
				MaxAttempts:     gov.RetryMaxAttempts,
				RetryableErrors: []string{"timeout", "unavailable"},
			},
			Permissions: []string{},
			DataClassification: tooldef.DataClassification{
				Input:  "unknown",
				Output: "unknown",
			},
			CostTags: tooldef.CostTags{Category: gov.CostCategory},
			Annotations: tooldef.Annotations{
				GeneratedBy:       opt.GeneratedBy,
				Warnings:          warnings,
				GovernanceReasons: gov.GovernanceReasons,
				Deprecated:        op.Deprecated,
			},
		},
	}
	_ = hadHumanDesc
	return tool
}

func buildInputSchema(op oapi.Operation, skipAuth bool) (map[string]any, []string) {
	props := map[string]any{}
	var required []string
	var warnings []string

	for _, pref := range op.Parameters {
		if pref == nil || pref.Value == nil {
			continue
		}
		p := pref.Value
		if oapi.FilterAuthHeader(p.Name, skipAuth) {
			continue
		}
		if !oapi.ParamLocationOK(p.In) {
			continue
		}
		key := p.Name
		var sch map[string]any
		if p.Schema != nil {
			sch = oapi.SchemaMap(p.Schema)
		} else {
			sch = map[string]any{"type": "string"}
			warnings = append(warnings, fmt.Sprintf("parameter %s missing schema; defaulted to string", key))
		}
		if p.Description != "" {
			if _, ok := sch["description"]; !ok {
				sch["description"] = p.Description
			}
		}
		// namespace location lightly for collision resistance when same name in query+header
		if _, exists := props[key]; exists {
			key = p.In + "_" + p.Name
		}
		props[key] = sch
		if p.Required || strings.EqualFold(p.In, "path") {
			required = append(required, key)
		}
	}

	if op.RequestBody != nil && op.RequestBody.Value != nil {
		rb := op.RequestBody.Value
		mt := oapi.PreferJSONMedia(rb.Content)
		if mt != nil && mt.Schema != nil {
			body := oapi.SchemaMap(mt.Schema)
			// merge body properties when object; else nest as "body"
			if t, _ := body["type"].(string); t == "object" {
				if bp, ok := body["properties"].(map[string]any); ok {
					for k, v := range bp {
						if _, exists := props[k]; exists {
							props["body_"+k] = v
							continue
						}
						props[k] = v
					}
				}
				if req, ok := body["required"].([]string); ok {
					required = append(required, req...)
				} else if reqAny, ok := body["required"].([]any); ok {
					for _, x := range reqAny {
						if s, ok := x.(string); ok {
							required = append(required, s)
						}
					}
				}
			} else {
				props["body"] = body
				if rb.Required {
					required = append(required, "body")
				}
			}
		} else if rb.Required {
			props["body"] = map[string]any{"type": "object"}
			required = append(required, "body")
			warnings = append(warnings, "requestBody has no JSON schema")
		}
	}

	schema := map[string]any{
		"type":       "object",
		"properties": props,
	}
	if len(required) > 0 {
		// unique required
		seen := map[string]struct{}{}
		var uniq []string
		for _, r := range required {
			if _, ok := seen[r]; ok {
				continue
			}
			if _, ok := props[r]; !ok {
				continue
			}
			seen[r] = struct{}{}
			uniq = append(uniq, r)
		}
		if len(uniq) > 0 {
			schema["required"] = uniq
		}
	}
	return schema, warnings
}

func buildOutputSchema(op oapi.Operation) (map[string]any, []string) {
	var warnings []string
	ref, _ := oapi.SuccessResponse(op.Responses)
	if ref == nil || ref.Value == nil {
		warnings = append(warnings, "no 2xx response schema; defaulted to object")
		return map[string]any{"type": "object"}, warnings
	}
	mt := oapi.PreferJSONMedia(ref.Value.Content)
	if mt == nil || mt.Schema == nil {
		warnings = append(warnings, "success response has no JSON schema; defaulted to object")
		return map[string]any{"type": "object"}, warnings
	}
	return oapi.SchemaMap(mt.Schema), warnings
}
