// Package digest builds the per-dependency digest of an audit bundle: digest.md, which says what was
// found, under which conditions and what stays open, and dependencies.jsonl, one self-contained
// record per declared direct dependency, set member package and residual group. Only for a project whose
// steps stand on no page of a remediation plan, digest.md also has an ordered action table. The records are a
// pure function of the bundle's findings, companion, saved lockfile and saved candidate inputs, and
// digest.md is one of these and of that page.
package digest

import "github.com/zazzcode/zazzles/audit/internal/model"

// Schema identifies a dependencies.jsonl record.
const Schema = "zazzles.audit.dependency/v1"

// FormatID identifies the digest.md layout.
const FormatID = "zazzles.audit.digest/v1"

// Record kinds.
const (
	KindDependency = "dependency"
	KindRuntime    = "runtime"
	KindSet        = "set"
	KindPackage    = "package"
	KindResidual   = "residual-group"
)

// Record is one line of dependencies.jsonl. Kind-specific fields are nested objects; the
// pointer fields are omitted for the kinds that lack them.
type Record struct {
	OtherMembers        []string        `json:"other_members,omitempty"`
	Schema              string          `json:"schema"`
	Kind                string          `json:"kind"`
	ID                  string          `json:"id"`
	Order               *int            `json:"order,omitempty"`
	Project             ProjectRef      `json:"project"`
	Name                string          `json:"name,omitempty"`
	Declared            string          `json:"declared,omitempty"`
	DeclaredIn          string          `json:"declared_in,omitempty"`
	Installed           string          `json:"installed,omitempty"`
	InstalledDeprecated *bool           `json:"installed_deprecated,omitempty"`
	OwnCopyAffected     *bool           `json:"own_copy_affected,omitempty"`
	Opaque              *Opaque         `json:"opaque,omitempty"`
	Scope               string          `json:"scope"`
	Support             *RecordSupport  `json:"support,omitempty"`
	Usage               *Usage          `json:"usage,omitempty"`
	Affected            Counts          `json:"affected"`
	Advisories          *AdvisoryRefs   `json:"advisories,omitempty"`
	Action              *Action         `json:"action,omitempty"`
	Fallback            *Action         `json:"fallback,omitempty"`
	Target              *Target         `json:"target,omitempty"`
	CodeChange          *CodeChange     `json:"code_change,omitempty"`
	StandaloneClears    *int            `json:"standalone_clears,omitempty"`
	Clears              *Cleared        `json:"clears,omitempty"`
	Leaves              *Left           `json:"leaves,omitempty"`
	OpenAfter           *int            `json:"open_after,omitempty"`
	Basis               string          `json:"basis,omitempty"`
	Alternatives        []Alternative   `json:"alternatives,omitempty"`
	Residual            []ResidualCause `json:"residual,omitempty"`
	JointClears         *JointCleared   `json:"joint_clears,omitempty"`
	Runtime             *RuntimeMove    `json:"runtime,omitempty"`
	Set                 *SetInfo        `json:"set,omitempty"`
	Package             *PackageMove    `json:"package,omitempty"`
	Group               *GroupInfo      `json:"group,omitempty"`
	EcosystemDetail     map[string]any  `json:"ecosystem_detail,omitempty"`
	Notes               []string        `json:"notes,omitempty"`
}

// RecordSupport says until when the installed and the target version line get security fixes. It
// is information and decided nothing in the record.
type RecordSupport struct {
	Installed *model.Support `json:"installed,omitempty"`
	Target    *model.Support `json:"target,omitempty"`
}

// ProjectRef names the project a record belongs to.
type ProjectRef struct {
	Dir       string `json:"dir"`
	Ecosystem string `json:"ecosystem"`
	Tool      string `json:"tool,omitempty"`
	Manifest  string `json:"manifest,omitempty"`
}

// Opaque is a declaration from a git, URL or path source.
type Opaque struct {
	Source    string `json:"source"`
	Resolved  string `json:"resolved,omitempty"`
	Integrity string `json:"integrity,omitempty"`
}

// Usage is the usage evidence of a declared dependency (specification 04): not-assessed when
// the project's files were not scanned, else a hint labelled with confidence hint.
type Usage struct {
	Status     string             `json:"status"`
	Confidence string             `json:"confidence,omitempty"`
	Surfaces   map[string]Surface `json:"surfaces,omitempty"`
	Guards     []string           `json:"guards,omitempty"`
	// Mentions holds up to three path:line locations of name mentions, with guard mention_only.
	Mentions []string `json:"mentions,omitempty"`
	// installScriptUnknown gives a not-found record the note install_script_unknown.
	installScriptUnknown bool
}

// Surface is where a dependency was referenced in one category of files.
type Surface struct {
	Count      int      `json:"count"`
	Files      int      `json:"files"`
	Where      []string `json:"where,omitempty"`
	Categories []string `json:"categories,omitempty"`
}

// Counts counts affected copies by band and scope.
type Counts struct {
	Copies  int            `json:"copies"`
	ByBand  map[string]int `json:"by_band"`
	Prod    int            `json:"prod,omitempty"`
	Dev     int            `json:"dev,omitempty"`
	Unknown int            `json:"unknown,omitempty"`
	Shared  int            `json:"shared,omitempty"`
}

// AdvisoryRefs lists the primary advisory IDs affecting the subject's copies.
type AdvisoryRefs struct {
	IDs     []string `json:"ids"`
	More    int      `json:"more,omitempty"`
	KEV     int      `json:"kev,omitempty"`
	EPSSMax *float64 `json:"epss_max,omitempty"`
}

// Action is a row's one action.
type Action struct {
	Class        string   `json:"class"`
	Target       string   `json:"target,omitempty"`
	Change       string   `json:"change,omitempty"`
	ManifestEdit bool     `json:"manifest_edit"`
	Commands     []string `json:"commands,omitempty"`
	// CommandsMore counts the commands cut from a set record's list so the record fits its
	// cap; every member package record carries its own commands.
	CommandsMore  int    `json:"commands_more,omitempty"`
	CommandReason string `json:"command_reason,omitempty"`
	// Declaration is the project's own declaration of the package, where it is in the way of an override.
	Declaration *Declaration `json:"declaration,omitempty"`
	Cwd         string       `json:"cwd,omitempty"`
	Requires    []string     `json:"requires,omitempty"`
	With        []string     `json:"with,omitempty"`
	// Edits lists the IDs of the other declarations the row's action also edits: those of the
	// same installed copy, whose commands follow the row's own, and those of another copy that
	// must admit what the action installs, which no command of the row changes. Those of another
	// copy come first.
	Edits []string `json:"edits,omitempty"`
	// EditsMore counts the declarations cut from the end of Edits. Those of the row's own copy
	// are among the other dependency records of the project with the same name and installed
	// version, except a declaration under another name (an alias). A declaration of another
	// package is not found that way either; it is cut only when those of other copies alone do
	// not fit.
	EditsMore      int    `json:"edits_more,omitempty"`
	Recommendation string `json:"recommendation,omitempty"`
}

// Target holds the facts about a row's target release.
type Target struct {
	Version         string            `json:"version"`
	InDeclaredRange *bool             `json:"in_declared_range,omitempty"`
	Published       string            `json:"published,omitempty"`
	Deprecated      *bool             `json:"deprecated,omitempty"`
	Runtime         map[string]string `json:"runtime,omitempty"`
	RuntimeStatus   string            `json:"runtime_status,omitempty"`
	Compatibility   []string          `json:"compatibility,omitempty"`
}

// CodeChange is the code-change hint and its evidence.
type CodeChange struct {
	Hint     string    `json:"hint"`
	Reasons  []string  `json:"reasons"`
	Crosses  []string  `json:"crosses,omitempty"`
	Pointers []Pointer `json:"pointers,omitempty"`
}

// Pointer is a link to where release notes are.
type Pointer struct {
	Kind string `json:"kind"`
	URL  string `json:"url"`
}

// Cleared counts the copies a row clears in the canonical order.
type Cleared struct {
	Members []string       `json:"members,omitempty"`
	Copies  int            `json:"copies"`
	ByBand  map[string]int `json:"by_band"`
	Via     string         `json:"via,omitempty"`
	Refs    []string       `json:"refs,omitempty"`
	More    int            `json:"more,omitempty"`
	// Unconfirmed says what to check before the count is trusted, at most capDoubts.
	Unconfirmed     []Doubt `json:"unconfirmed,omitempty"`
	UnconfirmedMore int     `json:"unconfirmed_more,omitempty"`
}

// Doubt is a package that can still be installed at an affected version after the plan.
type Doubt struct {
	Package string `json:"package"`
	Reason  string `json:"reason"`
	Check   string `json:"check"`
}

// JointCleared counts the copies only a picked joint recommendation clears, on the record of
// its member last in canonical order; they are part of that record's clears.
type JointCleared struct {
	Copies int            `json:"copies"`
	ByBand map[string]int `json:"by_band"`
	Refs   []string       `json:"refs,omitempty"`
	More   int            `json:"more,omitempty"`
}

// Left counts the copies reachable from the subject that stay open after every row.
type Left struct {
	Members    []string       `json:"members,omitempty"`
	Copies     int            `json:"copies"`
	ByBand     map[string]int `json:"by_band"`
	ByReason   map[string]int `json:"by_reason"`
	Groups     []string       `json:"groups,omitempty"`
	GroupsMore int            `json:"groups_more,omitempty"`
	Refs       []string       `json:"refs,omitempty"`
	More       int            `json:"more,omitempty"`
}

// Alternative is another target for a decision-set row, counted as if applied alone.
type Alternative struct {
	Kind        string `json:"kind"`
	Target      string `json:"target"`
	Change      string `json:"change"`
	Clears      int    `json:"clears"`
	Leaves      *int   `json:"leaves,omitempty"`
	LeavesWorst string `json:"leaves_worst,omitempty"`
	Status      string `json:"status"`
	Reason      string `json:"reason,omitempty"`
	// Support is the support of Target's version line; nil when the bundle did not record it.
	Support *model.Support `json:"support,omitempty"`
}

// ResidualCause groups the left copies only one dependency reaches by reason.
type ResidualCause struct {
	ID           string         `json:"id"`
	Reason       string         `json:"reason"`
	Copies       int            `json:"copies"`
	Scope        string         `json:"scope"`
	WorstBand    string         `json:"worst_band"`
	Packages     []PackageCount `json:"packages"`
	PackagesMore int            `json:"packages_more,omitempty"`
	Route        Route          `json:"route"`
	Refs         []string       `json:"refs,omitempty"`
	More         int            `json:"more,omitempty"`
}

// PackageCount is a package version and how many left copies it has.
type PackageCount struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Copies  int    `json:"copies"`
}

// OwnerRef names the package that vendors a group's copies.
type OwnerRef struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
}

// RuntimeMove is the runtime record's nested object. Recommended is the target line with its
// reason.
type RuntimeMove struct {
	Name              string   `json:"name"`
	Current           string   `json:"current,omitempty"`
	CurrentStatus     string   `json:"current_status"`
	Recommended       string   `json:"recommended,omitempty"`
	RecommendedEOL    string   `json:"recommended_eol,omitempty"`
	RecommendedReason string   `json:"recommended_reason,omitempty"`
	Impact            []string `json:"impact,omitempty"`
	ImpactMore        int      `json:"impact_more,omitempty"`
}

// SetInfo is the set record's nested object.
type SetInfo struct {
	Members     []string `json:"members"`
	MembersMore int      `json:"members_more,omitempty"`
	Packages    int      `json:"packages"`
	Locations   int      `json:"locations"`
}

// PackageMove is the package record's nested object.
type PackageMove struct {
	Name string   `json:"name"`
	From []string `json:"from"`
	// To is the one target when every moved copy has it; otherwise Moves lists each
	// (from, to) pair with its locations and To is absent.
	To              string   `json:"to,omitempty"`
	Moves           []Move   `json:"moves,omitempty"`
	MovesMore       int      `json:"moves_more,omitempty"`
	Locations       int      `json:"locations"`
	PredictedStatus string   `json:"predicted_status"`
	Controllers     []string `json:"controllers"`
	ControllersMore int      `json:"controllers_more,omitempty"`
	SetID           string   `json:"set_id"`
	// Releases says what each different target release needs. A release whose requirement was not
	// read has no entry.
	Releases []PackageRelease `json:"releases,omitempty"`
	// OwnMoves says of an override which of its moves are also moves of the project's own dependency.
	OwnMoves     []OwnMove `json:"own_moves,omitempty"`
	OwnMovesMore int       `json:"own_moves_more,omitempty"`
}

// PackageRelease is a target release of a package record: its runtime requirement, absent when it
// states none, and how the project's runtime meets it, in the words of Target.RuntimeStatus.
type PackageRelease struct {
	Version       string            `json:"version"`
	Runtime       map[string]string `json:"runtime,omitempty"`
	RuntimeStatus string            `json:"runtime_status"`
}

// Move is one installed version of a package moved to one target, and at how many locations.
type Move struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Locations int    `json:"locations"`
}

// GroupInfo is the residual-group record's nested object.
type GroupInfo struct {
	Members         []string       `json:"members,omitempty"`
	By              string         `json:"by"`
	Controllers     []string       `json:"controllers"`
	ControllersMore int            `json:"controllers_more,omitempty"`
	Owner           *OwnerRef      `json:"owner,omitempty"`
	Packages        []PackageCount `json:"packages"`
	PackagesMore    int            `json:"packages_more,omitempty"`
	ByReason        map[string]int `json:"by_reason"`
	WorstBand       string         `json:"worst_band"`
	Route           Route          `json:"route"`
	Refs            []string       `json:"refs,omitempty"`
	More            int            `json:"more,omitempty"`
}

// Route is the route object of a residual line: the class, the package it acts on, the target
// when the step names one, and the change size. It carries no command.
type Route struct {
	Class   string `json:"class"`
	Package string `json:"package,omitempty"`
	Target  string `json:"target,omitempty"`
	Change  string `json:"change,omitempty"`
}
