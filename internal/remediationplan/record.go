// Package remediationplan owns the record of a remediation plan and the one
// function that gives its places, shape, units and order. A planner says what
// each step does and needs. Build says where each step stands. Dependency
// Audit and the remediation Agent both use this package, so it imports neither
// of them.
package remediationplan

const (
	// Schema is the schema identifier of the record.
	Schema = "zazzles.audit.remediation-plan/v1"
	// Algorithm goes up whenever the same evidence gives other bytes.
	Algorithm = 8
)

// Where the steps of a project come from.
const (
	SourceRows        = "rows"
	SourcePlanActions = "plan_actions"
	SourcePlanner     = "planner"
	SourceNone        = "none"
)

// The shape of a plan, from its ordinary steps only.
const (
	ShapeFork           = "fork"
	ShapeMigrationOnTop = "migration_on_top"
	ShapeMigrationAlone = "migration_alone"
	ShapeOneStack       = "one_stack"
	ShapeNone           = "none"
)

// How Option A was found.
const (
	OptionADerived   = "derived"
	OptionAEvaluated = "evaluated"
	OptionANotStated = "not_stated"
)

// The place of a step.
const (
	PlaceCommon  = "common"
	PlaceOptionA = "option_a"
	PlaceOptionB = "option_b"
)

// What a step does. KindChange writes a value that a person keeps in a file.
// KindRefresh moves only what is installed.
const (
	KindRemove  = "remove"
	KindChange  = "change"
	KindRefresh = "refresh"
)

// Whether a step gives a library a version that it did not ask for. Every rule
// treats ForcedNotKnown as ForcedYes.
const (
	ForcedYes      = "yes"
	ForcedNo       = "no"
	ForcedNotKnown = "not_known"
)

// What a version does to the line of the one that it replaces.
const (
	LineInside    = "inside"
	LineLeaves    = "leaves"
	LineNotStated = "not_stated"
	LineNoValue   = "no_value"
)

// The form of what must be installed after a step.
const (
	InstalledLockfile      = "lockfile"
	InstalledPackageDigest = "package_digest"
)

// Whether today's runtime is enough for a step.
const (
	RuntimeMet         = "met"
	RuntimeNeeded      = "needed"
	RuntimeNotVerified = "not_verified"
)

// How a runtime changes. ChangeBuild changes who publishes it and keeps the line.
const (
	ChangeRaise = "raise"
	ChangeBuild = "build"
)

// Why the line of a runtime changes: its end of life has passed or is near, or a step needs a newer line.
const (
	UpgradeEnded        = "ended"
	UpgradeWithinLimit  = "within_limit"
	UpgradeNeededByStep = "needed_by_step"
)

// The support status of a runtime's line and of its publisher.
const (
	StatusSupported = "supported"
	StatusEnding    = "ending"
	StatusEOL       = "eol"
	StatusUnknown   = "unknown"
)

// The kinds of planned pull requests.
const (
	UnitTests    = "tests"
	UnitRemovals = "removals"
	UnitRuntime  = "runtime"
	UnitSteps    = "steps"
	UnitForced   = "forced"
)

// What a reader shows on a unit. Whether a mark asks for the owner's word is not decided here.
const (
	MarkRuntime       = "runtime"
	MarkForcedVersion = "forced_version"
	MarkMigration     = "migration"
)

// What a count counts.
const (
	OfAffectedCopies = "affected_copies"
	OfPackages       = "packages"
)

// How a count was made.
const (
	BasisEvaluated = "evaluated"
	BasisCredited  = "credited_in_audit_order"
	BasisNotKnown  = "not_known"
)

// Why a value is open.
const (
	ReasonPackageManagerDecides      = "package_manager_decides"
	ReasonValueNotRead               = "value_not_read"
	ReasonLineNotStated              = "line_not_stated"
	ReasonRuntimeNotStated           = "runtime_not_stated"
	ReasonRuntimeRequirementUnknown  = "runtime_requirement_unknown"
	ReasonRuntimeRequirementNotSaved = "runtime_requirement_not_saved"
	ReasonRuntimeAboveTarget         = "runtime_above_target"
	ReasonPublisherNotRead           = "publisher_not_read"
	ReasonClearsUnconfirmed          = "clears_unconfirmed"
	ReasonCanBeRefused               = "package_manager_can_refuse"
	ReasonJudgedWithWholePlan        = "judged_with_whole_plan"
	ReasonRangeNotRead               = "range_not_read"
	ReasonListCut                    = "list_cut"
	ReasonBesideNotBalanced          = "beside_not_balanced"
	ReasonRangeJudgedBeforePlan      = "range_judged_before_plan"
	ReasonCommandCoversMore          = "command_covers_more"
	ReasonDeclarationCovers          = "declaration_covers_override"
	ReasonCountNotWorkedOut          = "count_not_worked_out"
)

// Why a project has no ordered plan, in the order in which the reasons are asked.
const (
	NoPlanProjectNotAudited          = "project_not_audited"
	NoPlanNothingAffected            = "nothing_affected"
	NoPlanEvaluationUnsupported      = "evaluation_unsupported"
	NoPlanRecommendationsNotComputed = "recommendations_not_computed"
	NoPlanDigestUnbalanced           = "digest_unbalanced"
	NoPlanPinsWithoutOrder           = "pins_without_order"
	NoPlanNoStepFound                = "no_step_found"
	NoPlanNotPlaced                  = "plan_not_placed"
	NoPlanEvidenceIncomplete         = "evidence_incomplete"
)

// What the reason of a missing plan is about: AboutPlan, or for NoPlanNotPlaced
// the check that failed.
const (
	AboutPlan    = "plan"
	CheckInput   = "input"
	CheckRuntime = "runtime"
	CheckUnits   = "units"
	CheckNeeds   = "needs"
	CheckBalance = "balance"
)

// Record is the plan of a repository, with a part for each project. No rule reads Run.
type Record struct {
	Schema    string    `json:"schema"`
	Algorithm int       `json:"algorithm"`
	Identity  Identity  `json:"identity"`
	Run       *Run      `json:"run,omitempty"`
	Projects  []Project `json:"projects"`
}

// Identity says what a record was made from and which build wrote it. The
// caller fills it. A nil Revision or Evaluator was not recorded by the run.
type Identity struct {
	Target      string      `json:"target"`
	Revision    *string     `json:"revision"`
	AuditRun    *AuditRun   `json:"audit_run,omitempty"`
	Evaluator   *int        `json:"evaluator"`
	Build       ToolBuild   `json:"build"`
	Inputs      []InputFile `json:"inputs"`
	FactsSHA256 string      `json:"facts_sha256"`
}

// AuditRun names the run that collected the data, when it was made, and whether the checkout had
// changes that Revision does not have. DataSHA256 is the hash of the findings that the record was made
// from. A run of an earlier build has no ID, and the record then has no AuditRun.
type AuditRun struct {
	ID          string `json:"id"`
	GeneratedAt string `json:"generated_at"`
	Worktree    string `json:"worktree"`
	DataSHA256  string `json:"data_sha256"`
}

// ToolBuild is the build of the tool that wrote the record.
type ToolBuild struct {
	AuditVersion string `json:"audit_version"`
	VCSRevision  string `json:"vcs_revision,omitempty"`
	VCSModified  *bool  `json:"vcs_modified,omitempty"`
}

// InputFile is a saved file that the record was made from.
type InputFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// Project is the plan of one project, or in NoPlan the reason why it has none.
// Ecosystem is a label for people: no rule reads it, and none reads Beside.
type Project struct {
	Dir                string    `json:"dir"`
	Ecosystem          string    `json:"ecosystem"`
	Source             string    `json:"source"`
	VersionsStateLines bool      `json:"versions_state_lines"`
	NoPlan             *Open     `json:"no_plan,omitempty"`
	Shape              string    `json:"shape"`
	OptionA            string    `json:"option_a,omitempty"`
	Affected           Count     `json:"affected"`
	Ends               []End     `json:"ends"`
	Parts              []Part    `json:"parts"`
	WrittenByBoth      []Value   `json:"written_by_both"`
	Steps              []Step    `json:"steps"`
	Runtimes           []Runtime `json:"runtimes"`
	Units              []Unit    `json:"units"`
	Open               []Open    `json:"open"`
	Beside             *Beside   `json:"beside,omitempty"`
}

// Open says that a value is not known, why, and where to look. About names the
// field, such as "edits.after". One entry about a field of Edits or Moves
// covers every one of the step that lacks it.
type Open struct {
	About  string `json:"about"`
	Reason string `json:"reason"`
	Look   string `json:"look"`
}

// Count is a number with its unit and its basis. Value is nil when the number
// was not worked out, and Open then says why.
type Count struct {
	Value *int   `json:"value"`
	Of    string `json:"of"`
	Basis string `json:"basis"`
	Open  *Open  `json:"open,omitempty"`
}

// End is a place to stop, with what is cleared when every planned pull request
// up to there is merged, the forced versions included.
type End struct {
	Place   string `json:"place"`
	Cleared Count  `json:"cleared"`
}

// Part is what the steps of one place are credited with, ordinary steps and
// forced versions apart.
type Part struct {
	Place        string `json:"place"`
	Clears       Count  `json:"clears"`
	ForcedClears Count  `json:"forced_clears"`
}

// Value is a value in a file. The declaration of a package and an entry that forces
// a version of it can have one name, and Forces tells them apart as in an Edit.
type Value struct {
	File   string `json:"file"`
	Value  string `json:"value"`
	Forces bool   `json:"forces"`
}

// Step is one matter that is applied or left out as a whole. Needs has the IDs
// of the steps without which it does not hold, and OrderUnknown those of which nobody
// knows whether it needs them. Build sets Place.
type Step struct {
	ID             string         `json:"id"`
	Place          string         `json:"place"`
	Source         string         `json:"source"`
	Kind           string         `json:"kind"`
	Name           string         `json:"name"`
	Forced         string         `json:"forced"`
	Line           string         `json:"line"`
	Needs          []string       `json:"needs"`
	OrderUnknown   []string       `json:"order_unknown,omitempty"`
	Edits          []Edit         `json:"edits"`
	Commands       []string       `json:"commands"`
	Moves          []Move         `json:"moves"`
	InstalledAfter InstalledAfter `json:"installed_after"`
	Runtime        StepRuntime    `json:"runtime"`
	Clears         Count          `json:"clears"`
	Open           []Open         `json:"open"`
}

// Edit is what a step does to one value. Absent is true only when the planner
// knows that the value is not there today. Removes says that it is not there
// afterwards: the edit writes nothing, so it has neither After nor Target. Every
// other empty text is not known, and the step's Open says why. An empty Before
// says nothing about Absent. Forces says which kind of value it is: an entry that
// forces a version on the libraries, and not the declaration of a dependency.
type Edit struct {
	File    string `json:"file,omitempty"`
	Value   string `json:"value"`
	Absent  bool   `json:"absent"`
	Removes bool   `json:"removes"`
	Forces  bool   `json:"forces"`
	Before  string `json:"before,omitempty"`
	After   string `json:"after,omitempty"`
	Target  string `json:"target,omitempty"`
}

// Move is a package that a step moves. Own is true of a forced version that also moves the project's own dependency.
type Move struct {
	Name string `json:"name"`
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
	Line string `json:"line"`
	Own  bool   `json:"own,omitempty"`
}

// InstalledAfter is what must be installed after a step. File is the lockfile.
type InstalledAfter struct {
	Form   string `json:"form"`
	File   string `json:"file,omitempty"`
	Digest string `json:"digest,omitempty"`
}

// StepRuntime says whether today's runtime is enough for a step. Runtime names
// the entry of Runtimes that a needed one waits for, and Requires is the text
// that was read.
type StepRuntime struct {
	State    string `json:"state"`
	Runtime  string `json:"runtime,omitempty"`
	Requires string `json:"requires,omitempty"`
}

// Runtime is a change of the runtime: of its line, or of who publishes it. Upgrade says why its line
// changes. LineEOL and TargetEOL are the first days or months without security fixes, and Newest is the
// newest supported line when that is not the target. An older record has none of the four. StatedFile is the
// file that states the version of today, when it is known: that one line is changed.
type Runtime struct {
	ID              string       `json:"id"`
	Name            string       `json:"name"`
	Change          string       `json:"change"`
	Upgrade         string       `json:"upgrade,omitempty"`
	Line            string       `json:"line,omitempty"`
	LineStatus      string       `json:"line_status"`
	LineEOL         string       `json:"line_eol,omitempty"`
	TargetLine      string       `json:"target_line,omitempty"`
	TargetEOL       string       `json:"target_eol,omitempty"`
	Newest          *RuntimeLine `json:"newest,omitempty"`
	Publisher       string       `json:"publisher,omitempty"`
	PublisherStatus string       `json:"publisher_status"`
	TargetPublisher string       `json:"target_publisher,omitempty"`
	StatedFile      string       `json:"stated_file,omitempty"`
	Source          string       `json:"source"`
	Open            []Open       `json:"open"`
}

// RuntimeLine is a line of a runtime with its end of life, a day or a month.
type RuntimeLine struct {
	Line string `json:"line"`
	End  string `json:"end"`
}

// Unit is one planned pull request. Parent is the unit that it stands on, and
// Marks says what kind of change is in it or below it. ParentProject is the project
// of Parent when that is another one, and SharedWith are the other projects that this
// unit changes the runtime of.
type Unit struct {
	ID            string        `json:"id"`
	Kind          string        `json:"kind"`
	Place         string        `json:"place"`
	Parent        string        `json:"parent,omitempty"`
	ParentProject *ProjectName  `json:"parent_project,omitempty"`
	SharedWith    []ProjectName `json:"shared_with,omitempty"`
	Steps         []string      `json:"steps"`
	Runtime       string        `json:"runtime,omitempty"`
	Marks         []string      `json:"marks"`
}

// ProjectName names a project of the record.
type ProjectName struct {
	Dir       string `json:"dir"`
	Ecosystem string `json:"ecosystem"`
}
