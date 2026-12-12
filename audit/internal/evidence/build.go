package evidence

import (
	"bytes"
	"cmp"
	"encoding/json"
	"slices"
)

// Limit codes, a closed list; a code with a colon takes a suffix.
const (
	limitCopiesNotComputed = "copies_not_computed:"
	limitRecordPrecision   = "locations_record_precision:"
	limitLocationsCap      = "locations_cap"
	limitSectionCut        = "section_cut:"
	limitSingleDetector    = "single_detector"
	limitNotCaptured       = "response_not_captured:"
	limitScopeNotAudited   = "scope_not_audited:"
	limitLegacyBundle      = "legacy_bundle:"
)

// Build derives the evidence from the validated bundle. It reads nothing beyond its input and
// never fails on content: what the bundle cannot support is null with a reason.
func Build(in Input) (Evidence, error) {
	f := in.Findings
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
		v := projectView{index: i, project: p, records: p.Status == "audited" && !s.unstable()}
		if v.records {
			v.copies = computedCopies(in, i, p)
			switch {
			case v.copies == nil && nodeEcosystem(p.Ecosystem):
				e.Limits = append(e.Limits, limitCopiesNotComputed+p.Dir)
			case v.copies == nil:
				e.Limits = append(e.Limits, limitRecordPrecision+p.Dir)
			}
		}
		views = append(views, v)
	}
	e.Exposure = exposure(views, excluded, f.Scope)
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

func exposure(views []projectView, excluded []string, runScope string) Exposure {
	x := Exposure{Units: slices.Clone(unitDefinitions), AssociationPrecision: precision(views), Native: []Native{},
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
}

// complete is false when any section holds a null count, a non-final source state, an
// excluded lock or a cut.
func (e Evidence) complete() bool {
	for _, s := range []ScopeCounts{e.Exposure.Scopes.All, e.Exposure.Scopes.Prod, e.Exposure.Scopes.Dev, e.Exposure.Scopes.Unknown} {
		for _, c := range []Count{s.AffectedCopies, s.AdvisoryAssociations, s.AffectedRecords, s.DistinctAdvisories} {
			if c.Value == nil {
				return false
			}
		}
	}
	for _, n := range e.Exposure.Native {
		if n.Value == nil {
			return false
		}
	}
	for _, o := range e.Exposure.Overlap {
		if o.Value == nil {
			return false
		}
	}
	for _, row := range e.Sources {
		if row.State != stateMatches && row.State != stateNoMatches {
			return false
		}
	}
	return len(e.Exposure.ExcludedLocks) == 0 && e.Locations.Omitted == 0 && e.Locations.Cut == 0
}

// Marshal encodes the evidence as compact canonical JSON with one trailing LF, cutting
// location rows from the end until the file fits FileLimit. The header and exposure are never
// cut.
func Marshal(e Evidence) ([]byte, error) {
	data, err := encode(e)
	if err != nil || len(data) <= FileLimit {
		return data, err
	}
	rows := e.Locations.Rows
	fits := func(keep int) ([]byte, bool, error) {
		cut := e
		cut.Locations.Rows = rows[:keep]
		cut.Locations.Cut = len(rows) - keep
		cut.Complete = false
		cut.Limits = append(slices.Clone(e.Limits), limitSectionCut+"locations")
		slices.Sort(cut.Limits)
		cut.Limits = slices.Compact(cut.Limits)
		data, err := encode(cut)
		return data, err == nil && len(data) <= FileLimit, err
	}
	low, high := 0, len(rows)
	for low < high {
		mid := (low + high + 1) / 2
		if _, ok, err := fits(mid); err != nil {
			return nil, err
		} else if ok {
			low = mid
		} else {
			high = mid - 1
		}
	}
	data, _, err = fits(low)
	return data, err
}

func encode(e Evidence) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(e)
	return buf.Bytes(), err
}
