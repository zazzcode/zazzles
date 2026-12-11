package compare

import (
	"cmp"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
)

// Delta is the unprojected comparison: every detail row and the unit ledger counts reconcile.
type Delta struct {
	Pair     *Pair
	Rows     []*Row
	meta     map[*Row]*rowMeta
	ledger   []*ledgerUnit
	movement MovementCounts
	coverage []Coverage
	reasons  []string
}

// rowMeta keeps what projection needs about a row without putting it on the wire.
type rowMeta struct {
	pp     *ProjectPair
	before []*unit
	after  []*unit
	entry  *entry
	// nodes holds the moved locations of a movement row on each side.
	nodes [2][]string
	// owner is the member directory whose manifest holds a declaration or manifest movement, and
	// ownerDev marks a development declaration; owned is false for other rows.
	owner    string
	ownerDev bool
	owned    bool
}

// ledgerUnit is one distinct affected or unknown unit of one side and its classification.
type ledgerUnit struct {
	pp        *ProjectPair
	side      int
	u         *unit
	affected  bool
	unknown   bool
	class     string
	ambiguous bool
	rows      []*Row
	band      string
}

// group is a set of before and after units of one package that correspond.
type group struct {
	before, after []*unit
	basis         string
	// reparented marks an ambiguous group built from a removed route and an unmatched new copy
	// of the same package: the package may simply have moved under another parent.
	reparented bool
}

type builder struct {
	d   *Delta
	pp  *ProjectPair
	cat *catalog
	// comparable is true when both sides' detection is complete with one detector.
	comparable bool
	why        []string
}

// Compare computes the delta of a bound pair. It is deterministic and reads no file.
func Compare(pair *Pair) (*Delta, error) {
	d := &Delta{Pair: pair, meta: map[*Row]*rowMeta{}}
	edgesAdded, edgesRemoved, edgesKnown := 0, 0, true
	d.policyRows()
	both := 0
	for _, pp := range pair.Projects {
		b := &builder{d: d, pp: pp}
		if pp.Before == nil || pp.After == nil {
			b.absentProject()
			continue
		}
		both++
		b.cat = newCatalog(pp.Ecosystem, pp.Before, pp.After)
		b.coverageRows()
		b.affectedSets()
		b.projectPolicyRows()
		b.sourceRows()
		added, removed, known := b.movementRows()
		edgesAdded += added
		edgesRemoved += removed
		edgesKnown = edgesKnown && known
		b.transitions()
	}
	if edgesKnown {
		d.movement.EdgesAdded, d.movement.EdgesRemoved = &edgesAdded, &edgesRemoved
	}
	if both == 0 {
		d.reasons = append(d.reasons, "no_project_on_both_sides")
	}
	slices.SortStableFunc(d.Rows, compareRows)
	for i := 1; i < len(d.Rows); i++ {
		if d.Rows[i].ID == d.Rows[i-1].ID {
			return nil, fmt.Errorf("duplicate comparison row %s", d.Rows[i].ID)
		}
	}
	return d, nil
}

func compareRows(a, b *Row) int {
	return cmp.Or(cmp.Compare(ProjectKey(a.Project.Dir, a.Project.Ecosystem), ProjectKey(b.Project.Dir, b.Project.Ecosystem)),
		cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.ID, b.ID))
}

func (d *Delta) addRow(pp *ProjectPair, kind, subject string, keys []string, row Row, meta *rowMeta) *Row {
	row.Schema, row.Kind, row.Subject = Schema, kind, subject
	project := ""
	if pp != nil {
		row.Project = RowProject{Dir: pp.Dir, Ecosystem: pp.Ecosystem}
		project = pp.Key
	}
	row.ID = RowID(kind, project, append(keys, "subject:"+subject))
	row.Reasons = sortedUnique(row.Reasons)
	if row.ObjectiveKeys == nil {
		row.ObjectiveKeys = []string{}
	}
	for _, s := range []*RowSide{&row.Before, &row.After} {
		if s.Units == nil {
			s.Units = []RowUnit{}
		}
		s.Affected = sortedUnique(s.Affected)
	}
	if row.Refs == nil {
		row.Refs = []Ref{}
	}
	if row.Precision == "" {
		row.Precision = PrecisionInconclusive
	}
	r := &row
	if meta == nil {
		meta = &rowMeta{}
	}
	meta.pp = pp
	d.meta[r] = meta
	d.Rows = append(d.Rows, r)
	return r
}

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

// coverageRows records each dimension's status and decides whether detection is comparable.
func (b *builder) coverageRows() {
	pp := b.pp
	bp, ap := pp.Before.p, pp.After.p
	type dim struct {
		name, status string
		reasons      []string
	}
	var dims []dim
	okB, whyB := detectionComplete(bp)
	okA, whyA := detectionComplete(ap)
	det := dim{name: "detection", status: "complete"}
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
	dims = append(dims, det)
	graph := dim{name: "graph", status: "complete"}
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
	dims = append(dims, graph)
	member := dim{name: "member_reach", status: "complete"}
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
	dims = append(dims, member)
	release := dim{name: "release_evidence", status: "complete"}
	switch {
	case bp.ReleaseAge != ap.ReleaseAge:
		release.status, release.reasons = "changed", []string{"release_age_policy_changed"}
	case bp.ReleaseAge == "" && (pp.Ecosystem == "npm" || pp.Ecosystem == "pnpm"):
		release.status, release.reasons = "unavailable", []string{"release_age_policy_not_captured"}
	}
	dims = append(dims, release)
	enrich := dim{name: "enrichment", status: "complete"}
	if b.d.Pair.Before.AdvisoryDetails != b.d.Pair.After.AdvisoryDetails ||
		!slices.Equal(sortedUnique(b.d.Pair.Before.AdvisorySources), sortedUnique(b.d.Pair.After.AdvisorySources)) {
		enrich.status, enrich.reasons = "changed", []string{"enrichment_sources_changed"}
	}
	dims = append(dims, enrich)
	candidate := dim{name: "candidate_evaluation", status: "complete"}
	switch {
	case b.d.Pair.Before.Evaluator != b.d.Pair.After.Evaluator:
		candidate.status, candidate.reasons = "changed", []string{"evaluator_changed"}
	case b.d.Pair.Before.Evaluator == 0:
		candidate.status, candidate.reasons = "unavailable", []string{"candidate_evaluation_not_run"}
	}
	dims = append(dims, candidate)
	source := dim{name: "source", status: "complete"}
	if !b.d.Pair.Frozen {
		source.status, source.reasons = "partial", []string{"no_common_frozen_source"}
	}
	dims = append(dims, source)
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

func (b *builder) affectedSets() {
	for i, s := range []*state{b.pp.Before, b.pp.After} {
		for _, u := range s.units {
			b.affectedFor(s, i, u)
		}
	}
}

func (b *builder) affectedFor(s *state, side int, u *unit) {
	u.affected = map[string]bool{}
	u.unknown = u.version == "" || s.p.Status != "audited" ||
		s.side.Scope == "prod" && u.scope != "prod" && u.precision == PrecisionCopy
	if u.unknown || u.record == nil {
		return
	}
	for _, a := range u.record.Advisories {
		key := ""
		if b.cat != nil {
			key = b.cat.keyOf(side, u.name, a)
		}
		if key == "" {
			key = advisoryKey(s.p.Ecosystem, u.name, model.PrimaryAdvisoryID(a.IDs))
		}
		u.affected[key] = true
	}
}

func (b *builder) projectPolicyRows() {
	bp, ap := b.pp.Before.p, b.pp.After.p
	for _, s := range []struct{ name, before, after string }{
		{"release_age_policy", bp.ReleaseAge, ap.ReleaseAge},
		{"runtime", bp.Runtime, ap.Runtime},
		{"detector", bp.Tool + " " + bp.ToolVersion, ap.Tool + " " + ap.ToolVersion},
		{"lock_role", bp.LockTarget, ap.LockTarget},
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
	for _, key := range sortedKeys(b.cat.entries) {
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

func entryIDs(e *entry) []string {
	var ids []string
	for _, a := range []*Advisory{e.before, e.after} {
		if a != nil {
			ids = append(ids, a.IDs...)
		}
	}
	return sortedUnique(ids)
}

type located struct{ location, version string }

// movementRows reports package adds, removals, version and placement changes, root
// declaration changes and byte-only lock changes. It returns edge counts when both sides
// have complete edge evidence.
func (b *builder) movementRows() (added, removed int, known bool) {
	pp := b.pp
	bs, as := pp.Before, pp.After
	m := &b.d.movement
	if bs.p.Graph == nil || as.p.Graph == nil {
		return 0, 0, false
	}
	byName := func(s *state) map[string][]located {
		out := map[string][]located{}
		for location, node := range s.p.Graph.Nodes {
			if node.Name == "" {
				continue
			}
			out[node.Name] = append(out[node.Name], located{location, node.Version})
		}
		for name := range out {
			slices.SortFunc(out[name], func(x, y located) int { return cmp.Compare(x.location, y.location) })
		}
		return out
	}
	bn, an := byName(bs), byName(as)
	names := map[string]bool{}
	for n := range bn {
		names[n] = true
	}
	for n := range an {
		names[n] = true
	}
	precision := PrecisionRecord
	if copyPrecision(bs.p) && copyPrecision(as.p) {
		precision = PrecisionCopy
	}
	moved := 0
	for _, name := range sortedKeys(names) {
		before, after := bn[name], an[name]
		var reasons []string
		versions := func(list []located) []string {
			var v []string
			for _, l := range list {
				v = append(v, l.version)
			}
			return sortedUnique(v)
		}
		locations := func(list []located) []string {
			var v []string
			for _, l := range list {
				v = append(v, l.location)
			}
			return sortedUnique(v)
		}
		switch {
		case len(before) == 0:
			reasons = append(reasons, "package_added")
			m.PackagesAdded++
		case len(after) == 0:
			reasons = append(reasons, "package_removed")
			m.PackagesRemoved++
		default:
			if !slices.Equal(versions(before), versions(after)) {
				reasons = append(reasons, "version_changed")
				m.VersionsChanged++
			}
			if !slices.Equal(locations(before), locations(after)) && precision == PrecisionCopy {
				reasons = append(reasons, "placement_moved")
				m.PlacementsMoved++
			}
			if len(reasons) == 0 && !slices.Equal(before, after) {
				reasons = append(reasons, "version_changed")
				m.VersionsChanged++
			}
		}
		if len(reasons) == 0 {
			continue
		}
		moved++
		row := Row{Precision: precision, Reasons: reasons}
		meta := &rowMeta{}
		for _, l := range before {
			row.Before.Units = append(row.Before.Units, RowUnit{ID: "node:" + l.location, Location: l.location, Name: name, Version: l.version,
				Scope: bs.p.Graph.Nodes[l.location].Scope, Members: []string{}})
			meta.nodes[0] = append(meta.nodes[0], l.location)
		}
		for _, l := range after {
			row.After.Units = append(row.After.Units, RowUnit{ID: "node:" + l.location, Location: l.location, Name: name, Version: l.version,
				Scope: as.p.Graph.Nodes[l.location].Scope, Members: []string{}})
			meta.nodes[1] = append(meta.nodes[1], l.location)
		}
		row.Before.Present, row.After.Present = len(before) != 0, len(after) != 0
		row.Refs = append(lockRefs(bs, "package:"+name), lockRefs(as, "package:"+name)...)
		b.d.addRow(pp, KindMovement, name, []string{"package:" + name}, row, meta)
	}
	b.declarationRows(precision)
	b.inputRows()
	if moved == 0 && bs.p.Lock != nil && as.p.Lock != nil && bs.p.Lock.SHA256 != as.p.Lock.SHA256 {
		m.ByteOnlyChanges++
		b.d.addRow(pp, KindMovement, "lockfile", []string{"lock:" + bs.p.LockTarget}, Row{Precision: precision,
			Reasons: []string{"byte_only_change"}, Before: RowSide{Present: true, Value: bs.p.Lock.SHA256},
			After: RowSide{Present: true, Value: as.p.Lock.SHA256}, Refs: append(lockRefs(bs, "lockfile"), lockRefs(as, "lockfile")...)}, nil)
	}
	if !bs.p.EdgesAvailable || !as.p.EdgesAvailable {
		return 0, 0, false
	}
	edgeSet := func(s *state) map[string]bool {
		out := map[string]bool{}
		for _, e := range s.p.Graph.Edges {
			if e.From == "" {
				continue
			}
			from, to := s.p.Graph.Nodes[e.From], s.p.Graph.Nodes[e.To]
			out[from.Name+"@"+from.Version+">"+e.Name+">"+to.Name+"@"+to.Version] = true
		}
		return out
	}
	be, ae := edgeSet(bs), edgeSet(as)
	for e := range ae {
		if !be[e] {
			added++
		}
	}
	for e := range be {
		if !ae[e] {
			removed++
		}
	}
	return added, removed, true
}

// declarationRows reports manifest declarations added, removed or with a changed range.
func (b *builder) declarationRows(precision string) {
	decl := func(s *state) map[string]string {
		out := map[string]string{}
		for _, e := range s.p.Graph.Edges {
			if e.From == "" && e.Manifest != "" {
				out[e.Manifest+">"+e.Name+">"+e.Kind] = e.Range
			}
		}
		return out
	}
	bd, ad := decl(b.pp.Before), decl(b.pp.After)
	keys := map[string]bool{}
	for k := range bd {
		keys[k] = true
	}
	for k := range ad {
		keys[k] = true
	}
	for _, k := range sortedKeys(keys) {
		before, inB := bd[k]
		after, inA := ad[k]
		var reason string
		switch {
		case !inB:
			reason = "declaration_added"
		case !inA:
			reason = "declaration_removed"
		case before != after:
			reason = "range_changed"
		default:
			continue
		}
		b.d.movement.InputsChanged++
		manifest, _, _ := strings.Cut(k, ">")
		meta := &rowMeta{owner: path.Dir(manifest), ownerDev: strings.HasSuffix(k, ">dev"), owned: true}
		b.d.addRow(b.pp, KindMovement, "declaration:"+k, []string{"declaration:" + k}, Row{Precision: precision, Reasons: []string{reason},
			Before: RowSide{Present: inB, Value: before}, After: RowSide{Present: inA, Value: after}}, meta)
	}
}

// inputRows reports captured input files that differ between two captures.
func (b *builder) inputRows() {
	inputs := func(s *Side) map[string]ObservedInput {
		out := map[string]ObservedInput{}
		if s.Capture == nil {
			return nil
		}
		for _, p := range s.Capture.Observed.Projects {
			if p.Dir != b.pp.Dir || p.Ecosystem != b.pp.Ecosystem {
				continue
			}
			for _, in := range p.Inputs {
				out[in.Path+"|"+in.Role] = in
			}
		}
		return out
	}
	bi, ai := inputs(b.d.Pair.Before), inputs(b.d.Pair.After)
	if bi == nil || ai == nil {
		return
	}
	keys := map[string]bool{}
	for k := range bi {
		keys[k] = true
	}
	for k := range ai {
		keys[k] = true
	}
	for _, k := range sortedKeys(keys) {
		x, inB := bi[k]
		y, inA := ai[k]
		if inB && inA && x.State == y.State && x.SHA256 == y.SHA256 {
			continue
		}
		reason := "input_changed"
		if !inB || x.State == "absent" {
			reason = "input_added"
		} else if !inA || y.State == "absent" {
			reason = "input_removed"
		}
		b.d.movement.InputsChanged++
		var meta *rowMeta
		if name, role, _ := strings.Cut(k, "|"); role == "root_manifest" || role == "member_manifest" {
			meta = &rowMeta{owner: path.Dir(name), owned: true}
		}
		b.d.addRow(b.pp, KindMovement, "input:"+k, []string{"input:" + k}, Row{Precision: PrecisionInconclusive, Reasons: []string{reason},
			Before: RowSide{Present: inB, Value: x.SHA256}, After: RowSide{Present: inA, Value: y.SHA256}}, meta)
	}
}

func lockRefs(s *state, key string) []Ref {
	if s.p.Lock == nil {
		return nil
	}
	return []Ref{{Side: s.label, File: s.p.Lock.Path, SHA256: s.p.Lock.SHA256, Key: key}}
}

func findingRefs(s *state, u *unit) []Ref {
	var refs []Ref
	if u.record != nil && s.p.Findings.Path != "" {
		refs = append(refs, Ref{Side: s.label, File: s.p.Findings.Path, SHA256: s.p.Findings.SHA256,
			Key: fmt.Sprintf("projects/%s/libraries/%s@%s", ProjectKey(s.p.Dir, s.p.Ecosystem), u.name, u.version)})
	}
	if u.precision == PrecisionCopy {
		refs = append(refs, lockRefs(s, "location:"+u.location)...)
	}
	return refs
}

// transitions matches units package by package and writes advisory rows.
func (b *builder) transitions() {
	pp := b.pp
	byName := func(units []*unit) map[string][]*unit {
		out := map[string][]*unit{}
		for _, u := range units {
			out[u.name] = append(out[u.name], u)
		}
		return out
	}
	bn, an := byName(pp.Before.units), byName(pp.After.units)
	names := map[string]bool{}
	for n := range bn {
		names[n] = true
	}
	for n := range an {
		names[n] = true
	}
	for _, name := range sortedKeys(names) {
		var groups []group
		if pp.Before.p.Graph != nil && copyPrecision(pp.Before.p) && copyPrecision(pp.After.p) {
			groups = reparent(matchCopies(bn[name], an[name], pp.After.complete), b.atRisk)
		} else {
			groups = b.matchRecords(name, bn[name], an[name])
		}
		for _, g := range groups {
			b.groupRows(g)
		}
	}
}

// matchCopies pairs the copies of one package: a matching non-fallback anchor corroborated by
// peer and bundle context first, then unique reciprocal declaring-edge lineage. Everything
// else is a removal, a new installation or an ambiguous group; nothing is paired by position,
// nearest version or count.
func matchCopies(before, after []*unit, afterComplete bool) []group {
	var groups []group
	usedB, usedA := map[*unit]bool{}, map[*unit]bool{}
	anchors := map[string]*unit{}
	for _, a := range after {
		if !a.fallback {
			anchors[a.anchor] = a
		}
	}
	for _, b := range before {
		if b.fallback {
			continue
		}
		if a := anchors[b.anchor]; a != nil && a.peers == b.peers && a.bundled == b.bundled {
			groups = append(groups, group{before: []*unit{b}, after: []*unit{a}, basis: "anchor"})
			usedB[b], usedA[a] = true, true
		}
	}
	var rb, ra []*unit
	for _, u := range before {
		if !usedB[u] {
			rb = append(rb, u)
		}
	}
	for _, u := range after {
		if !usedA[u] {
			ra = append(ra, u)
		}
	}
	supported := func(x, y *unit) bool {
		if x.peers != y.peers || x.bundled != y.bundled {
			return false
		}
		for _, p := range x.parents {
			if slices.Contains(y.parents, p) {
				return true
			}
		}
		return false
	}
	n := len(rb) + len(ra)
	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	for i, x := range rb {
		for j, y := range ra {
			if supported(x, y) {
				parent[find(i)] = find(len(rb) + j)
			}
		}
	}
	components := map[int]*group{}
	var order []int
	for i := 0; i < n; i++ {
		root := find(i)
		g := components[root]
		if g == nil {
			g = &group{}
			components[root] = g
			order = append(order, root)
		}
		if i < len(rb) {
			g.before = append(g.before, rb[i])
		} else {
			g.after = append(g.after, ra[i-len(rb)])
		}
	}
	for _, root := range order {
		g := components[root]
		switch {
		case len(g.before) == 1 && len(g.after) == 1:
			g.basis = "lineage"
		case len(g.before) == 1 && len(g.after) == 0 && afterComplete:
			g.basis = "route_removed"
		case len(g.before) >= 1 && len(g.after) == 0:
			g.basis = "unmatched"
		case len(g.before) == 0 && len(g.after) == 1:
			g.basis = "new_install"
		case len(g.before) == 0:
			g.basis = "new_install"
		default:
			g.basis = "ambiguous"
		}
		if g.basis == "unmatched" && len(g.before) > 1 || g.basis == "new_install" && len(g.after) > 1 {
			// Unrelated copies of one package share no lineage: report them one by one.
			for _, u := range g.before {
				groups = append(groups, group{before: []*unit{u}, basis: map[bool]string{true: "route_removed", false: "unmatched"}[afterComplete]})
			}
			for _, u := range g.after {
				groups = append(groups, group{after: []*unit{u}, basis: "new_install"})
			}
			continue
		}
		groups = append(groups, *g)
	}
	return groups
}

// reparent folds removed routes and unmatched new copies of one package into one ambiguous
// group when a new copy is not proved outside a removed copy's advisories: a copy that lost its
// route while a still-vulnerable copy of the package appeared elsewhere may simply have moved,
// so neither a clear nor a new install is proved. New copies proved clean stay new installs and
// the removals beside them keep their clears.
func reparent(groups []group, atRisk func(removed, added *unit) bool) []group {
	var removed, added []group
	var kept []group
	for _, g := range groups {
		switch g.basis {
		case "route_removed":
			removed = append(removed, g)
		case "new_install":
			added = append(added, g)
		default:
			kept = append(kept, g)
		}
	}
	merged := group{basis: "ambiguous", reparented: true}
	risky := map[int]bool{}
	for i, a := range added {
		for _, r := range removed {
			if atRisk(r.before[0], a.after[0]) {
				risky[i] = true
			}
		}
	}
	if len(risky) == 0 {
		return groups
	}
	for _, r := range removed {
		merged.before = append(merged.before, r.before...)
	}
	for i, a := range added {
		if risky[i] {
			merged.after = append(merged.after, a.after...)
		} else {
			kept = append(kept, a)
		}
	}
	return append(kept, merged)
}

// atRisk reports whether a new copy could carry an advisory of a removed copy: it is reported
// affected, has the removed copy's version, or is not proved outside one of its predicates.
func (b *builder) atRisk(removed, added *unit) bool {
	if added.unknown || len(added.affected) != 0 || added.version == removed.version {
		return true
	}
	match := matcherFor(b.pp.Ecosystem)
	for k := range removed.affected {
		e := b.cat.entries[k]
		if e == nil || e.before == nil {
			return true
		}
		if affected, supported := evaluate(match, b.pp.Ecosystem, e.before, removed.version, added.version); affected || !supported {
			return true
		}
	}
	return false
}

// matchRecords pairs records of one package by version through the full inventory: an
// unchanged pin, a single replacement version or a proved removal.
func (b *builder) matchRecords(name string, before, after []*unit) []group {
	bs, as := b.pp.Before, b.pp.After
	var groups []group
	usedA := map[*unit]bool{}
	afterVersions := as.versions[name]
	for _, u := range before {
		var counterpart *unit
		for _, a := range after {
			if a.version == u.version {
				counterpart = a
			}
		}
		switch {
		case counterpart != nil:
			groups = append(groups, group{before: []*unit{u}, after: []*unit{counterpart}, basis: "same_version"})
			usedA[counterpart] = true
		case as.versions == nil:
			groups = append(groups, group{before: []*unit{u}, basis: "inventory_unavailable"})
		case slices.Contains(afterVersions, u.version):
			// The same pin is installed but the after detector reported nothing for it.
			ghost := &unit{key: "record:" + name + "@" + u.version, precision: PrecisionRecord, name: name, version: u.version,
				scope: u.scope, affected: map[string]bool{}, members: u.members}
			groups = append(groups, group{before: []*unit{u}, after: []*unit{ghost}, basis: "same_version"})
		case len(afterVersions) == 0 && as.complete:
			groups = append(groups, group{before: []*unit{u}, basis: "record_removed"})
		case len(afterVersions) == 0:
			groups = append(groups, group{before: []*unit{u}, basis: "unmatched"})
		case len(afterVersions) == 1:
			var counterpartA *unit
			for _, a := range after {
				if a.version == afterVersions[0] && !usedA[a] {
					counterpartA = a
				}
			}
			if counterpartA == nil {
				counterpartA = &unit{key: "record:" + name + "@" + afterVersions[0], precision: PrecisionRecord, name: name,
					version: afterVersions[0], scope: u.scope, affected: map[string]bool{}, members: u.members}
			} else {
				usedA[counterpartA] = true
			}
			groups = append(groups, group{before: []*unit{u}, after: []*unit{counterpartA}, basis: "replacement"})
		default:
			groups = append(groups, group{before: []*unit{u}, basis: "record_ambiguous"})
		}
	}
	for _, a := range after {
		if usedA[a] {
			continue
		}
		basis := "new_install"
		if bs.versions != nil && slices.Contains(bs.versions[name], a.version) {
			basis = "same_version_new_report"
		}
		groups = append(groups, group{after: []*unit{a}, basis: basis})
	}
	return groups
}

// outcome is one advisory transition decision.
type outcome struct {
	result    string
	basis     string
	precision string
	reasons   []string
}

func (b *builder) groupRows(g group) {
	pp := b.pp
	keys := map[string]bool{}
	for _, u := range g.before {
		for k := range u.affected {
			keys[k] = true
		}
	}
	for _, u := range g.after {
		for k := range u.affected {
			keys[k] = true
		}
	}
	rowsFor := map[*unit][]*Row{}
	results := map[*unit][]string{}
	for _, k := range sortedKeys(keys) {
		e := b.cat.entries[k]
		inBefore, inAfter := false, false
		for _, u := range g.before {
			inBefore = inBefore || u.affected[k]
		}
		for _, u := range g.after {
			inAfter = inAfter || u.affected[k]
		}
		o := b.decide(g, k, e, inBefore, inAfter)
		row := Row{Outcome: o.result, MatchBasis: o.basis, Precision: o.precision, Reasons: append(o.reasons, b.whyFor(o)...)}
		row.Reasons = append(row.Reasons, reachChanges(g)...)
		if e != nil {
			row.Advisory = &RowAdvisory{Key: k, IDs: entryIDs(e), Before: advisoryFacts(e.before), After: advisoryFacts(e.after)}
		} else {
			row.Advisory = &RowAdvisory{Key: k, IDs: []string{}}
		}
		evidence := []string{"advisory:" + k}
		for _, u := range g.before {
			row.Before.Units = append(row.Before.Units, rowUnit(u))
			row.Before.Affected = append(row.Before.Affected, sortedKeys(u.affected)...)
			row.Refs = append(row.Refs, findingRefs(pp.Before, u)...)
			evidence = append(evidence, "before:"+u.key)
		}
		for _, u := range g.after {
			row.After.Units = append(row.After.Units, rowUnit(u))
			row.After.Affected = append(row.After.Affected, sortedKeys(u.affected)...)
			row.Refs = append(row.Refs, findingRefs(pp.After, u)...)
			evidence = append(evidence, "after:"+u.key)
		}
		row.Before.Present, row.After.Present = len(g.before) != 0, len(g.after) != 0
		slices.SortFunc(row.Refs, func(x, y Ref) int { return cmp.Or(cmp.Compare(x.Side, y.Side), cmp.Compare(x.Key, y.Key)) })
		row.Refs = slices.Compact(row.Refs)
		r := b.d.addRow(pp, KindAdvisory, g.subject(), evidence, row, &rowMeta{before: g.before, after: g.after, entry: e})
		for _, u := range g.before {
			if u.affected[k] {
				rowsFor[u] = append(rowsFor[u], r)
				results[u] = append(results[u], o.result)
			}
		}
		for _, u := range g.after {
			if u.affected[k] {
				rowsFor[u] = append(rowsFor[u], r)
				results[u] = append(results[u], o.result)
			}
		}
	}
	ambiguous := g.basis == "ambiguous"
	predecessorAffected := len(g.before) == 1 && len(g.before[0].affected) != 0
	for i, units := range [][]*unit{g.before, g.after} {
		for _, u := range units {
			if len(u.affected) == 0 && !u.unknown {
				continue
			}
			lu := &ledgerUnit{pp: pp, side: i, u: u, affected: len(u.affected) != 0, unknown: u.unknown, rows: rowsFor[u], ambiguous: ambiguous}
			lu.band = b.unitBand(u)
			if lu.affected {
				lu.class = classify(i, results[u], ambiguous, predecessorAffected && len(g.after) == 1)
			}
			b.d.ledger = append(b.d.ledger, lu)
		}
	}
}

func (b *builder) unitBand(u *unit) string {
	best := "unknown"
	for k := range u.affected {
		if e := b.cat.entries[k]; e != nil && severityRank[e.band()] > severityRank[best] {
			best = e.band()
		}
	}
	return best
}

// reachChanges lists the members a matched unit gained or lost.
func reachChanges(g group) []string {
	if len(g.before) != 1 || len(g.after) != 1 || g.before[0].precision != PrecisionCopy {
		return nil
	}
	dirs := func(u *unit) map[string]bool {
		out := map[string]bool{}
		for _, m := range u.members {
			out[m.Dir] = true
		}
		return out
	}
	before, after := dirs(g.before[0]), dirs(g.after[0])
	var reasons []string
	for _, d := range sortedKeys(after) {
		if !before[d] {
			reasons = append(reasons, "reach_gained:"+d)
		}
	}
	for _, d := range sortedKeys(before) {
		if !after[d] {
			reasons = append(reasons, "reach_lost:"+d)
		}
	}
	return reasons
}

// classify turns a unit's per-advisory outcomes into its distinct-unit class.
func classify(side int, results []string, ambiguous, survivor bool) string {
	if side == 0 {
		switch {
		case ambiguous:
			return OutcomeInconclusive
		case slices.Contains(results, OutcomeRemaining):
			return OutcomeRemaining
		case slices.Contains(results, OutcomeInconclusive) || len(results) == 0:
			return OutcomeInconclusive
		default:
			return OutcomeCleared
		}
	}
	switch {
	case ambiguous:
		return "unresolved"
	case survivor:
		return "survivor"
	case len(results) != 0 && !slices.ContainsFunc(results, func(r string) bool { return r != OutcomeNew }):
		return OutcomeNew
	default:
		return "unresolved"
	}
}

func (g group) subject() string {
	for _, u := range g.before {
		return u.name
	}
	for _, u := range g.after {
		return u.name
	}
	return ""
}

func rowUnit(u *unit) RowUnit {
	members := []string{}
	for _, m := range u.members {
		members = append(members, m.Dir+":"+m.Scope)
	}
	id := strings.TrimPrefix(strings.TrimPrefix(u.key, "copy:"), "record:")
	return RowUnit{ID: id, Anchor: u.anchor, AnchorFallback: u.fallback, Location: u.location, Name: u.name, Version: u.version,
		Scope: u.scope, Members: sortedUnique(members)}
}

func (b *builder) whyFor(o outcome) []string {
	if o.result == OutcomeInconclusive && !b.comparable {
		return b.why
	}
	return nil
}

// decide applies the comparison rules to one advisory of one group. Without a bound pair the
// project lineage is unproven: a unit that is merely absent after earns no clear, and a clear on a
// matched unit carries the binding reason.
func (b *builder) decide(g group, k string, e *entry, inBefore, inAfter bool) outcome {
	o := b.decideBound(g, k, e, inBefore, inAfter)
	if o.result != OutcomeCleared || b.d.Pair.Binding.Status == "bound" {
		return o
	}
	// A lineage conflict makes the pair incomparable: no row of it may count as cleared.
	if len(g.after) == 0 || b.d.Pair.Binding.Status == "conflict" {
		return outcome{result: OutcomeInconclusive, basis: g.basis, precision: PrecisionInconclusive, reasons: []string{"binding_" + b.d.Pair.Binding.Status}}
	}
	o.reasons = append(slices.Clone(o.reasons), "binding_"+b.d.Pair.Binding.Status)
	return o
}

func (b *builder) decideBound(g group, k string, e *entry, inBefore, inAfter bool) outcome {
	prec := PrecisionCopy
	if len(g.before) != 0 && g.before[0].precision == PrecisionRecord || len(g.after) != 0 && g.after[0].precision == PrecisionRecord {
		prec = PrecisionRecord
	}
	inconclusive := func(reasons ...string) outcome {
		return outcome{result: OutcomeInconclusive, basis: g.basis, precision: PrecisionInconclusive, reasons: reasons}
	}
	if g.reparented {
		return inconclusive("ambiguous_lineage", "ambiguous_replacement")
	}
	if g.basis == "ambiguous" || g.basis == "record_ambiguous" {
		return inconclusive("ambiguous_lineage")
	}
	if e != nil && e.ambiguous != "" {
		return inconclusive(e.ambiguous)
	}
	if !inBefore {
		// The advisory affects an after unit only.
		var pred *unit
		if len(g.before) == 1 {
			pred = g.before[0]
		}
		switch {
		case !b.comparable:
			return inconclusive()
		case pred == nil && (g.basis == "new_install" || g.basis == "same_version_new_report"):
			if !b.pp.Before.complete {
				return inconclusive("baseline_incomplete")
			}
			if g.basis == "same_version_new_report" {
				return outcome{result: OutcomeNew, basis: g.basis, precision: prec, reasons: []string{"newly_reported"}}
			}
			return outcome{result: OutcomeNew, basis: g.basis, precision: prec, reasons: []string{"remediation_regression", "new_install"}}
		case pred == nil:
			return inconclusive("baseline_incomplete")
		case pred.unknown:
			return inconclusive("before_unit_unknown")
		case pred.version == g.after[0].version:
			return outcome{result: OutcomeNew, basis: g.basis, precision: prec, reasons: []string{"newly_reported"}}
		default:
			return outcome{result: OutcomeNew, basis: g.basis, precision: prec, reasons: []string{"remediation_regression"}}
		}
	}
	if len(g.after) == 0 {
		switch {
		case g.basis != "route_removed" && g.basis != "record_removed":
			return inconclusive("after_graph_incomplete")
		case !b.comparable:
			return inconclusive()
		default:
			return outcome{result: OutcomeCleared, basis: g.basis, precision: prec, reasons: []string{"route_removed"}}
		}
	}
	a, before := g.after[0], g.before[0]
	switch {
	case inAfter:
		return outcome{result: OutcomeRemaining, basis: g.basis, precision: prec}
	case !b.comparable:
		return inconclusive()
	case a.unknown:
		return inconclusive("after_unit_unknown")
	case a.version == before.version:
		return inconclusive("feed_omission_same_version")
	case prec == PrecisionRecord && b.pp.Before.p.Runtime != b.pp.After.p.Runtime:
		return inconclusive("environment_changed")
	case prec == PrecisionRecord && b.pp.Before.p.Runtime == "":
		// No captured markers or platform on either side: equal emptiness proves no environment.
		return inconclusive("environment_unobserved")
	case prec == PrecisionRecord && slices.Contains(b.pp.After.p.Provided, a.name):
		return inconclusive("replaced_or_provided")
	}
	matcher := matcherFor(b.pp.Ecosystem)
	var predicate *Advisory
	if e != nil {
		predicate = e.before
	}
	if predicate == nil {
		return inconclusive("predicate_unavailable")
	}
	verdict, supported := evaluate(matcher, b.pp.Ecosystem, predicate, before.version, a.version)
	switch {
	case !supported:
		return inconclusive("predicate_unsupported")
	case verdict:
		return inconclusive("predicate_contradicts_detector")
	case b.d.Pair.Frozen:
		return outcome{result: OutcomeCleared, basis: g.basis + "+frozen_source", precision: prec}
	case e.predicateEvidenced():
		return outcome{result: OutcomeCleared, basis: g.basis + "+common_predicate", precision: prec}
	default:
		// The successor lies outside the range the baseline observed, but nothing evidences that
		// range in the changed state: a live feed that stopped reporting the advisory cannot be
		// told apart from a fix. The reason tells a reviewer that a frozen-source rerun decides it.
		return inconclusive("source_not_comparable", "successor_outside_before_predicate")
	}
}

type matcher func(version, constraint string) (bool, bool)

func matcherFor(ecosystem string) matcher {
	switch ecosystem {
	case "npm", "pnpm":
		return npm.MatchRange
	case "composer":
		return model.MatchComposerConstraint
	default:
		return model.MatchPythonSpecifier
	}
}

// evaluate reports whether version is still inside an advisory's predicate: its affected
// range, or for fix-version evidence, whether no reported fix lies above from and at or below
// version.
func evaluate(match matcher, ecosystem string, a *Advisory, from, version string) (affected, supported bool) {
	if a.Affected != "" {
		return match(version, a.Affected)
	}
	if len(a.FixVersions) == 0 {
		return false, false
	}
	compare := func(x, y string) (int, bool) {
		switch ecosystem {
		case "npm", "pnpm":
			if !model.IsVersion(x) || !model.IsVersion(y) {
				return 0, false
			}
			return model.CompareVersions(x, y), true
		case "composer":
			return model.CompareComposerVersions(x, y), true
		default:
			return model.ComparePythonVersions(x, y)
		}
	}
	// One fix version: the successor is fixed when it reaches a fix above the baseline. Several
	// fix versions usually belong to separate release lines, so reaching a lower line's fix does
	// not fix a version on a higher line: the successor must reach the highest fix, or a fix on
	// its own major.minor line. Anything else is unsupported, never fixed.
	highest, line, raised := true, false, false
	for _, fix := range a.FixVersions {
		up, ok1 := compare(fix, version)
		above, ok2 := compare(fix, from)
		if !ok1 || !ok2 {
			return false, false
		}
		if up > 0 {
			highest = false
		}
		raised = raised || above > 0
		if up <= 0 && above > 0 && (len(a.FixVersions) == 1 || releaseLine(fix) != "" && releaseLine(fix) == releaseLine(version)) {
			line = true
		}
	}
	switch {
	case line || highest && raised && len(a.FixVersions) > 1:
		return false, true
	case len(a.FixVersions) > 1:
		return false, false
	default:
		return true, true
	}
}

// releaseLine is the major.minor prefix of a dotted numeric version, or "" when it has none.
func releaseLine(version string) string {
	parts := strings.SplitN(strings.TrimPrefix(version, "v"), ".", 3)
	if len(parts) < 2 {
		return ""
	}
	for _, p := range parts[:2] {
		if p == "" || strings.Trim(p, "0123456789") != "" {
			return ""
		}
	}
	return parts[0] + "." + parts[1]
}
