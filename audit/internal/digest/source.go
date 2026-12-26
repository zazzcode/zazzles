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
	// File and FileSHA256 name the document that the owner supplied, when there is one.
	File, FileSHA256 string
	SHA256           string
}

// sourceText words the source of a project's packages. The evidence decides, so it holds for every
// ecosystem.
func sourceText(ecosystem string, s InventorySource) string {
	text := ecosystemName(ecosystem) + " packages "
	switch {
	case s.File != "":
		return text + "from the supplied inventory " + span(s.File) + shortDigest(s.FileSHA256)
	case s.Level == inventory.Resolved && s.Manifest != "":
		text += "resolved by Audit from " + span(s.Manifest)
		if s.Modules > 0 {
			text += " and " + quantity(s.Modules, "module")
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

// ofInventory reports whether the packages of an ecosystem come from an inventory. Audit does not count
// installed copies, ask publishers or look up support dates for them yet.
func ofInventory(ecosystem string) bool { return model.EcosystemOf(ecosystem).Inventory }

// noCopies is why a project's copies were not computed, as the run conditions say it. Rule: Reason
// stays the recorded one, which speaks of a file that such a project never has.
func (p ProjectHeader) noCopies() string {
	if ofInventory(p.Ecosystem) && p.Reason != "not_requested" {
		return notBuilt + ecosystemName(p.Ecosystem)
	}
	return codeText(p.Reason)
}

const notBuilt = "not built yet for "

var notBuiltProject = regexp.MustCompile("^- Project `(.*?)` (\\([a-z]+\\)): .*; copies not computed \\(" + notBuilt + "([^)]+)\\)\\.")

// notCountedLimit says for a reader of the totals which project they leave out. project is the
// directory with the ecosystem, and label the name of the ecosystem.
func notCountedLimit(project, label string) string {
	return project + ": Audit does not count installed copies for " + label + " yet, so the totals leave this project out"
}
