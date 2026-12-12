package workflow

import "testing"

func TestStrategyUsesAuditPublicationEvidence(t *testing.T) {
	const asOf = "2026-12-12T00:00:00Z"
	lib := auditLibrary{Name: "renderer", Version: "1.0.0"}
	for _, tt := range []struct {
		name        string
		health      auditPackageHealth
		state       string
		replacement bool
	}{
		{"exactly one year", auditPackageHealth{LastPublished: "2025-12-12T00:00:00Z", NoRecentRelease: true}, "no_recent_release", true},
		{"364 days", auditPackageHealth{LastPublished: "2025-12-13T00:00:00Z"}, "recent_release", false},
		{"old installed version recent package", auditPackageHealth{Published: "2023-12-12T00:00:00Z", LastPublished: "2026-04-12T00:00:00Z"}, "recent_release", false},
		{"old installed version missing package evidence", auditPackageHealth{Published: "2023-12-12T00:00:00Z"}, "unknown", false},
		{"future release", auditPackageHealth{LastPublished: "2027-01-01T00:00:00Z", NoRecentRelease: true}, "unknown", false},
		{"conflicting summary", auditPackageHealth{LastPublished: "2025-12-12T00:00:00Z"}, "unknown", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			hint := strategySignal(Scope{Project: "root", Evidence: testDigest("report")}, lib, tt.health, asOf)
			if hint.ReleaseActivity != tt.state || hint.ConsiderReplacement != tt.replacement {
				t.Fatalf("got %+v", hint)
			}
		})
	}
}

func TestUnknownRouteAndTrialDiscoveredMigration(t *testing.T) {
	s := fixture(t)
	s.input.Findings[1].Routes = []string{"replacement"}
	if _, err := Replay(s.input, nil); err == nil {
		t.Fatal("accepted a route without a strategy classification")
	}
	// The fixture itself remains on its original signed genesis.
	s = fixture(t)
	s.plan("parser", "upgrade")
	t1 := trial("upgrade")
	t1.Passed, t1.Candidate, t1.Failure = false, "", "caller uses removed function"
	t1.Change = &Refactor{Impact: "public-api", Evidence: testDigest("caller investigation")}
	s.ok("verifier", "trial", "parser", t1)
	item := s.state.Items["parser"]
	if item.Disposition != "open" || !item.Refactor || len(item.Tasks) != 3 {
		t.Fatalf("trial diagnosis failed to open its own migration work: %+v", item)
	}
}
