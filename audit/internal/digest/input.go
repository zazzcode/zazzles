package digest

import (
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
	// Packages holds the saved candidate inputs by package name, nil when none were captured.
	Packages map[string]PackageFacts
	// Trial replays the coordinated trial of one controller and target over the saved
	// candidate inputs (facts.ExplainControllerTrial), returning the covered locations. It is
	// nil, or returns false, when the candidate inputs are absent.
	Trial func(project int, controller, target string) ([]string, bool)
	// RuntimeLines lists, per runtime name, the lines of the bundle's runtime schedule released
	// at the assessment time (freshness.Snapshot.Lines), in line order.
	RuntimeLines map[string][]string
	// Commands overrides the confirmed-template table; tests set it.
	Commands *Confirmations
	// Archives counts the archive entries of the saved candidate inputs: the published archives
	// inspected for vendored contents.
	Archives int
}

// ProjectInput is a project's saved lockfile graph and version rules.
type ProjectInput struct {
	// Graph is the lockfile graph; nil when the lockfile could not be read.
	Graph *facts.Graph
	// Locked holds the lockfile's resolved and integrity per location, when the lockfile
	// records them.
	Locked map[string]LockEntry
	// Policy orders and matches versions of the project's ecosystem; a zero policy compares
	// versions as semver.
	Policy facts.VersionPolicy
	// Usage is the project's captured usage scan; nil when it was not assessed.
	Usage *usage.Result
	// YarnLock is set for a Yarn project whose saved lockfile is in the input, and YarnLine is
	// then the Yarn major that installs it (yarnlock.Line of the lockfile and the
	// packageManager pin), 0 when it is not known. Neither is saved: both come from the bundle.
	YarnLock bool
	YarnLine int
	// PNPM holds what the capture recorded about a pnpm project for its commands, nil when it
	// recorded nothing. It is not saved: it comes from the bundle.
	PNPM *PNPMFacts
}

// LockEntry is a lockfile entry's source evidence.
type LockEntry struct {
	Resolved, Integrity string
}

// PackageFacts is what the saved candidate inputs hold about one package.
type PackageFacts struct {
	Repository string
	// Complete is set when Releases lists every release of the package.
	Complete bool
	Releases map[string]ReleaseFacts
}

// ReleaseFacts is one release's runtime requirement, deprecation, publish time and the packages
// it requires. RequirementsKnown is false when the registry gave no usable dependency lists.
type ReleaseFacts struct {
	Engines    map[string]string
	Deprecated *bool
	Published  string

	Dependencies, OptionalDependencies, PeerDependencies map[string]string
	RequirementsKnown                                    bool
}
