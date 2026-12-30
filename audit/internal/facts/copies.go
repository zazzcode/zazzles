package facts

import (
	"cmp"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// RecordKey identifies a package-version record within one project.
type RecordKey struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// RecordCopies combines the proven distinct locations for a package-version record.
type RecordCopies struct {
	Record   RecordKey `json:"record"`
	Affected int       `json:"affected"`
	Complete bool      `json:"complete"`
}

// Copy is one locked location of a package name flagged in the project.
type Copy struct {
	// ID is stable across versions of the copy; Anchor is the version-free string it is built
	// from. AnchorFallback marks an anchor that had to include the locator.
	ID             string        `json:"id,omitempty"`
	Anchor         string        `json:"anchor,omitempty"`
	AnchorFallback bool          `json:"anchor_fallback,omitempty"`
	Location       string        `json:"location"`
	Name           string        `json:"name"`
	Version        string        `json:"version,omitempty"`
	Scope          string        `json:"scope"`
	Status         string        `json:"status"`
	Reason         string        `json:"reason,omitempty"`
	AdvisoryIDs    []string      `json:"advisory_ids,omitempty"`
	Record         *RecordKey    `json:"record,omitempty"`
	Dependents     []Edge        `json:"dependents"`
	Paths          []Route       `json:"paths"`
	Public         bool          `json:"public"`
	Bundled        *bool         `json:"bundled,omitempty"`
	BundleOwner    string        `json:"bundle_owner,omitempty"`
	Override       *Override     `json:"override,omitempty"`
	Members        []MemberReach `json:"members,omitempty"`
}

// PackageAt names the package at a saved location for which no copy is saved. A location is a folder of
// node_modules, or a name with its version, which can be followed by the peers in brackets. Any other
// location is a name already. An alias is named as it is installed.
func PackageAt(location string) string {
	const folder = "node_modules/"
	if i := strings.LastIndex(location, folder); i >= 0 {
		return location[i+len(folder):]
	}
	name, _, _ := strings.Cut(location, "(")
	// The first letter can be the @ of a scope. No other part of a name has one.
	if i := strings.Index(name, "@"); i > 0 {
		return name[:i]
	} else if i == 0 {
		if version := strings.Index(name[1:], "@"); version >= 0 {
			return name[:version+1]
		}
	}
	return name
}

// ProjectCopies records the installed-copy assessment and its coverage.
type ProjectCopies struct {
	Dir            string          `json:"dir"`
	Ecosystem      string          `json:"ecosystem"`
	Status         string          `json:"status"`
	Reasons        []string        `json:"reasons,omitempty"`
	Copies         []Copy          `json:"copies"`
	Records        []RecordCopies  `json:"records"`
	Complete       bool            `json:"complete"`
	MemberClosures []MemberClosure `json:"member_closures,omitempty"`
	MemberReason   string          `json:"member_attribution_unavailable,omitempty"`
}

type recordEvidence struct {
	key       RecordKey
	advisory  map[string]bool
	ambiguous bool
}

type advisoryEvidence struct {
	ids    map[string]bool
	ranges map[string]bool
	// published are ranges of the package's publisher. They add affected versions and never
	// contradict the audit tool.
	published map[string]bool
	// shown and severity are the ID and the severity for a reader.
	shown, severity string
}

type packageEvidence struct {
	versions map[string][]*recordEvidence
	advisory map[string]advisoryEvidence
}

type rangeMatcher = func(version, constraint string) (matches, supported bool)

// Assess evaluates selected project findings against full lockfile graph evidence.
// Exact reports positive advisory IDs at known lockfile locations.
func Assess(graph Graph, project model.Project, scope string, exact map[string][]string, match rangeMatcher) ProjectCopies {
	assessment := ProjectCopies{
		Dir: project.Dir, Ecosystem: project.Ecosystem, Status: "computed",
		Copies: []Copy{}, Records: []RecordCopies{}, Complete: true,
	}
	packages, records := indexFindings(graph, project.Libraries)
	index := indexGraph(graph)
	reached := index.reachability()
	members, closures, memberReason := index.memberReach(graph, func(_ string, node Node) bool { return packages[node.Name] != nil })
	assessment.MemberClosures, assessment.MemberReason = closures, memberReason
	reasons := make(map[string]bool)
	incomplete := make(map[RecordKey]bool)
	if project.Status != "audited" {
		reasons["audit_incomplete"] = true
	}
	productionUncertain := false
	for reason, scopes := range reached.gaps {
		productionUncertain = productionUncertain || scopes&production != 0
		// Absent production edges can also prevent identifying development-only copies.
		if scope != "prod" || scopes&production != 0 {
			reasons[reason] = true
		}
	}
	for location := range exact {
		if _, known := graph.Nodes[location]; !known {
			reasons["tool_location_missing"] = true
		}
	}
	graphIncomplete := len(reasons) != 0
	affected := make(map[RecordKey]int)
	budget := graphRouteBudget
	for _, location := range slices.Sorted(maps.Keys(graph.Nodes)) {
		node := graph.Nodes[location]
		evidence := packages[node.Name]
		if evidence == nil {
			continue
		}
		paths, complete := index.routes(location, &budget)
		if !complete {
			reasons["route_limit"] = true
		}
		copy := assessCopy(location, node, scope, reached.scopes[location], productionUncertain, evidence, exact[location], match)
		copy.Dependents = describeEcosystemEdges(index.incoming[location], node.Version, node.Ecosystem, match)
		copy.Paths, copy.Members = paths, members[location]
		if copy.Status == "unknown" && copy.Reason != "out_of_scope" {
			reasons[copy.Reason] = true
			for version, candidates := range evidence.versions {
				if node.Version == "" || node.Version == version {
					for _, candidate := range candidates {
						incomplete[candidate.key] = true
					}
				}
			}
		}
		if copy.Record != nil && copy.Status == "affected" {
			affected[*copy.Record]++
		}
		assessment.Copies = append(assessment.Copies, copy)
	}
	for _, key := range slices.SortedFunc(maps.Keys(records), compareRecord) {
		observed := affected[key]
		if observed == 0 {
			reasons["affected_location_missing"] = true
		}
		assessment.Records = append(assessment.Records, RecordCopies{
			Record: key, Affected: observed,
			Complete: observed > 0 && !graphIncomplete && !incomplete[key] && !records[key].ambiguous,
		})
	}
	if len(reasons) != 0 {
		assessment.Status = "partial"
		assessment.Reasons = slices.Sorted(maps.Keys(reasons))
		assessment.Complete = false
	}
	assignCopyIDs(project.Dir, project.Ecosystem, assessment.Copies, index)
	return assessment
}

// assignCopyIDs gives each copy its anchor and ID. The anchor is the manifest path joined
// with the dependency names along the copy's shortest path, then the byte-first one; copies
// that share an anchor, and copies without a path, fall back to their locator.
func assignCopyIDs(dir, ecosystem string, copies []Copy, index graphIndex) {
	byAnchor := map[string][]int{}
	for i := range copies {
		c := &copies[i]
		c.Anchor, c.AnchorFallback = copyAnchor(dir, *c, index), false
		if c.Anchor == "" {
			c.Anchor, c.AnchorFallback = "unattributed>"+c.Location, true
		}
		byAnchor[c.Anchor] = append(byAnchor[c.Anchor], i)
	}
	for _, shared := range byAnchor {
		if len(shared) < 2 {
			continue
		}
		for _, i := range shared {
			copies[i].Anchor += "#" + copies[i].Location
			copies[i].AnchorFallback = true
		}
	}
	assignIDs(copies, func(anchor string, digits int) string { return CopyID(dir, ecosystem, anchor, digits) })
}

// assignIDs uses 10 digits, and for every copy whose 10-digit ID another copy shares, 16.
func assignIDs(copies []Copy, id func(anchor string, digits int) string) {
	for _, digits := range []int{10, 16, 64} {
		byID := map[string][]int{}
		for i := range copies {
			if digits == 10 || copies[i].ID == "" {
				copies[i].ID = id(copies[i].Anchor, digits)
				byID[copies[i].ID] = append(byID[copies[i].ID], i)
			}
		}
		collided := false
		for _, shared := range byID {
			if len(shared) > 1 {
				collided = true
				for _, i := range shared {
					copies[i].ID = ""
				}
			}
		}
		if !collided {
			return
		}
	}
}

// copyAnchor builds the anchor from the copy's routes, or returns "" when it has none.
func copyAnchor(dir string, c Copy, index graphIndex) string {
	best, bestLength := "", 0
	for _, route := range c.Paths {
		names := []string{route.Name}
		for i := 1; i < len(route.Locations); i++ {
			names = append(names, edgeName(index, route.Locations[i-1], route.Locations[i]))
		}
		anchor := path.Join(dir, route.Manifest) + ">" + strings.Join(names, ">")
		if best == "" || len(route.Locations) < bestLength || len(route.Locations) == bestLength && anchor < best {
			best, bestLength = anchor, len(route.Locations)
		}
	}
	return best
}

// edgeName is the name the parent at from uses for the dependency locked at to: an alias
// keeps its own name. Without a recorded edge it is the locked package name.
func edgeName(index graphIndex, from, to string) string {
	name := ""
	for _, edge := range index.outgoing[from] {
		if edge.To == to && edge.Name != "" && (name == "" || edge.Name < name) {
			name = edge.Name
		}
	}
	if name == "" {
		name = index.nodes[to].Name
	}
	return name
}

func compareRecord(a, b RecordKey) int {
	return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Version, b.Version))
}

func indexFindings(graph Graph, libraries []model.Library) (map[string]*packageEvidence, map[RecordKey]*recordEvidence) {
	names := make(map[string]map[string]bool)
	noteName := func(alias, canonical string) {
		if alias == "" || canonical == "" {
			return
		}
		if names[alias] == nil {
			names[alias] = make(map[string]bool)
		}
		names[alias][canonical] = true
	}
	for _, node := range graph.Nodes {
		noteName(node.Name, node.Name)
	}
	for _, edge := range graph.Edges {
		noteName(edge.Name, graph.Nodes[edge.To].Name)
	}
	packages := make(map[string]*packageEvidence)
	records := make(map[RecordKey]*recordEvidence)
	for _, library := range libraries {
		if len(library.Advisories) == 0 {
			continue
		}
		key := RecordKey{library.Name, library.Version}
		record, exists := records[key]
		if !exists {
			record = &recordEvidence{key: key, advisory: make(map[string]bool)}
			records[key] = record
		}
		canonical := names[library.Name]
		record.ambiguous = record.ambiguous || exists || len(canonical) > 1
		for name := range canonical {
			pkg := packages[name]
			if pkg == nil {
				pkg = &packageEvidence{
					versions: make(map[string][]*recordEvidence), advisory: make(map[string]advisoryEvidence),
				}
				packages[name] = pkg
			}
			if !exists {
				pkg.versions[library.Version] = append(pkg.versions[library.Version], record)
			}
			for _, advisory := range library.Advisories {
				id := originalAdvisoryID(advisory.IDs)
				record.advisory[id] = true
				evidence, seen := pkg.advisory[id]
				if !seen {
					evidence = advisoryEvidence{ids: make(map[string]bool), ranges: make(map[string]bool), published: make(map[string]bool),
						shown: advisory.ShownID(), severity: cmp.Or(model.AdvisoryBand(advisory), advisory.Severity)}
					pkg.advisory[id] = evidence
				}
				for _, original := range advisory.IDs {
					evidence.ids[original] = true
				}
				ranges := evidence.ranges
				if advisory.Source == model.SourcePublisher {
					ranges = evidence.published
				}
				ranges[strings.TrimSpace(advisory.Affected)] = true
			}
		}
	}
	return packages, records
}

func originalAdvisoryID(ids []string) string {
	for _, id := range ids {
		if strings.HasPrefix(id, "npm-advisory:") {
			return id
		}
	}
	if len(ids) != 0 {
		return ids[0]
	}
	return ""
}

func assessCopy(location string, node Node, requested string, scopes scopeSet, productionUncertain bool,
	evidence *packageEvidence, exact []string, match rangeMatcher) Copy {
	copy := Copy{
		Location: location, Name: node.Name, Version: node.Version, Scope: scopes.name(), Status: "unknown",
		Public: node.Public, Bundled: node.Bundled, BundleOwner: node.BundleOwner, Override: node.Override,
	}
	switch {
	case scopes&production != 0 && node.Scope == "dev":
		copy.Scope = "unknown"
		copy.Reason = "scope_conflict"
		return copy
	case node.ExcludedBy != "", requested == "prod" && node.Scope == "dev",
		requested == "dev" && scopes&production != 0:
		copy.Reason = "out_of_scope"
		return copy
	case scopes == 0:
		copy.Reason = "scope_unknown"
		return copy
	case node.Version == "":
		copy.Reason = "version_unknown"
		return copy
	}
	if scopes == development && node.Scope != "dev" && (productionUncertain || node.Scope == "prod") {
		copy.Scope = "unknown"
		if requested != "all" {
			copy.Reason = "scope_unknown"
			return copy
		}
	}
	if requested == "prod" && scopes == development {
		copy.Reason = "out_of_scope"
		return copy
	}
	var covered []string
	uncertain := node.AdvisoryUndecided
	for id, advisory := range evidence.advisory {
		positive := slices.ContainsFunc(exact, func(s string) bool { return advisory.ids[s] })
		excluded, unresolved := false, false
		for constraint := range advisory.ranges {
			affects, supported := matchKnown(match, node.Version, constraint)
			if !supported {
				unresolved = true
			} else if affects {
				positive = true
			} else {
				excluded = true
			}
		}
		if positive && excluded {
			copy.Reason = "advisory_conflict"
			return copy
		}
		for constraint := range advisory.published {
			affects, supported := matchKnown(match, node.Version, constraint)
			positive, unresolved = positive || affects && supported, unresolved || !supported
		}
		if positive {
			covered = append(covered, id)
		}
		uncertain = uncertain || unresolved
	}
	if len(covered) == 0 {
		switch {
		case len(exact) != 0:
			copy.Reason = "unmatched_advisory"
		case uncertain:
			copy.Reason = "advisory_range_unknown"
		default:
			copy.Status = "clear"
		}
		return copy
	}
	slices.Sort(covered)
	copy.AdvisoryIDs = covered
	for _, candidate := range evidence.versions[node.Version] {
		if !slices.ContainsFunc(covered, func(id string) bool { return candidate.advisory[id] }) {
			continue
		}
		if candidate.ambiguous || copy.Record != nil {
			copy.Record = nil
			copy.Reason = "ambiguous_record"
			return copy
		}
		copy.Record = &candidate.key
	}
	if copy.Record == nil {
		copy.Reason = "unmatched_record"
		return copy
	}
	copy.Status = "affected"
	return copy
}

func matchKnown(match rangeMatcher, version, constraint string) (matches, supported bool) {
	if constraint == "" || match == nil {
		return false, false
	}
	return match(version, constraint)
}

func describeEdges(incoming []Edge, version string, match rangeMatcher) []Edge {
	return describeEcosystemEdges(incoming, version, "", match)
}

// describeEcosystemEdges states which declared ranges pin the version. The rules are listed here,
// because a pin is an exact version of the ecosystem's own rules and not of its version scheme in the
// ecosystem table. An edge of an ecosystem without a rule states no pin.
func describeEcosystemEdges(incoming []Edge, version, ecosystem string, match rangeMatcher) []Edge {
	edges := append([]Edge{}, incoming...)
	var exactVersion func(string) bool
	switch {
	case ecosystem == "python":
		exactVersion = model.IsPythonVersion
	case ecosystem == "composer":
		exactVersion = model.IsComposerStable
	case model.NPMPackages(ecosystem):
		exactVersion = model.IsVersion
	default:
		return edges
	}
	for i := range edges {
		declared := strings.TrimSpace(edges[i].Range)
		if alias, ok := strings.CutPrefix(declared, "npm:"); ok {
			at := strings.LastIndexByte(alias, '@')
			if at <= 0 || !model.IsNPMPackageName(alias[:at]) {
				continue
			}
			declared = strings.TrimSpace(alias[at+1:])
		}
		exact := strings.TrimSpace(strings.TrimPrefix(declared, "="))
		if ecosystem == "python" || ecosystem == "composer" {
			exact = strings.TrimSpace(strings.TrimLeft(declared, "="))
		}
		switch {
		case exactVersion(exact):
			pinned := true
			edges[i].Pin = &pinned
		case match != nil && declared != "":
			if _, supported := match(version, declared); supported {
				pinned := false
				edges[i].Pin = &pinned
			}
		}
	}
	return edges
}
