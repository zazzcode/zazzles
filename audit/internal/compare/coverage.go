package compare

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// policyRows reports target-wide differences in the settings that shape the evidence.
func (d *Delta) policyRows() {
	b, a := d.Pair.Before, d.Pair.After
	settings := []struct{ name, before, after string }{
		{"scope", b.Scope, a.Scope},
		{"fail_on", b.FailOn, a.FailOn},
		{"ecosystem_filter", strings.Join(sortedUnique(b.EcosystemFilter), ","), strings.Join(sortedUnique(a.EcosystemFilter), ",")},
		{"advisory_sources", strings.Join(sortedUnique(b.AdvisorySources), ","), strings.Join(sortedUnique(a.AdvisorySources), ",")},
		{"advisory_details", b.AdvisoryDetails, a.AdvisoryDetails},
		{"min_release_age", b.MinReleaseAge, a.MinReleaseAge},
		{"evaluator", fmt.Sprint(b.Evaluator), fmt.Sprint(a.Evaluator)},
	}
	for _, s := range settings {
		if s.before == s.after {
			continue
		}
		d.addRow(nil, KindPolicy, s.name, nil, Row{Precision: PrecisionInconclusive, Reasons: []string{s.name + "_changed"},
			Before: RowSide{Present: true, Value: s.before}, After: RowSide{Present: true, Value: s.after}}, nil)
	}
	if b.DiscoveryIncomplete || a.DiscoveryIncomplete {
		d.reasons = append(d.reasons, "discovery_incomplete")
		d.addRow(nil, KindCoverage, "discovery", nil, Row{Reasons: []string{"discovery_incomplete"},
			Before: RowSide{Present: true, Value: fmt.Sprint(!b.DiscoveryIncomplete)}, After: RowSide{Present: true, Value: fmt.Sprint(!a.DiscoveryIncomplete)}}, nil)
	}
}

func (b *builder) absentProject() {
	pp := b.pp
	present, side := pp.Before, 0
	if present == nil {
		present, side = pp.After, 1
	}
	row := Row{Precision: PrecisionInconclusive, Reasons: pp.Reasons}
	rs := RowSide{Present: true, Value: present.p.Status}
	if side == 0 {
		row.Before = rs
	} else {
		row.After = rs
	}
	r := b.d.addRow(pp, KindScope, "project", []string{[]string{"before", "after"}[side] + ":project"}, row, nil)
	for _, u := range present.units {
		b.affectedFor(present, side, u)
		if len(u.affected) == 0 && !u.unknown {
			continue
		}
		lu := &ledgerUnit{pp: pp, side: side, u: u, affected: len(u.affected) != 0, unknown: u.unknown, rows: []*Row{r}}
		if side == 0 {
			lu.class = OutcomeInconclusive
		} else {
			lu.class = "unresolved"
		}
		b.d.ledger = append(b.d.ledger, lu)
	}
}

func detectionComplete(p *Project) (bool, []string) {
	var reasons []string
	if p.Status != "audited" {
		reasons = append(reasons, "project_"+p.Status)
	}
	for _, pass := range p.Passes {
		if pass.Reason != "" {
			reasons = append(reasons, "pass_"+pass.Scope+"_"+pass.Reason)
		}
	}
	return len(reasons) == 0, reasons
}

// coverageDim is one coverage dimension's status and the reasons behind it.
type coverageDim struct {
	name, status string
	reasons      []string
}

// coverageRows records each dimension's status and decides whether detection is comparable.
func (b *builder) coverageRows() {
	pp := b.pp
	dims := []coverageDim{b.detectionDim(), graphDim(pp), memberDim(pp), releaseDim(pp), b.enrichmentDim(), b.candidateDim(), b.sourceDim()}
	for _, x := range dims {
		reasons := sortedUnique(x.reasons)
		b.d.coverage = append(b.d.coverage, Coverage{Project: pp.Key, Dimension: x.name, Status: x.status, Reasons: reasons})
		if x.status == "complete" {
			continue
		}
		b.d.addRow(pp, KindCoverage, x.name, []string{"dimension:" + x.name}, Row{Precision: PrecisionInconclusive, Reasons: reasons,
			Before: RowSide{Present: true}, After: RowSide{Present: true, Value: x.status}}, nil)
	}
}

// detectionDim decides whether detection is comparable and records why when it is not.
func (b *builder) detectionDim() coverageDim {
	bp, ap := b.pp.Before.p, b.pp.After.p
	okB, whyB := detectionComplete(bp)
	okA, whyA := detectionComplete(ap)
	det := coverageDim{name: "detection", status: "complete"}
	for _, r := range whyB {
		det.reasons = append(det.reasons, "before_"+r)
	}
	for _, r := range whyA {
		det.reasons = append(det.reasons, "after_"+r)
	}
	if !okB || !okA {
		det.status = "partial"
	} else if bp.Tool != ap.Tool {
		det.status, det.reasons = "changed", append(det.reasons, "detector_changed")
	} else if bp.ToolVersion != ap.ToolVersion {
		det.status, det.reasons = "changed", append(det.reasons, "detector_version_changed")
	}
	b.comparable = okB && okA && bp.Tool == ap.Tool
	b.sameDetector = b.comparable && bp.ToolVersion == ap.ToolVersion
	if !b.comparable {
		b.why = append(b.why, "detection_not_comparable")
	}
	if missing := missingScopePasses(bp, ap); len(missing) != 0 {
		det.reasons = append(det.reasons, missing...)
		if det.status == "complete" {
			det.status = "partial"
		}
		b.comparable = false
		b.why = append(b.why, "detection_not_comparable")
	}
	return det
}

// graphDim reports whether each side's dependency graph is complete.
func graphDim(pp *ProjectPair) coverageDim {
	graph := coverageDim{name: "graph", status: "complete"}
	for i, s := range []*state{pp.Before, pp.After} {
		label := []string{"before", "after"}[i]
		switch {
		case s.p.Graph == nil:
			graph.status = "unavailable"
			graph.reasons = append(graph.reasons, label+"_graph_unavailable:"+s.p.GraphReason)
		case !s.complete:
			if graph.status == "complete" {
				graph.status = "partial"
			}
			for _, g := range s.inv.Gaps {
				if g != "flat_directness_unknown" {
					graph.reasons = append(graph.reasons, label+"_gap:"+g)
				}
			}
			if !s.inv.RoutesComplete {
				graph.reasons = append(graph.reasons, label+"_route_limit")
			}
			if s.p.GraphReason != "" {
				graph.reasons = append(graph.reasons, label+"_"+s.p.GraphReason)
			}
		}
		if s.p.Graph != nil && !s.p.EdgesAvailable {
			graph.reasons = append(graph.reasons, label+"_edges_unavailable")
		}
	}
	return graph
}

// memberDim reports whether workspace member reach is available and the member universe unchanged.
func memberDim(pp *ProjectPair) coverageDim {
	bp, ap := pp.Before.p, pp.After.p
	member := coverageDim{name: "member_reach", status: "complete"}
	for i, s := range []*state{pp.Before, pp.After} {
		if s.inv != nil && s.inv.MemberReason != "" {
			member.status = "unavailable"
			member.reasons = append(member.reasons, []string{"before", "after"}[i]+"_"+reasonCode(s.inv.MemberReason))
		} else if s.inv == nil && len(s.p.Members) > 1 {
			member.status = "unavailable"
			member.reasons = append(member.reasons, []string{"before", "after"}[i]+"_graph_unavailable")
		}
	}
	if !slices.Equal(sortedUnique(bp.Members), sortedUnique(ap.Members)) {
		member.reasons = append(member.reasons, "member_universe_changed")
		if member.status == "complete" {
			member.status = "changed"
		}
	}
	return member
}

// releaseDim reports whether release-age evidence is captured and consistent.
func releaseDim(pp *ProjectPair) coverageDim {
	bp, ap := pp.Before.p, pp.After.p
	release := coverageDim{name: "release_evidence", status: "complete"}
	switch {
	case bp.ReleaseAge != ap.ReleaseAge:
		release.status, release.reasons = "changed", []string{"release_age_policy_changed"}
	case bp.ReleaseAge == "" && (pp.Ecosystem == "npm" || pp.Ecosystem == "pnpm"):
		release.status, release.reasons = "unavailable", []string{"release_age_policy_not_captured"}
	}
	return release
}

// enrichmentDim reports whether both sides used the same advisory enrichment.
func (b *builder) enrichmentDim() coverageDim {
	enrich := coverageDim{name: "enrichment", status: "complete"}
	if b.d.Pair.Before.AdvisoryDetails != b.d.Pair.After.AdvisoryDetails ||
		!slices.Equal(sortedUnique(b.d.Pair.Before.AdvisorySources), sortedUnique(b.d.Pair.After.AdvisorySources)) {
		enrich.status, enrich.reasons = "changed", []string{"enrichment_sources_changed"}
	}
	return enrich
}

// candidateDim reports whether both sides ran the same candidate evaluator.
func (b *builder) candidateDim() coverageDim {
	candidate := coverageDim{name: "candidate_evaluation", status: "complete"}
	switch {
	case b.d.Pair.Before.Evaluator != b.d.Pair.After.Evaluator:
		candidate.status, candidate.reasons = "changed", []string{"evaluator_changed"}
	case b.d.Pair.Before.Evaluator == 0:
		candidate.status, candidate.reasons = "unavailable", []string{"candidate_evaluation_not_run"}
	}
	return candidate
}

// sourceDim reports whether the two sides share a frozen source.
func (b *builder) sourceDim() coverageDim {
	source := coverageDim{name: "source", status: "complete"}
	if !b.d.Pair.Frozen {
		source.status, source.reasons = "partial", []string{"no_common_frozen_source"}
	}
	return source
}

// missingScopePasses reports a scope pass one side ran successfully and the other did not.
func missingScopePasses(bp, ap *Project) []string {
	ok := func(p *Project) map[string]bool {
		out := map[string]bool{}
		for _, pass := range p.Passes {
			if pass.Reason == "" {
				out[pass.Scope] = true
			}
		}
		return out
	}
	ob, oa := ok(bp), ok(ap)
	var missing []string
	for scope := range ob {
		if !oa[scope] {
			missing = append(missing, "after_missing_pass_"+scope)
		}
	}
	for scope := range oa {
		if !ob[scope] {
			missing = append(missing, "before_missing_pass_"+scope)
		}
	}
	slices.Sort(missing)
	return missing
}

func reasonCode(text string) string {
	return strings.ReplaceAll(strings.ToLower(strings.TrimSpace(text)), " ", "_")
}

func (b *builder) projectPolicyRows() {
	bp, ap := b.pp.Before.p, b.pp.After.p
	for _, s := range []struct{ name, before, after string }{
		{"release_age_policy", bp.ReleaseAge, ap.ReleaseAge},
		{"runtime", bp.Runtime, ap.Runtime},
		{"detector", bp.Tool + " " + bp.ToolVersion, ap.Tool + " " + ap.ToolVersion},
		{"lock_role", bp.LockTarget, ap.LockTarget},
		{"unaudited_lock_document", bp.UnauditedLockSHA256, ap.UnauditedLockSHA256},
	} {
		if s.before == s.after {
			continue
		}
		b.d.addRow(b.pp, KindPolicy, s.name, nil, Row{Precision: PrecisionInconclusive, Reasons: []string{s.name + "_changed"},
			Before: RowSide{Present: true, Value: s.before}, After: RowSide{Present: true, Value: s.after}}, nil)
	}
	if !slices.Equal(sortedUnique(bp.Members), sortedUnique(ap.Members)) {
		b.d.addRow(b.pp, KindScope, "members", nil, Row{Precision: PrecisionInconclusive, Reasons: []string{"member_universe_changed"},
			Before: RowSide{Present: true, Value: strings.Join(sortedUnique(bp.Members), ",")},
			After:  RowSide{Present: true, Value: strings.Join(sortedUnique(ap.Members), ",")}}, nil)
	}
}

func (b *builder) sourceRows() {
	for _, key := range slices.Sorted(maps.Keys(b.cat.entries)) {
		e := b.cat.entries[key]
		reasons := e.sourceReasons()
		if len(reasons) == 0 {
			continue
		}
		b.d.addRow(b.pp, KindSource, e.pkg, []string{"advisory:" + key}, Row{Precision: PrecisionInconclusive, Reasons: reasons,
			Advisory: &RowAdvisory{Key: key, IDs: entryIDs(e), Before: advisoryFacts(e.before), After: advisoryFacts(e.after)},
			Before:   RowSide{Present: e.before != nil}, After: RowSide{Present: e.after != nil}}, &rowMeta{entry: e})
	}
}
