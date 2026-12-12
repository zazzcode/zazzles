package comparison

import (
	"errors"
	"slices"

	"github.com/zazzcode/zazzles/agent/internal/intake"
)

// Validate rechecks a signed receipt without reopening application files on replay.
// The verifier attests to the original public Audit invocation and detail bytes.
func (r Result) Validate(feed Context, keys []string, projects []intake.Project, final bool) error {
	if r.Schema != receiptSchema || !r.Qualified || len(r.Holds) != 0 || !slices.Equal(keys, r.Cleared) || r.Context == nil || *r.Context != feed ||
		!validDigest(feed.FeedFixtureSHA256) || feed.FeedFixture == "" || !validID(r.BeforeID, "s-") || !validID(r.AfterID, "s-") || !validID(r.ObjectiveID, "o-") ||
		!validDigest(r.WholeDetailSHA256) || r.WholeTransitions.New != 0 || r.WholeTransitions.Inconclusive != 0 || final && r.WholeTransitions.Remaining != 0 {
		return errors.New("unqualified source, identity or advisory outcome")
	}
	if len(coverageHolds(r.Coverage)) != 0 {
		return errors.New("incomplete source or detector coverage")
	}
	if _, err := coverageIdentity(r.Coverage); err != nil {
		return err
	}
	actual := r.ComparisonID
	r.ComparisonID = ""
	body, err := canonicalJSON(r)
	if err != nil || actual != "ac-"+framedHash(receiptSchema+" receipt", body) {
		return errors.New("altered Audit receipt")
	}
	matches := func(ids []string, id string) bool {
		o, err := Bounded(projects, r.BeforeID, ids)
		if err != nil {
			return false
		}
		pin, err := o.pin()
		return err == nil && pin.ObjectiveID == id
	}
	if !matches(keys, r.ObjectiveID) {
		return errors.New("wrong baseline objective")
	}
	var union []string
	seen := map[string]bool{}
	for _, part := range r.Parts {
		if !validID(part.ComparisonID, "x-") || !validID(part.ObjectiveID, "o-") || !validDigest(part.DetailSHA256) || part.DetailCount < 1 || len(part.Targets) == 0 || part.Verdict != "met_in_compared_state" || seen[part.ObjectiveID] {
			return errors.New("incomplete child receipt")
		}
		seen[part.ObjectiveID] = true
		first := len(union)
		for _, t := range part.Targets {
			if t.Outcome != "cleared" || !validID(t.RowID, "r-") {
				return errors.New("uncleared child")
			}
			union = append(union, t.Key)
		}
		if !matches(union[first:], part.ObjectiveID) {
			return errors.New("wrong child objective")
		}
	}
	slices.Sort(union)
	if !slices.Equal(union, keys) || len(union) == 0 {
		return errors.New("child targets differ from signed objective")
	}
	return nil
}
