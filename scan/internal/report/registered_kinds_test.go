package report

import (
	"reflect"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// TestRegisteredKindsHaveTheirOwnFinding: every kind that a family registers
// has a finding type, a title and summary, advice and a SARIF rule of its own.
// A kind that is missing in one of the switches silently gets what an unknown
// operation gets, or what another kind of its family gets. So the test compares
// with an unknown kind and with every other registered one.
func TestRegisteredKindsHaveTheirOwnFinding(t *testing.T) {
	unknown := analysis.CandidateUse{Kind: "no_such_candidate"}
	unknownFinding, unknownAdvice := describe(unknown), kindGuidance(unknown)
	unknownRule, _ := ruleIdentity(unknown)
	taken := map[string]string{}
	own := func(t *testing.T, kind, place, value string) {
		if other := taken[place+value]; other != "" {
			t.Errorf("kinds %s and %s share the %s %q; give each its own (finding_types.go, guidance.go, sarif.go, account_findings.go)", other, kind, place, value)
		}
		taken[place+value] = kind
	}
	for _, family := range analysispacks.Families() {
		for _, kind := range family.Kinds {
			t.Run(kind, func(t *testing.T) {
				set, listed := factsOfKind[kind]
				if !listed {
					t.Fatalf("family %s registers %s: add it to factsOfKind", family.Name, kind)
				}
				u := analysis.CandidateUse{Kind: kind}
				if set != nil {
					set(&u)
				}
				gaps := registeredKindGaps(u, unknownFinding, unknownAdvice, unknownRule, family.ObservationOnly)
				for _, gap := range gaps {
					t.Errorf("family %s, kind %s: %s", family.Name, kind, gap)
				}
				own(t, kind, "finding type", findingTypeIDs(u)[0])
				if !family.ObservationOnly {
					rule, _ := ruleIdentity(u)
					own(t, kind, "SARIF rule", rule)
					own(t, kind, "advice", kindGuidance(u).Title)
				}
			})
		}
	}
	// The unknown kind fails every check, so none of them is vacuous.
	if got := registeredKindGaps(unknown, unknownFinding, unknownAdvice, unknownRule, false); len(got) != 4 {
		t.Fatalf("an unknown kind must fail all four checks, failed: %q", got)
	}
}

// factsOfKind sets the one fact object of a kind, because some steps look at
// the facts and not at the kind. Kinds that carry none are listed with nil.
var factsOfKind = map[string]func(*analysis.CandidateUse){
	"sql_query_candidate":           nil,
	"nosql_query_candidate":         nil,
	"input_validation_candidate":    nil,
	"log_sink_candidate":            nil,
	"code_execution_candidate":      func(u *analysis.CandidateUse) { u.Code = &analysis.CodeFacts{} },
	"template_injection_candidate":  func(u *analysis.CandidateUse) { u.Code = &analysis.CodeFacts{} },
	"open_redirect_candidate":       func(u *analysis.CandidateUse) { u.Redirect = &analysis.RedirectFacts{} },
	"file_upload_candidate":         func(u *analysis.CandidateUse) { u.Upload = &analysis.UploadFacts{} },
	"xss_candidate":                 func(u *analysis.CandidateUse) { u.XSS = &analysis.XSSFacts{} },
	"command_execution_candidate":   func(u *analysis.CandidateUse) { u.Command = &analysis.CommandFacts{} },
	"path_traversal_candidate":      func(u *analysis.CandidateUse) { u.Path = &analysis.PathFacts{} },
	"ssrf_candidate":                func(u *analysis.CandidateUse) { u.Outbound = &analysis.OutboundFacts{} },
	"outbound_http_candidate":       func(u *analysis.CandidateUse) { u.Outbound = &analysis.OutboundFacts{} },
	analysis.PollutionKind:          func(u *analysis.CandidateUse) { u.Pollution = &analysis.PollutionFacts{} },
	analysis.DeserializationKind:    func(u *analysis.CandidateUse) { u.Deserialization = &analysis.DeserializationFacts{} },
	analysis.ExposureKind:           func(u *analysis.CandidateUse) { u.Exposure = &analysis.ExposureFacts{} },
	analysis.MassAssignmentKind:     func(u *analysis.CandidateUse) { u.MassAssignment = &analysis.MassAssignmentFacts{} },
	analysis.AuthorizationKind:      func(u *analysis.CandidateUse) { u.Authorization = &analysis.AuthorizationFacts{} },
	analysis.AccountEnumerationKind: func(u *analysis.CandidateUse) { u.Enumeration = &analysis.EnumerationFacts{} },
	analysis.RecoveryDeliveryKind:   func(u *analysis.CandidateUse) { u.Recovery = &analysis.RecoveryFacts{} },
	analysis.PasswordHashKind:       func(u *analysis.CandidateUse) { u.PasswordHash = &analysis.PasswordHashFacts{} },
	analysis.ConfigurationKind:      func(u *analysis.CandidateUse) { u.Configuration = &analysis.ConfigurationFacts{} },
}

// registeredKindGaps lists what a kind lacks. A family that only observes has
// no claim to advise on and shares the rule for unresolved uses.
func registeredKindGaps(u analysis.CandidateUse, unknown analysis.Finding, advice Guidance, rule string, observes bool) []string {
	var gaps []string
	ids := findingTypeIDs(u)
	if len(ids) == 0 || ids[0] == unknown.TypeIDs[0] {
		gaps = append(gaps, "no finding type of its own; add it to findingTypeIDs in finding_types.go")
	}
	for _, id := range ids {
		if f := findingTypesByID[id]; f.Label == "" || f.Description == "" || f.Interpretation == "" || f.Remediation == "" {
			gaps = append(gaps, "finding type "+id+" is not registered with label, description, interpretation and remediation")
		}
	}
	if f := describe(u); f.Title == unknown.Title && f.Summary == unknown.Summary && f.Protection == unknown.Protection {
		gaps = append(gaps, "the finding keeps the text of an unknown operation; add a describe step in findings.go")
	}
	if observes {
		return gaps
	}
	if reflect.DeepEqual(kindGuidance(u), advice) {
		gaps = append(gaps, "no advice of its own; add it to kindGuidance in guidance.go")
	}
	if got, _ := ruleIdentity(u); got == rule {
		gaps = append(gaps, "no SARIF rule of its own; add it to ruleIdentity in sarif.go")
	}
	return gaps
}
