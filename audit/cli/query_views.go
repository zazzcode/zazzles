package cli

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
)

// summary states the verdict's totals. With stored records it checks the saved schedule and
// reads dependencies.jsonl and digest.md. --units and --project also read findings.json.
func (q *queryBundle) summary(o queryOptions) ([]outLine, error) {
	if o.memberView != nil {
		return q.memberSummary(o)
	}
	if err := q.loadRecords(); err != nil {
		return nil, err
	}
	totals, err := q.totals(o.project)
	if err != nil {
		return nil, err
	}
	stats := q.summaryRecordStats(o.project, nil)
	total := 0
	for _, n := range totals.ByScope {
		total += n
	}
	out := object{{"unit", "affected_copies"}, {"total", total}, {"prod", totals.ByScope["prod"]}, {"dev", totals.ByScope["dev"]}}
	if n := totals.ByScope["unknown"]; n > 0 {
		out = append(out, entry{"unknown", n})
	}
	limits := totals.Limits
	if limits == nil {
		limits = []string{}
	}
	out = append(out, entry{"by_band", bandObject(totals.ByBand)}, entry{"planned", stats.planned}, entry{"planned_on_steps", stats.onSteps},
		entry{"left", total - stats.planned}, entry{"rows", stats.rowCounts()},
		entry{"residual_lines", stats.lines}, entry{"code_change_likely", stats.likely}, entry{"order", "canonical"},
		entry{"complete", totals.UnknownStatus == 0 && !totals.Partial && totals.NotComputed == 0}, entry{"limits", limits})
	if v := q.m.CandidateEvaluationVersion; v != nil {
		out = append(out, entry{"evaluator", *v})
	}
	if q.m.Selection != nil {
		projects := slices.DeleteFunc(slices.Clone(q.m.Selection.Projects), func(p depdigest.ProjectSelection) bool {
			return o.project != "" && o.project != p.Dir
		})
		if len(projects) > 0 {
			out = append(out, entry{"selection", depdigest.Selection{Projects: projects}})
		}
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

type summaryRecordStats struct {
	rows                            map[string]int
	planned, onSteps, likely, lines int
}

func (s summaryRecordStats) rowCounts() object {
	return object{{"dependency", s.rows["dependency"]}, {"runtime", s.rows["runtime"]},
		{"set", s.rows["set"]}, {"package", s.rows["package"]}}
}

func (q *queryBundle) summaryRecordStats(project string, member *queryMember) summaryRecordStats {
	s := summaryRecordStats{rows: map[string]int{depdigest.KindDependency: 0, depdigest.KindRuntime: 0, depdigest.KindSet: 0, depdigest.KindPackage: 0}}
	for _, r := range q.records {
		if project != "" && r.Project.Dir != project || !member.allowsRecord(r) {
			continue
		}
		if _, counted := s.rows[r.Kind]; counted {
			s.rows[r.Kind]++
		}
		if r.Kind == depdigest.KindResidual {
			s.lines++
		}
		if r.Order == nil {
			continue
		}
		s.lines += len(r.Residual)
		if r.Clears != nil {
			s.planned += r.Clears.Copies
			if r.Basis == "step" {
				s.onSteps += r.Clears.Copies
			}
		}
		if r.CodeChange != nil && r.CodeChange.Hint == "likely" {
			s.likely++
		}
	}
	return s
}

// totals are the verdict's copy counts: read from the stored digest.md when the bundle
// records it, else from the in-memory build.
func (q *queryBundle) totals(project string) (depdigest.Totals, error) {
	if project == "" && q.stored && q.m.Digest != nil {
		data, err := q.load(q.m.Digest.Path, q.m.Digest.SHA256, depdigest.FileLimit)
		if err != nil {
			return depdigest.Totals{}, err
		}
		totals, err := depdigest.ParseTotals(data)
		if err != nil {
			return totals, bundleFailure("invalid", entry{"file", q.m.Digest.Path}, entry{"message", err.Error()})
		}
		return totals, nil
	}
	result, err := q.build()
	if err != nil {
		return depdigest.Totals{}, err
	}
	header := result.Header
	if project != "" {
		header.Projects = slices.DeleteFunc(slices.Clone(header.Projects), func(p depdigest.ProjectHeader) bool { return p.Dir != project })
	}
	return header.Totals(), nil
}

// bandObject lists the non-zero band counts in band order.
func bandObject(counts map[string]int) object {
	out := object{}
	for _, band := range depdigest.Bands {
		if counts[band] > 0 {
			out = append(out, entry{band, counts[band]})
		}
	}
	return out
}

// deps prints the matching record lines as stored.
func (q *queryBundle) deps(o queryOptions) ([]outLine, error) {
	if err := q.loadRecords(); err != nil {
		return nil, err
	}
	decision := q.decisionSet()
	var lines []outLine
	for i, r := range q.records {
		if o.project != "" && r.Project.Dir != o.project || !o.memberView.allowsRecord(r) {
			continue
		}
		if o.decision {
			if !decision[i] {
				continue
			}
		} else if !slices.Contains(o.kinds, r.Kind) {
			continue
		}
		if o.scope != "" && r.Scope != o.scope || len(o.classes) > 0 && (r.Action == nil || !slices.Contains(o.classes, r.Action.Class)) ||
			len(o.bands) > 0 && !slices.Contains(o.bands, worstAffected(r)) {
			continue
		}
		lines = append(lines, q.recordLine(i))
	}
	return q.orNoCopies(o, limited(lines, o.limit))
}

// decisionSet marks the records of the decision set: the rows and residual groups the
// digest's verdict names, computed from record fields.
func (q *queryBundle) decisionSet() map[int]bool {
	type project struct{ dir, ecosystem string }
	runtimeOrder, runtimes := map[project]map[string]int{}, map[project]*depdigest.Record{}
	for i, r := range q.records {
		key := project{r.Project.Dir, r.Project.Ecosystem}
		if runtimeOrder[key] == nil {
			runtimeOrder[key] = map[string]int{}
		}
		if r.Order != nil {
			runtimeOrder[key][r.ID] = *r.Order
		}
		if r.Kind == depdigest.KindRuntime && r.Order != nil {
			runtimes[key] = &q.records[i]
		}
	}
	set := map[int]bool{}
	for i, r := range q.records {
		key := project{r.Project.Dir, r.Project.Ecosystem}
		if (r.Order != nil || r.Kind == depdigest.KindResidual) && depdigest.InDecisionSet(r, runtimeOrder[key], runtimes[key]) {
			set[i] = true
		}
	}
	return set
}

// worstAffected is the worst band with a non-zero count in affected.by_band, or "".
func worstAffected(r depdigest.Record) string {
	for _, band := range depdigest.Bands {
		if r.Affected.ByBand[band] > 0 {
			return band
		}
	}
	return ""
}

// recordLine is a stored record printed as its bytes, with the cells of the table format.
func (q *queryBundle) recordLine(i int) outLine {
	r := q.records[i]
	order := ""
	if r.Order != nil {
		order = itoa(*r.Order)
	}
	class, target := "", ""
	if r.Action != nil {
		class, target = r.Action.Class, r.Action.Target
	}
	if r.Group != nil {
		class = r.Group.Route.Class
	}
	number := func(p *int) string {
		if p == nil {
			return ""
		}
		return itoa(*p)
	}
	clears, leaves := "", ""
	if r.Clears != nil {
		clears = depdigest.CountText(r.Clears)
		if r.Clears.Via != "" {
			clears = "in " + r.Clears.Via
		}
	}
	if r.Leaves != nil {
		leaves = itoa(r.Leaves.Copies)
	}
	if r.Kind == depdigest.KindResidual {
		leaves = itoa(r.Affected.Copies)
	}
	runtimeOrder := map[string]int{}
	for _, other := range q.records {
		if other.Order != nil && other.Project == r.Project {
			runtimeOrder[other.ID] = *other.Order
		}
	}
	table := object{{"#", order}, {"ID", r.ID}, {"ACTION", class}, {"TARGET", target}, {"ALONE", number(r.StandaloneClears)},
		{"CLEARS", clears}, {"LEAVES", leaves}, {"OPEN", number(r.OpenAfter)}, {"FLAGS", strings.Join(depdigest.Flags(r, runtimeOrder), " ")}}
	return outLine{raw: q.lines[i], table: table}
}

// findRecord resolves an ID, or a dependency, package or runtime name, to one record.
func (q *queryBundle) findRecord(key string, o queryOptions) (int, error) {
	var matches []int
	for i, r := range q.records {
		if (o.project == "" || r.Project.Dir == o.project) && r.ID == key && o.memberView.allowsRecord(r) {
			return i, nil
		}
	}
	for i, r := range q.records {
		if o.project != "" && r.Project.Dir != o.project || !o.memberView.allowsRecord(r) {
			continue
		}
		name := r.Name
		switch {
		case r.Package != nil:
			name = r.Package.Name
		case r.Runtime != nil:
			name = r.Runtime.Name
		}
		if name == key && (r.Kind == depdigest.KindDependency || r.Kind == depdigest.KindPackage || r.Kind == depdigest.KindRuntime) {
			matches = append(matches, i)
		}
	}
	switch len(matches) {
	case 0:
		return 0, &queryError{exit: exitUsage, object: object{{"error", "unknown_id"}, {"id", key}}}
	case 1:
		return matches[0], nil
	}
	var ids []string
	for _, i := range matches {
		ids = append(ids, q.records[i].ID)
	}
	return 0, &queryError{exit: exitUsage, object: object{{"error", "ambiguous_name"}, {"name", key}, {"ids", ids}}}
}

// dep prints one record as stored, then one line per affected copy it reaches.
func (q *queryBundle) dep(o queryOptions) ([]outLine, error) {
	if err := q.loadRecords(); err != nil {
		return nil, err
	}
	i, err := q.findRecord(o.args[0], o)
	if err != nil {
		return nil, err
	}
	r := q.records[i]
	lines := []outLine{q.recordLine(i)}
	if r.Kind == depdigest.KindRuntime {
		return lines, nil
	}
	states, err := q.dispositions()
	if err != nil {
		return nil, err
	}
	var copies []outLine
	for _, c := range states {
		if c.Dir != r.Project.Dir || c.Ecosystem != r.Project.Ecosystem || !reaches(r, c) && (o.memberView == nil || c.ClearedBy != r.ID) {
			continue
		}
		scope := c.Scope
		if o.memberView != nil {
			scope = o.memberView.copyScope(c.Dir, c.Ecosystem, c.Members)
			if scope == "" {
				continue
			}
		}
		line := object{{"copy", c.ID}, {"name", c.Name}, {"version", c.Version}, {"scope", scope}, {"band", c.Band}}
		if c.ClearedBy != "" {
			line = append(line, entry{"disposition", "cleared"}, entry{"by", c.ClearedBy})
		} else {
			line = append(line, entry{"disposition", "left"}, entry{"reason", c.Reason})
		}
		if c.Selection != nil {
			line = append(line, entry{"reach", c.Selection.Disposition}).add("other_members", c.Selection.OtherMembers)
		}
		line = line.add("shared_with", slices.DeleteFunc(slices.Clone(c.Subjects), func(id string) bool { return id == r.ID }))
		copies = append(copies, outLine{obj: line})
	}
	return append(lines, limited(copies, o.limit)...), nil
}

// reaches reports whether a copy belongs to a record: reachable from a dependency, cleared by
// a set or by a set's member package, or left in a residual group.
func reaches(r depdigest.Record, c depdigest.CopyState) bool {
	switch r.Kind {
	case depdigest.KindDependency:
		return slices.Contains(c.Subjects, r.ID)
	case depdigest.KindSet:
		return c.ClearedBy == r.ID
	case depdigest.KindPackage:
		return r.Package != nil && c.ClearedBy == r.Package.SetID && c.Name == r.Package.Name
	case depdigest.KindResidual:
		return c.Line == r.ID
	}
	return false
}

// residualGroup accumulates the left copies of one residual grouping key.
type residualGroup struct {
	key            string
	counted, other []depdigest.CopyState
}

// residual groups the left copies by controller, by the residual line that owns them, or by
// reason. By controller, copies counts the left copies only that controller reaches and
// shared those it reaches with others. A controller or reason line prints route only when all
// its copies share one, else routes, the count per route class; an owner line prints the route
// its residual line stores.
func (q *queryBundle) residual(o queryOptions) ([]outLine, error) {
	states, err := q.dispositions()
	if err != nil {
		return nil, err
	}
	// The route each residual line stores, which owner lines print.
	storedRoutes := map[string]depdigest.Route{}
	for _, r := range q.records {
		for _, cause := range r.Residual {
			storedRoutes[cause.ID] = cause.Route
		}
		if r.Group != nil {
			storedRoutes[r.ID] = r.Group.Route
		}
	}
	groups := map[string]*residualGroup{}
	at := func(key string) *residualGroup {
		if groups[key] == nil {
			groups[key] = &residualGroup{key: key}
		}
		return groups[key]
	}
	for _, c := range states {
		if c.ClearedBy != "" || o.project != "" && c.Dir != o.project {
			continue
		}
		if o.memberView != nil {
			c.Scope = o.memberView.copyScope(c.Dir, c.Ecosystem, c.Members)
			if c.Scope == "" {
				continue
			}
		}
		switch o.by {
		case "controller":
			if len(c.Subjects) == 0 {
				at(c.Line).counted = append(at(c.Line).counted, c)
			}
			for _, id := range c.Subjects {
				if len(c.Subjects) == 1 {
					at(id).counted = append(at(id).counted, c)
				} else {
					at(id).other = append(at(id).other, c)
				}
			}
		case "owner":
			at(c.Line).counted = append(at(c.Line).counted, c)
		default:
			at(c.Reason).counted = append(at(c.Reason).counted, c)
		}
	}
	ordered := slices.SortedFunc(maps.Values(groups), func(x, y *residualGroup) int {
		return cmp.Or(cmp.Compare(len(y.counted), len(x.counted)), cmp.Compare(len(y.other), len(x.other)), cmp.Compare(x.key, y.key))
	})
	var lines []outLine
	for _, g := range ordered {
		basis := g.counted
		if len(basis) == 0 {
			basis = g.other
		}
		shared := len(g.other)
		if o.by != "controller" {
			shared = 0
			for _, c := range g.counted {
				if len(c.Subjects) > 1 {
					shared++
				}
			}
		}
		scope, worst := residualScope(basis), ""
		byBand, byReason := map[string]int{}, map[string]int{}
		for _, c := range g.counted {
			byBand[c.Band]++
			byReason[c.Reason]++
		}
		route := depdigest.Route{}
		for _, c := range basis {
			if worst == "" || depdigest.BandRank(c.Band) < depdigest.BandRank(worst) {
				worst, route = c.Band, c.Route
			}
		}
		if o.scope != "" && scope != o.scope || len(o.bands) > 0 && !slices.Contains(o.bands, worst) {
			continue
		}
		reasons := object{}
		for _, reason := range slices.Sorted(maps.Keys(byReason)) {
			reasons = append(reasons, entry{reason, byReason[reason]})
		}
		line := object{{o.by, g.key}, {"copies", len(g.counted)}, {"shared", shared}, {"by_band", bandObject(byBand)},
			{"by_reason", reasons}, {"scope", scope}}
		classes := map[string]int{}
		same := true
		for _, c := range basis {
			classes[c.Route.Class]++
			same = same && c.Route == basis[0].Route
		}
		if stored, ok := storedRoutes[g.key]; ok && o.by == "owner" {
			route, same = stored, true
		}
		if same {
			line = append(line, entry{"route", routeObject(route)})
		} else {
			counts := object{}
			for _, class := range slices.Sorted(maps.Keys(classes)) {
				counts = append(counts, entry{class, classes[class]})
			}
			line = append(line, entry{"routes", counts})
		}
		lines = append(lines, outLine{obj: line})
	}
	return q.orNoCopies(o, limited(lines, o.limit))
}

// routeObject prints a route object.
func routeObject(r depdigest.Route) object {
	return object{{"class", r.Class}}.add("package", r.Package).add("target", r.Target).add("change", r.Change)
}

func residualScope(copies []depdigest.CopyState) string {
	scope := "unknown"
	for _, c := range copies {
		if c.Scope == "prod" {
			return "prod"
		}
		if c.Scope == "dev" {
			scope = "dev"
		}
	}
	return scope
}
