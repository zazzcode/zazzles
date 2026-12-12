package evidence

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/compare"
)

// Clearance claim values and the closed list of reasons a claim is only partial.
const (
	claimComplete      = "complete_for_scope"
	claimPartial       = "partial"
	claimNone          = "none"
	claimNoAssociation = "no_baseline_association"

	claimLiveFeed          = "live_feed_basis"
	claimBeforePredicate   = "before_predicate_clears"
	claimRemaining         = "remaining_transitions"
	claimNew               = "new_transitions"
	claimInconclusive      = "inconclusive_transitions"
	claimBindingNotBound   = "binding_not_bound"
	claimDetectionPartial  = "detection_incomplete"
	claimStatusPartial     = "status_partial"
	claimGraphChangeOnly   = "graph_change_only"
	claimNoAssociationText = "no original association available to verify"

	scopeWhole     = "whole"
	scopeObjective = "objective"
)

// clearanceClaim states the strongest claim the comparison supports for its scope (§4.6). It
// reads the comparator's tallies, rows and coverage; it adds no clearing basis.
func clearanceClaim(in ComparisonInput, deltas []ProjectDelta) ClearanceClaim {
	s := in.Result.Summary
	c := ClearanceClaim{Scope: scopeWhole, Reasons: []string{}}
	t := s.Counts.Transitions.Whole
	affected := baselineAffected(s.Counts.Copy.Whole, s.Counts.Record.Whole)
	if s.ObjectiveID != nil && s.Counts.Transitions.Selected != nil {
		c.Scope, t = scopeObjective, *s.Counts.Transitions.Selected
		affected = baselineAffected(s.Counts.Copy.Selected, s.Counts.Record.Selected)
	}
	switch {
	case affected == 0:
		c.Value, c.Statement = claimNoAssociation, optional(claimNoAssociationText)
		return c
	case t.Cleared == 0:
		c.Value = claimNone
		if graphChanged(deltas, s.MovementCounts) {
			c.Reasons = append(c.Reasons, claimGraphChangeOnly)
		}
		return c
	}
	if !in.Pair.Frozen {
		c.Reasons = append(c.Reasons, claimLiveFeed)
	}
	for _, r := range in.Result.Rows {
		if r.Kind == compare.KindAdvisory && r.Outcome == compare.OutcomeCleared && strings.HasSuffix(r.MatchBasis, compare.BasisSuffixBeforePredicate) &&
			(c.Scope == scopeWhole || r.Association == compare.AssocObjective) {
			c.Reasons = append(c.Reasons, claimBeforePredicate)
			break
		}
	}
	for _, x := range []struct {
		n      int
		reason string
	}{{t.Remaining, claimRemaining}, {t.New, claimNew}, {t.Inconclusive, claimInconclusive}} {
		if x.n > 0 {
			c.Reasons = append(c.Reasons, x.reason)
		}
	}
	if s.Binding.Status != compare.BindingBound {
		c.Reasons = append(c.Reasons, claimBindingNotBound)
	}
	for _, cov := range s.Coverage {
		if cov.Dimension == "detection" && cov.Status != "complete" {
			c.Reasons = append(c.Reasons, claimDetectionPartial)
		}
	}
	if s.Status != "complete" {
		c.Reasons = append(c.Reasons, claimStatusPartial)
	}
	slices.Sort(c.Reasons)
	if len(c.Reasons) == 0 {
		c.Value = claimComplete
	} else {
		c.Value = claimPartial
	}
	return c
}

// baselineAffected adds the before-affected units of the copy and record tallies: two disjoint
// sets of projects, used only to tell zero from non-zero.
func baselineAffected(tallies ...*compare.Tally) int {
	n := 0
	for _, t := range tallies {
		if t != nil {
			n += t.BeforeAffected
		}
	}
	return n
}

// Source disagreement codes.
const (
	reasonSameLockClaims = "same_lock_claims_differ"
	recoveryReplay       = "replay_on_frozen_snapshot"
	recoveryPreserve     = "preserve_both_observations"
	sameLockAffected     = "affected"
	sameLockNotReported  = "not_reported"
	sameLockUnknown      = "unknown"
)

// sourceDisagreement lists, for each project whose lock digests are equal, the unit and
// advisory tuples whose affected claim differs between the sides. It never states agreement.
func sourceDisagreement(in ComparisonInput) SourceDisagreement {
	sd := SourceDisagreement{IdenticalLockProjects: []string{}, Rows: []SameLockRow{}, SourcesDiffer: []SourcesDiffer{},
		LinkedDisagreements: []string{}}
	locks := map[string][2]*compare.Project{}
	for i, side := range []*compare.Side{in.Pair.Before, in.Pair.After} {
		for j := range side.Projects {
			p := &side.Projects[j]
			key := compare.ProjectKey(p.Dir, p.Ecosystem)
			entry := locks[key]
			entry[i] = p
			locks[key] = entry
		}
	}
	identical := map[string]bool{}
	for _, key := range slices.Sorted(maps.Keys(locks)) {
		p := locks[key]
		if p[0] != nil && p[1] != nil && p[0].Lock != nil && p[1].Lock != nil && p[0].Lock.SHA256 == p[1].Lock.SHA256 {
			identical[key] = true
			sd.IdenticalLockProjects = append(sd.IdenticalLockProjects, key)
		}
	}
	withRows := map[string]bool{}
	for _, c := range in.Delta.Correspondences() {
		if !identical[c.Project] {
			continue
		}
		for _, row := range sameLockRows(c) {
			sd.Rows = append(sd.Rows, row)
			withRows[c.Project] = true
		}
	}
	slices.SortStableFunc(sd.Rows, func(a, b SameLockRow) int {
		return cmp.Or(cmp.Compare(a.Project, b.Project), cmp.Compare(a.Package, b.Package), cmp.Compare(a.Unit, b.Unit),
			cmp.Compare(a.Advisory, b.Advisory))
	})
	for _, key := range slices.Sorted(maps.Keys(withRows)) {
		p := locks[key]
		sd.SourcesDiffer = append(sd.SourcesDiffer, SourcesDiffer{Project: key,
			Before: sourceFacts(p[0], in.Before.Evidence), After: sourceFacts(p[1], in.After.Evidence)})
	}
	if len(sd.Rows) > 0 {
		sd.Recovery = recovery(in.Pair)
	}
	if e := in.After.Evidence; e != nil {
		for _, d := range e.Disagreements {
			sd.LinkedDisagreements = append(sd.LinkedDisagreements, d.ID)
		}
		slices.Sort(sd.LinkedDisagreements)
	}
	return sd
}

// sameLockRows lists a one-to-one correspondence's advisory claims that differ between sides.
func sameLockRows(c compare.Correspondence) []SameLockRow {
	if len(c.Before) != 1 || len(c.After) != 1 {
		return nil
	}
	b, a := c.Before[0], c.After[0]
	claim := func(u compare.UnitView, key string) string {
		switch {
		case u.Unknown:
			return sameLockUnknown
		case slices.Contains(u.Affected, key):
			return sameLockAffected
		default:
			return sameLockNotReported
		}
	}
	rows := map[string]string{}
	for _, r := range c.Rows {
		if r.Advisory != nil {
			rows[r.Advisory.Key] = r.ID
		}
	}
	keys := slices.Concat(b.Affected, a.Affected)
	slices.Sort(keys)
	var out []SameLockRow
	for _, k := range slices.Compact(keys) {
		before, after := claim(b, k), claim(a, k)
		if before == after {
			continue
		}
		row := SameLockRow{Project: c.Project, Package: b.Name, Version: b.Version, Unit: b.ID, Advisory: k,
			BeforeClaim: before, AfterClaim: after, Reason: reasonSameLockClaims}
		if id, ok := rows[k]; ok {
			row.RowID = optional(id)
		}
		out = append(out, row)
	}
	return out
}

// sourceFacts is one side's detector versions, feeds and receipts for a project.
func sourceFacts(p *compare.Project, e *Evidence) SourceFacts {
	f := SourceFacts{DetectorVersions: []string{}, Feeds: []Feed{}, Receipts: receipts(*p)}
	if p.ToolVersion != "" {
		f.DetectorVersions = append(f.DetectorVersions, p.Tool+" "+p.ToolVersion)
	}
	if e == nil {
		return f
	}
	for _, row := range e.Sources {
		if row.Project == p.Dir && row.Role == roleDetector {
			f.Feeds = append(f.Feeds, row.Feed)
		}
	}
	f.Feeds = slices.CompactFunc(f.Feeds, func(a, b Feed) bool {
		return a.Identity == b.Identity && compareOptional(a.Snapshot, b.Snapshot) == 0
	})
	return f
}

// recovery names a side whose capture names a frozen feed fixture, else preserves both.
func recovery(pair *compare.Pair) *Recovery {
	r := &Recovery{Value: recoveryPreserve, Sides: []FrozenSide{}}
	for i, side := range []*compare.Side{pair.Before, pair.After} {
		if fixture, digest, _ := side.FeedFixture(); digest != "" {
			r.Value = recoveryReplay
			r.Sides = append(r.Sides, FrozenSide{Side: []string{"before", "after"}[i], Fixture: fixture, FixtureSHA256: digest})
		}
	}
	return r
}
