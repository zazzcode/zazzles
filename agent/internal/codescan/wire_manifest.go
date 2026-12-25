package codescan

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
)

func validateScopeShape(s AppliedScope) error {
	for _, v := range [][]string{s.CheckIDs, s.OnlyFamilies, s.SkipFamilies, s.Runners, s.EligibleEntries, s.SelectedEntries} {
		if !sortedSet(v) {
			return errors.New("invalid_schema: scope arrays must be sorted sets")
		}
	}
	if s.Exclusions == nil || s.ChecksSHA256 != nil && !isHex(*s.ChecksSHA256, 64) ||
		s.DiscoverRoutes && (s.Route != nil || s.EntryKind != nil || s.EntryID != nil || s.ChecksSHA256 != nil || len(s.CheckIDs) > 0) {
		return errors.New("invalid_schema: incompatible scope fields")
	}
	return nil
}

func validateManifest(m manifest, r report, i reportIndex, count Counts) error {
	if m.Scope != nil {
		s := m.Scope
		if err := validateScopeShape(s.Applied); err != nil {
			return err
		}
		recorded, err := canonical(s.Requested)
		if err != nil || digest(bytes.TrimSuffix(recorded, []byte("\n"))) != s.Digest {
			return referenceError("requested scope digest mismatch")
		}
		req, app := s.Requested, s.Applied
		if str(req.Entry) != str(app.Entry) || str(req.Route) != str(app.Route) || str(req.EntryKind) != str(app.EntryKind) ||
			str(req.EntryID) != str(app.EntryID) || str(req.ChecksSHA256) != str(app.ChecksSHA256) ||
			req.DiscoverRoutes != app.DiscoverRoutes || !slices.Equal(req.LoggingPrivacy, app.LoggingPrivacy) || !slices.Equal(req.CheckIDs, app.CheckIDs) ||
			!slices.Equal(app.OnlyFamilies, canonicalSet(slices.Clone(r.Only))) || !slices.Equal(app.SkipFamilies, canonicalSet(slices.Clone(r.Skipped))) {
			return referenceError("requested/applied selectors disagree")
		}
		if r.SelectedScope != nil {
			sel := r.SelectedScope
			// validateAppliedManifestScope checks the registration file with the
			// receipt's redaction rule before normalizing it for runner selection.
			if sel.Route != "" && str(app.Route) != sel.Route ||
				sel.Kind != "" && str(app.EntryKind) != sel.Kind || sel.ID != "" && str(app.EntryID) != sel.ID {
				return referenceError("scope selector does not match report")
			}
		} else if str(app.Entry) != "" || str(app.Route) != "" || str(app.EntryKind) != "" || str(app.EntryID) != "" {
			return referenceError("report did not record applied selection")
		}
		if r.SelectedRoute != "" && r.SelectedRoute != str(app.Route) {
			return referenceError("route selector does not match report")
		}
		if len(app.SelectedEntries) != len(i.entries) {
			return referenceError("selected entries count does not match report")
		}
		for _, id := range app.SelectedEntries {
			if i.entries[id].ID == "" {
				return referenceError("selected entry missing in report")
			}
			if _, ok := slices.BinarySearch(app.EligibleEntries, id); !ok {
				return referenceError("selected entry was not eligible")
			}
		}
		omitted := map[string]bool{}
		for _, x := range app.Exclusions {
			if x.EntryID != nil {
				if _, ok := slices.BinarySearch(app.EligibleEntries, *x.EntryID); !ok {
					return referenceError("excluded entry was not eligible")
				}
				if _, ok := slices.BinarySearch(app.SelectedEntries, *x.EntryID); ok {
					return referenceError("selected entry is excluded")
				}
				omitted[*x.EntryID] = true
			} else if x.Path == nil || !safePath(*x.Path) {
				return referenceError("invalid excluded path")
			}
		}
		if len(omitted)+len(app.SelectedEntries) != len(app.EligibleEntries) {
			return referenceError("eligible entry disappeared")
		}
		for _, match := range r.CheckMatches {
			if len(app.CheckIDs) > 0 {
				if _, ok := slices.BinarySearch(app.CheckIDs, match.CheckID); !ok {
					return referenceError("check match absent from declaration")
				}
			}
		}
		if err := validateTarget(*m.Target, r, m.Limits, str(app.Entry)); err != nil {
			return err
		}
	}
	if err := validateAppliedManifestScope(m, r, i); err != nil {
		return err
	}
	if m.Coverage != nil {
		return validateCoverage(m, r, i, count)
	}
	return nil
}

func validateTarget(t target, r report, limits []string, entry string) error {
	if t.RepositoryID != nil && !safeLabel(*t.RepositoryID, 128) || (t.RepositoryID == nil) != slices.Contains(limits, "repository_id_unrecorded") {
		return errors.New("invalid_schema: invalid repository identity")
	}
	for _, state := range []targetState{t.targetState, t.Before, t.After} {
		if !validTargetPins(state) {
			return errors.New("invalid_schema: invalid passive target pins")
		}
		if (state.ObjectFormat == nil || state.Revision == nil || state.Tree == nil) && !slices.Contains(limits, "git_observation_unavailable") {
			return errors.New("invalid_schema: missing passive target limit")
		}
	}
	if !sameTargetPins(t.targetState, t.After) || !sameTargetPins(t.Before, t.After) && t.Worktree != "changed" {
		return referenceError("target pins disagree with passive observations")
	}
	stateReason := map[string]string{"unknown": "worktree_unrecorded", "dirty": "uncommitted_worktree", "changed": "git_target_changed"}
	if reason := stateReason[t.Worktree]; reason != "" && !slices.Contains(limits, reason) {
		return errors.New("invalid_schema: missing worktree observation limit")
	}

	return validateInputObservations(t, r.Files, limits, entry)
}

func sameTargetPins(a, b targetState) bool {
	return str(a.ObjectFormat) == str(b.ObjectFormat) && str(a.Revision) == str(b.Revision) && str(a.Tree) == str(b.Tree)
}
func validTargetPins(s targetState) bool {
	if !oneOf(s.Worktree, "clean", "dirty", "unknown", "changed") {
		return false
	}
	if s.ObjectFormat == nil {
		return s.Revision == nil && s.Tree == nil && oneOf(s.Worktree, "unknown", "changed")
	}
	lengths := map[string]int{"sha1": 40, "sha256": 64}
	n := lengths[*s.ObjectFormat]
	if n == 0 {
		return false
	}
	for _, oid := range []*string{s.Revision, s.Tree} {
		if oid == nil && s.Worktree == "clean" || oid != nil && !isHex(*oid, n) {
			return false
		}
	}
	return true
}

func validateChildren(children []directoryChild) error {
	last := ""
	for _, c := range children {
		if !safePath(c.Name) || strings.Contains(c.Name, "/") || c.Name <= last || !oneOf(c.Type, "file", "directory", "symlink", "other") {
			return errors.New("invalid_schema: invalid directory membership")
		}
		last = c.Name
	}
	return nil
}

func validateCoverage(m manifest, r report, i reportIndex, count Counts) error {
	rows, byUse, err := validateCoverageProjection(*m.Coverage, r, i, m.Scope.Applied)
	if err != nil {
		return err
	}

	if len(m.Claims) != len(r.Uses) {
		return referenceError("claims do not cover final findings")
	}
	blocked := 0
	lastFinding := ""
	for _, claim := range m.Claims {
		if claim.FindingID <= lastFinding {
			return referenceError("claims must be ordered and distinct")
		}
		lastFinding = claim.FindingID
		f, u := i.findings[claim.FindingID], i.uses[claim.UseID]
		if f.ID == "" || u.ID == "" || f.UseID != u.ID || claim.Kind != u.Kind ||
			claim.Blockers == nil || claim.Resolved == nil || claim.Coverage == nil || claim.Unclassified == nil ||
			claim.Rows == nil || claim.ResolutionIndices == nil || claim.OmissionIndices == nil || claim.LinkedFindingIDs == nil {
			return referenceError("invalid claim join")
		}
		if !matchesClaimDescriptor(claim.Descriptor, u, i) {
			return referenceError("claim descriptor does not match saved facts")
		}

		if len(claim.Blockers) > 0 {
			blocked++
		}
		if !sortedSet(claim.Rows) || len(claim.Rows) != len(byUse[u.ID]) {
			return referenceError("claim coverage join is incomplete")
		}
		seenRows := map[string]bool{}
		for _, id := range claim.Rows {
			if rows[id].ID == "" || !byUse[u.ID][id] || seenRows[id] {
				return referenceError("invalid claim coverage row")
			}
			seenRows[id] = true
		}
		if err := validateClaimPartitions(claim, f, u); err != nil {
			return err
		}

		linked := make([]string, 0, len(f.LinkedUseIDs))
		for _, id := range f.LinkedUseIDs {
			linked = append(linked, i.byUse[id].ID)
		}
		if !slices.Equal(claim.LinkedFindingIDs, canonicalSet(linked)) {
			return referenceError("claim links disagree with saved findings")
		}
	}
	numbers := map[string]int{"blocked_claims": blocked, "contextual_uses": count.ContextualUses, "folded_members": count.FoldedMembers, "practice_observations": count.PracticeObservations,
		"report_gaps": count.ReportGaps, "representatives": count.Representatives, "rows": len(rows), "selected_entries": count.SelectedEntries, "uses_with_gaps": count.UsesWithGaps}
	if len(m.Coverage.Counts) != len(numbers)+1 {
		return referenceError("coverage count keys are wrong")
	}
	for k, n := range numbers {
		var got *int
		if json.Unmarshal(m.Coverage.Counts[k], &got) != nil || got == nil || *got != n {
			return referenceError("coverage count mismatch")
		}
	}
	var statuses map[string]int
	if json.Unmarshal(m.Coverage.Counts["findings_by_status"], &statuses) != nil || !maps.Equal(statuses, count.FindingsByStatus) {
		return referenceError("findings count mismatch")
	}
	return validateJudgment(*m.Judgment, i, r)
}

func claimGap(_ report, u scanUse, f scanFinding, ref claimRef) (gap, bool) {
	var gs []gap
	switch ref.Ledger {
	case "use_gap", "use_gaps":
		gs = u.Gaps
	case "finding_blocker", "finding_blocking_evidence":
		gs = f.BlockingEvidence
	case "assessment_blocker", "assessment_blocking_gaps":
		gs = u.Assessment.Blocking
	case "completeness_blockers":
		if u.Completeness != nil {
			gs = u.Completeness.Blockers
		}
	case "completeness_coverage":
		if u.Completeness != nil {
			gs = u.Completeness.Coverage
		}
	case "completeness_judged_limits":
		if u.Completeness != nil {
			gs = u.Completeness.Judged
		}
	case "completeness_resolved_gaps":
		if u.Completeness != nil {
			gs = u.Completeness.Resolved
		}
	}
	if ref.Index < 0 || ref.Index >= len(gs) {
		return gap{}, false
	}
	return gs[ref.Index], true
}

func validateClaimPartitions(c scanClaim, f scanFinding, u scanUse) error {
	var active, resolved, coverage, unknown []claimRef
	discharged, classified := map[gap]bool{}, map[gap]bool{}
	if u.Completeness != nil {
		for n, g := range u.Completeness.Resolved {
			discharged[g] = true
			resolved = append(resolved, claimRef{"completeness_resolved_gaps", n})
		}
	}
	activeAssessment := map[gap]bool{}
	for _, g := range u.Assessment.Blocking {
		activeAssessment[g] = true
	}
	var resolutions []int
	citationIndex := dischargeEvidenceIndex{}
	for n, res := range u.Assessment.Resolutions {
		if !res.Discharged {
			continue
		}
		if !res.Verified || res.Rejection != "" || len(res.Citation) == 0 || len(res.CitedSpans) == 0 ||
			res.Blocker != nil && activeAssessment[*res.Blocker] ||
			!citationIndex.matches(u, res) {
			return referenceError("recorded resolution lacks verified saved support")
		}
		resolutions = append(resolutions, n)
		if res.Blocker != nil {
			discharged[*res.Blocker] = true
		}
	}
	for g := range activeAssessment {
		delete(discharged, g)
	}
	partitionBlockers := func(ledger string, gs []gap) {
		for n, g := range gs {
			classified[g] = true
			ref := claimRef{ledger, n}
			if discharged[g] {
				resolved = append(resolved, ref)
			} else {
				active = append(active, ref)
			}
		}
	}
	partitionBlockers("assessment_blocking_gaps", u.Assessment.Blocking)
	if p := u.Completeness; p != nil {
		partitionBlockers("completeness_blockers", p.Blockers)
		for n, g := range p.Coverage {
			classified[g] = true
			coverage = append(coverage, claimRef{"completeness_coverage", n})
		}
		for n, g := range p.Judged {
			classified[g] = true
			coverage = append(coverage, claimRef{"completeness_judged_limits", n})
		}
	}
	for n, g := range u.Gaps {
		ref := claimRef{"use_gaps", n}
		if discharged[g] {
			resolved = append(resolved, ref)
		} else if !classified[g] {
			unknown = append(unknown, ref)
		}
		classified[g] = true
	}
	for n, g := range f.BlockingEvidence {
		ref := claimRef{"finding_blocking_evidence", n}
		if discharged[g] {
			resolved = append(resolved, ref)
		} else if !classified[g] {
			active = append(active, ref)
		}
	}
	if !slices.Equal(active, c.Blockers) || !slices.Equal(resolved, c.Resolved) || !slices.Equal(coverage, c.Coverage) ||
		!slices.Equal(unknown, c.Unclassified) || !slices.Equal(resolutions, c.ResolutionIndices) || len(c.OmissionIndices) != len(u.Assessment.Omissions) {
		return referenceError("claim gap partitions disagree with saved evidence")
	}
	for n, v := range c.OmissionIndices {
		if n != v {
			return referenceError("claim omission indices disagree with saved evidence")
		}
	}
	return nil
}

type dischargeEvidenceIndex struct {
	dependencies map[int]map[span]bool
	context      map[span]bool
	writes       map[span]bool
}

func (idx *dischargeEvidenceIndex) matches(u scanUse, r savedResolution) bool {
	spans := r.CitedSpans
	if r.Dependency == nil {
		if r.Blocker == nil || r.Blocker.Kind != "storage_origin_unresolved" || r.QuestionVersion != "stored-origin-v2" ||
			r.Answer != "request_write_cited" || len(r.Citation) != 1 || !citationID(r.Citation[0], 'e') || len(spans) != 1 || u.StoredOrigin == nil {
			return false
		}
		if idx.writes == nil {
			idx.writes = map[span]bool{}
			for _, store := range u.StoredOrigin.Stores {
				for _, w := range store.Writes {
					if !w.Literal {
						indexCitationSpan(idx.writes, w.Evidence.Span)
					}
				}
			}
		}
		return validSpan(spans[0]) && idx.writes[spans[0]]
	}
	n := *r.Dependency
	if n < 0 || n >= len(u.Dependencies) || len(spans) < 2 {
		return false
	}
	d := u.Dependencies[n]
	if !citationSpanMatches(spans[0], d.Source.Span) || !citationSpanMatches(spans[len(spans)-1], u.Sink.Span) {
		return false
	}
	if r.Verifier == "scanner" {
		return u.Command != nil && r.QuestionVersion == "bypass-citation-v2" && r.Blocker == nil &&
			spans[0] == d.Source.Span && spans[len(spans)-1] == u.Sink.Span && slices.Equal(r.Citation, []string{"implied_single_path"}) &&
			slices.EqualFunc(spans[1:len(spans)-1], d.Transfers, func(s span, e evidence) bool { return validSpan(s) && s == e.Span })
	}
	if len(r.Citation) != len(spans) || !citationID(r.Citation[0], 'e') || !citationID(r.Citation[len(r.Citation)-1], 'e') {
		return false
	}
	if idx.dependencies == nil {
		idx.dependencies = map[int]map[span]bool{}
	}
	known := idx.dependencies[n]
	if known == nil {
		known = map[span]bool{}
		for _, e := range d.Transfers {
			indexCitationSpan(known, e.Span)
		}
		idx.dependencies[n] = known
	}
	if r.Blocker == nil && idx.context == nil {
		idx.context = map[span]bool{}
		for _, e := range u.Context {
			indexCitationSpan(idx.context, e.Span)
		}
	}
	seen := map[string]bool{}
	gapSeen := false
	for n, id := range r.Citation {
		if seen[id] {
			return false
		}
		seen[id] = true
		if n == 0 || n == len(spans)-1 {
			continue
		}
		at := spans[n]
		if citationID(id, 'g') {
			if gapSeen || r.Blocker == nil || !citationSpanMatches(at, r.Blocker.At) {
				return false
			}
			gapSeen = true
		} else if !citationID(id, 'e') || !known[at] && (r.Blocker != nil || !idx.context[at]) {
			return false
		}
	}
	return r.Blocker == nil || gapSeen
}

func citationID(v string, prefix byte) bool {
	if len(v) < 2 || v[0] != prefix {
		return false
	}
	for _, c := range []byte(v[1:]) {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func citationSpanMatches(cited, actual span) bool {
	if !validSpan(actual) || actual.StartLine < 1 {
		return false
	}
	if cited.StartByte == 0 && cited.EndByte == 0 {
		actual.StartByte, actual.EndByte = 0, 0
	}
	return cited == actual
}
func indexCitationSpan(index map[span]bool, at span) {
	if validSpan(at) && at.StartLine >= 1 {
		index[at] = true
		at.StartByte, at.EndByte = 0, 0
		index[at] = true
	}
}
