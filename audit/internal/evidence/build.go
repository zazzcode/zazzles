package evidence

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Limit codes, a closed list; a code with a colon takes a suffix.
const (
	limitCopiesNotComputed = "copies_not_computed:"
	limitRecordPrecision   = "locations_record_precision:"
	limitLocationsCap      = "locations_cap"
	limitSectionCut        = "section_cut:"
	limitSingleDetector    = "single_detector"
	limitOSVRangesAbsent   = "osv_ranges_absent"
	limitNotCaptured       = "response_not_captured:"
	limitScopeNotAudited   = "scope_not_audited:"
	limitLegacyBundle      = "legacy_bundle:"
)

// ErrLimit is evidence whose sections that are never cut exceed FileLimit on their own.
var ErrLimit = errors.New("evidence_limit")

// Informational limit codes and null reasons, a closed list: by design, or a gap no rerun of
// Audit closes, so they never make the evidence incomplete. Every other limit code and null
// reason is actionable and does.
var (
	informationalLimits  = []string{limitSingleDetector, limitNotCaptured, limitScopeNotAudited}
	informationalReasons = []string{reasonRecordScope, reasonScopeNotAudited}
)

// actionableLimit reports whether a limit code makes the evidence incomplete.
func actionableLimit(code string) bool {
	return !slices.ContainsFunc(informationalLimits, func(l string) bool {
		if strings.HasSuffix(l, ":") {
			return strings.HasPrefix(code, l)
		}
		return code == l
	})
}

// actionableNull reports whether a value is null for a reason other than an informational one.
func actionableNull(value *int, reason *string) bool {
	return value == nil && (reason == nil || !slices.Contains(informationalReasons, *reason))
}

// Build derives the evidence from the validated bundle. It reads nothing beyond its input and
// never fails on content: what the bundle cannot support is null with a reason.
func Build(in Input) (Evidence, error) {
	f := in.Findings
	in.Graph = memoGraph(in.Graph)
	e := Evidence{Schema: Schema, Kind: "run", Algorithm: Algorithm, Limits: []string{}, Sources: []SourceRow{},
		Disagreements: []Disagreement{}, Needs: []Need{},
		Graph: Graph{InconsistentEdges: []InconsistentEdge{}, UncheckedEdges: map[string]int{}, Gaps: map[string]int{}},
		Bundle: Bundle{TargetRevision: optional(f.TargetRevision), GeneratedAt: f.GeneratedAt, AuditVersion: f.AuditVersion,
			FindingsSHA256: in.FindingsSHA256, RemediationSHA256: optional(in.RemediationSHA256)}}
	if in.Run != nil {
		e.Bundle.Mode = optional(in.Run.Mode)
	} else {
		e.Limits = append(e.Limits, limitLegacyBundle+"raw/run.json")
	}
	s := sourceBuilder{in: in, generated: f.GeneratedAt}
	var views []projectView
	var excluded []string
	var selected []int
	for i, p := range f.Projects {
		if in.Project != "" && p.Dir != in.Project {
			continue
		}
		selected = append(selected, i)
		if p.Status == "excluded" {
			excluded = append(excluded, p.Dir)
			continue
		}
		v := projectView{index: i, project: p, records: suppliesRecords(p) && !s.unstable()}
		if v.records {
			v.copies = computedCopies(in, i, p)
			switch {
			case v.copies == nil && model.NodeEcosystem(p.Ecosystem):
				e.Limits = append(e.Limits, limitCopiesNotComputed+p.Dir)
			case v.copies == nil:
				e.Limits = append(e.Limits, limitRecordPrecision+p.Dir)
			}
		}
		views = append(views, v)
	}
	e.Exposure = exposure(views, excluded, f)
	var memberLimits []string
	e.Exposure.ExcludedLocks, memberLimits = excludedLocks(in)
	e.Limits = append(e.Limits, memberLimits...)
	for _, v := range views {
		e.Exposure.Native = append(e.Exposure.Native, s.native(v))
	}
	for _, scope := range []string{"all", "prod", "dev", statusUnknown} {
		if !audited(f.Scope, scope) {
			e.Limits = append(e.Limits, limitScopeNotAudited+scope)
		}
	}
	rows, omitted := locations(in, views)
	e.Locations = Locations{Rows: append([]Location{}, rows...), Omitted: omitted}
	if omitted > 0 {
		e.Limits = append(e.Limits, limitLocationsCap)
	}
	if in.Policy != nil {
		e.Disagreements = append(e.Disagreements, disagreements(in.Policy, views)...)
		var limits []string
		e.Graph, limits = consistency(in, views)
		e.Limits = append(e.Limits, limits...)
	}
	if sources := f.Run.EffectiveAdvisoryOptions().Sources; !model.EnrichedDetails(f.AdvisoryDetails) || !slices.Contains(sources, "osv") {
		e.Limits = append(e.Limits, limitOSVRangesAbsent)
	}
	e.Needs = needs(e.Exposure.ExcludedLocks)
	e.Sources = append(e.Sources, s.rows(selected)...)
	for _, row := range e.Sources {
		switch row.Role {
		case roleDetector:
			e.Limits = append(e.Limits, limitSingleDetector)
		case roleEnrichment:
			e.Limits = append(e.Limits, limitNotCaptured+row.Source)
		}
	}
	e.order()
	e.Complete = e.complete()
	return e, nil
}

// memoGraph reads each project's saved graph once for every section that needs it.
func memoGraph(read func(int) *facts.Graph) func(int) *facts.Graph {
	if read == nil {
		return nil
	}
	graphs := map[int]*facts.Graph{}
	return func(i int) *facts.Graph {
		if g, ok := graphs[i]; ok {
			return g
		}
		graphs[i] = read(i)
		return graphs[i]
	}
}

// needs lists the evidence Audit does not observe, owned by the Framework; deployment context
// only when a member lock was not audited.
func needs(excluded []ExcludedLock) []Need {
	reasons := [][2]string{
		{"installation", "audit_installs_nothing"},
		{"graph_validation", "lock_only_partial:graph.inconsistent_edges,graph.unchecked_edges"},
		{"tests", "audit_runs_no_tests"},
		{"hosted_checks", "audit_runs_no_hosted_checks"},
		{"installed_inventory", "installed_inventory_not_captured"},
	}
	if len(excluded) > 0 {
		reasons = append(reasons, [2]string{"deployment_context", "member_lock_not_audited"})
	}
	out := []Need{}
	for _, r := range reasons {
		out = append(out, Need{Need: r[0], Status: "not_observed_by_audit", Owner: "framework", Reason: r[1]})
	}
	slices.SortFunc(out, func(a, b Need) int { return cmp.Compare(a.Need, b.Need) })
	return out
}

func exposure(views []projectView, excluded []string, f model.Findings) Exposure {
	runScope := f.Scope
	x := Exposure{Units: units(f.Projects), AssociationPrecision: precision(views), Native: []Native{},
		NotCovered: notCovered(views, excluded), ExcludedLocks: []ExcludedLock{}}
	x.Scopes = Scopes{All: scopeCounts(views, runScope, "all"), Prod: scopeCounts(views, runScope, "prod"),
		Dev: scopeCounts(views, runScope, "dev"), Unknown: scopeCounts(views, runScope, statusUnknown)}
	x.Overlap = overlap(views, runScope, x.Scopes)
	return x
}

// order sorts rows bytewise on project, then section key, and sets sorted and unique.
func (e *Evidence) order() {
	slices.Sort(e.Limits)
	e.Limits = slices.Compact(e.Limits)
	x := &e.Exposure
	slices.SortStableFunc(x.AssociationPrecision, func(a, b Precision) int { return cmp.Compare(a.Project, b.Project) })
	slices.SortStableFunc(x.Native, func(a, b Native) int { return cmp.Or(cmp.Compare(a.Project, b.Project), cmp.Compare(a.Tool, b.Tool)) })
	slices.SortStableFunc(x.NotCovered, func(a, b NotCovered) int {
		return cmp.Or(cmp.Compare(a.Project, b.Project), cmp.Compare(a.Reason, b.Reason))
	})
	slices.SortStableFunc(e.Sources, func(a, b SourceRow) int {
		return cmp.Or(cmp.Compare(a.Project, b.Project), cmp.Compare(a.Scope, b.Scope), cmp.Compare(a.Source, b.Source))
	})
	slices.SortFunc(e.Disagreements, func(a, b Disagreement) int {
		return cmp.Or(cmp.Compare(a.Project, b.Project), cmp.Compare(a.Package, b.Package), compareOptional(a.Version, b.Version),
			cmp.Compare(a.ID, b.ID))
	})
	slices.SortFunc(e.Graph.InconsistentEdges, func(a, b InconsistentEdge) int {
		return cmp.Or(cmp.Compare(a.Project, b.Project), cmp.Compare(a.From, b.From), cmp.Compare(a.Name, b.Name), cmp.Compare(a.Reason, b.Reason))
	})
}

// complete is false when any section holds an actionable null, a non-final source state, an
// excluded lock or a cut, or when any limit is actionable.
func (e Evidence) complete() bool {
	for _, s := range []ScopeCounts{e.Exposure.Scopes.All, e.Exposure.Scopes.Prod, e.Exposure.Scopes.Dev, e.Exposure.Scopes.Unknown} {
		for _, c := range []Count{s.AffectedCopies, s.AdvisoryAssociations, s.AffectedRecords, s.DistinctAdvisories} {
			if actionableNull(c.Value, c.Reason) {
				return false
			}
		}
	}
	for _, n := range e.Exposure.Native {
		if actionableNull(n.Value, n.Reason) {
			return false
		}
	}
	for _, o := range e.Exposure.Overlap {
		if actionableNull(o.Value, o.Reason) {
			return false
		}
	}
	for _, row := range e.Sources {
		if !row.Final() {
			return false
		}
	}
	return !slices.ContainsFunc(e.Limits, actionableLimit) && len(e.Exposure.ExcludedLocks) == 0 && e.Locations.Omitted == 0 &&
		e.Locations.Cut == 0 && e.DisagreementsCut == 0 && e.Graph.Cut == 0
}

// cuts are the sections Marshal shortens to fit FileLimit, in order, each keeping its first
// rows and counting the rest. The header and exposure are never cut.
var cuts = []struct {
	name string
	rows func(Evidence) int
	keep func(e *Evidence, keep, total int)
}{
	{"locations", func(e Evidence) int { return len(e.Locations.Rows) }, func(e *Evidence, keep, total int) {
		e.Locations.Rows, e.Locations.Cut = e.Locations.Rows[:keep], total-keep
	}},
	{"disagreements", func(e Evidence) int { return len(e.Disagreements) }, func(e *Evidence, keep, total int) {
		e.Disagreements, e.DisagreementsCut = e.Disagreements[:keep], total-keep
	}},
	{"graph", func(e Evidence) int { return len(e.Graph.InconsistentEdges) }, func(e *Evidence, keep, total int) {
		e.Graph.InconsistentEdges, e.Graph.Cut = e.Graph.InconsistentEdges[:keep], total-keep
	}},
}

// Marshal encodes the evidence as compact canonical JSON with one trailing LF. Over FileLimit,
// it cuts rows from the end of locations, then disagreements, then graph, until the file fits,
// or fails with ErrLimit when it cannot.
func Marshal(e Evidence) ([]byte, error) {
	_, data, err := Fit(e)
	return data, err
}

// Fit returns the evidence as Marshal writes it, cut to FileLimit, with its encoding. The views
// render the returned struct, so they show what evidence.json holds. When the sections that are
// never cut exceed FileLimit alone, it returns ErrLimit and no bytes.
func Fit(e Evidence) (Evidence, []byte, error) {
	data, err := encode(e)
	if err != nil || len(data) <= FileLimit {
		return e, data, err
	}
	e.Complete = false
	for _, section := range cuts {
		total := section.rows(e)
		if total == 0 {
			continue
		}
		e.Limits = append(slices.Clone(e.Limits), limitSectionCut+section.name)
		slices.Sort(e.Limits)
		trial := func(keep int) (Evidence, []byte, bool, error) {
			cut := e
			section.keep(&cut, keep, total)
			data, err := encode(cut)
			return cut, data, err == nil && len(data) <= FileLimit, err
		}
		if _, _, ok, err := trial(0); err != nil {
			return e, nil, err
		} else if !ok {
			section.keep(&e, 0, total)
			continue
		}
		low, high := 0, total
		for low < high {
			mid := (low + high + 1) / 2
			if _, _, ok, err := trial(mid); err != nil {
				return e, nil, err
			} else if ok {
				low = mid
			} else {
				high = mid - 1
			}
		}
		cut, data, _, err := trial(low)
		return cut, data, err
	}
	if data, err = encode(e); err != nil {
		return e, nil, err
	} else if len(data) > FileLimit {
		return e, nil, ErrLimit
	}
	return e, data, nil
}

func encode(e Evidence) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(e)
	return buf.Bytes(), err
}
