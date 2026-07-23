package tooldef

import (
	"testing"
)

func TestRoundTripYAMLJSON(t *testing.T) {
	orig := &ToolDraft{
		APIVersion: APIVersion,
		Kind:       KindDraft,
		Metadata: Metadata{
			Name:    "crm.customer.lookup",
			Version: "0.1.0",
			Source: Source{
				Type:     "openapi",
				SpecHash: "sha256:abc",
				Method:   "GET",
				Path:     "/customers/{customer_id}",
			},
		},
		Spec: Spec{
			Description:  "lookup",
			InputSchema:  map[string]any{"type": "object"},
			OutputSchema: map[string]any{"type": "object"},
			RiskLevel:    RiskLow,
			SideEffect:   SideRead,
			Idempotency:  IdemSafe,
			Confirmation: ConfirmNever,
			TimeoutMs:    3000,
			Permissions:  []string{},
			DataClassification: DataClassification{
				Input:  "unknown",
				Output: "unknown",
			},
			CostTags: CostTags{Category: "api_read"},
			Annotations: Annotations{
				GeneratedBy: "o2t@0.1.0",
			},
		},
	}

	y, err := Encode(orig, "yaml")
	if err != nil {
		t.Fatal(err)
	}
	back, err := Decode(y)
	if err != nil {
		t.Fatal(err)
	}
	if back.Metadata.Name != orig.Metadata.Name {
		t.Fatalf("name mismatch: %s", back.Metadata.Name)
	}

	j, err := Encode(orig, "json")
	if err != nil {
		t.Fatal(err)
	}
	back2, err := Decode(j)
	if err != nil {
		t.Fatal(err)
	}
	if back2.Spec.RiskLevel != RiskLow {
		t.Fatalf("risk: %s", back2.Spec.RiskLevel)
	}
}
