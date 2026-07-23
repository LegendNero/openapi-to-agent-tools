package export

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/legendnero/openapi-to-agent-tools/pkg/tooldef"
	"gopkg.in/yaml.v3"
)

func Export(tools []*tooldef.ToolDraft, format, outDir string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	switch strings.ToLower(format) {
	case "platform":
		return exportPlatform(tools, outDir)
	case "openai":
		return exportOpenAI(tools, outDir)
	case "langchain":
		return exportLangChain(tools, outDir)
	case "mcp":
		return exportMCP(tools, outDir)
	default:
		return fmt.Errorf("unsupported export format: %s (want platform|openai|langchain|mcp)", format)
	}
}

func exportPlatform(tools []*tooldef.ToolDraft, outDir string) error {
	for _, t := range tools {
		path := filepath.Join(outDir, t.Metadata.Name+".yaml")
		if err := tooldef.WriteFile(path, t, "yaml"); err != nil {
			return err
		}
	}
	return writeManifest(tools, outDir)
}

func exportOpenAI(tools []*tooldef.ToolDraft, outDir string) error {
	var list []map[string]any
	gov := map[string]any{}
	for _, t := range tools {
		list = append(list, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        t.Metadata.Name,
				"description": t.Spec.Description,
				"parameters":   t.Spec.InputSchema,
			},
		})
		gov[t.Metadata.Name] = map[string]any{
			"risk_level":   t.Spec.RiskLevel,
			"side_effect":  t.Spec.SideEffect,
			"idempotency":  t.Spec.Idempotency,
			"confirmation": t.Spec.Confirmation,
			"method":       t.Metadata.Source.Method,
			"path":         t.Metadata.Source.Path,
		}
	}
	if err := writeJSON(filepath.Join(outDir, "tools.json"), list); err != nil {
		return err
	}
	return writeJSON(filepath.Join(outDir, "governance.json"), gov)
}

func exportLangChain(tools []*tooldef.ToolDraft, outDir string) error {
	var list []map[string]any
	for _, t := range tools {
		list = append(list, map[string]any{
			"name":        t.Metadata.Name,
			"description": t.Spec.Description,
			"parameters":   t.Spec.InputSchema,
		})
	}
	if err := writeJSON(filepath.Join(outDir, "tools.json"), list); err != nil {
		return err
	}
	readme := `# Load tools in LangChain (Python)

` + "```python" + `
import json
from langchain_core.tools import StructuredTool
from pydantic import create_model

with open("tools.json") as f:
    defs = json.load(f)

# Map each definition to a StructuredTool with your own callable.
# parameters is a JSON Schema object — convert as needed for your stack.
for d in defs:
    print(d["name"], d["description"][:80])
` + "```" + `
`
	return os.WriteFile(filepath.Join(outDir, "README_LANGCHAIN.md"), []byte(readme), 0o644)
}

func exportMCP(tools []*tooldef.ToolDraft, outDir string) error {
	var list []map[string]any
	for _, t := range tools {
		list = append(list, map[string]any{
			"name":        t.Metadata.Name,
			"description": t.Spec.Description,
			"inputSchema": t.Spec.InputSchema,
		})
	}
	return writeJSON(filepath.Join(outDir, "tools.json"), list)
}

func writeManifest(tools []*tooldef.ToolDraft, outDir string) error {
	m := tooldef.Manifest{
		GeneratedBy: toolsGeneratedBy(tools),
		ToolCount:   len(tools),
	}
	if len(tools) > 0 {
		m.SpecHash = tools[0].Metadata.Source.SpecHash
		m.SpecTitle = tools[0].Metadata.Source.SpecTitle
	}
	for _, t := range tools {
		m.Tools = append(m.Tools, tooldef.ManifestTool{
			Name:      t.Metadata.Name,
			Method:    t.Metadata.Source.Method,
			Path:      t.Metadata.Source.Path,
			RiskLevel: t.Spec.RiskLevel,
		})
	}
	return writeJSON(filepath.Join(outDir, "_manifest.json"), m)
}

func toolsGeneratedBy(tools []*tooldef.ToolDraft) string {
	if len(tools) == 0 {
		return ""
	}
	return tools[0].Spec.Annotations.GeneratedBy
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

// WriteImportArtifacts writes tool files + manifest for import command.
func WriteImportArtifacts(tools []*tooldef.ToolDraft, outDir, format string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	ext := ".yaml"
	if strings.EqualFold(format, "json") {
		ext = ".json"
	}
	for _, t := range tools {
		path := filepath.Join(outDir, t.Metadata.Name+ext)
		if err := tooldef.WriteFile(path, t, format); err != nil {
			return err
		}
	}
	return writeManifest(tools, outDir)
}

// LoadTools loads tools from a file or directory.
func LoadTools(path string) ([]*tooldef.ToolDraft, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return tooldef.LoadDir(path)
	}
	tool, err := tooldef.LoadFile(path)
	if err != nil {
		return nil, err
	}
	return []*tooldef.ToolDraft{tool}, nil
}

// DumpYAML helper for tests.
func DumpYAML(v any) ([]byte, error) {
	return yaml.Marshal(v)
}
