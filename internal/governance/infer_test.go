package governance

import (
	"testing"

	"github.com/legendnero/openapi-to-agent-tools/pkg/tooldef"
)

func TestInferGET(t *testing.T) {
	r := Infer("GET", "/pets")
	if r.RiskLevel != tooldef.RiskLow || r.SideEffect != tooldef.SideRead {
		t.Fatalf("%+v", r)
	}
	if r.Confirmation != tooldef.ConfirmNever {
		t.Fatalf("confirm %s", r.Confirmation)
	}
}

func TestInferDELETE(t *testing.T) {
	r := Infer("DELETE", "/pets/{id}")
	if r.RiskLevel != tooldef.RiskHigh || r.SideEffect != tooldef.SideDelete {
		t.Fatalf("%+v", r)
	}
	if r.Confirmation != tooldef.ConfirmRequired {
		t.Fatalf("confirm %s", r.Confirmation)
	}
}

func TestInferPaymentRaisesRisk(t *testing.T) {
	r := Infer("POST", "/v1/payments/charge")
	if r.RiskLevel != tooldef.RiskHigh {
		t.Fatalf("expected high, got %s reasons=%v", r.RiskLevel, r.GovernanceReasons)
	}
	if r.Confirmation != tooldef.ConfirmRequired {
		t.Fatalf("confirm %s", r.Confirmation)
	}
}

func TestInferAdminDELETECritical(t *testing.T) {
	r := Infer("DELETE", "/admin/users/{id}")
	if r.RiskLevel != tooldef.RiskCritical {
		t.Fatalf("expected critical, got %s", r.RiskLevel)
	}
}
