package tooldef

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

func Encode(tool *ToolDraft, format string) ([]byte, error) {
	switch strings.ToLower(format) {
	case "json":
		return json.MarshalIndent(tool, "", "  ")
	case "yaml", "yml", "":
		return yaml.Marshal(tool)
	default:
		return nil, fmt.Errorf("unsupported format: %s", format)
	}
}

func Decode(data []byte) (*ToolDraft, error) {
	var tool ToolDraft
	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, "{") {
		if err := json.Unmarshal(data, &tool); err != nil {
			return nil, err
		}
		return &tool, nil
	}
	if err := yaml.Unmarshal(data, &tool); err != nil {
		return nil, err
	}
	return &tool, nil
}

func LoadFile(path string) (*ToolDraft, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Decode(data)
}

func WriteFile(path string, tool *ToolDraft, format string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := Encode(tool, format)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func LoadDir(dir string) ([]*ToolDraft, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var tools []*ToolDraft
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if name == "_manifest.json" || name == "_manifest.yaml" {
			continue
		}
		ext := strings.ToLower(filepath.Ext(name))
		if ext != ".yaml" && ext != ".yml" && ext != ".json" {
			continue
		}
		tool, err := LoadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		tools = append(tools, tool)
	}
	return tools, nil
}
