package evidence

import (
	"os"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// completeInput is an npm run with computed copies, accepted passes, the native report and
// every requested enrichment source answered: nothing a rerun could add.
func completeInput(t *testing.T, scope string) Input {
	t.Helper()
	native, err := os.ReadFile("../../testdata/evidence/units/npm/all.json")
	if err != nil {
		t.Fatal(err)
	}
	passes := []Pass{{Scope: "all", Exit: 1, SHA256: "a"}, {Scope: "prod", Exit: 1, SHA256: "p"}}
	if scope == "prod" {
		passes = passes[1:]
	}
	in := runInput([]model.Project{npmProject("audited", "", library("x", "prod", advisory("npm-advisory:1", status("fetched"))))}, passes)
	in.Findings.Scope, in.Findings.AdvisoryDetails = scope, "enabled"
	in.Copies = []facts.ProjectCopies{{Dir: ".", Ecosystem: "npm", Status: "computed", Copies: []facts.Copy{copyAt("node_modules/x", 1, 1)}}}
	in.RawPass = func(int, string) ([]byte, error) { return native, nil }
	return in
}

func TestEvidenceComplete(t *testing.T) {
	for _, scope := range []string{"all", "prod"} {
		t.Run("nothing actionable, scope "+scope, func(t *testing.T) {
			e, err := Build(completeInput(t, scope))
			if err != nil {
				t.Fatal(err)
			}
			if !e.Complete {
				t.Fatalf("incomplete: limits %v, sources %+v, unknown %+v", e.Limits, e.Sources, e.Exposure.Scopes.Unknown)
			}
			// The informational limits and by-design nulls are present and leave it complete.
			for _, limit := range []string{"single_detector", "response_not_captured:osv"} {
				if !slices.Contains(e.Limits, limit) {
					t.Errorf("limits %v lack %s", e.Limits, limit)
				}
			}
			if scope == "prod" && !slices.Contains(e.Limits, "scope_not_audited:dev") {
				t.Errorf("prod run limits %v", e.Limits)
			}
			if r := e.Exposure.Scopes.Unknown.AffectedRecords; scope == "all" && deref(r.Reason) != reasonRecordScope {
				t.Errorf("unknown records %+v, want null with record_scope_not_tracked", r)
			}
		})
	}
	t.Run("each limit code", func(t *testing.T) {
		base, err := Build(completeInput(t, "all"))
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			limit    string
			complete bool
		}{
			{"single_detector", true},
			{"response_not_captured:nvd", true},
			{"scope_not_audited:dev", true},
			{"copies_not_computed:.", false},
			{"locations_record_precision:.", false},
			{"locations_cap", false},
			{"section_cut:locations", false},
			{"osv_ranges_absent", false},
			{"excluded_lock:.:packages/a", false},
			{"legacy_bundle:raw/run.json", false},
			{"units_cap", false},
			{"side_evidence_unavailable:after", false},
		} {
			e := base
			e.Limits = append(slices.Clone(base.Limits), tc.limit)
			if got := e.complete(); got != tc.complete {
				t.Errorf("%s: complete %v, want %v", tc.limit, got, tc.complete)
			}
		}
	})
	t.Run("each null reason", func(t *testing.T) {
		base, err := Build(completeInput(t, "all"))
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			reason   string
			complete bool
		}{
			{reasonRecordScope, true},
			{reasonScopeNotAudited, true},
			{reasonDetector, false},
			{reasonCopies, false},
		} {
			e := base
			e.Exposure.Scopes.Dev.AffectedRecords = Count{Reason: text(tc.reason), ProjectsTotal: 1}
			if got := e.complete(); got != tc.complete {
				t.Errorf("count null with %s: complete %v, want %v", tc.reason, got, tc.complete)
			}
		}
		e := base
		e.Exposure.Native = []Native{{Project: ".", Tool: "npm", Reason: text("native_total_absent")}}
		if e.complete() {
			t.Error("complete with an absent native total")
		}
	})
	t.Run("actionable cases stay incomplete", func(t *testing.T) {
		for name, change := range map[string]func(*Input){
			"offline enrichment": func(in *Input) { in.Findings.AdvisoryDetails = "offline" },
			"no copies":          func(in *Input) { in.Copies = nil },
			"unstable capture":   func(in *Input) { in.Run.Capture = &Capture{InputsStable: false} },
			"legacy bundle":      func(in *Input) { in.Run = nil },
		} {
			in := completeInput(t, "all")
			change(&in)
			e, err := Build(in)
			if err != nil {
				t.Fatal(err)
			}
			if e.Complete {
				t.Errorf("%s: complete", name)
			}
		}
	})
	t.Run("comparison over complete sides", func(t *testing.T) {
		side, err := Build(completeInput(t, "all"))
		if err != nil {
			t.Fatal(err)
		}
		if doc := NewComparisonEvidence("pair", nil, &side, &side); !doc.Complete {
			t.Errorf("pair over complete sides is incomplete: limits %v", doc.Limits)
		}
		if doc := NewComparisonEvidence("pair", []ComparisonView{{UnitsOmitted: 1}}, &side, &side); doc.Complete {
			t.Error("pair with units_cap is complete")
		}
		if doc := NewComparisonEvidence("pair", nil, &side, nil); doc.Complete {
			t.Error("pair without the after evidence is complete")
		}
	})
}
