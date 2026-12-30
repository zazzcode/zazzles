package model

import (
	"slices"
	"strings"
)

// Node package managers. A check that means "a Node project" or "a location is a name and version"
// asks a helper of this file, not a manager's name. A check that means one manager's own command or
// lockfile detail keeps its name.
const (
	EcosystemNPM  = "npm"
	EcosystemPNPM = "pnpm"
	EcosystemYarn = "yarn"
)

// The ecosystems of the JVM whose projects are audited. They have no lockfile that Audit reads: it
// writes an inventory. A check that means either of them asks for the Inventory cell, not for a name.
const (
	EcosystemMaven = "maven" // a pom.xml describes the project
	// EcosystemGradle is a project with a Gradle build file and an inventory that its build wrote.
	// Without one the project is "jvm".
	EcosystemGradle = "gradle"
)

// Ecosystem is what Audit knows about one ecosystem. An empty cell means that Audit cannot do that
// for the ecosystem, and a reader then refuses or says that it did not evaluate.
type Ecosystem struct {
	Name string
	// Display is the name for a reader, where it is not Name.
	Display string
	// GraphName is the name in lockfile graph nodes and registry lookups, where it is another one.
	// No project carries it.
	GraphName string
	// OSV and PackageURL are the OSV ecosystem and the package URL type of the packages.
	OSV, PackageURL string
	// Lockfile is the one lockfile that is read. Python has several, which run.PythonLock lists.
	Lockfile string
	// Inventory is set when the evidence of a project is an inventory that Audit wrote, not a lockfile.
	Inventory bool
	// InventoryOption is the option that gives a project an inventory that its build wrote.
	InventoryOption string
	// Unread is set when a project can be audited only from such an inventory. It says what Audit does not read.
	Unread string
	// Tools are the audit tools. A Python project's inputs decide which of its two runs.
	Tools []string
	// AuditCommand is how a report names the tool, where that is not the tool's own name.
	AuditCommand string
	// Manifest is the file that declares the dependencies when no other one is known.
	Manifest string
	// OtherManifest is the file that takes its place in a project without it.
	OtherManifest string
	// Feed is GitHub's name of the ecosystem and Registry the name of its public registry.
	Feed, Registry string
	// ReleasePage is the address of a release's page in the public registry, with {name} and {version}.
	ReleasePage string
	// Following tells a reader how the package manager lets packages move that a change does not name, where it
	// refuses the change otherwise.
	Following string
	// KeepsFailed is set when a failed project keeps the libraries that were found.
	KeepsFailed bool
	// ReaderFix is set when the fix of a library is the one that the reader of the audit tool's output
	// chose. Advisory detail then neither sets nor changes it.
	ReaderFix bool
	// Versions reads and orders versions.
	Versions *VersionScheme
	// VersionLine is set when a version states its line: by the rules of the ecosystem, a release with
	// the same major number, or below 1.0 the same minor number, stays compatible.
	VersionLine bool
}

// VersionScheme is how the versions of an ecosystem are read and ordered.
type VersionScheme struct {
	Compare func(a, b string) int
	Valid   func(version string) bool
	// Minimum returns the lowest version that a range text names, or "" when it names none.
	Minimum func(rng string) string
	// Change returns the size of the change between two versions, "unknown" when it cannot.
	Change func(from, to string) string
}

var semanticVersions = &VersionScheme{Compare: CompareVersions, Valid: IsVersion, Minimum: ExactMinimum, Change: VersionChange}

const (
	javaInventory  = "--java-inventory"
	npmReleasePage = "https://www.npmjs.com/package/{name}/v/{version}"
)

// ecosystems is the one table of ecosystems. The rows without tools are recognized and not audited.
var ecosystems = []Ecosystem{
	{Name: EcosystemNPM, OSV: "npm", PackageURL: "npm", Lockfile: "package-lock.json", Tools: []string{"npm"}, AuditCommand: "npm audit",
		Manifest: "package.json", Feed: "npm", Registry: "npm registry", ReleasePage: npmReleasePage, Versions: semanticVersions, VersionLine: true},
	{Name: EcosystemPNPM, OSV: "npm", PackageURL: "npm", Lockfile: "pnpm-lock.yaml", Tools: []string{"pnpm"}, AuditCommand: "pnpm audit",
		Manifest: "package.json", Feed: "npm", Registry: "npm registry", ReleasePage: npmReleasePage, Versions: semanticVersions, VersionLine: true},
	{Name: "python", OSV: "PyPI", PackageURL: "pypi", Tools: []string{"pip-audit", "osv-scanner"},
		Manifest: "requirements.txt", Feed: "pip", Registry: "PyPI", ReleasePage: "https://pypi.org/project/{name}/{version}/",
		KeepsFailed: true, Versions: semanticVersions},
	// Yarn is never run: OSV-Scanner reads its lockfile.
	{Name: EcosystemYarn, OSV: "npm", PackageURL: "npm", Lockfile: "yarn.lock", Tools: []string{"osv-scanner"},
		Manifest: "package.json", Feed: "npm", Registry: "npm registry", ReleasePage: npmReleasePage, KeepsFailed: true, Versions: semanticVersions, VersionLine: true},
	{Name: "php", GraphName: "composer", OSV: "Packagist", PackageURL: "composer", Lockfile: "composer.lock", Tools: []string{"composer"},
		AuditCommand: "composer audit", Manifest: "composer.json", Feed: "composer", Registry: "Packagist", ReleasePage: "https://packagist.org/packages/{name}#{version}",
		Following: "Composer changes only the packages that a command names, and refuses when another one has to move too. With Composer 2.7 or later " +
			"this lets the others follow, and no more than needed: `composer update -W --minimal-changes`, then each package that the pull request changes " +
			"with its new version, such as `acme/package:v1.2.3`, all in one command.",
		KeepsFailed: true, Versions: semanticVersions, VersionLine: true},
	{Name: EcosystemMaven, Display: "Maven", OSV: "Maven", PackageURL: "maven", Inventory: true, InventoryOption: javaInventory, Tools: []string{"osv-scanner"},
		Manifest: "pom.xml", KeepsFailed: true, ReaderFix: true, Versions: MavenVersions},
	{Name: EcosystemGradle, Display: "Gradle", OSV: "Maven", PackageURL: "maven", Inventory: true, InventoryOption: javaInventory, Tools: []string{"osv-scanner"},
		Manifest: "build.gradle", OtherManifest: "build.gradle.kts", KeepsFailed: true, ReaderFix: true, Versions: MavenVersions},
	{Name: "bun", Manifest: "package.json"},
	// Advisory records of Go modules are read, although no Go project is audited.
	{Name: "go", Versions: semanticVersions},
	{Name: "rust"},
	{Name: "ruby"},
	{Name: "jvm", Display: "Gradle", InventoryOption: javaInventory, Unread: "Audit does not read Gradle build files"},
	{Name: "dotnet"},
}

// NeedsInventory reports whether an inventory is the only evidence of a project's packages: one that Audit
// wrote or was given, or one that the owner can still supply for a project that Audit does not read.
func (e Ecosystem) NeedsInventory() bool { return e.Inventory || e.Unread != "" }

// InventoryEcosystems names the ecosystems of a run whose packages come only from an inventory. Audit has no
// installed copies, recommendations, publishers, archives or lifecycle for them yet. only is set when no
// other project of the run has an audit tool, so that an option for such a part does nothing in the run.
func InventoryEcosystems(projects []Project) (names []string, only bool) {
	others := false
	for _, p := range projects {
		row := EcosystemOf(p.Ecosystem)
		switch {
		case p.Status == "excluded":
		case row.NeedsInventory():
			if !slices.Contains(names, row.Display) {
				names = append(names, row.Display)
			}
		case len(row.Tools) > 0:
			others = true
		}
	}
	return names, len(names) > 0 && !others
}

// ReaderReason is why a project was not audited, as a report says it. The saved reason of a project that
// needs an inventory names an ecosystem that no reader knows.
func ReaderReason(p Project) string {
	if text := EcosystemOf(p.Ecosystem).Unread; text != "" && p.Status == "unsupported" {
		return text
	}
	return p.Reason
}

// Ecosystems returns the rows of the table in its order.
func Ecosystems() []Ecosystem { return slices.Clone(ecosystems) }

// EcosystemOf returns the row of a project's ecosystem, or an empty row for an unknown name.
func EcosystemOf(name string) Ecosystem {
	if i := slices.IndexFunc(ecosystems, func(e Ecosystem) bool { return e.Name == name }); i >= 0 {
		return ecosystems[i]
	}
	return Ecosystem{}
}

// ProjectEcosystem returns the ecosystem that a graph node or a saved name stands for, as a project
// names it. An empty name means npm: Node graphs leave it empty, and so did the first Audit versions.
// Only a reader that took it for npm asks this function; to the others an empty name is unknown.
func ProjectEcosystem(name string) string {
	if name == "" {
		return EcosystemNPM
	}
	if i := slices.IndexFunc(ecosystems, func(e Ecosystem) bool { return e.GraphName == name }); i >= 0 {
		return ecosystems[i].Name
	}
	return name
}

// NPMPackages reports whether the packages come from the npm registry and follow its rules.
func NPMPackages(ecosystem string) bool { return NodeEcosystem(ProjectEcosystem(ecosystem)) }

// VersionsOf returns the version scheme of an ecosystem, named as a project, a graph node or OSV
// names it. It is nil for an ecosystem whose versions Audit cannot order.
func VersionsOf(name string) *VersionScheme { return namedRow(name).Versions }

// KeepsReaderFix reports whether advisory detail leaves the fixes of an ecosystem, named as for
// VersionsOf, as the reader of the audit tool chose them.
func KeepsReaderFix(name string) bool { return namedRow(name).ReaderFix }

func namedRow(name string) Ecosystem {
	name = ProjectEcosystem(name)
	if i := slices.IndexFunc(ecosystems, func(e Ecosystem) bool { return strings.EqualFold(e.Name, name) || strings.EqualFold(e.OSV, name) }); i >= 0 {
		return ecosystems[i]
	}
	return Ecosystem{}
}

// ToolLockName returns the lockfile of the one ecosystem that a tool audits, or "" when it audits
// several or has no single lockfile.
func ToolLockName(tool string) string {
	name, found := "", 0
	for _, e := range ecosystems {
		if slices.Contains(e.Tools, tool) {
			name, found = e.Lockfile, found+1
		}
	}
	if found != 1 {
		return ""
	}
	return name
}

// NodeEcosystem reports whether a project's ecosystem is a Node package manager.
func NodeEcosystem(ecosystem string) bool {
	switch ecosystem {
	case EcosystemNPM, EcosystemPNPM, EcosystemYarn:
		return true
	}
	return false
}

// KeyedLayout reports whether a Node manager's lockfile keys each copy by name and version, so
// a location is a name and version rather than a node_modules folder.
func KeyedLayout(ecosystem string) bool {
	return ecosystem == EcosystemPNPM || ecosystem == EcosystemYarn
}

// NodeLockName returns the lockfile name of a Node manager, or "" for another ecosystem.
func NodeLockName(ecosystem string) string {
	if !NodeEcosystem(ecosystem) {
		return ""
	}
	return EcosystemOf(ecosystem).Lockfile
}

// NodeLockEcosystem returns the Node manager whose lockfile has this file name, or "" for none.
func NodeLockEcosystem(name string) string {
	for _, e := range ecosystems {
		if name != "" && NodeLockName(e.Name) == name {
			return e.Name
		}
	}
	return ""
}

// ComposerEcosystem reports whether a project is audited by Composer. A project's ecosystem is
// "php"; "composer" is the ecosystem of lockfile graph nodes and registry lookups, never a project's.
func ComposerEcosystem(ecosystem string) bool { return ecosystem == "php" }

// OSVEcosystem returns the OSV ecosystem name of a project's packages, or "" when unknown.
func OSVEcosystem(ecosystem string) string { return EcosystemOf(ecosystem).OSV }

// PackageURLType returns the package URL type of a project's packages, or "" when unknown.
func PackageURLType(ecosystem string) string { return EcosystemOf(ecosystem).PackageURL }

// auditTool reports whether a tool audits one of the ecosystems.
func auditTool(name string) bool {
	return slices.ContainsFunc(ecosystems, func(e Ecosystem) bool { return slices.Contains(e.Tools, name) })
}

// SameRegistry reports whether the packages of two ecosystems come from one registry, so that one
// name is one package. An unknown ecosystem shares a registry with none.
func SameRegistry(a, b string) bool {
	kind := PackageURLType(a)
	return kind != "" && kind == PackageURLType(b)
}

// RangeMatcher reports whether a version satisfies an npm range, and whether the range was
// understood (parse/npm.MatchRange).
type RangeMatcher func(version, rng string) (matched, understood bool)

// PerVersionPatched reports whether an advisory's patched range is the lower bound for its
// locked version rather than advisory-wide: OSV-Scanner's records are (D-6), npm and pnpm
// audit's are not.
func PerVersionPatched(a Advisory) bool { return a.Source == "osv-scanner" }

// NodeFix chooses a Node library's fix from its advisories, for npm advisories read by pnpm or
// OSV-Scanner. Each advisory's patched range gives its lowest fixed version; the target is the
// highest of them, and an advisory without a patched version is unresolved.
//
// An advisory-wide patched range (pnpm) is used as it stands. A per-version one (OSV-Scanner)
// is only a lower bound, so the target is checked against those advisories' affected ranges:
// while one holds the target, the target is raised to the exclusive end of the interval that
// holds it. An advisory whose interval holding the target has no exclusive end ("<=X", open, or
// not understood as an interval) is unresolved. Without a matcher or a version scheme every advisory is.
func NodeFix(l Library, match RangeMatcher, versions *VersionScheme) Fix {
	fix := Fix{Source: "tool", Change: "unknown", Unresolved: []string{}}
	if match == nil || versions == nil {
		for _, advisory := range l.Advisories {
			fix.Unresolved = append(fix.Unresolved, advisory.IDs[0])
		}
		return fix
	}
	intervals := 0
	for _, advisory := range l.Advisories {
		candidate := versions.Minimum(advisory.Patched)
		switch {
		case candidate == "":
			fix.Unresolved = append(fix.Unresolved, advisory.IDs[0])
		case versions.Compare(candidate, fix.Target) > 0:
			fix.Target = candidate
		}
		intervals += strings.Count(advisory.Affected, "||") + 1
	}
	if fix.Target == "" {
		return fix
	}
	// Each raise passes the end of one interval, so there are at most as many as intervals.
	for range intervals {
		raised := false
		for _, advisory := range l.Advisories {
			if !checkedAgainstAffected(advisory, versions) {
				continue
			}
			if end := intervalEnd(fix.Target, advisory.Affected, match, versions); end != "" && versions.Compare(end, fix.Target) > 0 {
				fix.Target, raised = end, true
			}
		}
		if !raised {
			break
		}
	}
	for _, advisory := range l.Advisories {
		if !checkedAgainstAffected(advisory, versions) {
			continue
		}
		if affected, understood := match(fix.Target, advisory.Affected); affected && understood {
			fix.Unresolved = append(fix.Unresolved, advisory.IDs[0])
		}
	}
	fix.Package = l.Name
	fix.Available = true
	fix.Change = versions.Change(l.Version, fix.Target)
	return fix
}

func checkedAgainstAffected(a Advisory, versions *VersionScheme) bool {
	return PerVersionPatched(a) && versions.Minimum(a.Patched) != "" && a.Affected != ""
}

// intervalEnd returns the exclusive end X of a "<X" bound in the interval of affected that holds
// version, the highest when several do, or "" when none holds it or one that does has no such end.
func intervalEnd(version, affected string, match RangeMatcher, versions *VersionScheme) string {
	end := ""
	for part := range strings.SplitSeq(affected, "||") {
		if holds, understood := match(version, part); !holds || !understood {
			continue
		}
		bound := ""
		for _, field := range strings.Fields(part) {
			if rest, ok := strings.CutPrefix(field, "<"); ok && !strings.HasPrefix(rest, "=") && versions.Valid(rest) {
				bound = rest
			}
		}
		if bound == "" {
			return ""
		}
		if end == "" || versions.Compare(bound, end) > 0 {
			end = bound
		}
	}
	return end
}
