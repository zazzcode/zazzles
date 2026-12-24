package cli

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestLanguageModuleCardCounts(t *testing.T) {
	cases := readModuleCases(t, "B-py", []string{"B1a", "B1b", "B2a", "B2b", "B3a", "B3b", "B4a", "B4b"})
	r := scanModule(t, cases[2], false)
	status := moduleStatuses(r)
	counts := moduleOperationCounts(r.Uses, status)
	want := map[string]analysis.SharedPlaceCounts{
		"store.py:4": {Entries: 2, EntriesToRepair: 2, PoorPractice: 2},
		"store.py:6": {Entries: 1, EntriesToRepair: 1, PoorPractice: 1},
	}
	for _, p := range r.SharedCode.Places {
		if p.Role != analysis.SharedRoleOperation {
			continue
		}
		loc := moduleAt(p.Location)
		if got := counts[p.Location]; got != want[loc] {
			t.Errorf("%s: calculated %+v, want %+v", loc, got, want[loc])
		}
		if err := moduleCountError(p, counts); err != nil {
			t.Error(err)
		}
		for _, u := range r.Uses {
			if u.Sink.Span == p.Location {
				status[u.ID+"-extra"] = status[u.ID]
				u.ID += "-extra"
				extra := want[loc]
				extra.PoorPractice++
				if got := moduleOperationCounts(append(slices.Clone(r.Uses), u), status)[p.Location]; got != extra {
					t.Errorf("%s: extra use by the same caller got %+v, want %+v", loc, got, extra)
				}
				break
			}
		}
		delete(want, loc)
		p.Counts.PoorPractice++
		if moduleCountError(p, counts) == nil {
			t.Errorf("%s: accepted a changed count", loc)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing operations %v", want)
	}
}

func moduleStatuses(r *analysis.AnalysisReport) map[string]string {
	status := map[string]string{}
	for _, f := range r.Findings {
		status[f.UseID] = f.Status
	}
	return status
}

func moduleCountError(p analysis.SharedPlace, counts map[analysis.Span]analysis.SharedPlaceCounts) error {
	if want := counts[p.Location]; p.Counts != want {
		return fmt.Errorf("counts at %v: got %+v, want %+v", p.Location, p.Counts, want)
	}
	return nil
}

func moduleOperationCounts(uses []analysis.CandidateUse, status map[string]string) map[analysis.Span]analysis.SharedPlaceCounts {
	type caller struct {
		span  analysis.Span
		entry string
	}
	entries, repairs := map[caller]bool{}, map[caller]bool{}
	counts := map[analysis.Span]analysis.SharedPlaceCounts{}
	for _, u := range uses {
		outcome, _, ok := scanmeaning.FinalStatus(status[u.ID])
		if !ok {
			continue
		}
		span := u.Sink.Span
		key := caller{span, u.EntryID}
		c := counts[span]
		if !entries[key] {
			c.Entries++
			entries[key] = true
		}
		if outcome.Repair() && !repairs[key] {
			c.EntriesToRepair++
			repairs[key] = true
		}
		switch outcome {
		case scanmeaning.OutcomeConfirmed:
			c.Vulnerable++
		case scanmeaning.OutcomeExposed:
			c.Exposed++
		case scanmeaning.OutcomePoorPractice:
			c.PoorPractice++
		case scanmeaning.OutcomeReview:
			c.Review++
		case scanmeaning.OutcomeProtected:
			c.Protected++
		case scanmeaning.OutcomeNotApplicable:
			c.NotApplicable++
		}
		counts[span] = c
	}
	return counts
}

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
	status := moduleStatuses(r)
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
		counts := moduleOperationCounts(groups[key], status)
		for _, id := range card.PlaceIDs {
			p, ok := places[id]
			if !ok {
				t.Fatalf("missing or repeated place %s", id)
			}
			delete(places, id)
			if err := moduleCountError(p, counts); err != nil {
				t.Error(err)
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
