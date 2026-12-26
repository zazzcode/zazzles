package cli

import (
	"cmp"
	"path"
	"slices"
	"strings"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/evidence"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/report"
)

// projectCopy is one companion copy with its project.
type projectCopy struct {
	project *facts.ProjectCopies
	copy    facts.Copy
}

// companionCopies lists the companion's copies, or fails when the bundle has none.
func (q *queryBundle) companionCopies(project string) ([]projectCopy, error) {
	if reason := q.noCopies(project); reason != "" {
		return nil, bundleFailure("copies_not_computed", entry{"message", reason})
	}
	companion, err := q.loadCompanion()
	if err != nil {
		return nil, err
	}
	if companion == nil {
		return nil, bundleFailure("copies_not_computed", entry{"message", errNoCompanion.Error()})
	}
	var out []projectCopy
	for i := range companion.Projects {
		p := &companion.Projects[i]
		if project != "" && p.Dir != project {
			continue
		}
		for _, c := range p.Copies {
			out = append(out, projectCopy{project: p, copy: c})
		}
	}
	return out, nil
}

// copyView describes one installed copy, found by copy ID or locator.
func (q *queryBundle) copyView(o queryOptions) ([]outLine, error) {
	copies, err := q.companionCopies(o.project)
	if err != nil {
		return nil, err
	}
	var matches []projectCopy
	for _, pc := range copies {
		if pc.copy.ID == o.args[0] || pc.copy.Location == o.args[0] {
			matches = append(matches, pc)
		}
	}
	if len(matches) == 0 {
		return nil, &queryError{exit: exitUsage, object: object{{"error", "unknown_id"}, {"id", o.args[0]}}}
	}
	if len(matches) > 1 {
		var ids []string
		for _, pc := range matches {
			ids = append(ids, pc.copy.ID)
		}
		return nil, &queryError{exit: exitUsage, object: object{{"error", "ambiguous_name"}, {"name", o.args[0]}, {"ids", ids}}}
	}
	pc := matches[0]
	c := pc.copy
	f, err := q.loadFindings()
	if err != nil {
		return nil, err
	}
	var state *depdigest.CopyState
	if c.Status == "affected" {
		var states []depdigest.CopyState
		if q.m.Selection.For(pc.project.Dir, pc.project.Ecosystem) != nil {
			var result depdigest.Result
			result, err = q.buildResult(false)
			states = result.Copies
		} else {
			states, err = q.dispositions()
		}
		if err != nil {
			return nil, err
		}
		for i := range states {
			if states[i].Dir == pc.project.Dir && states[i].Ecosystem == pc.project.Ecosystem && states[i].Location == c.Location {
				state = &states[i]
			}
		}
	}
	graph := q.graphFor(f, pc.project.Dir, pc.project.Ecosystem)
	line := object{{"copy", c.ID}, {"name", c.Name}, {"version", c.Version}, {"scope", c.Scope}, {"locator", c.Location}}
	if len(c.Members) > 0 {
		line = append(line, entry{"members", c.Members})
	}
	line = line.add("vendored_in", vendoredIn(c, graph))
	line = line.add("advisories", copyAdvisories(f, pc.project, c))
	var dependents []object
	for _, e := range c.Dependents {
		d := object{{"from", e.From}}.add("range", e.Range)
		if e.Pin != nil {
			d = append(d, entry{"pin", *e.Pin})
		}
		dependents = append(dependents, d)
	}
	line = line.add("dependents", dependents)
	line = line.add("controllers", copyControllers(pc.project, c))
	switch {
	case state != nil && state.ClearedBy != "":
		line = append(line, entry{"disposition", "cleared"}, entry{"by", state.ClearedBy})
	case state != nil:
		line = append(line, entry{"disposition", "left"}, entry{"reason", state.Reason})
	default:
		line = append(line, entry{"disposition", "not-counted"}).add("reason", strings.TrimSpace(c.Status+" "+c.Reason))
	}
	line = line.add("next_steps", q.nextSteps(pc.project, c.Location))
	return []outLine{{obj: line}}, nil
}

// copyAdvisories maps the copy's native advisory IDs to the findings advisories of its
// package version: primary ID, band, affected range and fixed versions.
func copyAdvisories(f model.Findings, p *facts.ProjectCopies, c facts.Copy) []object {
	key := facts.RecordKey{Name: c.Name, Version: c.Version}
	if c.Record != nil {
		key = *c.Record
	}
	var library *model.Library
	for i := range f.Projects {
		if f.Projects[i].Dir != p.Dir || f.Projects[i].Ecosystem != p.Ecosystem {
			continue
		}
		for j := range f.Projects[i].Libraries {
			l := &f.Projects[i].Libraries[j]
			if l.Name == key.Name && l.Version == key.Version {
				library = l
			}
		}
	}
	var out []object
	seen := map[string]bool{}
	for _, native := range c.AdvisoryIDs {
		var match *model.Advisory
		if library != nil {
			for i := range library.Advisories {
				if slices.Contains(library.Advisories[i].IDs, native) {
					match = &library.Advisories[i]
				}
			}
		}
		if match == nil {
			if !seen[native] {
				seen[native] = true
				out = append(out, object{{"id", native}, {"band", "unknown"}})
			}
			continue
		}
		if seen[match.ID()] {
			continue
		}
		seen[match.ID()] = true
		out = append(out, object{{"id", match.ID()}, {"band", advisoryBand(*match)}}.add("affected", match.Affected).add("fixed", fixedVersions(*match)))
	}
	return out
}

func advisoryBand(a model.Advisory) string {
	if a.Ordering != nil && a.Ordering.Band != "" {
		return depdigest.NormalBand(a.Ordering.Band)
	}
	return depdigest.NormalBand(a.Severity)
}

func fixedVersions(a model.Advisory) []string {
	if len(a.FixVersions) > 0 {
		return a.FixVersions
	}
	if a.Patched != "" {
		return []string{a.Patched}
	}
	return nil
}

// copyControllers lists the dependency IDs whose declaration starts one of the copy's paths.
func copyControllers(p *facts.ProjectCopies, c facts.Copy) []string {
	var ids []string
	for _, route := range c.Paths {
		id := depdigest.DependencyID(p.Ecosystem, depdigest.ManifestPath(p.Ecosystem, p.Dir, route.Manifest), route.Name)
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}

// nextSteps are the plan's next steps for a copy it leaves.
func (q *queryBundle) nextSteps(p *facts.ProjectCopies, location string) []object {
	companion, _ := q.loadCompanion()
	if companion == nil {
		return nil
	}
	var out []object
	for _, cand := range companion.Candidates {
		if cand.Dir != p.Dir || cand.Ecosystem != p.Ecosystem || cand.Plan == nil {
			continue
		}
		for _, remaining := range cand.Plan.Remaining {
			if remaining.Location != location {
				continue
			}
			for _, s := range remaining.NextSteps {
				out = append(out, object{{"action", s.Action}, {"package", s.Package}}.add("target", s.Target).add("reason", s.Reason))
			}
		}
	}
	return out
}

// graphFor reads a project's saved lockfile graph, or returns nil without raw/.
func (q *queryBundle) graphFor(f model.Findings, dir, ecosystem string) *facts.Graph {
	if !q.hasRun {
		return nil
	}
	for i, p := range f.Projects {
		if p.Dir != dir || p.Ecosystem != ecosystem || i >= len(q.m.Projects) || q.m.Projects[i].Lock == nil {
			continue
		}
		lock := q.m.Projects[i].Lock
		data, err := q.load(lock.Path, lock.SHA256, copyByteLimit)
		if err != nil {
			return nil
		}
		var declarations []byte
		if input := q.m.Projects[i].YarnDeclarations; input != nil {
			if declarations, err = q.load(input.Path, input.SHA256, copyFileLimit); err != nil {
				return nil
			}
		}
		if graph := nodeLockGraph(p, data, declarations); graph != nil {
			return graph
		}
	}
	return nil
}

// labelAt names the package installed at a location as name@version.
func labelAt(graph *facts.Graph, location string) string {
	if graph != nil {
		if node, ok := graph.Nodes[location]; ok && node.Name != "" {
			if node.Version != "" {
				return node.Name + "@" + node.Version
			}
			return node.Name
		}
	}
	return nameAt(location)
}

func vendoredIn(c facts.Copy, graph *facts.Graph) string {
	if c.Bundled == nil || !*c.Bundled || c.BundleOwner == "" {
		return ""
	}
	return labelAt(graph, c.BundleOwner)
}

// why shows, per copy of a package, how many declarations reach it and its shortest path.
func (q *queryBundle) why(o queryOptions) ([]outLine, error) {
	name, version, _ := strings.Cut(o.args[0], "@")
	if strings.HasPrefix(o.args[0], "@") {
		scoped, rest, _ := strings.Cut(o.args[0][1:], "@")
		name, version = "@"+scoped, rest
	}
	copies, err := q.companionCopies(o.project)
	if err != nil {
		return nil, err
	}
	f, err := q.loadFindings()
	if err != nil {
		return nil, err
	}
	graphs := map[*facts.ProjectCopies]*facts.Graph{}
	var lines []outLine
	for _, pc := range copies {
		c := pc.copy
		if c.Name != name || version != "" && c.Version != version {
			continue
		}
		if q.queryCopyScope(o, pc.project.Dir, pc.project.Ecosystem, c.Scope, c.Members) == "" {
			continue
		}
		graph, seen := graphs[pc.project]
		if !seen {
			graph = q.graphFor(f, pc.project.Dir, pc.project.Ecosystem)
			graphs[pc.project] = graph
		}
		roots := map[string]bool{}
		var best *facts.Route
		for i := range c.Paths {
			route := &c.Paths[i]
			if !q.queryRouteAllowed(o, pc.project.Dir, pc.project.Ecosystem, *route) {
				continue
			}
			roots[path.Join(pc.project.Dir, route.Manifest)+">"+route.Name] = true
			if best == nil || len(route.Locations) < len(best.Locations) ||
				len(route.Locations) == len(best.Locations) && route.Manifest+">"+route.Name < best.Manifest+">"+best.Name {
				best = route
			}
		}
		var shortest []string
		if best != nil {
			for _, location := range best.Locations {
				label := labelAt(graph, location)
				// Without the saved graph only the copy's own version is known.
				if graph == nil && location == c.Location && c.Version != "" {
					label = c.Name + "@" + c.Version
				}
				shortest = append(shortest, label)
			}
		}
		line := object{{"copy", c.ID}, {"roots", len(roots)}}
		if shortest == nil {
			shortest = []string{}
		}
		line = append(line, entry{"shortest", shortest})
		if o.memberView != nil || q.m.Selection.For(pc.project.Dir, pc.project.Ecosystem) != nil {
			c.Paths = slices.DeleteFunc(slices.Clone(c.Paths), func(route facts.Route) bool {
				return !q.queryRouteAllowed(o, pc.project.Dir, pc.project.Ecosystem, route)
			})
		}
		controllers := copyControllers(pc.project, c)
		if controllers == nil {
			controllers = []string{}
		}
		line = append(line, entry{"controllers", controllers})
		line = line.add("vendored_in", vendoredIn(c, graph))
		lines = append(lines, outLine{obj: line})
	}
	if len(lines) == 0 {
		return nil, &queryError{exit: exitUsage, object: object{{"error", "unknown_id"}, {"id", o.args[0]}}}
	}
	return limited(lines, o.limit), nil
}

// advisoryView accumulates one advisory of one package across its versions and copies.
type advisoryView struct {
	advisory model.Advisory
	// rated is the advisory with the highest band: the audit tool and the publisher can differ.
	rated   model.Advisory
	sources map[string]bool
	// publisher is the advisory as the package's publisher states it, nil without one.
	publisher *model.Advisory
	pkg       string
	versions  []string
	copies    []string
	scopes    map[string]bool
}

// advisories lists each advisory once per package with its evidence and affected copies.
func (q *queryBundle) advisories(o queryOptions) ([]outLine, error) {
	f, err := q.loadFindings()
	if err != nil {
		return nil, err
	}
	companion, err := q.loadCompanion()
	if err != nil {
		return nil, err
	}
	views := map[string]*advisoryView{}
	var order []string
	for _, p := range f.Projects {
		if o.project != "" && p.Dir != o.project {
			continue
		}
		var copies *facts.ProjectCopies
		if companion != nil {
			for i := range companion.Projects {
				if companion.Projects[i].Dir == p.Dir && companion.Projects[i].Ecosystem == p.Ecosystem {
					copies = &companion.Projects[i]
				}
			}
		}
		for _, l := range p.Libraries {
			for _, a := range l.Advisories {
				var selected []facts.Copy
				filtered := o.memberView != nil || q.m.Selection.For(p.Dir, p.Ecosystem) != nil
				if filtered {
					if copies == nil {
						continue
					}
					for _, c := range copies.Copies {
						if memberAdvisoryCopy(c, l, a) && q.queryCopyScope(o, p.Dir, p.Ecosystem, c.Scope, c.Members) != "" {
							selected = append(selected, c)
						}
					}
					if len(selected) == 0 {
						continue
					}
				}
				key := a.ID() + "\n" + l.Name
				v := views[key]
				if v == nil {
					v = &advisoryView{advisory: a, rated: a, sources: map[string]bool{}, pkg: l.Name, scopes: map[string]bool{}}
					views[key] = v
					order = append(order, key)
				}
				v.sources[a.Source] = true
				if depdigest.BandRank(advisoryBand(a)) < depdigest.BandRank(advisoryBand(v.rated)) {
					v.rated = a
				}
				if a.Source == model.SourcePublisher && v.publisher == nil {
					v.publisher = &a
				}
				if !slices.Contains(v.versions, l.Version) {
					v.versions = append(v.versions, l.Version)
				}
				if copies == nil {
					v.scopes[l.Scope] = true
					continue
				}
				candidates := copies.Copies
				if filtered {
					candidates = selected
				}
				for _, c := range candidates {
					if memberAdvisoryCopy(c, l, a) {
						scope := q.queryCopyScope(o, p.Dir, p.Ecosystem, c.Scope, c.Members)
						v.copies = append(v.copies, c.ID)
						v.scopes[scope] = true
					}
				}
			}
		}
	}
	matched := map[string]bool{}
	var lines []outLine
	slices.SortStableFunc(order, func(x, y string) int {
		return cmp.Or(cmp.Compare(depdigest.BandRank(advisoryBand(views[x].rated)), depdigest.BandRank(advisoryBand(views[y].rated))), cmp.Compare(x, y))
	})
	for _, key := range order {
		v := views[key]
		a := v.advisory
		aliases := slices.DeleteFunc(slices.Clone(a.IDs), func(id string) bool { return id == a.ID() })
		if a.Enrichment != nil {
			for _, alias := range a.Enrichment.Aliases {
				if alias != a.ID() && !slices.Contains(aliases, alias) {
					aliases = append(aliases, alias)
				}
			}
		}
		if v.publisher != nil {
			// The audit tool's IDs, which the publisher's advisory took over, can lack its own.
			if own := v.publisher.PublisherID(); own != "" && own != a.ID() && !slices.Contains(aliases, own) {
				aliases = append(aliases, own)
			}
		}
		if len(o.ids) > 0 {
			hit := false
			for _, id := range o.ids {
				if id == a.ID() || slices.Contains(aliases, id) {
					hit, matched[id] = true, true
				}
			}
			if !hit {
				continue
			}
		}
		if o.source != "" && !v.sources[o.source] {
			continue
		}
		band := advisoryBand(v.rated)
		if o.scope != "" && !v.scopes[o.scope] || len(o.bands) > 0 && !slices.Contains(o.bands, band) {
			continue
		}
		source := "tool"
		if v.rated.Ordering != nil && v.rated.Ordering.Band != "" {
			source = v.rated.Ordering.Source
		}
		line := object{{"id", a.ID()}}
		if shown := a.ShownID(); shown != a.ID() {
			line = append(line, entry{"shown_id", shown})
		}
		line = line.add("aliases", aliases).add("package", v.pkg)
		slices.SortFunc(v.versions, model.CompareVersions)
		line = line.add("versions", v.versions).add("affected", a.Affected).add("fixed", fixedVersions(a))
		line = append(line, entry{"band", band}, entry{"band_source", source})
		if v.publisher != nil {
			line = append(line, entry{"source", model.SourcePublisher}, entry{"repository", v.publisher.Publisher.Repository})
			if only := v.publisher.PublisherOnly(); only != nil {
				line = append(line, entry{"publisher_only", *only})
			}
		}
		if a.Enrichment != nil {
			if epss, ok := maxEPSS(a.Enrichment); ok {
				line = append(line, entry{"epss", epss})
			}
			if slices.ContainsFunc(a.Enrichment.KEV, func(k model.KEVEntry) bool { return k.Listed }) {
				line = append(line, entry{"kev", true})
			}
			symbols := report.NamedFunctions(a.Enrichment)
			if len(symbols) > 10 {
				symbols = symbols[:10]
			}
			line = line.add("symbols", symbols)
		}
		slices.Sort(v.copies)
		v.copies = slices.Compact(v.copies)
		if len(v.copies) > 20 {
			v.copies = v.copies[:20]
		}
		line = line.add("copies", v.copies).add("url", a.URL)
		lines = append(lines, outLine{obj: line})
	}
	for _, id := range o.ids {
		if !matched[id] {
			return nil, &queryError{exit: exitUsage, object: object{{"error", "unknown_id"}, {"id", id}}}
		}
	}
	return limited(lines, o.limit), nil
}

func memberAdvisoryCopy(c facts.Copy, l model.Library, a model.Advisory) bool {
	record := facts.RecordKey{Name: c.Name, Version: c.Version}
	if c.Record != nil {
		record = *c.Record
	}
	return c.Status == "affected" && record.Name == l.Name && record.Version == l.Version &&
		slices.ContainsFunc(c.AdvisoryIDs, func(id string) bool { return slices.Contains(a.IDs, id) })
}

func maxEPSS(e *model.Enrichment) (float64, bool) {
	best, known := 0.0, false
	for _, score := range e.EPSS {
		if !known || score.Score > best {
			best, known = score.Score, true
		}
	}
	return best, known
}

// units are the other counting units, labelled, read from findings.json and the native tool
// outputs under raw/.
func (q *queryBundle) units(project string) (object, error) {
	f, err := q.loadFindings()
	if err != nil {
		return nil, err
	}
	primary := map[string]bool{}
	var tools []string
	native, nativeKnown := 0, false
	for i, p := range f.Projects {
		if project != "" && p.Dir != project {
			continue
		}
		for _, l := range p.Libraries {
			for _, a := range l.Advisories {
				primary[a.ID()] = true
			}
		}
		if count, tool, ok := q.nativeCount(i, p); ok {
			native, nativeKnown = native+count, true
			if !slices.Contains(tools, tool) {
				tools = append(tools, tool)
			}
		}
	}
	out := object{}
	if t := f.Totals; t != nil && project == "" {
		out = append(out, entry{"affected_package_versions", t.Records})
	}
	out = append(out, entry{"advisories", len(primary)})
	if t := f.Totals; t != nil && project == "" {
		out = append(out, entry{"advisory_id_sets", t.Advisories.Total()}, entry{"occurrences", t.Occurrences.Total()})
	}
	if nativeKnown {
		out = append(out, entry{"native_tool_count", native}, entry{"native_tool", strings.Join(tools, ", ")})
	}
	return out, nil
}

// nativeCount reads the vulnerable-package total the package manager's own audit printed, from
// the widest saved pass of an npm or pnpm project.
func (q *queryBundle) nativeCount(i int, p model.Project) (int, string, bool) {
	if !q.hasRun || i >= len(q.m.Projects) || !nodeCopies(p.Ecosystem) {
		return 0, "", false
	}
	var pass *passRun
	for j := range q.m.Projects[i].Passes {
		candidate := &q.m.Projects[i].Passes[j]
		if candidate.Reason == "" && (pass == nil || candidate.Scope == "all") {
			pass = candidate
		}
	}
	if pass == nil {
		return 0, "", false
	}
	data, err := q.load(pass.Input.Path, pass.Input.SHA256, copyByteLimit)
	if err != nil {
		return 0, "", false
	}
	total, ok := evidence.NativeTotal(data)
	if !ok {
		return 0, "", false
	}
	tool := p.Tool.Name
	if v := p.Tool.Version; v != "" && v != "unknown" {
		tool += " " + v
	}
	return int(total), tool, true
}
