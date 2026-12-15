package codescan

import (
	"strings"
	"testing"
)

func TestLoggingPolicyComparison(t *testing.T) {
	id := "logging-privacy:sample"
	pin := loggingPin{ID: id, SHA256: strings.Repeat("a", 64), Selector: loggingSelector{Kind: "http", Method: "POST", Path: "/login", RegistrationFile: "app.js"}}
	left := ScopePolicy{CheckIDs: []string{id}, LoggingPrivacy: []loggingPin{pin}}
	if !validLoggingPins(left) || !sameCoverageChecks(left, left) {
		t.Fatal("valid identical pins rejected")
	}
	for _, change := range []func(*loggingPin){func(p *loggingPin) { p.SHA256 = strings.Repeat("b", 64) }, func(p *loggingPin) { p.Selector.Method = "GET" }} {
		right := left
		right.LoggingPrivacy = []loggingPin{pin}
		change(&right.LoggingPrivacy[0])
		if !validLoggingPins(right) || sameCoverageChecks(left, right) {
			t.Fatal("policy drift did not hold comparison")
		}
	}
	if validLoggingPins(ScopePolicy{CheckIDs: left.CheckIDs}) || validLoggingPins(ScopePolicy{LoggingPrivacy: left.LoggingPrivacy}) {
		t.Fatal("missing reciprocal pin accepted")
	}
}
