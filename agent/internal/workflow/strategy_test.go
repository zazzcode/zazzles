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
		{"day ends at midnight", auditPackageHealth{LastPublished: "2026-12-13T00:00:00Z"}, "unknown", false},
		{"future release", auditPackageHealth{LastPublished: "2027-01-01T00:00:00Z", NoRecentRelease: true}, "unknown", false},
		{"conflicting summary", auditPackageHealth{LastPublished: "2025-12-12T00:00:00Z"}, "unknown", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			date := asOf
			if tt.name == "day ends at midnight" {
				date = "2026-12-12"
			}
			hint := strategySignal(Scope{Project: "root", Evidence: testDigest("report")}, lib, tt.health, date)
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

func TestCompareAlternativeTrialsOnSameBase(t *testing.T) {
	s := fixture(t)
	s.plan("templates", "replace")
	s.ok("lead", "refactor", "templates", Refactor{Impact: "public-api", Evidence: testDigest("callers change")})
	minimum := trial("replace")
	s.ok("verifier", "trial", "templates", minimum)
	latest := minimum
	latest.Inputs, latest.Evidence, latest.Candidate = testDigest("latest inputs"), testDigest("latest evidence"), testDigest("latest candidate")
	s.ok("verifier", "trial", "templates", latest)
	s.ok("lead", "choose-trial", "templates", TrialChoice{Evidence: minimum.Evidence, Reason: "candidate needed a smaller supported runtime change"})
	if item := s.state.Items["templates"]; item.Trial == nil || item.Trial.Candidate != minimum.Candidate {
		t.Fatal("could not reselect an earlier qualified alternative")
	}
	for _, item := range s.state.Report().Items {
		if item.Item.ID == "templates" && len(item.Alternatives) != 2 {
			t.Fatal("lost comparable alternative receipts")
		}
	}
}
