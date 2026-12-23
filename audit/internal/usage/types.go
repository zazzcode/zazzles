// Package usage scans a repository's files for references to its declared direct
// dependencies. The result is a hint at one of three levels, referenced, not-found or
// inconclusive, and never a statement about whether vulnerable code is reached. The scan reads
// files inside the repository only, follows no symlink, executes nothing and contacts nothing,
// and it stores only path:line locations, category names and counts, never file content.
package usage

import (
	"maps"
	"slices"
)

// Schema identifies the captured usage file raw/projects/<n>/usage.json.
const Schema = "zazzles.audit.usage/v1"

// Confidence labels every usage output: a hint about references, not reachability.
const Confidence = "hint"

// Statuses of a declared dependency.
const (
	StatusReferenced   = "referenced"
	StatusNotFound     = "not-found"
	StatusInconclusive = "inconclusive"
	StatusNotAssessed  = "not-assessed"
)

// Surfaces, in the order the digest's Used column reads them.
const (
	SurfaceCode    = "code"
	SurfaceScripts = "scripts"
	SurfaceCI      = "ci"
	SurfaceConfig  = "config"
	SurfaceMarkup  = "markup"
	SurfaceOther   = "other"
)

// SurfaceOrder is the Used column's order.
var SurfaceOrder = []string{SurfaceCode, SurfaceScripts, SurfaceCI, SurfaceConfig, SurfaceMarkup, SurfaceOther}

// Reference categories. Categories 1 to 6 make a dependency referenced; mention never does.
const (
	CategoryImport    = "import"
	CategoryLoader    = "loader"
	CategoryBin       = "bin"
	CategoryArgument  = "argument"
	CategoryPath      = "path"
	CategoryConfigKey = "config-key"
	CategoryMention   = "mention"
)

// Categories lists the seven categories in their order.
var Categories = []string{CategoryImport, CategoryLoader, CategoryBin, CategoryArgument, CategoryPath, CategoryConfigKey, CategoryMention}

// Guard codes, in the order a result lists them.
const (
	GuardScanIncomplete    = "scan_incomplete"
	GuardMentionOnly       = "mention_only"
	GuardBinUnknown        = "bin_unknown"
	GuardDynamicLoad       = "dynamic_load"
	GuardPeerProvider      = "peer_provider"
	GuardConventionLoaded  = "convention_loaded"
	GuardTypesPackage      = "types_package"
	GuardInstallScript     = "has_install_script"
	GuardWorkspaceSibling  = "workspace_sibling"
	GuardOpaqueDeclaration = "opaque_declaration"
	GuardCategoryUnscanned = "category_unscanned"
)

// Guards lists every guard code in order.
var Guards = []string{GuardScanIncomplete, GuardMentionOnly, GuardBinUnknown, GuardDynamicLoad, GuardPeerProvider,
	GuardConventionLoaded, GuardTypesPackage, GuardInstallScript, GuardWorkspaceSibling, GuardOpaqueDeclaration,
	GuardCategoryUnscanned}

// Limit codes of an incomplete scan.
const (
	LimitFiles      = "file_limit"
	LimitBytes      = "byte_limit"
	LimitFileSize   = "file_size"
	LimitUnreadable = "unreadable"
	// LimitSymlink is a symlink whose target lies outside the scan root, inside an
	// always-skipped directory, dangling or unresolvable: what it points at is not read.
	LimitSymlink = "symlink"
)

// LimitCodes lists every limit code.
var LimitCodes = []string{LimitFiles, LimitBytes, LimitFileSize, LimitUnreadable, LimitSymlink}

// MaxLocations is how many path:line strings a surface's where and a mentions list hold.
const MaxLocations = 3

// Limits bound the scan.
type Limits struct {
	Files      int
	FileBytes  int64
	TotalBytes int64
}

// DefaultLimits are 20,000 files, 2 MiB a file and 256 MiB in total.
var DefaultLimits = Limits{Files: 20000, FileBytes: 2 << 20, TotalBytes: 256 << 20}

// Dependency is one declared direct dependency to look for, with what its lock entry says.
type Dependency struct {
	Name string
	// Bins are the dependency's command names; BinsKnown says they could be read. HasBin is
	// set when the lock entry says the package has a bin.
	Bins          []string
	HasBin        bool
	BinsKnown     bool
	InstallScript bool
	// InstallScriptUnknown is set when no saved file says whether the package has one.
	InstallScriptUnknown bool
	// Peer is set when another installed package declares this one as a peer dependency.
	Peer bool
	// Members are the workspace members (slash paths relative to the scan root, "." for the
	// root) whose manifests declare the dependency.
	Members []string
}

// LockFacts is what a lockfile says about a project's declared direct dependencies.
type LockFacts struct {
	// Dependencies by name; a name several members declare merges their facts.
	Dependencies map[string]Dependency
}

// Add merges one member's facts for a declared name: bins are joined, unknown bins and an
// install script or peer anywhere win.
func (f *LockFacts) Add(d Dependency) {
	if f.Dependencies == nil {
		f.Dependencies = map[string]Dependency{}
	}
	existing, ok := f.Dependencies[d.Name]
	if !ok {
		f.Dependencies[d.Name] = d
		return
	}
	for _, bin := range d.Bins {
		if !slices.Contains(existing.Bins, bin) {
			existing.Bins = append(existing.Bins, bin)
		}
	}
	slices.Sort(existing.Bins)
	existing.HasBin = existing.HasBin || d.HasBin
	existing.BinsKnown = existing.BinsKnown && d.BinsKnown
	existing.InstallScript = existing.InstallScript || d.InstallScript
	existing.InstallScriptUnknown = existing.InstallScriptUnknown || d.InstallScriptUnknown
	existing.Peer = existing.Peer || d.Peer
	existing.Members = append(existing.Members, d.Members...)
	slices.Sort(existing.Members)
	existing.Members = slices.Compact(existing.Members)
	f.Dependencies[d.Name] = existing
}

// Declared lists the declared names in byte order.
func (f LockFacts) Declared() []string { return slices.Sorted(maps.Keys(f.Dependencies)) }

// Request is one project's scan.
type Request struct {
	// Root is the scan root, a slash path relative to the file system's root (the repository
	// root): the workspace root of a workspace, else the project directory. "." is the
	// repository root; for any other root the repository-root ci files are read as well.
	Root string
	// Exclude lists slash paths relative to the repository root that are never read.
	Exclude []string
	// Dependencies are the declared direct dependencies to report, keyed by name.
	Dependencies []Dependency
	// Declared names every declared direct dependency of the project, for convention hosts.
	Declared []string
	Limits   Limits
}

// Result is the captured usage file and the usage of each scanned dependency.
type Result struct {
	Schema     string `json:"schema"`
	Confidence string `json:"confidence"`
	Complete   bool   `json:"complete"`
	// Limit names what made the scan incomplete; absent when complete.
	Limit string `json:"limit,omitempty"`
	// Files is the number of text files read; Skipped the files skipped over a limit or
	// unreadable.
	Files        int                         `json:"files"`
	Skipped      int                         `json:"skipped"`
	Categories   []string                    `json:"categories"`
	Dependencies map[string]DependencyResult `json:"dependencies"`
}

// DependencyResult is one dependency's usage.
type DependencyResult struct {
	Status   string             `json:"status"`
	Surfaces map[string]Surface `json:"surfaces,omitempty"`
	Guards   []string           `json:"guards,omitempty"`
	// Mentions holds up to three path:line locations of category 7 matches, written only with
	// the guard mention_only.
	Mentions []string `json:"mentions,omitempty"`
	// InstallScriptUnknown limits a not-found result: the package can have an install script that
	// no saved file records.
	InstallScriptUnknown bool `json:"install_script_unknown,omitempty"`
	// Members holds, for a declaring manifest directory (repository-relative, "." for the
	// repository root), the where samples of each surface listed in that member's order, when
	// that order differs from the project's: locations under a nested declaring manifest's
	// directory first, or for a root declaration shared with a nested one, locations outside
	// every nested declaring directory first. Counts stay project-wide.
	Members map[string]map[string][]string `json:"members,omitempty"`
}

// Surface is where a dependency was referenced on one surface.
type Surface struct {
	// Count is the number of matched lines, Files the distinct files matched.
	Count int `json:"count"`
	Files int `json:"files"`
	// Where holds at most three path:line strings in path order.
	Where      []string `json:"where,omitempty"`
	Categories []string `json:"categories,omitempty"`
}
