package facts

// Recommendation records a coordinated action under one declaration.
type Recommendation struct {
	ID                 string                      `json:"id"`
	Controller         Edge                        `json:"controller"`
	Scope              string                      `json:"scope"`
	Actions            []RecommendationAction      `json:"actions"`
	MinimumKnown       bool                        `json:"minimum_known"`
	RequiresResolution bool                        `json:"requires_resolution"`
	Status             string                      `json:"status"`
	Coverage           string                      `json:"coverage"`
	Eligibility        string                      `json:"eligibility"`
	AdvisoryScope      string                      `json:"advisory_scope"`
	Covered            []RecommendationCopy        `json:"covered"`
	Remaining          []RecommendationCopy        `json:"remaining"`
	GapIDs             []string                    `json:"gap_ids,omitempty"`
	Reason             string                      `json:"reason,omitempty"`
	ReleaseEvidence    []RecommendationRelease     `json:"release_evidence"`
	Alternatives       []RecommendationAlternative `json:"alternatives,omitempty"`
	AlternativesReason string                      `json:"alternatives_reason,omitempty"`
	ConditionalCopies  int                         `json:"conditional_copies"`
	Evaluated          []RecommendationTrial       `json:"evaluated,omitempty"`
	// RuntimeOption names the lowest controller release that clears the controller's own copy
	// but needs a newer runtime than the project declares. It is reported only when the
	// controller itself is affected.
	RuntimeOption *RecommendationRuntimeOption `json:"runtime_option,omitempty"`
	// InstalledDeprecated is the registry's deprecation flag for the controller's installed
	// release, so a planner sees when a route keeps a deprecated controller.
	InstalledDeprecated *bool `json:"installed_deprecated,omitempty"`
	// Projection is present when the selected target rests on a projected tree.
	Projection       *RecommendationProjection `json:"projection,omitempty"`
	searchIncomplete bool
	// changed and resolved record the releases the chosen plan installs, so next steps are
	// judged on the graph the plan produces.
	changed  map[string]releaseChoice
	resolved bool
	// projection is the projected tree this result was judged on, when it was projected.
	projection *Projection
	// resolveOwn lets the package manager resolve afresh only the dependencies of this
	// recommendation's own changed releases, on a consolidated graph.
	resolveOwn bool
	// joint is set on a member of a joint recommendation standing in for its controller in a
	// consolidated plan: the joint recommendation's ID.
	joint string
	// owners records what this result's trial does to each vendoring owner of its members.
	owners map[string]ownerState
}

// RecommendationRuntimeOption is a controller release held only because it requires a runtime
// version the project does not declare. Engines lists what that release requires.
type RecommendationRuntimeOption struct {
	Target  string            `json:"target"`
	Engines map[string]string `json:"engines"`
}

// RecommendationStep is a concrete next step for a copy the recommendation does not cover.
// Action is "refresh" (the selectors already admit Target; refresh the lock), "manifest-edit"
// (a root declaration excludes Target), "parent-upgrade" (a parent release admits a clearing
// version), "override" (npm and pnpm only: force Target past the parent selectors),
// "upgrade-blocked" (the lowest clearing release cannot be installed as the project stands;
// Reason names why, such as runtime_unbound:ext-xml, or for Composer, which has no override,
// parent_selector_excludes:<parent> <selector> when no parent release admits the fix) or "replace" (no clearing release exists). Target is the exact
// release; Selectors are the declarations to change.
type RecommendationStep struct {
	Action    string `json:"action"`
	Package   string `json:"package"`
	Location  string `json:"location,omitempty"`
	Target    string `json:"target,omitempty"`
	Selectors []Edge `json:"selectors,omitempty"`
	Reason    string `json:"reason,omitempty"`
	// ResolvesTo is the release the package manager selects for a refresh today: the highest
	// stable release every selector admits. ResolvesStatus is "clears", "affected" or "unknown"
	// against every captured advisory for the package.
	ResolvesTo     string `json:"resolves_to,omitempty"`
	ResolvesStatus string `json:"resolves_status,omitempty"`
	// UndatedDependencies is set on a refresh step as on a RecommendationAction.
	UndatedDependencies []string `json:"undated_dependencies,omitempty"`
	// Current is the installed release the step changes; for a parent-upgrade, the parent's
	// release once the plan is applied. ChangeSize compares it with Target, and
	// RefactorRequired is set when the change crosses a major (or a 0.x minor).
	Current          string `json:"current,omitempty"`
	ChangeSize       string `json:"change_size,omitempty"`
	RefactorRequired bool   `json:"refactor_required,omitempty"`
	// Through names, for a parent-upgrade of an ancestor, the releases the package manager is
	// expected to install below it down to the clearing copy, as "name version".
	Through []string `json:"through,omitempty"`
	// RemainingSelectors is set only on parent-upgrade and manifest-edit steps in the plan's
	// remaining entries: the copy's other incoming selectors on the consolidated graph that
	// exclude every clearing release, so the step alone does not clear the copy.
	RemainingSelectors []Edge `json:"remaining_selectors,omitempty"`
	// Owner is set on an owner-upgrade step: the package that vendors the copy and the release
	// the controller's target installs. Verify names what would settle an unverified owner move:
	// "inspect-artifacts".
	Owner  *StepOwner `json:"owner,omitempty"`
	Verify string     `json:"verify,omitempty"`
	// Release is set when no release is free of every advisory: the best one, with those that name it.
	Release *StepRelease `json:"release,omitempty"`
}

// StepRelease is a release that fixes a copy only in part, or that has an advisory of its own.
type StepRelease struct {
	Version string         `json:"version"`
	NamedBy []StepAdvisory `json:"named_by"`
}

// StepAdvisory is an advisory that names a release, or that does not settle whether it does.
type StepAdvisory struct {
	ID        string `json:"id"`
	Severity  string `json:"severity,omitempty"`
	Undecided bool   `json:"undecided,omitempty"`
}

// StepOwner names the vendoring owner an owner-upgrade step moves, and its new release.
type StepOwner struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// VendoredGroup is one owner's affected vendored copies and the route at the declared
// dependencies that bring the owner. Outcome is the group outcome of the combining rule.
type VendoredGroup struct {
	Owner       VendoredOwner        `json:"owner"`
	Copies      int                  `json:"copies"`
	CopyIDs     []string             `json:"copy_ids"`
	More        int                  `json:"more,omitempty"`
	WorstBand   string               `json:"worst_band"`
	Controllers []VendoredController `json:"controllers"`
	Outcome     string               `json:"outcome"`
	Route       VendoredRoute        `json:"route"`
}

// VendoredOwner is the package that vendors a group's copies; Copy is its own copy ID when it is
// itself affected.
type VendoredOwner struct {
	Name     string `json:"name"`
	Version  string `json:"version"`
	Location string `json:"location"`
	Copy     string `json:"copy,omitempty"`
}

// VendoredController is a declared dependency whose paths reach a vendoring owner, with the
// package names from the declaration to the owner and its own outcome for the group.
type VendoredController struct {
	Manifest string   `json:"manifest"`
	Name     string   `json:"name"`
	Chain    []string `json:"chain"`
	Outcome  string   `json:"outcome"`
	Target   string   `json:"target,omitempty"`
}

// VendoredRoute is a group's route: Kind is controller-upgrade (Controller, Target and Outcome),
// owner-override (Package, the owner, and Target, the forced release), replace-controller or
// none. Reason is the reason code its remaining copies carry, or that covered them.
type VendoredRoute struct {
	Kind       string `json:"kind"`
	Controller string `json:"controller,omitempty"`
	Package    string `json:"package,omitempty"`
	Target     string `json:"target,omitempty"`
	Outcome    string `json:"outcome,omitempty"`
	Reason     string `json:"reason"`
}

// ConsolidatedPlan combines a project's candidate recommendations into one ordered set of
// actions that covers the most affected copies, with conflicting targets and uncovered copies.
type ConsolidatedPlan struct {
	Recommendations []string       `json:"recommendations"`
	Actions         []PlanAction   `json:"actions"`
	Conflicts       []PlanConflict `json:"conflicts,omitempty"`
	Covered         []string       `json:"covered"`
	// CoveredCopies lists the copy ID of each Covered location, in the same order.
	CoveredCopies []string             `json:"covered_copies,omitempty"`
	Remaining     []RecommendationCopy `json:"remaining"`
	// Excluded names each recommendation the plan does not use and why.
	Excluded []PlanExclusion `json:"excluded,omitempty"`
	// Reconciled lists, in location order, the locations whose disposition or plan action
	// changed when the plan was judged on the graph all its selected actions produce together.
	Reconciled []PlanReconciliation `json:"reconciled,omitempty"`
	// Unconfirmed names planned releases after which a covered copy must be checked.
	Unconfirmed []PlanUnconfirmed `json:"unconfirmed,omitempty"`
	// Joint lists the IDs of the joint recommendations the plan picked.
	Joint []string `json:"joint,omitempty"`
}

// PlanReconciliation is one location the consolidated graph judged differently from the
// individual recommendations: Change is "covered", "uncovered" or "retargeted"; Reason is the
// member rule's reason; Recommendations are the picked recommendations whose changed releases
// select the location on the consolidated graph.
type PlanReconciliation struct {
	Location        string   `json:"location"`
	Copy            string   `json:"copy,omitempty"`
	Name            string   `json:"name"`
	Version         string   `json:"version,omitempty"`
	Change          string   `json:"change"`
	Reason          string   `json:"reason"`
	Recommendations []string `json:"recommendations"`
	// MovedBy is set on a covered location every consolidated selector of which comes from a
	// changed release (a controller or intermediate, not a refresh) of one picked
	// recommendation: the copy cannot move before that recommendation's controller action is
	// applied. It names the first such recommendation.
	MovedBy string `json:"moved_by,omitempty"`
}

// PlanExclusion is a recommendation left out of the plan: "conflict" (it wants another target
// for a package an earlier pick changes), "no_added_coverage" (picked recommendations already
// cover its copies) or its own status when it found no candidate.
type PlanExclusion struct {
	Recommendation string `json:"recommendation"`
	Reason         string `json:"reason"`
}

// PlanAction is one deduplicated action and the recommendations that propose it.
type PlanAction struct {
	RecommendationAction
	Recommendations []string `json:"recommendations"`
	// Joint is the ID of the picked joint recommendation the action belongs to.
	Joint string `json:"joint,omitempty"`
	// Basis is absent for an action judged on the current runtime; "runtime" when the action is
	// not shown to work on the current runtime, and "projected" for an action that exists only in
	// a Python projection on the recommended line. Prerequisite names the plan's runtime action
	// the action depends on.
	// PrerequisiteReason is current_runtime_unknown when the current runtime is not known. The plan then has
	// no runtime action, and Prerequisite is absent. It is
	// release_requirement_unknown when the target release has no evidence or its requirement
	// cannot be matched, and absent when the action is admitted only on the evaluated runtime.
	Basis              string `json:"basis,omitempty"`
	Prerequisite       string `json:"prerequisite,omitempty"`
	PrerequisiteReason string `json:"prerequisite_reason,omitempty"`
	// Follows are installed packages that no action moves and whose version of today does not go with the
	// target, with what they need in turn. It is worked out for a package manager that installs one version
	// of each package.
	Follows []Follower `json:"follows,omitempty"`
}

// Follower is a package that has to move with an action. Target is the highest release that fits, or the one
// that the recommendations expect, and is left out when none is known.
type Follower struct {
	Package  string `json:"package"`
	Location string `json:"location"`
	Current  string `json:"current"`
	Target   string `json:"target,omitempty"`
}

// PlanConflict is a location that chosen recommendations move to different targets.
type PlanConflict struct {
	Package         string   `json:"package"`
	Location        string   `json:"location"`
	Targets         []string `json:"targets"`
	Recommendations []string `json:"recommendations"`
}

type RecommendationAction struct {
	Action        string `json:"action"`
	Package       string `json:"package"`
	Location      string `json:"location"`
	Current       string `json:"current"`
	Target        string `json:"target,omitempty"`
	Declaration   string `json:"declaration,omitempty"`
	ManifestEdits []Edge `json:"manifest_edits,omitempty"`
	ManifestEdit  bool   `json:"manifest_edit"`
	Selectors     []Edge `json:"selectors,omitempty"`
	// ResolvesTo and ResolvesStatus are set on refresh actions as on RecommendationStep: the
	// release the package manager selects when it may pick above Target.
	ResolvesTo     string `json:"resolves_to,omitempty"`
	ResolvesStatus string `json:"resolves_status,omitempty"`
	// ChangeSize compares Current with Target. RefactorRequired is set on a change of an
	// application declaration that crosses a major (or a 0.x minor); a child moved inside its
	// parent's own range is part of the parent's change.
	ChangeSize       string `json:"change_size,omitempty"`
	RefactorRequired bool   `json:"refactor_required,omitempty"`
	// UnmetPeers lists peers that a release the action installs requires and an installed copy
	// does not satisfy, as "dependent version → peer selector (installed version)".
	UnmetPeers []string `json:"unmet_peers,omitempty"`
	// UndatedDependencies lists new packages, as "name version", whose age against the minimum
	// release age is not known because the registry gave no publish time; only
	// "name" when the package's releases could not be read.
	UndatedDependencies []string `json:"undated_dependencies,omitempty"`
}

type RecommendationCopy struct {
	Location string `json:"location"`
	// Copy is the ID of the installed copy at Location.
	Copy        string     `json:"copy,omitempty"`
	Record      *RecordKey `json:"record,omitempty"`
	Name        string     `json:"name"`
	Version     string     `json:"version,omitempty"`
	AdvisoryIDs []string   `json:"advisory_ids"`
	Selectors   []Edge     `json:"selectors"`
	Target      string     `json:"target,omitempty"`
	Reason      string     `json:"reason"`
	// NextSteps is set on remaining copies: what would clear the copy outside this plan.
	NextSteps []RecommendationStep `json:"next_steps,omitempty"`
	// Becomes is the locked location this copy resolves to once the plan is applied: on a
	// remaining becomes_locked_copy entry, another installed copy that is still affected, whose
	// own entry carries the next steps; on a covered replaced_by_target entry, the reused locked
	// copy at the clean projected version.
	Becomes string `json:"becomes,omitempty"`
	// Hold is set on a plan remaining entry the consolidated graph could not answer, or one a
	// plan allowance ran out before it was judged:
	// consolidated_graph_unknown, consolidated_conflict, consolidated_limit or
	// consolidated_identity_ambiguous. The entry keeps its individual reason and has no step.
	Hold string `json:"hold,omitempty"`
}

type RecommendationRelease struct {
	Package    string            `json:"package"`
	Version    string            `json:"version"`
	Source     string            `json:"source"`
	Artifact   string            `json:"artifact,omitempty"`
	Engines    map[string]string `json:"engines,omitempty"`
	Peers      map[string]string `json:"peers,omitempty"`
	Deprecated *bool             `json:"deprecated,omitempty"`
	Support    string            `json:"support"`
}

type RecommendationAlternative struct {
	// Kind is "minimum" for the lowest release that covers the controller's own copy when the
	// recommended target is higher, "full_coverage" for a later line that covers more,
	// "within_line" for a projected release of the installed line; empty for a same-line patch
	// alternative.
	Kind       string `json:"kind,omitempty"`
	Target     string `json:"target"`
	ChangeSize string `json:"change_size"`
	Coverage   string `json:"coverage"`
	Covered    int    `json:"covered"`
	Reason     string `json:"reason,omitempty"`
	// Projected marks an alternative judged on its projected tree; its Kind is "within_line"
	// for the installed line's newest release and "full_coverage" for a later line's.
	Projected bool `json:"projected,omitempty"`
}

type RecommendationTrial struct {
	Target      string   `json:"target,omitempty"`
	Status      string   `json:"status"`
	Coverage    string   `json:"coverage"`
	Eligibility string   `json:"eligibility"`
	Covered     int      `json:"covered"`
	Held        []string `json:"held,omitempty"`
	// Blockers names the selectors behind a range_excludes or peer hold, such as
	// "eslint-plugin-react-hooks → eslint ^8.0.0", so the planner need not look them up.
	Blockers []string `json:"blockers,omitempty"`
	// Projected is set when the trial was judged on its projected tree; Remaining is then the
	// number of copies it leaves, and Covered the number it clears.
	Projected bool `json:"projected,omitempty"`
	Remaining *int `json:"remaining,omitempty"`
	// owners is the trial's state of each vendoring owner of the controller's copies.
	owners map[string]ownerState
}

// JointRecommendation is two or three controllers moved together: Audit 11's consolidated
// evaluation of the plan with every controller moved to its target. Covered lists the copies
// the combination clears that the plan's single recommendations do not; Added counts them.
// Origin names the evidence the set came from: shared_residual, peer_link or sibling_target. With conflict
// the members are packages, declared or not, whose releases refuse each other's versions of today.
// A tried set that found no such copy has status none-available or unknown, its reason and no
// covered copies.
type JointRecommendation struct {
	ID                 string                 `json:"id"`
	Controllers        []JointController      `json:"controllers"`
	Origin             string                 `json:"origin"`
	Status             string                 `json:"status"`
	Reason             string                 `json:"reason,omitempty"`
	Covered            []RecommendationCopy   `json:"covered"`
	Added              int                    `json:"added"`
	Remaining          []RecommendationCopy   `json:"remaining"`
	Actions            []RecommendationAction `json:"actions"`
	UnmetPeers         []string               `json:"unmet_peers"`
	Trials             int                    `json:"trials"`
	RequiresResolution bool                   `json:"requires_resolution"`
	// ReleaseEvidence describes each controller's target release, as a recommendation does.
	ReleaseEvidence []RecommendationRelease `json:"release_evidence,omitempty"`
	// trial is the successful combination, kept for selection and the plan.
	trial *jointTrial
}

// JointController is one member of a joint recommendation: its declaration, installed release
// and, on a successful entry, the release it moves to.
type JointController struct {
	Manifest string `json:"manifest"`
	Name     string `json:"name"`
	Location string `json:"location"`
	Current  string `json:"current"`
	Target   string `json:"target,omitempty"`
}
