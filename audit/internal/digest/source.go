package digest

import (
	"regexp"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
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
	// NotRead is set when a declaration in a file of the project itself could not be read.
	NotRead bool
	// Path is the saved inventory, relative to the bundle, when it names what its limits count.
	Path string
	// Provided has the packages, as name@version, that the server is expected to supply, with the build
	// tool's own scope, or "in part" beside it when another module needs the package otherwise.
	Provided map[string]string
	// File and FileSHA256 name the document that the owner supplied, when there is one.
	File, FileSHA256 string
	SHA256           string
}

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
	case p.Way != "" && p.outcome.status == "unsupported":
		return "the project was not audited"
	case !ofInventory(p.Ecosystem) || p.Reason == "not_requested":
	case p.outcome.status == "failed":
		return "the project failed"
	default:
		return notBuilt + ecosystemName(p.Ecosystem)
	}
	return codeText(p.Reason)
}

const notBuilt = "not built yet for "

var notBuiltProject = regexp.MustCompile("^- Project `(.*?)` (\\([a-z]+\\)): .*; copies not computed \\(" + notBuilt + "([^)]+)\\)\\.")

// inventoryGuide is the place of the guide that says how a build writes an inventory.
const inventoryGuide = "docs/audit/guides/running.md"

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
		"its command line, supply an inventory that the build writes as CycloneDX JSON, with " + andList(flags) + "."
}

// notCountedLimit says for a reader of the totals which project they leave out. project is the
// directory with the ecosystem, and label the name of the ecosystem.
func notCountedLimit(project, label string) string {
	return project + ": Audit does not count installed copies for " + label + " yet, so the totals leave this project out"
}
