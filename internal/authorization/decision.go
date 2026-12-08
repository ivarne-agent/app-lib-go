package authorization

import (
	"encoding/json"
	"strconv"
	"strings"
)

// Decision is the app's verdict on one request, after the obligation check.
// It is the Go form of Altinn.Common.PEP EnforcementResult.
type Decision struct {
	// Authorized is true only for a single result that is "Permit" and whose minimum authentication level
	// obligation, if any, is met by the caller.
	Authorized bool
	// RequiredAuthenticationLevel is set when the PDP permitted but the caller's authentication level is below the
	// obligation. It is the level as the PDP wrote it, for example "3". Empty otherwise.
	RequiredAuthenticationLevel string
}

// FailedObligations is EnforcementResult.FailedObligations: nil unless the denial was caused by the authentication
// level obligation.
func (d Decision) FailedObligations() map[string]string {
	if d.RequiredAuthenticationLevel == "" {
		return nil
	}
	return map[string]string{requiredLevelKey: d.RequiredAuthenticationLevel}
}

// ForbiddenBody is the JSON body of the 403 the .NET controllers send for a denied decision:
// {"RequiredAuthenticationLevel":"3"} when the level obligation failed, and ok=false (no body) otherwise.
// The frontend starts the step-up login when the body has RequiredAuthenticationLevel
// (frontend src/utils/maybeAuthenticationRedirect.ts). The key is PascalCase and the value a string, because .NET
// serialises Dictionary<string,string> without a key naming policy.
func (d Decision) ForbiddenBody() (body []byte, ok bool) {
	if d.RequiredAuthenticationLevel == "" {
		return nil, false
	}
	body, _ = json.Marshal(d.FailedObligations())
	return body, true
}

// Evaluate is DecisionHelper.ValidatePdpDecisionDetailed: exactly one result is required, it must be "Permit"
// (exact, case-sensitive) and the authentication level obligations must be met.
func Evaluate(results []Result, claims []Claim) Decision {
	if len(results) != 1 {
		return Decision{}
	}
	d, _ := evaluateResult(results[0], claims)
	return d
}

// EvaluateResult is DecisionHelper.ValidateDecisionResultDetailed for one result of a multi decision response.
func EvaluateResult(result Result, claims []Claim) Decision {
	d, _ := evaluateResult(result, claims)
	return d
}

func evaluateResult(r Result, claims []Claim) (Decision, bool) {
	if r.Decision != decisionPermit {
		return Decision{}, false
	}
	if required, ok := checkAuthenticationLevel(r, claims); !ok {
		return Decision{RequiredAuthenticationLevel: required}, false
	}
	return Decision{Authorized: true}, true
}

// checkAuthenticationLevel is DecisionHelper.ValidateAuthenticationLevelObligations. It returns the level the caller
// failed to meet when ok is false.
//
// The user's level is the "urn:altinn:authlevel" claim (missing counts as 0). A caller with an "urn:altinn:org"
// claim may satisfy the -org obligation instead. A system user counts as level 3 against the -systemuser
// obligation. Both only relax the general obligation; they never tighten it.
func checkAuthenticationLevel(r Result, claims []Claim) (required string, ok bool) {
	min := findObligation(obligationMinLevel, r.Obligations)
	if min == nil {
		return "", true
	}
	required = min.Value
	minLevel, valid := parseLevel(min.Value)
	if !valid {
		return required, false
	}
	level := toInt(claimLevel(claims))
	if level >= minLevel {
		return "", true
	}

	if _, isOrg := ClaimValue(claims, claimOrg); isOrg {
		if orgObl := findObligation(obligationMinLevelOrg, r.Obligations); orgObl != nil {
			orgLevel, valid := parseLevel(orgObl.Value)
			if !valid {
				return orgObl.Value, false
			}
			if level >= orgLevel {
				return "", true
			}
			required = orgObl.Value
		}
	}

	if IsSystemUser(claims) {
		if sysObl := findObligation(obligationMinLevelSys, r.Obligations); sysObl != nil {
			sysLevel, valid := parseLevel(sysObl.Value)
			if !valid {
				return sysObl.Value, false
			}
			if sysLevel <= systemUserLevel || minLevel <= systemUserLevel {
				return "", true
			}
			required = sysObl.Value
		}
	}
	return required, false
}

// parseLevel reads an obligation value, which must be a plain non-negative integer.
//
// Deliberate difference from .NET: Convert.ToInt32 throws on text such as "abc", "" or "3.0", so the .NET caller
// fails the request with an exception, while it accepts "-1" and "+3". Here every such value denies the request
// (the obligation value is reported as the required level), so a malformed policy can never permit a caller.
func parseLevel(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if s == "" || strings.Trim(s, "0123456789") != "" {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	return n, err == nil
}

func claimLevel(claims []Claim) string {
	v, _ := ClaimValue(claims, claimAuthLevel)
	return v
}

// toInt reads the caller's level claim; unparsable text counts as 0, the restrictive side.
func toInt(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return n
}

// findObligation is DecisionHelper.GetObligation: the first assignment of the category in any obligation.
func findObligation(category string, obligations []Obligation) *AttributeAssignment {
	for _, o := range obligations {
		for i := range o.AttributeAssignment {
			if o.AttributeAssignment[i].Category == category {
				return &o.AttributeAssignment[i]
			}
		}
	}
	return nil
}

// EvaluateMulti is MultiDecisionHelper.ValidatePdpMultiDecision. actions maps each requested action to false; every
// result that is Permit and passes the level obligation marks the actions echoed in its categories as true. Like
// .NET it also adds echoed actions that were not requested.
func EvaluateMulti(actions map[string]bool, results []Result, claims []Claim) map[string]bool {
	for _, r := range results {
		if _, ok := evaluateResult(r, claims); !ok {
			continue
		}
		for _, c := range r.Category {
			for _, a := range c.Attribute {
				if a.AttributeID == attrActionID && a.Value != nil {
					actions[*a.Value] = true
				}
			}
		}
	}
	return actions
}
