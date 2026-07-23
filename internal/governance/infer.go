package governance

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/legendnero/openapi-to-agent-tools/pkg/tooldef"
)

var riskPath = regexp.MustCompile(`(?i)(admin|payment|transfer|execute|command|refund|charge)`)

type Result struct {
	RiskLevel          tooldef.RiskLevel
	SideEffect         tooldef.SideEffect
	Idempotency        tooldef.Idempotency
	Confirmation       tooldef.Confirmation
	TimeoutMs          int
	RetryMaxAttempts   int
	CostCategory       string
	GovernanceReasons  []string
}

func Infer(method, path string) Result {
	m := strings.ToUpper(strings.TrimSpace(method))
	r := Result{
		TimeoutMs:        3000,
		RetryMaxAttempts: 2,
	}

	switch m {
	case "GET", "HEAD":
		r.RiskLevel = tooldef.RiskLow
		r.SideEffect = tooldef.SideRead
		r.Idempotency = tooldef.IdemSafe
		r.Confirmation = tooldef.ConfirmNever
		r.GovernanceReasons = append(r.GovernanceReasons, fmt.Sprintf("method %s → read/safe/low", m))
	case "OPTIONS":
		r.RiskLevel = tooldef.RiskLow
		r.SideEffect = tooldef.SideNone
		r.Idempotency = tooldef.IdemSafe
		r.Confirmation = tooldef.ConfirmNever
		r.GovernanceReasons = append(r.GovernanceReasons, "method OPTIONS → none/safe/low")
	case "PUT", "PATCH":
		r.RiskLevel = tooldef.RiskMedium
		r.SideEffect = tooldef.SideWrite
		r.Idempotency = tooldef.IdemIdempotent
		r.Confirmation = tooldef.ConfirmRecommended
		r.RetryMaxAttempts = 1
		r.GovernanceReasons = append(r.GovernanceReasons, fmt.Sprintf("method %s → write/idempotent/medium", m))
	case "POST":
		r.RiskLevel = tooldef.RiskMedium
		r.SideEffect = tooldef.SideWrite
		r.Idempotency = tooldef.IdemNonIdempotent
		r.Confirmation = tooldef.ConfirmRecommended
		r.RetryMaxAttempts = 1
		r.GovernanceReasons = append(r.GovernanceReasons, "method POST → write/non_idempotent/medium")
	case "DELETE":
		r.RiskLevel = tooldef.RiskHigh
		r.SideEffect = tooldef.SideDelete
		r.Idempotency = tooldef.IdemIdempotent
		r.Confirmation = tooldef.ConfirmRequired
		r.RetryMaxAttempts = 1
		r.GovernanceReasons = append(r.GovernanceReasons, "method DELETE → delete/high/required")
	default:
		r.RiskLevel = tooldef.RiskMedium
		r.SideEffect = tooldef.SideExecute
		r.Idempotency = tooldef.IdemUnknown
		r.Confirmation = tooldef.ConfirmRecommended
		r.RetryMaxAttempts = 1
		r.GovernanceReasons = append(r.GovernanceReasons, fmt.Sprintf("method %s → execute/unknown", m))
	}

	if riskPath.MatchString(path) {
		old := r.RiskLevel
		r.RiskLevel = raiseRisk(r.RiskLevel)
		r.Confirmation = raiseConfirm(r.Confirmation)
		r.GovernanceReasons = append(r.GovernanceReasons,
			fmt.Sprintf("path keyword match raised risk %s→%s", old, r.RiskLevel))
	}

	if r.SideEffect == tooldef.SideRead || r.SideEffect == tooldef.SideNone {
		r.CostCategory = "api_read"
	} else {
		r.CostCategory = "api_write"
	}
	return r
}

func raiseRisk(r tooldef.RiskLevel) tooldef.RiskLevel {
	switch r {
	case tooldef.RiskLow:
		return tooldef.RiskMedium
	case tooldef.RiskMedium:
		return tooldef.RiskHigh
	case tooldef.RiskHigh:
		return tooldef.RiskCritical
	default:
		return tooldef.RiskCritical
	}
}

func raiseConfirm(c tooldef.Confirmation) tooldef.Confirmation {
	switch c {
	case tooldef.ConfirmNever:
		return tooldef.ConfirmRecommended
	case tooldef.ConfirmRecommended:
		return tooldef.ConfirmRequired
	default:
		return tooldef.ConfirmRequired
	}
}
