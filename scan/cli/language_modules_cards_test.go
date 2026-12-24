package cli

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Derive membership from the recorded operations, without requiring the
// language reader to have found all of the calls in the source manifest.
// These fixtures have no included pages or settings.
func checkModuleCards(t *testing.T, r *analysis.AnalysisReport) {
	t.Helper()
	s := r.SharedCode
	rebuilt := analysis.SharedCode(r)
	if s == nil || !reflect.DeepEqual(s.Cards, rebuilt.Cards) || !reflect.DeepEqual(s.Places, rebuilt.Places) {
		t.Fatal("saved and computed cards or places differ")
	}
	status := map[string]string{}
	for _, f := range r.Findings {
		status[f.UseID] = f.Status
	}
	callers := map[string]map[string]bool{}
	groups := map[string][]analysis.CandidateUse{}
	for _, u := range r.Uses {
		if _, ok := analysis.OperationOf(&u); !ok || status[u.ID] == "" {
			continue
		}
		key := u.FunctionID
		if key == "" {
			key = fmt.Sprint(u.Sink.Span)
		}
		if callers[key] == nil {
			callers[key] = map[string]bool{}
		}
		callers[key][u.EntryID] = true
		groups[key] = append(groups[key], u)
	}
	var want, got []moduleFact
	for key, uses := range groups {
		if len(callers[key]) < 2 {
			continue
		}
		want = append(want, moduleFact{"card", key})
		for _, u := range uses {
			want = append(want, moduleFact{key + " " + fmt.Sprint(u.Sink.Span) + " " + u.EntryID, u.ID + " " + status[u.ID]})
		}
	}
	places := map[string]analysis.SharedPlace{}
	for _, p := range s.Places {
		if p.Role == analysis.SharedRoleOperation {
			places[p.ID] = p
		}
	}
	for _, card := range s.Cards {
		key := card.FunctionID
		if key == "" && len(card.PlaceIDs) == 1 {
			key = fmt.Sprint(places[card.PlaceIDs[0]].Location)
		}
		got = append(got, moduleFact{"card", key})
		for _, id := range card.PlaceIDs {
			p, ok := places[id]
			if !ok {
				t.Fatalf("missing or repeated place %s", id)
			}
			delete(places, id)
			if p.Counts != analysis.SharedCountsOf(p.Entries, status) {
				t.Errorf("counts at %v", p.Location)
			}
			seen := map[string]bool{}
			for _, e := range p.Entries {
				if seen[e.EntryID] {
					t.Errorf("duplicate caller at %v", p.Location)
				}
				seen[e.EntryID] = true
				var results []string
				for _, use := range e.UseIDs {
					results = append(results, status[use])
					got = append(got, moduleFact{key + " " + fmt.Sprint(p.Location) + " " + e.EntryID, use + " " + status[use]})
				}
				slices.Sort(results)
				if !slices.Equal(slices.Compact(results), e.Statuses) {
					t.Errorf("caller outcomes at %v", p.Location)
				}
			}
		}
	}
	if diff := moduleDifferences(want, got); len(diff) > 0 || len(places) > 0 {
		t.Errorf("card disagreement %v, %d unlisted operations", diff, len(places))
	}
}
