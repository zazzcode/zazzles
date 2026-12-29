package digest

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// copyInfo is one affected copy and its disposition.
type copyInfo struct {
	c          facts.Copy
	id         string
	band       string
	scope      string
	advisories []string
	kev        []string
	epss       float64
	epssKnown  bool
	selection  *SelectedCopy
	subjects   []string // dependency IDs whose declaration starts one of its paths
	// cleared is the row the copy's disposition attributes it to; nil when left.
	cleared *row
	// reason, route and line describe a left copy.
	reason string
	route  Route
	line   string
	group  string
	// chained marks a copy that becomes another locked copy once its controller moves and is
	// cleared by the row that clears that copy; no row clears it alone.
	chained bool
	// removal marks a copy every path of which starts at a removed declaration.
	removal bool
}

// subject is a declared direct dependency: one (manifest path, normalized name).
type subject struct {
	id, name, manifest, declared, section, kind, location, installed string
	opaque                                                           *Opaque
	rec                                                              *facts.Recommendation
}

// rootEdge is a declaration of the project's manifests and the location it resolves to.
type rootEdge struct {
	manifest, name, declared, kind, location string
}

// projectBuilder builds one project's records.
type projectBuilder struct {
	in        Input
	index     int
	project   model.Project
	copies    *facts.ProjectCopies
	cand      *facts.ProjectCandidates
	evaluated bool
	policy    facts.VersionPolicy
	graph     *facts.Graph

	affected map[string]*copyInfo // by location
	ordered  []*copyInfo          // in copy ID order
	unknown  int
	roots    map[string][]rootEdge // by resolved location
	subjects map[string]*subject   // by ID
	recs     map[string]*facts.Recommendation

	runtime  *row
	deps     map[string]*row // by subject ID
	packages map[string]*row // by package ID
	sets     map[string]*row // by set name
	rows     []*row          // table rows in canonical order once ordered
	groups   map[string]*group
	dropped  int
	// planJoins counts copies that joined a plan action through half 1 of the contradiction
	// guard. Companions of evaluator 6 and later reconcile the plan's steps, so it stays zero.
	planJoins int
	// upgradeRows is the row of each entry of plan.unconfirmed, nil when it has none.
	upgradeRows []*row
	// movers is the row that moves each package at each location, from the plan or a chosen
	// route.
	movers map[pkgLoc]*row
	// withheld counts override members whose commands were withheld by the cross-set guard.
	withheld int
	// higher records, per dependency ID, the targets of higher_step_available steps naming it.
	higher map[string][]facts.RecommendationStep
	// resolved lists, per dependency ID, the packages resolved afresh under its action.
	resolved map[string][]string
	// joints holds the picked joint recommendations by ID, and jointCopy the one whose
	// combination alone clears each copy, by location.
	joints    map[string]*jointGroup
	jointCopy map[string]*jointGroup
	kevKnown  bool
	// vendored holds the companion's vendored groups by owner location.
	vendored map[string]*facts.VendoredGroup
}

func newProjectBuilder(in Input, index int, p model.Project, copies *facts.ProjectCopies, cand *facts.ProjectCandidates, evaluated bool) *projectBuilder {
	cand = digestCandidates(cand)
	b := &projectBuilder{
		in: in, index: index, project: p, copies: copies, cand: cand, evaluated: evaluated,
		affected: map[string]*copyInfo{}, roots: map[string][]rootEdge{}, subjects: map[string]*subject{},
		recs: map[string]*facts.Recommendation{}, deps: map[string]*row{}, packages: map[string]*row{},
		sets: map[string]*row{}, groups: map[string]*group{}, higher: map[string][]facts.RecommendationStep{},
		resolved: map[string][]string{}, movers: map[pkgLoc]*row{}, joints: map[string]*jointGroup{},
		jointCopy: map[string]*jointGroup{}, vendored: map[string]*facts.VendoredGroup{},
	}
	if index < len(in.Projects) {
		b.policy, b.graph = in.Projects[index].Policy, in.Projects[index].Graph
	}
	if versions := model.VersionsOf(p.Ecosystem); versions != nil {
		if b.policy.Compare == nil {
			b.policy.Compare = versions.Compare
		}
		if b.policy.ChangeSize == nil {
			b.policy.ChangeSize = versions.Change
		}
		if b.policy.Valid == nil {
			b.policy.Valid = versions.Valid
		}
	}
	b.kevKnown = kevFetched(in.Findings)
	return b
}

// changeSize describes a change of version, or is "unknown" for an ecosystem whose versions Audit
// cannot order.
func (b *projectBuilder) changeSize(from, to string) string {
	if b.policy.ChangeSize == nil {
		return "unknown"
	}
	return b.policy.ChangeSize(from, to)
}

func (b *projectBuilder) dir() string { return b.project.Dir }

// eco is the ecosystem name used for name normalization.
func (b *projectBuilder) eco() string { return b.project.Ecosystem }

// build places every affected copy. It returns a non-empty reason when a copy cannot be
// placed.
func (b *projectBuilder) build() string {
	b.indexRecommendations()
	b.indexVendored()
	b.indexRoots()
	b.indexCopies()
	if b.evaluated {
		if failure := b.placePlan(); failure != "" {
			return failure
		}
	}
	b.reconcileOwnMoves()
	b.placeLeftovers()
	b.dependencyRows()
	b.settleJoints()
	if b.anyNotFound() {
		// The ladder first classifies every row without rule 1, which is each removal's
		// fallback; the removals then settle which copies stay left.
		b.classify()
		b.applyRemovals()
	}
	b.placeResiduals()
	b.classify()
	b.order()
	b.placeDoubts()
	b.assignCommands()
	return ""
}

func (b *projectBuilder) indexRecommendations() {
	if b.cand == nil || b.cand.Recommendations == nil {
		return
	}
	for i := range *b.cand.Recommendations {
		r := &(*b.cand.Recommendations)[i]
		b.recs[r.ID] = r
	}
}

// indexRoots collects the declarations of the project's manifests from the lockfile graph,
// the copies' paths and the recommendations' controllers; each is a root edge.
func (b *projectBuilder) indexRoots() {
	add := func(e rootEdge) {
		if e.location == "" || e.name == "" {
			return
		}
		for _, existing := range b.roots[e.location] {
			if existing.manifest == e.manifest && existing.name == e.name && existing.kind == e.kind {
				return
			}
		}
		b.roots[e.location] = append(b.roots[e.location], e)
	}
	if b.graph != nil {
		for _, e := range b.graph.Edges {
			if e.From == "" && e.Manifest != "" && e.To != "" && e.ExcludedBy == "" {
				add(rootEdge{manifest: e.Manifest, name: e.Name, declared: e.Range, kind: e.Kind, location: e.To})
			}
		}
	}
	if b.copies != nil {
		for _, c := range b.copies.Copies {
			for _, route := range c.Paths {
				if len(route.Locations) > 0 {
					add(rootEdge{manifest: route.Manifest, name: route.Name, declared: route.Range, kind: route.Kind, location: route.Locations[0]})
				}
			}
		}
	}
	for _, id := range slices.Sorted(maps.Keys(b.recs)) {
		c := b.recs[id].Controller
		if c.Manifest != "" {
			add(rootEdge{manifest: c.Manifest, name: c.Name, declared: c.Range, kind: c.Kind, location: c.To})
		}
	}
	for location := range b.roots {
		slices.SortFunc(b.roots[location], func(x, y rootEdge) int {
			return cmp.Or(cmp.Compare(x.manifest, y.manifest), cmp.Compare(x.name, y.name), cmp.Compare(kindRank(x.kind), kindRank(y.kind)))
		})
	}
}

// kindRank puts the production section first, so a name declared in two sections is one
// record whose section is the production one.
func kindRank(kind string) int {
	switch kind {
	case "prod":
		return 0
	case "optional":
		return 1
	case "peer":
		return 2
	case "dev":
		return 3
	}
	return 4
}

func sectionOf(ecosystem, kind string) string {
	switch kind {
	case "prod":
		return "dependencies"
	case "dev":
		return "devDependencies"
	case "optional":
		return "optionalDependencies"
	case "peer":
		return "peerDependencies"
	}
	return kind
}

// subjectFor returns the subject of a root edge, creating it on first use.
func (b *projectBuilder) subjectFor(e rootEdge) *subject {
	manifest := ManifestPath(b.eco(), b.dir(), e.manifest)
	id := DependencyID(b.eco(), manifest, e.name)
	if s := b.subjects[id]; s != nil {
		if kindRank(e.kind) < kindRank(s.kind) {
			s.kind, s.section, s.declared = e.kind, sectionOf(b.eco(), e.kind), e.declared
		}
		return s
	}
	s := &subject{id: id, name: e.name, manifest: manifest, declared: e.declared, kind: e.kind,
		section: sectionOf(b.eco(), e.kind), location: e.location, installed: b.versionAt(e.location)}
	for _, other := range b.roots[e.location] {
		if other.manifest == e.manifest && other.name == e.name && kindRank(other.kind) < kindRank(s.kind) {
			s.kind, s.section, s.declared = other.kind, sectionOf(b.eco(), other.kind), other.declared
		}
	}
	if strings.TrimSpace(s.declared) == "" {
		s.opaque = b.opaqueAt(e.location)
	}
	for _, id := range slices.Sorted(maps.Keys(b.recs)) {
		c := b.recs[id].Controller
		if c.To == e.location && c.Manifest == e.manifest && c.Name == e.name {
			s.rec = b.recs[id]
			break
		}
	}
	b.subjects[id] = s
	return s
}

// subjectAt returns the declared dependency resolving to a location, preferring the
// declaration a recommendation controls; nil when no root edge targets the location.
func (b *projectBuilder) subjectAt(location string, recommendations []string) *subject {
	edges := b.roots[location]
	if len(edges) == 0 {
		return nil
	}
	for _, id := range recommendations {
		if r := b.recs[id]; r != nil && r.Controller.To == location {
			for _, e := range edges {
				if e.manifest == r.Controller.Manifest && e.name == r.Controller.Name {
					return b.subjectFor(e)
				}
			}
		}
	}
	return b.subjectFor(edges[0])
}

func (b *projectBuilder) declared(location string) bool { return len(b.roots[location]) > 0 }

// versionAt is the installed version at a location, from the lockfile graph or the copies.
func (b *projectBuilder) versionAt(location string) string {
	if b.graph != nil {
		if n, ok := b.graph.Nodes[location]; ok {
			return n.Version
		}
	}
	if b.copies != nil {
		for _, c := range b.copies.Copies {
			if c.Location == location {
				return c.Version
			}
		}
	}
	return ""
}

// packageOf names the package that a declared dependency installs. An alias installs one of another name. A
// local or git copy is no release of a registry, so it keeps the declared name.
func (b *projectBuilder) packageOf(s *subject) string {
	if b.graph != nil && b.graph.Nodes[s.location].Origin != "" {
		return s.name
	}
	return cmp.Or(b.lockedName(s.location), s.name)
}

func (b *projectBuilder) nameAt(location string) string {
	if name := b.lockedName(location); name != "" {
		return name
	}
	if i := strings.LastIndex(location, "node_modules/"); i >= 0 {
		return location[i+len("node_modules/"):]
	}
	return location
}

// lockedName is the name of the package at a location, from the lockfile graph or the copies.
func (b *projectBuilder) lockedName(location string) string {
	if b.graph != nil {
		if n, ok := b.graph.Nodes[location]; ok && n.Name != "" {
			return n.Name
		}
	}
	if b.copies != nil {
		for _, c := range b.copies.Copies {
			if c.Location == location {
				return c.Name
			}
		}
	}
	return ""
}

// opaqueAt describes a declaration without a range from the saved lockfile entry.
func (b *projectBuilder) opaqueAt(location string) *Opaque {
	entry := LockEntry{}
	if b.index < len(b.in.Projects) {
		entry = b.in.Projects[b.index].Locked[location]
	}
	source := "path"
	switch {
	case strings.HasPrefix(entry.Resolved, "git") || strings.Contains(entry.Resolved, "git+") || strings.HasPrefix(entry.Resolved, "github:"):
		source = "git"
	case strings.HasPrefix(entry.Resolved, "http://") || strings.HasPrefix(entry.Resolved, "https://"):
		source = "url"
	}
	o := &Opaque{Source: source}
	if safeLockText(entry.Resolved) {
		o.Resolved = entry.Resolved
	}
	if safeLockText(entry.Integrity) {
		o.Integrity = entry.Integrity
	}
	return o
}

// safeLockText admits lockfile source strings that cannot carry instructions or markup.
func safeLockText(s string) bool {
	if s == "" || len(s) > 512 || model.HasFilePath(s) {
		return false
	}
	for _, r := range s {
		if r <= ' ' || r == '`' || r == '<' || r == '>' || r == '"' || r == '\\' || r > '~' {
			return false
		}
	}
	return true
}

// indexCopies records each affected copy with its band, scope, advisories and subjects.
func (b *projectBuilder) indexCopies() {
	if b.copies == nil {
		return
	}
	libraries := map[facts.RecordKey]*model.Library{}
	for i := range b.project.Libraries {
		l := &b.project.Libraries[i]
		libraries[facts.RecordKey{Name: l.Name, Version: l.Version}] = l
	}
	for _, c := range b.copies.Copies {
		switch c.Status {
		case "affected":
		case "unknown":
			if c.Reason != "out_of_scope" {
				b.unknown++
			}
			continue
		default:
			continue
		}
		info := &copyInfo{c: c, id: c.ID, scope: c.Scope}
		if info.id == "" {
			info.id = "loc:" + c.Location
		}
		if info.scope != "prod" && info.scope != "dev" {
			info.scope = "unknown"
		}
		key := facts.RecordKey{Name: c.Name, Version: c.Version}
		if c.Record != nil {
			key = *c.Record
		}
		b.describeAdvisories(info, libraries[key])
		seen := map[string]bool{}
		for _, route := range c.Paths {
			if len(route.Locations) == 0 {
				continue
			}
			s := b.subjectFor(rootEdge{manifest: route.Manifest, name: route.Name, declared: route.Range, kind: route.Kind, location: route.Locations[0]})
			if !seen[s.id] {
				seen[s.id] = true
				info.subjects = append(info.subjects, s.id)
			}
		}
		slices.Sort(info.subjects)
		b.affected[c.Location] = info
		b.ordered = append(b.ordered, info)
	}
	slices.SortFunc(b.ordered, func(x, y *copyInfo) int { return cmp.Compare(x.id, y.id) })
}

// describeAdvisories maps the copy's native advisory IDs to primary IDs through any member of
// a findings advisory's ids for the same package and version, and takes the copy's band, KEV
// listings and EPSS scores from those advisories. An unmatched ID is kept as written.
func (b *projectBuilder) describeAdvisories(info *copyInfo, library *model.Library) {
	band := ""
	seen := map[string]bool{}
	for _, native := range info.c.AdvisoryIDs {
		var match *model.Advisory
		if library != nil {
			for i := range library.Advisories {
				if slices.Contains(library.Advisories[i].IDs, native) {
					match = &library.Advisories[i]
					break
				}
			}
		}
		if match == nil {
			if !seen[native] {
				seen[native] = true
				info.advisories = append(info.advisories, native)
			}
			band = worse(band, "unknown")
			continue
		}
		primary := match.ID()
		value := match.Severity
		if match.Ordering != nil && match.Ordering.Band != "" {
			value = match.Ordering.Band
		}
		band = worse(band, normalBand(value))
		if seen[primary] {
			continue
		}
		seen[primary] = true
		info.advisories = append(info.advisories, primary)
		if e := match.Enrichment; e != nil {
			if slices.ContainsFunc(e.KEV, func(k model.KEVEntry) bool { return k.Listed }) {
				info.kev = append(info.kev, primary)
			}
			for _, score := range e.EPSS {
				if !info.epssKnown || score.Score > info.epss {
					info.epss, info.epssKnown = score.Score, true
				}
			}
		}
	}
	if band == "" {
		band = "unknown"
	}
	info.band = band
}

func kevFetched(f model.Findings) bool {
	if !model.EnrichedDetails(f.AdvisoryDetails) {
		return false
	}
	return slices.Contains(f.Run.EffectiveAdvisoryOptions().Sources, "kev")
}

// reachable lists the affected copies whose paths start at the subject, in copy ID order.
func (b *projectBuilder) reachable(id string) []*copyInfo {
	var out []*copyInfo
	for _, c := range b.ordered {
		if slices.Contains(c.subjects, id) {
			out = append(out, c)
		}
	}
	return out
}

// digestCandidates gives the digest the runtime baseline it describes: the move and its impact on
// the move target. Its evaluation omits current-line impact. Modern baselines with a disabled
// PHP platform still report the prospective target and fallback.
func digestCandidates(cand *facts.ProjectCandidates) *facts.ProjectCandidates {
	if cand == nil || cand.Runtime == nil {
		return cand
	}
	out := *cand
	if cand.Runtime.CurrentSource == "platform-disabled" && cand.Runtime.RecommendedReason == "" {
		out.Runtime = nil
		return &out
	}
	rt := *cand.Runtime
	rt.Impact = rt.MoveImpact()
	out.Runtime = &rt
	return &out
}
