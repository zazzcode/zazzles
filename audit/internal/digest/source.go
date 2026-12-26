package digest

import (
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/maven"
	"github.com/zazzcode/zazzles/audit/internal/parse/mavenproject"
)

// InventorySource says where the packages of a project come from whose evidence is an inventory that
// the run saved, and not a lockfile.
type InventorySource struct {
	// Level is the inventory's own word for it. It is empty for an inventory that cannot be read.
	Level string
	// Manifest is the file of the first module, relative to the target, and Modules counts the others.
	Manifest string
	Modules  int
	// Incomplete is set when a dependency could not be read, so packages can be missing.
	Incomplete bool
	// Path is the saved inventory, relative to the bundle, when it names what its limits count.
	Path string
	// Provided has the packages, as name@version, that the server is expected to supply, with the build
	// tool's own scope, or "in part" beside it when another module needs the package otherwise.
	Provided map[string]string
	// File and FileSHA256 name the document that the owner supplied, when there is one.
	File, FileSHA256 string
	SHA256           string
	// Releases has the saved releases of the vulnerable packages by name, nil when they could not be read.
	Releases map[string][]string
	// MinReleaseAge is the minimum release age of the run in minutes, 0 when the fix targets have none. AgeState then
	// says whether a release has it: "eligible", "ineligible" or "unknown".
	MinReleaseAge int
	AgeState      func(name, version string) string
}

// InventoryState is what a run saved about a project whose packages come only from an inventory. The
// reports and `audit query` print it and conclude nothing else about such a project.
type InventoryState struct {
	// Status is the audit status of the project.
	Status string
	// Packages is set when the run saved a package for it that Audit could read.
	Packages bool
	// Unread is set when Audit cannot read the project without an inventory of its build.
	Unread bool
	// Clean is set when a package was saved and the findings have no vulnerable one.
	Clean bool
	// NotHeld is set when Maven Central does not hold a package or a parent that the project needs. The run
	// does not say whether the name is wrong or the package is private.
	NotHeld bool
	// OtherRepository is set when a repository that the project names was not contacted.
	OtherRepository bool
	// NotRead is set when a declaration in a file of the project itself could not be read.
	NotRead bool
}

// StateOf reads the state from a project and its saved inventory, nil when the run has none or it could not
// be read. Then the reason is the only sign of a parent that Maven Central does not hold.
func StateOf(p model.Project, saved *inventory.Inventory) InventoryState {
	row := model.EcosystemOf(p.Ecosystem)
	s := InventoryState{Status: p.Status, Packages: p.Status == "audited", Unread: p.Status == "unsupported" && row.Unread != ""}
	if saved == nil {
		s.Clean, s.NotHeld = s.Packages && len(p.Libraries) == 0, row.Inventory && mavenproject.NamesNotHeld(p.Reason)
		return s
	}
	s.Packages = false
	for _, m := range saved.Modules {
		for _, p := range m.Packages {
			s.Packages, s.NotHeld = s.Packages || p.Missing == "", s.NotHeld || p.Missing != ""
		}
	}
	s.Clean = s.Packages && len(p.Libraries) == 0
	if file, _ := saved.SuppliedFile(); file != "" {
		return s // The build has already given its inventory.
	}
	for _, l := range saved.Limits {
		s.NotRead = s.NotRead || l.Kind == inventory.DeclarationsNotRead && len(l.Subjects) > 0
		s.OtherRepository = s.OtherRepository || l.Kind == maven.LimitRepositoriesNotContacted && len(l.Subjects) > 0
	}
	return s
}

// NamedState is the state of the project in a directory.
type NamedState struct {
	Dir string
	InventoryState
}

// WhereInstead follows the sentence that Audit counts no copies for these projects. It says where the reader
// finds their packages, and which projects have none. A project is named only beside another one.
func WhereInstead(states []NamedState) string {
	named := func(in func(NamedState) bool) (names string, n int) {
		var dirs []string
		for _, s := range states {
			if in(s) {
				dirs = append(dirs, s.Dir)
			}
		}
		if n = len(dirs); n > maxOutcomeProjects {
			dirs = append(dirs[:maxOutcomeProjects], quantity(n-maxOutcomeProjects, "more project"))
		}
		return andList(dirs), n
	}
	text := ""
	if names, n := named(func(s NamedState) bool { return s.Packages && !s.Clean }); n > 0 {
		text = "; findings.json has each vulnerable package with its paths and fix target"
		if n < len(states) {
			text = "; findings.json has each vulnerable package of " + names + " with its paths and fix target"
		}
	}
	// A project that failed can have packages that were not checked.
	if names, n := named(func(s NamedState) bool { return s.Clean && s.Status == "audited" }); n > 0 {
		text += "; no vulnerable package was found"
		if n < len(states) {
			text += " in " + names
		}
	}
	if names, n := named(func(s NamedState) bool { return s.Status == "failed" }); len(states) == 1 && n == 1 {
		text += "; the project failed, and its reason is in findings.json"
	} else if n > 0 {
		text += "; " + names + " failed, and the reason is in findings.json"
	}
	if names, n := named(func(s NamedState) bool { return s.Unread }); n > 0 && n == len(states) {
		text += map[bool]string{true: ", and the project was not audited", false: ", and the projects were not audited"}[n == 1]
	} else if n > 0 {
		text += "; Audit did not read " + names
	}
	return text
}

// buildHelps reports whether an inventory of the project's own build can give what is missing. A build
// refuses a declaration that cannot be read, so NotRead is no such case.
func (s InventoryState) buildHelps() bool { return s.Unread || s.NotHeld || s.OtherRepository }

// sourceText words the source of a project's packages. The evidence decides, so it holds for every
// ecosystem.
func sourceText(ecosystem string, s InventorySource, failed bool) string {
	text := ecosystemName(ecosystem) + " packages "
	switch {
	case s.File != "":
		return text + "from the supplied inventory " + span(s.File) + shortDigest(s.FileSHA256)
	case s.Level == inventory.Resolved && s.Manifest != "":
		if failed {
			text += "read by Audit from "
		} else {
			text += "resolved by Audit from "
		}
		text += span(s.Manifest)
		if s.Modules > 0 {
			text += " and " + quantity(s.Modules, "module")
		}
		if s.Incomplete {
			text += ", not completely"
		}
		return text + ", inventory" + shortDigest(s.SHA256)
	case s.Level != "":
		return text + "listed in an inventory of the level " + span(s.Level) + shortDigest(s.SHA256)
	}
	return text + "listed in the saved inventory" + shortDigest(s.SHA256)
}

func shortDigest(sha256 string) string {
	if len(sha256) < 8 {
		return ""
	}
	return " " + span("sha256:"+sha256[:8])
}

// ofInventory reports whether the packages of an ecosystem come only from an inventory. Audit does not count
// installed copies, ask publishers or look up support dates for them yet.
func ofInventory(ecosystem string) bool { return model.EcosystemOf(ecosystem).NeedsInventory() }

// noCopies is why a project's copies were not computed, as the run conditions say it. Rule: Reason
// stays the recorded one, which speaks of a file that such a project never has.
func (p ProjectHeader) noCopies() string {
	switch {
	case p.state.Unread:
		return projectNotAudited
	case !ofInventory(p.Ecosystem) || p.Reason == "not_requested":
	case p.outcome.status == "failed":
		return projectFailed
	default:
		return notBuilt + ecosystemName(p.Ecosystem)
	}
	return codeText(p.Reason)
}

// These words of noCopies stand only for a project that needs an inventory.
const (
	notBuilt          = "not built yet for "
	projectFailed     = "the project failed"
	projectNotAudited = "the project was not audited"
)

var leftOutProject = regexp.MustCompile("^- Project `(.*?)` (\\([a-z]+\\)): .*; copies not computed \\((" + notBuilt + "[^)]+|" + projectFailed + "|" + projectNotAudited + ")\\)\\.")

// inventoryGuide is the place of the guide that says how a build writes an inventory.
const inventoryGuide = "docs/audit/guides/running.md"

// checkNames stands before inventoryWay when Maven Central does not hold what the project needs.
const checkNames = "Maven Central does not hold what the reason names. First check the name and the version there. "

// wayOut says how the reader gets what Audit could not read for the projects, "" when an inventory of
// the build would not help any of them.
func wayOut(projects []ProjectHeader) string {
	helped := slices.DeleteFunc(slices.Clone(projects), func(p ProjectHeader) bool { return !p.state.buildHelps() })
	if len(helped) == 0 {
		return ""
	}
	if slices.ContainsFunc(helped, func(p ProjectHeader) bool { return p.state.NotHeld }) {
		return checkNames + inventoryWay(helped)
	}
	return inventoryWay(helped)
}

// inventoryWay says how the reader gets the packages of projects that Audit cannot read itself: from an
// inventory of the project's own build. The option is the one of the ecosystem table.
func inventoryWay(projects []ProjectHeader) string {
	var flags []string
	for _, p := range projects[:min(len(projects), maxOutcomeProjects)] {
		flags = append(flags, span(model.EcosystemOf(p.Ecosystem).InventoryOption+" "+p.Dir+"=<file>"))
	}
	build := "The project's own build"
	if len(projects) > 1 {
		build = "The build of each project"
	}
	if extra := len(projects) - len(flags); extra > 0 {
		flags = append(flags, "in the same way for "+quantity(extra, "more project"))
	}
	return build + " can write an inventory of its packages as CycloneDX JSON, also of those from a private repository. Audit reads the file with " +
		andList(flags) + ". See \"Java inventory from the build\" in " + span(inventoryGuide) + "."
}

// correctFiles says what the reader does about declarations that Audit could not read. An inventory of the
// build helps only where the build itself supplies the value, because a build refuses the file otherwise.
func correctFiles(projects []ProjectHeader) string {
	var flags []string
	for _, p := range projects[:min(len(projects), maxOutcomeProjects)] {
		flags = append(flags, span(model.EcosystemOf(p.Ecosystem).InventoryOption+" "+p.Dir+"=<file>"))
	}
	return "Correct the declarations that the reason names, at the place that it gives, and run Audit again. Only when the build sets a missing value on " +
		"its command line, in `settings.xml` or in `.mvn/maven.config`, supply an inventory that the build writes as CycloneDX JSON, with " + andList(flags) + "."
}

// leftOutLimit says for a reader of the totals which project they leave out. project is the directory with
// the ecosystem, and why the words of noCopies.
func leftOutLimit(project, why string) string {
	if label, found := strings.CutPrefix(why, notBuilt); found {
		why = "Audit does not count installed copies for " + label + " yet"
	}
	return project + ": " + why + ", so the totals leave this project out"
}
