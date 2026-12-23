package compare

// Reason codes and match bases of the v1 comparison, one named constant per code. The
// comparison evidence object maps every constant here to the evidence that resolves it,
// lists it as an annotation or as a reason that never makes an advisory row inconclusive; its
// completeness test fails on a constant without such a decision. Coverage reasons built from a
// side label, a scope or a gap name keep their composed form at the call site.

// Decision reasons that leave an advisory row inconclusive.
const (
	ReasonAmbiguousLineage        = "ambiguous_lineage"
	ReasonAmbiguousReplacement    = "ambiguous_replacement"
	ReasonAliasConflict           = "alias_conflict"
	ReasonIdentityAmbiguous       = "identity_ambiguous"
	ReasonBaselineIncomplete      = "baseline_incomplete"
	ReasonBeforeUnitUnknown       = "before_unit_unknown"
	ReasonAfterGraphIncomplete    = "after_graph_incomplete"
	ReasonAfterUnitUnknown        = "after_unit_unknown"
	ReasonFeedOmissionSameVersion = "feed_omission_same_version"
	ReasonEnvironmentChanged      = "environment_changed"
	ReasonEnvironmentUnobserved   = "environment_unobserved"
	// ReasonAuditPythonDiffers marks a Python package whose pins do not prove the same result for the
	// audit tool's Python and the measured one. ReasonPinDroppedByMarker marks one that is still
	// listed and that only its marker leaves out on the changed Python.
	ReasonAuditPythonDiffers = "audit_python_differs"
	ReasonPinDroppedByMarker = "pin_dropped_by_marker"
	// ReasonPublisherIncomplete marks an advisory that only a package's publisher reported, on a
	// side whose check with that publisher does not show the version clear.
	ReasonPublisherIncomplete          = "publisher_check_incomplete"
	ReasonReplacedOrProvided           = "replaced_or_provided"
	ReasonPredicateUnavailable         = "predicate_unavailable"
	ReasonPredicateUnsupported         = "predicate_unsupported"
	ReasonPredicateContradictsDetector = "predicate_contradicts_detector"
	ReasonDetectorVersionChanged       = "detector_version_changed"
	ReasonPrereleaseSuccessor          = "prerelease_successor"
	ReasonPredicateChanged             = "predicate_changed"
	ReasonDetectionNotComparable       = "detection_not_comparable"
	// ReasonBindingPrefix and a binding status form a row's binding reason.
	ReasonBindingPrefix           = "binding_"
	ReasonBindingUnbound          = ReasonBindingPrefix + BindingUnbound
	ReasonBindingBoundWithReasons = ReasonBindingPrefix + BindingBoundWithReasons
	ReasonBindingConflict         = ReasonBindingPrefix + BindingConflict
)

// Outcome details: reasons the comparator writes on cleared and new rows only.
const (
	ReasonRouteRemoved          = "route_removed"
	ReasonNewInstall            = "new_install"
	ReasonRemediationRegression = "remediation_regression"
	ReasonNewlyReported         = "newly_reported"
)

// Annotations: reasons that describe a row and never decide it.
const (
	ReasonSuccessorOutsideBeforePredicate = "successor_outside_before_predicate"
	ReasonSeverityUnknown                 = "severity_unknown"
	ReasonBeforePredicateClears           = "before_predicate_clears"
	// ReasonReachGained and ReasonReachLost take a member directory suffix.
	ReasonReachGained       = "reach_gained:"
	ReasonReachLost         = "reach_lost:"
	ReasonEnrichmentChanged = "enrichment_changed"
	ReasonAliasAdded        = "alias_added"
	ReasonAliasRemoved      = "alias_removed"
	// Why the two steps of a chain did not settle a row that carries environment_changed.
	ReasonFirstStepIncomplete  = "first_step_incomplete"
	ReasonFirstStepDetector    = "first_step_detector_changed"
	ReasonFirstStepScope       = "first_step_scope_changed"
	ReasonFirstStepPackages    = "first_step_packages_changed"
	ReasonFirstStepAdvisories  = "first_step_advisories_changed"
	ReasonSecondStepNotCleared = "second_step_not_cleared"
	// Objective association labels of a matched copy.
	ReasonSelectedExclusive = "selected_exclusive"
	ReasonSelectedShared    = "selected_shared"
	ReasonSharedToExclusive = "shared_to_exclusive"
	ReasonExclusiveToShared = "exclusive_to_shared"
)

// Binding statuses and binding reasons.
const (
	BindingBound            = "bound"
	BindingBoundWithReasons = "bound_with_reasons"
	BindingUnbound          = "unbound"
	BindingConflict         = "conflict"

	ReasonCaptureAbsentBefore     = "capture_absent_before"
	ReasonCaptureAbsentAfter      = "capture_absent_after"
	ReasonLineageConflict         = "lineage_conflict"
	ReasonBaselineRevisionDiffers = "baseline_revision_differs"
	// ReasonInputsChangedPrefix and ReasonRootUnobservedPrefix take a side label suffix.
	ReasonInputsChangedPrefix  = "inputs_changed_during_capture_"
	ReasonRootUnobservedPrefix = "root_unobserved_"
	ReasonWeakProvenance       = "weak_provenance"
)

// Project, status and objective verdict reasons.
const (
	ReasonProjectAbsentBefore     = "project_absent_before"
	ReasonProjectAbsentAfter      = "project_absent_after"
	ReasonLockRoleChanged         = "lock_role_changed"
	ReasonNoProjectOnBothSides    = "no_project_on_both_sides"
	ReasonDiscoveryIncomplete     = "discovery_incomplete"
	ReasonInconclusiveRows        = "inconclusive_rows"
	ReasonLegacyEvidence          = "legacy_evidence"
	ReasonIncomparable            = "incomparable"
	ReasonCopyProofRequired       = "copy_proof_required"
	ReasonTargetRowsDisagree      = "target_rows_disagree"
	ReasonTargetInconclusive      = "target_inconclusive"
	ReasonMemberAttribution       = "member_attribution_unavailable"
	ReasonSelectedUnresolved      = "selected_units_unresolved"
	ReasonObjectiveInconclusive   = "objective_rows_inconclusive"
	ReasonResidualAffectedUnits   = "residual_affected_units"
	ReasonDescriptive             = "descriptive"
	ReasonDetectorChanged         = "detector_changed"
	ReasonMemberUniverseChanged   = "member_universe_changed"
	ReasonReleaseAgeChanged       = "release_age_policy_changed"
	ReasonReleaseAgeNotCaptured   = "release_age_policy_not_captured"
	ReasonEnrichmentSources       = "enrichment_sources_changed"
	ReasonEvaluatorChanged        = "evaluator_changed"
	ReasonCandidateEvalNotRun     = "candidate_evaluation_not_run"
	ReasonNoCommonFrozenSource    = "no_common_frozen_source"
	ReasonFlatDirectnessUnknown   = "flat_directness_unknown"
	ReasonAfterMissingPassPrefix  = "after_missing_pass_"
	ReasonBeforeMissingPassPrefix = "before_missing_pass_"
)

// Movement reasons.
const (
	ReasonPackageAdded       = "package_added"
	ReasonPackageRemoved     = "package_removed"
	ReasonVersionChanged     = "version_changed"
	ReasonPlacementMoved     = "placement_moved"
	ReasonByteOnlyChange     = "byte_only_change"
	ReasonDeclarationAdded   = "declaration_added"
	ReasonDeclarationRemoved = "declaration_removed"
	ReasonRangeChanged       = "range_changed"
	ReasonInputAdded         = "input_added"
	ReasonInputRemoved       = "input_removed"
	ReasonInputChanged       = "input_changed"
)

// Match bases of a unit correspondence, and the suffixes a clear adds to its basis.
const (
	BasisAnchor                = "anchor"
	BasisLineage               = "lineage"
	BasisRouteRemoved          = "route_removed"
	BasisUnmatched             = "unmatched"
	BasisNewInstall            = "new_install"
	BasisAmbiguous             = "ambiguous"
	BasisSameVersion           = "same_version"
	BasisInventoryUnavailable  = "inventory_unavailable"
	BasisRecordRemoved         = "record_removed"
	BasisReplacement           = "replacement"
	BasisRecordAmbiguous       = "record_ambiguous"
	BasisSameVersionNewReport  = "same_version_new_report"
	BasisSuffixFrozenSource    = "+frozen_source"
	BasisSuffixCommonPredicate = "+common_predicate"
	BasisSuffixBeforePredicate = "+before_predicate"
	// BasisPartRuntimeSteps stands before the suffix of a clear that rests on the two steps of a
	// chain: a runtime change alone, then the version change.
	BasisPartRuntimeSteps = "+runtime_steps"
)

// bindingReason is the reason a row or status carries for a binding that is not bound.
func bindingReason(status string) string { return ReasonBindingPrefix + status }
