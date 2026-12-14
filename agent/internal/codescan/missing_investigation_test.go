package codescan

import (
	"slices"
	"testing"
)

// A review disposition resolves its comparison's investigation, not the
// missing claim. Exercise the same disappearance with a repair origin.
func TestMissingInvestigationCredit(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		repair, reviewed, removal bool
		want                      string
	}{
		{"unreviewed", false, false, false, "held"},
		{"reviewed", false, true, false, "held"},
		{"reviewed with removal proof", false, true, true, "held"},
		{"actionable with removal proof", true, false, true, "accepted"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := loadPortableComparisonCoverage(t, "before"), loadPortableComparisonCoverage(t, "before")
			if !tc.repair {
				a.items[0].Action, a.items[0].Status = "investigate", "needs_review"
			}
			work := a.items[0]
			b.items = b.items[1:]
			h := matrixChain("final", a, b)
			if tc.removal {
				addMatrixBehavior(t, h, work, a.items[1].EntryID, 2, 2, true)
			}
			if tc.reviewed {
				pair, err := compareBound(verificationPair(h.req.Captures[0], h.req.Captures[1]), h.captures[0], h.captures[1], new(budget))
				if err != nil {
					t.Fatal(err)
				}
				key := dispositionKey{"investigation", work.WorkID, "", pair.ComparisonID, h.req.CaptureRefs[0], h.req.CaptureRefs[1]}
				h.proofs.dispositions[key] = verificationDisposition{Ref: "review"}
			}
			runMatrixChain(t, h, nil)
			i := slices.IndexFunc(h.result.History, func(row WorkHistory) bool { return row.WorkID == work.WorkID })
			if i < 0 || len(h.result.History[i].Observations) != 2 {
				t.Fatal("lost original work or observation")
			}
			row := h.result.History[i]
			obs := row.Observations[1]
			if row.State != tc.want || slices.Contains(obs.DispositionRefs, "review") != tc.reviewed {
				t.Fatalf("state=%s holds=%v dispositions=%v", row.State, obs.Holds, obs.DispositionRefs)
			}
			if tc.repair {
				if h.result.RepairsAccepted != 1 {
					t.Fatalf("accepted=%d", h.result.RepairsAccepted)
				}
				return
			}
			if h.result.RepairsAccepted != 0 || !hasComparisonCoverageHold(obs.Holds, "claim_missing") || len(h.result.Regressed) != 0 {
				t.Fatalf("accepted=%d holds=%v regressed=%v", h.result.RepairsAccepted, obs.Holds, h.result.Regressed)
			}
		})
	}
}
