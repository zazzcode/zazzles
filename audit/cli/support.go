package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/composer"
	"github.com/zazzcode/zazzles/audit/internal/parse/python"
	"github.com/zazzcode/zazzles/audit/internal/run"
	"github.com/zazzcode/zazzles/audit/internal/schema"
	"github.com/zazzcode/zazzles/audit/internal/support"
)

// supportDates is the support_dates object of raw/run.json: the instant the statuses are
// computed for and the exact snapshot they are read from, so a replay gives the same answers.
type supportDates struct {
	AssessedAt string          `json:"assessed_at"`
	SHA256     string          `json:"sha256"`
	Snapshot   json.RawMessage `json:"snapshot"`
	// PublicDefaults lists the directories of the Python projects whose settings and
	// pyproject.toml lead only to the public index.
	PublicDefaults []string `json:"public_defaults,omitempty"`
}

// embeddedSupport is the snapshot a run saves; the test harness replaces it.
var embeddedSupport = support.Embedded

// captureSupportDates saves the snapshot of this build, the assessment time and what the live
// settings prove about the Python projects' package index. It sends no request.
func (b *bundle) captureSupportDates(target string, env Env, now time.Time) {
	snapshot := embeddedSupport()
	saved := &supportDates{AssessedAt: now.UTC().Format(time.RFC3339Nano), SHA256: snapshot.SHA256(), Snapshot: snapshot.Bytes()}
	publicPyPIDefaults := env.publicPyPIDefaults
	if publicPyPIDefaults == nil {
		publicPyPIDefaults = func(project string) bool { return freshness.PublicPyPIDefaults(env.vars, project) }
	}
	for _, pr := range b.Manifest.Projects {
		dir := filepath.Join(target, pr.Project.Dir)
		if len(pr.Python) > 0 && publicPyPIDefaults(dir) && publicPyproject(dir) {
			saved.PublicDefaults = append(saved.PublicDefaults, pr.Project.Dir)
		}
	}
	slices.Sort(saved.PublicDefaults)
	saved.PublicDefaults = slices.Compact(saved.PublicDefaults)
	b.Manifest.SupportDates, b.support = saved, snapshot
}

// publicPyproject reports whether the pyproject.toml files of a project and of every folder above
// it, also above the audited folder, are absent or name no index. uv reads those files too.
func publicPyproject(dir string) bool {
	for ; ; dir = filepath.Dir(dir) {
		if _, err := os.Lstat(filepath.Join(dir, "pyproject.toml")); !errors.Is(err, os.ErrNotExist) && !publicPyprojectIn(dir) {
			return false
		}
		if dir == filepath.Dir(dir) {
			return true
		}
	}
}

func publicPyprojectIn(dir string) bool {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return false
	}
	defer root.Close()
	data, err := readBoundDeclaration(root, "pyproject.toml")
	return err == nil && python.PublicIndexOnly(data)
}

// restoreSupportDates reads and checks the saved snapshot. A bundle without one has no support
// fields.
func (b *bundle) restoreSupportDates() error {
	saved := b.Manifest.SupportDates
	if saved == nil {
		return nil
	}
	if err := schema.Validate(schema.SupportDates, saved.Snapshot, schema.Current); err != nil {
		return errors.New("invalid saved support date snapshot: " + err.Error())
	}
	snapshot, err := support.Load(saved.Snapshot)
	if err != nil {
		return err
	}
	if snapshot.SHA256() != saved.SHA256 {
		return errors.New("saved support date snapshot differs from its recorded digest")
	}
	if _, err := time.Parse(time.RFC3339Nano, saved.AssessedAt); err != nil {
		return errors.New("invalid saved support date assessment time")
	}
	for i, dir := range saved.PublicDefaults {
		if i > 0 && saved.PublicDefaults[i-1] >= dir ||
			!slices.ContainsFunc(b.Manifest.Projects, func(p projectRun) bool { return p.Project.Ecosystem == "python" && p.Project.Dir == dir }) {
			return errors.New("invalid saved public index projects")
		}
	}
	// run.json may be indented; a published bundle saves the compact form again.
	saved.Snapshot = snapshot.Bytes()
	b.support = snapshot
	return nil
}

// attachSupport writes projects[].support from the saved evidence only, after every
// recommendation was made, so the dates cannot change one.
func (b bundle) attachSupport(f *model.Findings, companion []byte) error {
	for i := range f.Projects {
		f.Projects[i].Support = nil
	}
	if b.support == nil {
		return nil
	}
	at, err := time.Parse(time.RFC3339Nano, b.Manifest.SupportDates.AssessedAt)
	if err != nil {
		return err
	}
	var saved copyCompanion
	if companion != nil {
		if err := json.Unmarshal(companion, &saved); err != nil {
			return err
		}
	}
	for i := range f.Projects {
		p := &f.Projects[i]
		if p.Status == "excluded" || i >= len(b.Manifest.Projects) {
			continue
		}
		l := &supportList{bundle: b, index: i, project: *p, scope: f.Scope, at: at, byLocation: map[string]int{}}
		reason := l.collect()
		for _, candidates := range saved.Candidates {
			if candidates.Dir == p.Dir && candidates.Ecosystem == p.Ecosystem {
				l.recommendations(candidates)
			}
		}
		l.fixes()
		out := &model.ProjectSupport{AsOf: at.UTC().Format(time.DateOnly), Snapshot: b.support.ID, Retrieved: b.support.Retrieved,
			Stale: b.support.Stale(at), Reason: reason}
		for n := range l.rows {
			out.Packages = append(out.Packages, l.finish(&l.rows[n]))
		}
		policy := versionPolicy(p.Ecosystem)
		slices.SortStableFunc(out.Packages, func(x, y model.PackageSupport) int {
			if c := strings.Compare(x.Name, y.Name); c != 0 {
				return c
			}
			if policy.Reads(x.Version) && policy.Reads(y.Version) {
				if c := policy.Compare(x.Version, y.Version); c != 0 {
					return c
				}
			}
			return strings.Compare(x.Version, y.Version)
		})
		p.Support = out
	}
	return nil
}

// recordSupport returns the lookup for the records of dependencies.jsonl, nil without a saved
// snapshot. It reads each project's lockfile once.
func (b bundle) recordSupport(f model.Findings) func(int, string, string) model.Support {
	if b.support == nil {
		return nil
	}
	at, err := time.Parse(time.RFC3339Nano, b.Manifest.SupportDates.AssessedAt)
	if err != nil {
		return nil
	}
	lists := map[int]*supportList{}
	return func(project int, location, version string) model.Support {
		l := lists[project]
		if l == nil {
			// Every scope: a record can stand outside the scope of the findings.
			l = &supportList{bundle: b, index: project, project: f.Projects[project], at: at, byLocation: map[string]int{}}
			l.collect()
			lists[project] = l
		}
		row, found := l.byLocation[location]
		if !found {
			return model.Support{Status: model.SupportUnknown, Reason: model.SupportNotPinned}
		}
		if version == "" {
			return l.lookup(&l.rows[row], l.rows[row].Version, l.rows[row].release)
		}
		return l.lookup(&l.rows[row], version, true)
	}
}

// supportRow is a direct dependency before its dates are looked up.
type supportRow struct {
	model.PackageSupport
	release, public bool
}

type supportList struct {
	bundle     bundle
	index      int
	project    model.Project
	scope      string
	at         time.Time
	rows       []supportRow
	byLocation map[string]int
}

// collect lists the direct dependencies of the saved lockfile or Python inputs, and returns why
// some or all are missing.
func (l *supportList) collect() string {
	pr := l.bundle.Manifest.Projects[l.index]
	if l.project.Ecosystem == "python" {
		return l.collectPython(pr)
	}
	if pr.Lock == nil {
		if l.project.Status == model.SupportNoLockfile {
			return model.SupportNoLockfile
		}
		return model.SupportLockfileNotReadable
	}
	lock := l.bundle.Raw[pr.Lock.Path]
	if l.project.Ecosystem == "php" {
		manifest, unknown := []byte("{}"), true
		if pr.Composer != nil {
			manifest, unknown = l.bundle.Raw[pr.Composer.Path], false
		}
		graph, err := composer.CopyGraph(manifest, lock)
		if err != nil {
			return model.SupportLockfileNotReadable
		}
		l.addGraph(graph, unknown)
		return ""
	}
	graph, err := readNodeGraph(l.project, lock, l.bundle.yarnDeclarationBytes(l.index))
	if err != nil {
		return model.SupportLockfileNotReadable
	}
	var declarations copyDeclarations
	if pr.CopyDeclarations != nil {
		declarations, _ = loadCopyDeclarations(l.bundle.Raw[pr.CopyDeclarations.Path])
	}
	for location, node := range graph.Nodes {
		node.Public = node.Public && declarations.PublicRegistry
		graph.Nodes[location] = node
	}
	l.addGraph(graph, false)
	return ""
}

// pythonUnrooted are the graph gaps of an input that does not say which packages are direct.
var pythonUnrooted = []string{"flat_directness_unknown", "manifest_missing", "lockfile_version", "target_unbound", "dependency_references_missing"}

func (l *supportList) collectPython(pr projectRun) string {
	if len(pr.Python) == 0 {
		return model.SupportNoLockfile
	}
	var declarations pythonDeclarations
	if pr.PythonDeclarations != nil {
		declarations, _ = loadPythonDeclarations(l.bundle.Raw[pr.PythonDeclarations.Path])
	}
	reason := ""
	for _, entry := range pr.Python {
		if entry.Snapshot == nil {
			reason = model.SupportLockfileNotReadable
			continue
		}
		public := slices.Contains(l.bundle.Manifest.SupportDates.PublicDefaults, l.project.Dir)
		if !run.PythonLock(entry.Source) {
			public = public && l.bundle.pinsPublic(entry)
		}
		graph := python.CopyGraphForProjection(entry.Source, l.bundle.Raw[entry.Snapshot.Path], declarations.Manifest,
			declarations.Workspaces, public, l.project.Markers, entry.Scope)
		has := func(reasons ...string) bool {
			return slices.ContainsFunc(graph.Edges, func(e facts.Edge) bool { return e.Name == "" && slices.Contains(reasons, e.Reason) })
		}
		if has("lockfile_graph_unavailable") || has("lockfile_version") && len(graph.Nodes) == 0 {
			reason = model.SupportLockfileNotReadable
			continue
		}
		// The graph leaves out a pin with extras or an undecided marker, though it is installed.
		for _, pin := range graph.Flat {
			active, known := model.PythonMarker(pin.Marker, graph.Environment)
			if _, listed := graph.Nodes[pin.Location]; !listed && (active || !known) {
				graph.Nodes[pin.Location] = facts.Node{Location: pin.Location, Name: pin.Name, Version: pin.Version,
					Scope: pythonScope(pin.Group, entry.Scope), Public: pin.Public}
			}
		}
		// An extra that bundles others names its own project: all = ["app[redis]"].
		graph.Edges = slices.DeleteFunc(graph.Edges, func(e facts.Edge) bool {
			return e.From == "" && e.Name != "" && e.Name == graph.Projects[e.Manifest]
		})
		l.addGraph(graph.Graph, has(pythonUnrooted...))
		for _, pin := range graph.Unlisted {
			if active, known := model.PythonMarker(pin.Marker, graph.Environment); active || !known {
				l.add(pin.Name, pin.Version, pythonScope(pin.Group, entry.Scope), !pin.Source, pin.Public, true)
			}
		}
	}
	return reason
}

// pinsPublic reports whether the requirements files of an input name no other package index. An
// include that was not read may name one.
func (b bundle) pinsPublic(entry pythonRun) bool {
	if slices.ContainsFunc(entry.NotAudited, func(l model.UnauditedLine) bool { return l.Kind == model.LineInclude }) {
		return false
	}
	sources := make([][]byte, 0, len(entry.Sources))
	for _, source := range entry.Sources {
		sources = append(sources, bytes.TrimPrefix(b.Raw[source.Raw.Path], []byte("\xef\xbb\xbf")))
	}
	return !slices.ContainsFunc(sources, func(data []byte) bool { return !knownPinLines(data) }) && freshness.PinSourcesPublic(sources)
}

// knownPinLine matches the lines of a requirements file that cannot name an unread package index:
// comments, pins, local paths, hashes, includes, and an index address, which PinSourcesPublic judges.
var knownPinLine = regexp.MustCompile(`^(?:#|[A-Za-z0-9]|\.{0,2}/|-[rc]|--hash[= ]|--require-hashes(?:[ \t]+#.*)?$|(?:-e|-i|--requirement|--constraint|--editable|--index-url)[ \t=])`)

// knownPinLines reports whether every line has a known form. Any other line is no proof that the
// packages come from the public index.
func knownPinLines(data []byte) bool {
	// pip also ends a line at these characters, and the readers here do not.
	return !bytes.ContainsAny(data, "\v\f\x1c\x1d\x1e\u0085\u2028\u2029") && !slices.ContainsFunc(run.ConfigLines(data), func(line string) bool {
		line = strings.TrimSpace(line)
		return line != "" && !knownPinLine.MatchString(line)
	})
}

func pythonScope(group, input string) string {
	if group == "develop" || group == "" && input == "dev" {
		return "dev"
	}
	return "prod"
}

// addGraph adds a row for each copy a project declaration resolves to, and one without a version
// for a declaration that resolves to none. When the declarations are unknown, every copy is one.
func (l *supportList) addGraph(graph facts.Graph, directnessUnknown bool) {
	byName := map[string][]string{}
	locations := make([]string, 0, len(graph.Nodes))
	for location := range graph.Nodes {
		locations = append(locations, location)
	}
	slices.Sort(locations)
	for _, location := range locations {
		if node := graph.Nodes[location]; node.ExcludedBy == "" {
			byName[node.Name] = append(byName[node.Name], location)
		}
	}
	addNode := func(location, scope string) {
		node := graph.Nodes[location]
		name := node.Name
		if name == "" {
			name = node.Member
		}
		// A Composer branch, such as dev-main or 7.4.x-dev, is no release.
		branch := l.project.Ecosystem == "php" && (strings.HasPrefix(node.Version, "dev-") || strings.HasSuffix(node.Version, "-dev"))
		if row := l.add(name, node.Version, scope, node.Origin == "" && !branch, node.Public, directnessUnknown); row >= 0 {
			l.byLocation[location] = row
		}
	}
	if directnessUnknown {
		for _, location := range locations {
			if node := graph.Nodes[location]; node.ExcludedBy == "" && node.Origin != facts.OriginProject {
				addNode(location, node.Scope)
			}
		}
		for _, name := range graph.SourceNames {
			l.add(name, "", "prod", false, false, true)
		}
		return
	}
	for _, edge := range graph.Edges {
		// An alias entry of a Composer lock is no declaration of the project.
		if edge.From != "" || edge.Name == "" || edge.Manifest == "" || edge.ExcludedBy != "" || edge.Reason == "alias_resolution_unverified" ||
			l.project.Ecosystem == "php" && !model.IsComposerPackage(edge.Name) {
			continue
		}
		scope := "prod"
		if edge.Kind == "dev" {
			scope = "dev"
		}
		if edge.To != "" {
			node := graph.Nodes[edge.To]
			if edge.Kind == "peer" && node.Scope != "" {
				// npm lists a package that is a peer and a development dependency as a peer.
				scope = node.Scope
			}
			if node.Name == "" {
				// A linked workspace member is named as it is declared.
				node.Name = edge.Name
				graph.Nodes[edge.To] = node
			}
			addNode(edge.To, scope)
			continue
		}
		if edge.Kind == "peer" {
			continue
		}
		// An npm name can have several copies, so only the ecosystems with one version per name,
		// or per marker, are joined by the name.
		if found := byName[strings.ToLower(edge.Name)]; len(found) > 0 && !model.NodeEcosystem(l.project.Ecosystem) {
			for _, location := range found {
				addNode(location, scope)
			}
			continue
		}
		source := edge.Reason == "unsupported_resolution" || edge.Reason == "unsupported_workspace_link" ||
			slices.Contains(graph.SourceNames, edge.Name)
		l.add(edge.Name, "", scope, !source, false, false)
	}
}

// add merges a copy into the row of its name, version and kind of source, and returns the row's
// index, or -1 when the scope of the run leaves it out. A row is public only when each copy is.
func (l *supportList) add(name, version, scope string, release, public, directnessUnknown bool) int {
	if scope != "dev" {
		scope = "prod"
	}
	if l.scope == "prod" && scope == "dev" || l.scope == "dev" && scope != "dev" {
		return -1
	}
	for i := range l.rows {
		row := &l.rows[i]
		if row.Name == name && row.Version == version && row.release == release {
			row.public = row.public && public
			row.DirectnessUnknown = row.DirectnessUnknown && directnessUnknown
			if scope == "prod" {
				row.Scope = scope
			}
			return i
		}
	}
	l.rows = append(l.rows, supportRow{PackageSupport: model.PackageSupport{Name: name, Version: version, Scope: scope,
		DirectnessUnknown: directnessUnknown}, release: release, public: public})
	return len(l.rows) - 1
}

// recommendations adds the targets and alternatives of remediation.json to the rows they change.
func (l *supportList) recommendations(candidates facts.ProjectCandidates) {
	action := func(a facts.RecommendationAction) {
		if row, ok := l.byLocation[a.Location]; ok && a.Action != "runtime-upgrade" {
			l.propose(row, a.Target, model.ProposedRecommended)
		}
	}
	if candidates.Plan != nil {
		for _, a := range candidates.Plan.Actions {
			action(a.RecommendationAction)
		}
	}
	if candidates.Recommendations == nil {
		return
	}
	for _, r := range *candidates.Recommendations {
		if candidates.Plan == nil {
			for _, a := range r.Actions {
				action(a)
			}
		}
		if row, ok := l.byLocation[r.Controller.To]; ok {
			for _, a := range r.Alternatives {
				l.propose(row, a.Target, model.ProposedAlternative)
			}
		}
	}
}

// fixes adds each record's own fix to the rows of the package it names, which for npm can be the
// direct parent of the affected package. With several installed versions of that parent, the fix
// belongs to those below it.
func (l *supportList) fixes() {
	policy := versionPolicy(l.project.Ecosystem)
	below := func(row supportRow, target string) bool {
		return policy.Reads(row.Version) && policy.Reads(target) && policy.Compare(row.Version, target) < 0
	}
	// pip-audit writes a Python version in its normal form: 2022.6.15 for a pin of 2022.06.15.
	same := func(a, b string) bool {
		return a == b || l.project.Ecosystem == "python" && policy.Reads(a) && policy.Reads(b) && policy.Compare(a, b) == 0
	}
	for _, library := range l.project.Libraries {
		if library.Fix.Target == "" {
			continue
		}
		upgrades := slices.ContainsFunc(l.rows, func(row supportRow) bool {
			return row.Name == library.Fix.Package && below(row, library.Fix.Target)
		})
		for i, row := range l.rows {
			if library.Fix.Package == row.Name && library.Fix.Package != library.Name && (!upgrades || below(row, library.Fix.Target)) ||
				(library.Fix.Package == "" || library.Fix.Package == library.Name) && library.Name == row.Name && same(row.Version, library.Version) {
				l.propose(i, library.Fix.Target, model.ProposedFix)
			}
		}
	}
}

func (l *supportList) propose(row int, version, role string) {
	r := &l.rows[row]
	if version == "" || slices.ContainsFunc(r.Proposed, func(p model.ProposedVersion) bool { return p.Version == version && p.Role == role }) {
		return
	}
	r.Proposed = append(r.Proposed, model.ProposedVersion{Version: version, Role: role})
}

func (l *supportList) lookup(row *supportRow, version string, release bool) model.Support {
	return l.bundle.support.Lookup(support.Installed{Ecosystem: l.project.Ecosystem, Name: row.Name, Version: version,
		Release: release, Public: row.public}, l.at)
}

var proposedOrder = []string{model.ProposedFix, model.ProposedRecommended, model.ProposedAlternative}

// finish looks up the dates of a row and its newest release.
func (l *supportList) finish(row *supportRow) model.PackageSupport {
	policy := versionPolicy(l.project.Ecosystem)
	row.Support = l.lookup(row, row.Version, row.release)
	target := map[string]string{}
	for i := range row.Proposed {
		p := &row.Proposed[i]
		p.Support = l.lookup(row, p.Version, true)
		if best := target[p.Role]; policy.Reads(p.Version) && (best == "" || policy.Compare(best, p.Version) < 0) {
			target[p.Role] = p.Version
		}
	}
	slices.SortStableFunc(row.Proposed, func(a, b model.ProposedVersion) int {
		if c := slices.Index(proposedOrder, a.Role) - slices.Index(proposedOrder, b.Role); c != 0 {
			return c
		}
		if !policy.Known() {
			return 0
		}
		return policy.Compare(a.Version, b.Version)
	})
	from := row.Version
	for _, role := range []string{model.ProposedFix, model.ProposedRecommended} {
		if target[role] != "" {
			from = target[role]
		}
	}
	row.Newest, row.NewestReason = l.newest(row, from, policy)
	return row.PackageSupport
}

// newest names the newest release the release age allows, when it is on another line than the
// target. It reads only the saved candidate inputs and never asks for more, because a further
// lookup would change what the candidates are judged on.
func (l *supportList) newest(row *supportRow, target string, policy facts.VersionPolicy) (*model.NewestRelease, string) {
	releases, found := l.captured(row)
	if !found || !policy.Reads(target) {
		return nil, model.NewestNotCaptured
	}
	if !releases.Complete {
		return nil, model.NewestListIncomplete
	}
	node := model.NodeEcosystem(l.project.Ecosystem)
	age := facts.ReleaseAgePolicy{}
	if node {
		age = l.releaseAge()
	}
	versions := make([]string, 0, len(releases.Releases))
	for version := range releases.Releases {
		if policy.Reads(version) && policy.Stable(version) {
			versions = append(versions, version)
		}
	}
	slices.SortFunc(versions, func(a, b string) int {
		if c := policy.Compare(b, a); c != 0 {
			return c
		}
		return strings.Compare(a, b)
	})
	for _, version := range versions {
		release := releases.Releases[version]
		if release.Ineligible != "" || release.Deprecated != nil && *release.Deprecated {
			continue
		}
		state, _ := age.Check(row.Name, version, release.Published)
		if state == "ineligible" {
			continue
		}
		if policy.Compare(version, target) <= 0 || l.sameLine(row.Name, target, version, policy) {
			// Every release left is older, so none is on a newer line.
			return nil, ""
		}
		undecided := release.EligibilityUnknown == "artifact_status_unknown" || release.EligibilityUnknown == "release_identity_unverified" ||
			node && release.Deprecated == nil && !release.Omitted("deprecated")
		if state != "eligible" || undecided {
			return nil, model.NewestListIncomplete
		}
		out := &model.NewestRelease{Version: version, Support: l.lookup(row, version, true)}
		if node {
			out.Published = release.Published
		}
		if releases.AdvisoriesChecked {
			var advisories []facts.PackageAdvisory
			for _, a := range releases.Advisories {
				advisories = append(advisories, facts.PackageAdvisory{ID: a.ID, Affected: a.Affected})
			}
			if affected, known := facts.PublishedAffected(policy, advisories, version); affected || known {
				out.Affected = &affected
			}
		}
		return out, ""
	}
	return nil, model.NewestNoEligibleRelease
}

// captured returns the saved list of a public package's releases.
func (l *supportList) captured(row *supportRow) (freshness.CandidatePackage, bool) {
	if l.bundle.candidates == nil || !row.public {
		return freshness.CandidatePackage{}, false
	}
	snapshot := l.bundle.candidates.snapshot
	releases, found := snapshot.Packages[row.Name]
	if !model.NodeEcosystem(l.project.Ecosystem) {
		ecosystem := l.project.Ecosystem
		if ecosystem == "php" {
			ecosystem = "composer"
		}
		releases, found = snapshot.Registries[freshness.RegistryCandidateKey(ecosystem, row.Name)]
	}
	return releases, found && len(releases.Releases) > 0
}

func (l *supportList) releaseAge() facts.ReleaseAgePolicy {
	var declarations copyDeclarations
	if ref := l.bundle.Manifest.Projects[l.index].CopyDeclarations; ref != nil {
		declarations, _ = loadCopyDeclarations(l.bundle.Raw[ref.Path])
	}
	age := effectiveReleaseAge(declarations.ReleaseAge, l.bundle.releaseAgeFloor())
	return facts.ReleaseAgePolicy{Minutes: age.Minutes, FloorMinutes: age.Floor, Exclude: age.Exclude, AssessedAt: l.bundle.assessedTime()}
}

// sameLine compares by the listed line of the target. When that line is not listed, the major
// version decides, and below 1.0 the minor version.
func (l *supportList) sameLine(name, target, version string, policy facts.VersionPolicy) bool {
	if same, known := l.bundle.support.OnLine(l.project.Ecosystem, name, target, version); known {
		return same
	}
	change := policy.ChangeSize(target, version)
	return change != "major" && !(change == "minor" && strings.HasPrefix(strings.TrimPrefix(target, "v"), "0."))
}
