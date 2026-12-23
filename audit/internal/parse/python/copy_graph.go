// Package python reads non-executable Python recommendation inputs.
package python

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

type lockSource struct {
	Registry string `toml:"registry"`
	Type     string `toml:"type"`
	URL      string `toml:"url"`
	Git      string `toml:"git"`
	Path     string `toml:"path"`
	Editable string `toml:"editable"`
	Virtual  string `toml:"virtual"`
	// Directory names a uv.lock package built from a local folder.
	Directory string `toml:"directory"`
}

type lockEntry struct {
	Name              string           `toml:"name"`
	Version           string           `toml:"version"`
	Marker            string           `toml:"marker"`
	Markers           any              `toml:"markers"`
	ResolutionMarkers []string         `toml:"resolution-markers"`
	Groups            []string         `toml:"groups"`
	Category          string           `toml:"category"`
	Source            *lockSource      `toml:"source"`
	Dependencies      any              `toml:"dependencies"`
	Requires          []lockDependency `toml:"requires-dist"`
	Metadata          struct {
		Requires []lockDependency `toml:"requires-dist"`
	} `toml:"metadata"`
	Files []struct {
		URL string `toml:"url"`
	} `toml:"files"`
	Wheels []struct {
		URL string `toml:"url"`
	} `toml:"wheels"`
	SDist struct {
		URL string `toml:"url"`
	} `toml:"sdist"`
	Directory, VCS, Archive any
	// Git, Path and URL name the source of a pdm.lock entry that is no registry release.
	Git  string `toml:"git"`
	Path string `toml:"path"`
	URL  string `toml:"url"`
}

type lockInput struct {
	Manifest       struct{ Members []string } `toml:"manifest"`
	Version        int                        `toml:"version"`
	Revision       int                        `toml:"revision"`
	LockVersion    string                     `toml:"lock-version"`
	RequiresPython string                     `toml:"requires-python"`
	DefaultGroups  []string                   `toml:"default-groups"`
	Package        []lockEntry                `toml:"package"`
	Packages       []lockEntry                `toml:"packages"`
	Metadata       struct {
		Version    string   `toml:"lock-version"`
		PDMVersion string   `toml:"lock_version"`
		Python     string   `toml:"python-versions"`
		Groups     []string `toml:"groups"`
		Targets    []struct {
			Python         string `toml:"requires_python"`
			Platform       string `toml:"platform"`
			Implementation string `toml:"implementation"`
		} `toml:"targets"`
	} `toml:"metadata"`
}

type lockDependency struct {
	Name, Version, Specifier, Marker string
	Source                           *lockSource
	Extra                            []string
	Unbound                          bool
}

// ProjectionGraph carries the marker inputs a projection compares alongside the graph used for
// candidate assessment. The selected copy graph keeps its existing edges and reasons.
type ProjectionGraph struct {
	facts.Graph
	Environment map[string]string
	Markers     []MarkerDependency
	Flat        []FlatEntry
	// Unlisted lists the flat entries that Graph and Flat leave out: those of a Pipfile.lock
	// without an exact version, such as git sources, which have no Version here, and the pins of
	// a requirements file with a space before the version ("django == 5.2").
	Unlisted []FlatEntry
	// Projects names the project of each pyproject.toml whose declarations the graph has.
	Projects map[string]string
}

type MarkerDependency struct {
	Edge          facts.Edge
	RootWorkspace string
	State         string
	Extras        bool
	Candidates    []MarkerCandidate
}

type MarkerCandidate struct {
	Location, Predicate string
	State               string
}

type graphReader struct {
	ProjectionGraph
	input       string
	environment map[string]string
	projection  bool
	// fixed is a prebuilt environment applied after any lock-level binding.
	fixed   map[string]string
	entries map[string]lockEntry
	byName  map[string][]string
}

// CopyGraph separates flat evidence from rooted lock inputs. A gap includes the
// file that establishes its provenance, including when a declaration is missing. The marker
// environment is the detector interpreter's, which a lock's own Python binding replaces.
func CopyGraph(input string, data, declaration []byte, workspace map[string][]byte, publicDefaults bool, markers *model.PythonMarkers, inputScope string) facts.Graph {
	return readGraph(input, data, declaration, workspace, publicDefaults, detectorEnvironment(markers), nil, inputScope, false).Graph
}

// CopyGraphForProjection keeps the bound environment and marker choices of the current graph.
func CopyGraphForProjection(input string, data, declaration []byte, workspace map[string][]byte, publicDefaults bool,
	markers *model.PythonMarkers, inputScope string) ProjectionGraph {
	return readGraph(input, data, declaration, workspace, publicDefaults, detectorEnvironment(markers), nil, inputScope, true)
}

func detectorEnvironment(markers *model.PythonMarkers) map[string]string {
	environment := make(map[string]string)
	if markers != nil {
		model.BindPythonVersion(environment, cmp.Or(markers.Measured, markers.Version))
		if markers.Platform != "" && markers.Platform != "unknown" {
			environment["sys_platform"] = markers.Platform
		}
		if markers.Machine != "" && markers.Machine != "unknown" {
			environment["platform_machine"] = markers.Machine
		}
	}
	return environment
}

// MarkerActive reports whether a marker selects a package for the project's interpreter, and
// whether that can be told.
func MarkerActive(marker string, markers *model.PythonMarkers) (active, known bool) {
	return model.PythonMarker(marker, detectorEnvironment(markers))
}

// CopyGraphIn builds the graph in a prebuilt marker environment, such as a projected one. The
// environment is applied after the lock's own binding, so a lock's recorded interpreter never
// replaces it. The caller's map is not changed.
func CopyGraphIn(input string, data, declaration []byte, workspace map[string][]byte, publicDefaults bool, env map[string]string, inputScope string) ProjectionGraph {
	return readGraph(input, data, declaration, workspace, publicDefaults, maps.Clone(env), env, inputScope, true)
}

func readGraph(input string, data, declaration []byte, workspace map[string][]byte, publicDefaults bool, environment, fixed map[string]string,
	inputScope string, projection bool) ProjectionGraph {
	if environment == nil {
		environment = make(map[string]string)
	}
	reader := graphReader{
		ProjectionGraph: ProjectionGraph{Graph: facts.Graph{Nodes: make(map[string]facts.Node)}, Environment: environment},
		input:           input, entries: make(map[string]lockEntry), byName: make(map[string][]string),
		environment: environment, fixed: fixed, projection: projection,
	}
	switch input {
	case "Pipfile.lock":
		reader.readPipenv(data)
	case "uv.lock", "poetry.lock", "pdm.lock", "pylock.toml":
		reader.readTOML(data, declaration, workspace, publicDefaults)
	default:
		reader.readPins(data, publicDefaults, inputScope)
	}
	return reader.ProjectionGraph
}

// bound applies the prebuilt environment over the lock-level binding.
func (g *graphReader) bound() {
	maps.Copy(g.environment, g.fixed)
}

func (g *graphReader) gap(reason string) {
	g.Edges = append(g.Edges, facts.Edge{Manifest: g.input, Reason: reason})
}

func (g *graphReader) addNode(entry lockEntry, public, inventory bool, scope, variant string) {
	name := model.PythonPackage(entry.Name)
	if name == "" || !model.IsPythonVersion(entry.Version) {
		g.gap("locked_release_unknown")
		return
	}
	location := g.input + "#" + name + "@" + entry.Version + variant
	if _, exists := g.Nodes[location]; exists {
		g.gap("ambiguous_package_variant")
		return
	}
	node := facts.Node{
		Location: location, Name: name, Version: entry.Version, Scope: scope, Public: public, Ecosystem: "python",
		Environment: g.environment, InventoryOnly: inventory, Origin: entryOrigin(entry),
	}
	marker, unbound := variantMarker(entry, "")
	if active, known := model.PythonMarker(marker, g.environment); !unbound && known && !active && model.SafePythonMarker(marker) {
		node.ExcludedBy = "captured-python-marker"
		g.Edges = append(g.Edges, facts.Edge{Manifest: g.input, To: location, Name: name, Marker: marker,
			Kind: scope, Reason: "marker_excluded", ExcludedBy: node.ExcludedBy})
	}
	g.Nodes[location] = node
	g.entries[location] = entry
	g.byName[name] = append(g.byName[name], location)
}

// pinnedRequirements lists a requirements file's exact (==) pins in file order.
func pinnedRequirements(data []byte) []model.PythonRequirement {
	var pins []model.PythonRequirement
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if r, ok := model.ParsePythonRequirement(line); ok && strings.HasPrefix(r.Specifier, "==") {
			pins = append(pins, r)
		}
	}
	return pins
}

func (g *graphReader) readPins(data []byte, public bool, scope string) {
	g.gap("flat_directness_unknown")
	for _, r := range pinnedRequirements(data) {
		version := strings.TrimPrefix(r.Specifier, "==")
		g.recordFlat(r.Name, version, r.Marker, "", "", r.Extras, public)
		if spaced := strings.TrimSpace(version); g.projection && spaced != version && model.IsPythonVersion(spaced) {
			g.Unlisted = append(g.Unlisted, FlatEntry{Name: r.Name, Version: spaced, Marker: r.Marker, Public: public})
		}
		active, known := model.PythonMarker(r.Marker, g.environment)
		if !known || r.Extras {
			g.gap("marker_unbound")
			continue
		}
		if active {
			g.addNode(lockEntry{Name: r.Name, Version: version}, public, true, scope, "")
		}
	}
}

type pipenvEntry struct {
	Version, Index, Markers   string
	Git, Path, File, URL, Ref any
	Extras                    []string
}

type pipenvLock struct {
	Meta struct {
		Version  int               `json:"pipfile-spec"`
		Requires map[string]string `json:"requires"`
		Sources  []struct {
			Name, URL string
			Verify    bool `json:"verify_ssl"`
		}
	} `json:"_meta"`
	Default, Develop map[string]pipenvEntry
}

type pipenvGroup struct {
	name, scope string
	packages    map[string]pipenvEntry
}

// decodePipenv reads a Pipfile.lock of the supported specification and its groups in order.
func decodePipenv(data []byte) (pipenvLock, []pipenvGroup, bool) {
	var lock pipenvLock
	if json.Unmarshal(data, &lock) != nil || lock.Meta.Version != 6 {
		return lock, nil, false
	}
	return lock, []pipenvGroup{{"default", "prod", lock.Default}, {"develop", "dev", lock.Develop}}, true
}

func (g *graphReader) readPipenv(data []byte) {
	lock, groups, ok := decodePipenv(data)
	if !ok {
		g.gap("lockfile_version")
		return
	}
	model.BindPythonVersion(g.environment, lock.Meta.Requires["python_full_version"])
	g.bound()
	g.gap("flat_directness_unknown")
	for _, group := range groups {
		for _, name := range slices.Sorted(maps.Keys(group.packages)) {
			entry := group.packages[name]
			version, pinned := strings.CutPrefix(entry.Version, "==")
			registry := entry.Git == nil && entry.Path == nil && entry.File == nil && entry.URL == nil && entry.Ref == nil
			sourcePublic, count := false, 0
			for _, source := range lock.Meta.Sources {
				if source.Name == entry.Index || entry.Index == "" && len(lock.Meta.Sources) == 1 {
					count++
					sourcePublic = source.Verify && publicIndex(source.URL)
				}
			}
			public := registry && count == 1 && sourcePublic
			if pinned {
				g.recordFlat(name, version, entry.Markers, group.name, ":"+group.name, len(entry.Extras) > 0, public)
			} else if g.projection && model.PythonPackage(name) != "" {
				g.Unlisted = append(g.Unlisted, FlatEntry{Name: model.PythonPackage(name), Marker: entry.Markers, Group: group.name, Source: !registry})
			}
			active, known := model.PythonMarker(entry.Markers, g.environment)
			if !known || len(entry.Extras) > 0 {
				g.gap("marker_unbound")
				continue
			}
			if !active || !pinned {
				continue
			}
			locked := lockEntry{Name: name, Version: version}
			if !registry {
				locked.VCS = true
			}
			g.addNode(locked, public, true, group.scope, ":"+group.name)
		}
	}
}

// FlatEntry is one pinned entry of a flat Python input, a requirements file or Pipfile.lock:
// the location its copy has when selected, its name and release, the marker that selects it,
// its Pipfile group, whether it requests extras, and whether its source is proven public.
type FlatEntry struct {
	Location, Name, Version, Marker, Group string
	Extras, Public                         bool
	// Source marks an entry without an exact version that comes from git, a URL or a path.
	Source bool
}

// FlatEntries lists a flat input's pinned entries in the order the graph reader reads them,
// whatever their markers select. A rooted lock input has none.
func FlatEntries(input string, data []byte) []FlatEntry {
	switch input {
	case "uv.lock", "poetry.lock", "pdm.lock", "pylock.toml":
		return nil
	}
	return readGraph(input, data, nil, nil, false, nil, nil, "", true).Flat
}

// ListedPins lists every package that a requirements file names, whatever its marker selects. An
// entry without a Location is one that the graph cannot place: a pin with extras, one written with
// spaces, such as "django == 5.2", or a line without one exact version. A lock input has none.
func ListedPins(input string, data []byte) []FlatEntry {
	switch input {
	case "uv.lock", "poetry.lock", "pdm.lock", "pylock.toml", "Pipfile.lock":
		return nil
	}
	var out []FlatEntry
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		name := model.PythonPackage(listedName.FindString(line))
		if name == "" {
			continue
		}
		_, marker, _ := strings.Cut(line, ";")
		pin := FlatEntry{Name: name, Marker: strings.TrimSpace(marker)}
		if r, ok := model.ParsePythonRequirement(line); ok {
			version, exact := strings.CutPrefix(r.Specifier, "==")
			pin.Extras = r.Extras
			if trimmed := strings.TrimSpace(version); exact && model.IsPythonVersion(trimmed) {
				pin.Version = trimmed
				if trimmed == version && !r.Extras {
					pin.Location = input + "#" + name + "@" + version
				}
			}
		}
		out = append(out, pin)
	}
	return out
}

var listedName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*`)

func (g *graphReader) recordFlat(name, version, marker, group, variant string, extras, public bool) {
	if !g.projection {
		return
	}
	name = model.PythonPackage(name)
	if name != "" && model.IsPythonVersion(version) {
		g.Flat = append(g.Flat, FlatEntry{Location: g.input + "#" + name + "@" + version + variant, Name: name, Version: version,
			Marker: marker, Group: group, Extras: extras, Public: public})
	}
}

func publicIndex(value string) bool {
	return slices.Contains([]string{"https://pypi.org/simple", "https://pypi.org/simple/", "https://pypi.org", "https://pypi.org/"}, value)
}

func publicArtifact(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Host == "files.pythonhosted.org" && u.User == nil &&
		u.RawQuery == "" && u.Fragment == "" && strings.HasPrefix(u.Path, "/packages/")
}

func (g *graphReader) readTOML(data, declaration []byte, workspace map[string][]byte, publicDefaults bool) {
	var lock lockInput
	if toml.Unmarshal(data, &lock) != nil {
		g.gap("lockfile_graph_unavailable")
		return
	}
	manifest, haveRoot := readDeclarations(declaration)
	lockedPython := lock.RequiresPython
	if g.input == "poetry.lock" {
		lockedPython = lock.Metadata.Python
	}
	if g.input == "pdm.lock" && len(lock.Metadata.Targets) == 1 {
		target := lock.Metadata.Targets[0]
		lockedPython = target.Python
		switch target.Platform {
		case "linux", "alpine":
			g.environment["sys_platform"] = "linux"
		case "windows", "windows_amd64", "windows_x86", "windows_arm64":
			g.environment["sys_platform"] = "win32"
		case "macos", "macos_arm64", "macos_x86_64":
			g.environment["sys_platform"] = "darwin"
		}
		if target.Implementation != "" {
			g.environment["implementation_name"] = target.Implementation
		}
	}
	model.BindPythonVersion(g.environment, lockedPython)
	if g.input == "uv.lock" && len(manifest.Tool.UV.Environments) == 1 {
		marker := manifest.Tool.UV.Environments[0]
		for _, platform := range []string{"linux", "darwin", "win32"} {
			if marker == "sys_platform == '"+platform+"'" || marker == `sys_platform == "`+platform+`"` {
				g.environment["sys_platform"] = platform
			}
		}
	}
	g.bound()
	supported := false
	switch g.input {
	case "uv.lock":
		supported = lock.Version == 1 && lock.Revision <= 3
	case "poetry.lock":
		supported = lock.Metadata.Version == "2.1"
	case "pdm.lock":
		supported = slices.Contains([]string{"4.5.0", "4.6.0"}, lock.Metadata.PDMVersion)
	case "pylock.toml":
		supported = lock.LockVersion == "1.0"
		lock.Package = lock.Packages
	}
	rooted := supported && haveRoot
	switch {
	case !supported:
		g.gap("lockfile_version")
	case !haveRoot:
		g.gap("manifest_missing")
	case g.input == "pdm.lock" && (len(lock.Metadata.Targets) != 1 || len(lock.Metadata.Groups) == 0):
		g.gap("target_unbound")
		rooted = false
	case g.input == "pylock.toml" && !slices.ContainsFunc(lock.Package, func(p lockEntry) bool { return p.Dependencies != nil }):
		g.gap("dependency_references_missing")
		rooted = false
	}
	slices.SortFunc(lock.Package, func(a, b lockEntry) int {
		return strings.Compare(entryIdentity(a), entryIdentity(b))
	})
	for index, entry := range lock.Package {
		if name := model.PythonPackage(entry.Name); name != "" && !model.IsPythonVersion(entry.Version) && entryOrigin(entry) == facts.OriginSource {
			// A local package with a dynamic version is locked without one.
			g.SourceNames = append(g.SourceNames, name)
		}
		if entry.Source != nil && (entry.Source.Virtual != "" || entry.Source.Editable != "") && !model.IsPythonVersion(entry.Version) {
			continue
		}
		scope := "prod"
		if len(entry.Groups) > 0 && !slices.Contains(entry.Groups, "main") && !slices.Contains(entry.Groups, "default") || entry.Category == "dev" {
			scope = "dev"
		}
		public := entryPublic(g.input, entry, publicDefaults && manifest.publicDefaults())
		g.addNode(entry, public, !rooted, scope, fmt.Sprintf(":%d", index+1))
	}
	if !rooted {
		return
	}
	g.addRoots(manifest, DeclarationPath(g.input), ".")
	if g.input == "uv.lock" {
		g.addWorkspaces(lock, data, declaration, workspace)
	}
	for _, location := range slices.Sorted(maps.Keys(g.entries)) {
		entry := g.entries[location]
		for _, declared := range lockedDependencies(entry) {
			dir := workspaceLocation(entry)
			if dir == "" {
				dir = "."
			}
			group := ""
			if len(entry.Groups) == 1 {
				group = entry.Groups[0]
			}
			g.addEdge(location, "", declared, "prod", group, dir)
		}
	}
}

func entryIdentity(e lockEntry) string {
	source := ""
	if e.Source != nil {
		source = e.Source.Registry + e.Source.Type + e.Source.URL + e.Source.Git + e.Source.Path
	}
	return strings.Join([]string{e.Name, e.Version, e.Marker, strings.Join(e.ResolutionMarkers, ","), strings.Join(e.Groups, ","), source}, "\x00")
}

// entryOrigin tells a registry release from a git, URL or path source and from the project itself.
func entryOrigin(entry lockEntry) string {
	source := entry.Source
	switch {
	case source != nil && (source.Virtual == "." || source.Editable == "."):
		return facts.OriginProject
	case entry.Directory != nil || entry.VCS != nil || entry.Archive != nil || entry.Git != "" || entry.Path != "" || entry.URL != "",
		source != nil && (source.Git != "" || source.Path != "" || source.Directory != "" || source.Editable != "" || source.Virtual != "" ||
			slices.Contains([]string{"git", "url", "file", "directory"}, source.Type) || source.Registry == "" && source.Type == "" && source.URL != ""):
		return facts.OriginSource
	}
	return ""
}

func entryPublic(input string, entry lockEntry, defaults bool) bool {
	if entry.Directory != nil || entry.VCS != nil || entry.Archive != nil {
		return false
	}
	if entry.Source != nil {
		source := entry.Source
		if source.Git != "" || source.Path != "" || source.Editable != "" || source.Virtual != "" {
			return false
		}
		return source.Type == "" && publicIndex(source.Registry) ||
			(source.Type == "legacy" || source.Type == "index") && publicIndex(source.URL)
	}
	if input == "pylock.toml" || input == "pdm.lock" {
		var urls []string
		for _, file := range entry.Files {
			if file.URL != "" {
				urls = append(urls, file.URL)
			}
		}
		for _, wheel := range entry.Wheels {
			urls = append(urls, wheel.URL)
		}
		if entry.SDist.URL != "" {
			urls = append(urls, entry.SDist.URL)
		}
		if len(urls) > 0 {
			return !slices.ContainsFunc(urls, func(raw string) bool { return !publicArtifact(raw) })
		}
	}
	return defaults && (input == "poetry.lock" || input == "pdm.lock")
}

// DeclarationPath returns the sibling manifest used by the supported rooted formats.
func DeclarationPath(input string) string { return path.Join(path.Dir(input), "pyproject.toml") }
