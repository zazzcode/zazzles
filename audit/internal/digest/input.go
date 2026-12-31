package digest

import (
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/usage"
)

// Input is everything the builder reads. Every field is taken from the saved bundle, so the
// records and digest.md are pure functions of it.
type Input struct {
	Findings  model.Findings
	Selection *Selection
	// Copies and Candidates are the companion's projects and candidates; nil without one.
	Copies     []facts.ProjectCopies
	Candidates []facts.ProjectCandidates
	// Evaluator is the companion's candidate evaluator version, nil when not recorded.
	Evaluator *int
	// Projects is indexed like Findings.Projects.
	Projects []ProjectInput
	// Packages holds the saved candidate inputs by freshness.CandidateKey, nil when none were captured.
	Packages map[string]PackageFacts
	// Trial replays the coordinated trial of one controller and target over the saved
	// candidate inputs (facts.ExplainControllerTrial), returning the covered locations. It is
	// nil, or returns false, when the candidate inputs are absent.
	Trial func(project int, controller, target string) ([]string, bool)
	// Support looks up the support of the declared dependency installed at a location: of the
	// installed version when version is empty, else of that version of the same package. nil when
	// the bundle did not record support dates.
	Support func(project int, location, version string) model.Support
	// RuntimeLines lists, per runtime name, the lines of the bundle's runtime schedule released
	// at the assessment time (freshness.Snapshot.Lines), in line order.
	RuntimeLines map[string][]string
	// Commands overrides the confirmed-template table; tests set it.
	Commands *Confirmations
	// AssessedAt is the saved candidate assessment time, zero when none was saved. Release age is
	// measured against it.
	AssessedAt time.Time
	// Notes lists warnings about the projects from the saved evidence and the given candidates; nil
	// without saved evidence.
	Notes func(candidates []facts.ProjectCandidates) []Note
	// RuntimeDue reports whether a project whose plan is a set of versions has the upgrade of its runtime
	// beside it; nil without saved evidence.
	RuntimeDue func(p model.Project, base *facts.RuntimeBaseline) bool
	// Archives counts the archive entries of the saved candidate inputs: the published archives
	// inspected for vendored contents.
	Archives int
}

// Note is a warning about one project, shown as a run condition. It changes no record.
type Note struct {
	Term, Dir, Ecosystem string
	Statement
}

// ProjectInput is a project's saved lockfile graph and version rules.
type ProjectInput struct {
	// Graph is the lockfile graph; nil when the lockfile could not be read.
	Graph *facts.Graph
	// Locked holds the lockfile's resolved and integrity per location, when the lockfile
	// records them.
	Locked map[string]LockEntry
	// Policy orders and matches versions of the project's ecosystem. A zero policy gets the version
	// scheme of the ecosystem, and compares nothing for an ecosystem without one.
	Policy facts.VersionPolicy
	// Usage is the project's captured usage scan; nil when it was not assessed.
	Usage *usage.Result
	// YarnLock is set for a Yarn project whose saved lockfile is in the input, and YarnLine is
	// then the Yarn major that installs it (yarnlock.Line of the lockfile and the
	// packageManager pin), 0 when it is not known. Neither is saved: both come from the bundle.
	YarnLock bool
	YarnLine int
	// Inventory is set for a project whose evidence is a saved inventory.
	Inventory *InventorySource
	// State is what the run saved about such a project, nil when only its findings say something about it.
	State *InventoryState
}

// LockEntry is a lockfile entry's source evidence.
type LockEntry struct {
	Resolved, Integrity string
}

// PackageFacts is what the saved candidate inputs hold about one package.
type PackageFacts struct {
	Repository string
	Releases   map[string]ReleaseFacts
}

// ReleaseFacts is one release's runtime requirement, deprecation and publish time. Engines is empty
// for a release that states no requirement, and nil when it was not read.
type ReleaseFacts struct {
	Engines    map[string]string
	Deprecated *bool
	Published  string
}
