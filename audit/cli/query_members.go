package cli

import (
	"path"
	"slices"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
)

type queryMember struct {
	project       *facts.ProjectCopies
	dirs, closure []string
}

// resolveMember resolves a target-relative directory against the retained member evidence.
func (q *queryBundle) resolveMember(dir, project string) (*queryMember, error) {
	clean := cleanMemberDir(dir)
	companion, err := q.loadCompanion()
	if err != nil {
		return nil, err
	}
	var match *queryMember
	var known []string
	if companion != nil {
		for i := range companion.Projects {
			p := &companion.Projects[i]
			if project != "" && p.Dir != project {
				continue
			}
			for _, m := range p.MemberClosures {
				name := path.Join(p.Dir, m.Dir)
				known = append(known, name)
				if name != clean {
					continue
				}
				if match != nil {
					return nil, usageFailure("ambiguous_member", "member directory belongs to multiple projects")
				}
				match = &queryMember{project: p, dirs: []string{m.Dir}, closure: m.Closure}
			}
		}
	}
	if match != nil {
		return match, nil
	}
	// A recorded workspace may be known even when its graph did not support member reach.
	f, err := q.loadFindings()
	if err != nil {
		return nil, err
	}
	for _, p := range f.Projects {
		if project != "" && p.Dir != project {
			continue
		}
		for _, member := range p.Workspaces {
			if path.Join(p.Dir, member) == clean {
				message := "this bundle has no member attribution for " + dir
				if companion != nil {
					for _, pc := range companion.Projects {
						if pc.Dir == p.Dir && pc.Ecosystem == p.Ecosystem && pc.MemberReason != "" {
							message += ": " + pc.MemberReason
							break
						}
					}
				}
				return nil, usageFailure("member_attribution_unavailable", message)
			}
		}
	}
	slices.Sort(known)
	return nil, &queryError{exit: exitUsage, object: object{{"error", "unknown_member"}, {"member", dir}, {"members", slices.Compact(known)}}}
}

func (m *queryMember) copyScope(dir, ecosystem string, members []facts.MemberReach) string {
	if m.project.Dir != dir || m.project.Ecosystem != ecosystem {
		return ""
	}
	return facts.MemberScope(members, m.dirs)
}

func (m *queryMember) allowsRecord(r depdigest.Record) bool {
	if m == nil {
		return true
	}
	if r.Project.Dir != m.project.Dir || r.Project.Ecosystem != m.project.Ecosystem {
		return false
	}
	for _, dir := range m.dirs {
		if r.Clears != nil && slices.Contains(r.Clears.Members, dir) ||
			r.Leaves != nil && slices.Contains(r.Leaves.Members, dir) ||
			r.Group != nil && slices.Contains(r.Group.Members, dir) {
			return true
		}
	}
	return false
}

func (q *queryBundle) memberSummary(o queryOptions) ([]outLine, error) {
	states, err := q.dispositions()
	if err != nil {
		return nil, err
	}
	m := o.memberView
	states = slices.DeleteFunc(slices.Clone(states), func(c depdigest.CopyState) bool {
		return c.Dir != m.project.Dir || c.Ecosystem != m.project.Ecosystem
	})
	totals, planned, onSteps := depdigest.MemberSummary(states, m.dirs, m.closure)
	prod, dev := 0, 0
	bands := map[string]int{}
	for band, n := range totals.Prod {
		prod += n
		bands[band] += n
	}
	for band, n := range totals.Dev {
		dev += n
		bands[band] += n
	}
	stats := q.summaryRecordStats(o.project, m)
	leftLines := map[string]bool{}
	for _, c := range states {
		if c.ClearedBy == "" && c.Line != "" && facts.MemberScope(c.Members, m.dirs) != "" {
			leftLines[c.Line] = true
		}
	}
	result, err := q.build()
	if err != nil {
		return nil, err
	}
	out := object{{"unit", "affected_copies"}, {"member", o.member}, {"total", prod + dev}, {"prod", prod}, {"dev", dev},
		{"by_band", bandObject(bands)}, {"prod_by_band", bandObject(totals.Prod)}, {"dev_by_band", bandObject(totals.Dev)},
		{"exclusive", totals.Exclusive}, {"planned", planned}, {"planned_on_steps", onSteps}, {"left", prod + dev - planned},
		{"rows", stats.rowCounts()}, {"residual_lines", len(leftLines)}, {"code_change_likely", stats.likely},
		{"order", "canonical"}, {"complete", m.project.Complete}, {"limits", result.Header.Totals().Limits}}
	if v := q.m.CandidateEvaluationVersion; v != nil {
		out = append(out, entry{"evaluator", *v})
	}
	if o.units {
		units, err := q.units(o.project)
		if err != nil {
			return nil, err
		}
		out = append(out, entry{"units", units})
	}
	return []outLine{{obj: out}}, nil
}

// queryCopyScope applies the bundle's saved selection before any extra member filter.
func (q *queryBundle) queryCopyScope(o queryOptions, dir, ecosystem, scope string, members []facts.MemberReach) string {
	if selected := q.m.Selection.For(dir, ecosystem); selected != nil {
		scope = facts.MemberScope(members, selected.Members)
		if scope == "" {
			return ""
		}
	}
	if o.memberView != nil {
		return o.memberView.copyScope(dir, ecosystem, members)
	}
	return scope
}

func (q *queryBundle) queryRouteAllowed(o queryOptions, dir, ecosystem string, route facts.Route) bool {
	member := path.Dir(route.Manifest)
	if selection := q.m.Selection.For(dir, ecosystem); selection != nil && !slices.Contains(selection.Closure, member) {
		return false
	}
	return o.memberView == nil || slices.Contains(o.memberView.closure, member)
}
