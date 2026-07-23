package openapi

import (
	"fmt"
	"sort"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

type Operation struct {
	Method      string
	Path        string
	OperationID string
	Summary     string
	Description string
	Deprecated  bool
	Parameters  openapi3.Parameters
	RequestBody *openapi3.RequestBodyRef
	Responses   *openapi3.Responses
}

func Enumerate(doc *openapi3.T, includeDeprecated bool) []Operation {
	var ops []Operation
	if doc.Paths == nil {
		return ops
	}
	for path, item := range doc.Paths.Map() {
		if item == nil {
			continue
		}
		for method, op := range item.Operations() {
			if op == nil {
				continue
			}
			if op.Deprecated && !includeDeprecated {
				continue
			}
			params := openapi3.Parameters{}
			params = append(params, item.Parameters...)
			params = append(params, op.Parameters...)
			ops = append(ops, Operation{
				Method:      strings.ToUpper(method),
				Path:        path,
				OperationID: op.OperationID,
				Summary:     op.Summary,
				Description: op.Description,
				Deprecated:  op.Deprecated,
				Parameters:  params,
				RequestBody: op.RequestBody,
				Responses:   op.Responses,
			})
		}
	}
	sort.Slice(ops, func(i, j int) bool {
		if ops[i].Path != ops[j].Path {
			return ops[i].Path < ops[j].Path
		}
		return ops[i].Method < ops[j].Method
	})
	return ops
}

func SpecTitle(doc *openapi3.T) string {
	if doc.Info != nil && doc.Info.Title != "" {
		return doc.Info.Title
	}
	return "OpenAPI"
}

func SpecVersion(doc *openapi3.T) string {
	if doc.Info != nil {
		return doc.Info.Version
	}
	return ""
}

func OpenAPIVersion(doc *openapi3.T) string {
	return doc.OpenAPI
}

func SchemaMap(ref *openapi3.SchemaRef) map[string]any {
	if ref == nil || ref.Value == nil {
		return map[string]any{"type": "object"}
	}
	return schemaToMap(ref.Value)
}

func schemaToMap(s *openapi3.Schema) map[string]any {
	out := map[string]any{}
	if s.Type != nil && len(*s.Type) > 0 {
		types := *s.Type
		if len(types) == 1 {
			out["type"] = types[0]
		} else {
			out["type"] = types
		}
	}
	if s.Description != "" {
		out["description"] = s.Description
	}
	if s.Format != "" {
		out["format"] = s.Format
	}
	if s.Default != nil {
		out["default"] = s.Default
	}
	if len(s.Enum) > 0 {
		out["enum"] = s.Enum
	}
	if s.Items != nil {
		out["items"] = SchemaMap(s.Items)
	}
	if len(s.Properties) > 0 {
		props := map[string]any{}
		for k, v := range s.Properties {
			props[k] = SchemaMap(v)
		}
		out["properties"] = props
	}
	if len(s.Required) > 0 {
		out["required"] = s.Required
	}
	if s.AdditionalProperties.Has != nil {
		out["additionalProperties"] = *s.AdditionalProperties.Has
	} else if s.AdditionalProperties.Schema != nil {
		out["additionalProperties"] = SchemaMap(s.AdditionalProperties.Schema)
	}
	if len(s.AllOf) > 0 {
		var arr []any
		for _, r := range s.AllOf {
			arr = append(arr, SchemaMap(r))
		}
		out["allOf"] = arr
	}
	if len(s.OneOf) > 0 {
		var arr []any
		for _, r := range s.OneOf {
			arr = append(arr, SchemaMap(r))
		}
		out["oneOf"] = arr
	}
	if len(s.AnyOf) > 0 {
		var arr []any
		for _, r := range s.AnyOf {
			arr = append(arr, SchemaMap(r))
		}
		out["anyOf"] = arr
	}
	if len(out) == 0 {
		out["type"] = "object"
	}
	return out
}

func PreferJSONMedia(content openapi3.Content) *openapi3.MediaType {
	if content == nil {
		return nil
	}
	if mt, ok := content["application/json"]; ok {
		return mt
	}
	for _, mt := range content {
		return mt
	}
	return nil
}

func SuccessResponse(responses *openapi3.Responses) (*openapi3.ResponseRef, string) {
	if responses == nil {
		return nil, ""
	}
	m := responses.Map()
	if ref, ok := m["200"]; ok {
		return ref, "200"
	}
	var codes []string
	for code := range m {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	for _, code := range codes {
		if len(code) == 3 && code[0] == '2' {
			return m[code], code
		}
	}
	return nil, ""
}

func ParamLocationOK(in string) bool {
	switch strings.ToLower(in) {
	case "path", "query", "header", "cookie":
		return true
	default:
		return false
	}
}

func FilterAuthHeader(name string, skipAuth bool) bool {
	if !skipAuth {
		return false
	}
	return strings.EqualFold(name, "authorization")
}

func DescribeOp(op Operation) string {
	if strings.TrimSpace(op.Description) != "" {
		return strings.TrimSpace(op.Description)
	}
	if strings.TrimSpace(op.Summary) != "" {
		return strings.TrimSpace(op.Summary)
	}
	return fmt.Sprintf("%s %s", op.Method, op.Path)
}
