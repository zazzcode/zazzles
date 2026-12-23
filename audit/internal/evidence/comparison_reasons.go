package evidence

import (
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/compare"
)

// need is the evidence that would resolve an inconclusive reason, and the step that gets it.
type need struct{ evidence, step string }

var (
	needContext     = need{"comparison_context_capture", "Audit both states with one --comparison-context declaration"}
	needDetection   = need{"comparable_detection", "Re-audit both states with the same scope, passes and detector"}
	needFrozenFeed  = need{"frozen_feed_replay", "Audit both states against one frozen feed fixture"}
	needRange       = need{"supported_advisory_range", "Inspect the linked run-evidence disagreement"}
	needReconcile   = need{"source_reconciliation", "Compare the detector record with the linked range"}
	needDetectorVer = need{"same_detector_version", "Re-audit one state with the other's detector version"}
	needStable      = need{"stable_successor_or_frozen_feed", "Choose a stable successor, or replay on a frozen feed"}
	needLineage     = need{"copy_lineage_evidence", "Inspect the row's before and after sets"}
	needGraph       = need{"complete_lock_graph", "Resolve the listed graph gaps on that side"}
	needUnitStatus  = need{"unit_status", "Resolve the copy's unknown reason"}
	needEnvironment = need{"environment_capture", "Capture runtime and platform on both sides"}
	needRuntimeStep = need{"runtime_only_step", "Audit right after the runtime change, with the same packages, settings and --comparison-context lineage, and pass that folder as --parent"}
	needAuditPython = need{"audit_on_application_python", "Run pip-audit on the application's Python in both states, and audit them again"}
	needPinRemoved  = need{"pin_removed", "Remove the pin that only its marker leaves out, and audit again"}
	needDiscovery   = need{"complete_discovery", "Make every directory of the target readable, and audit each state again"}
	needSecondStep  = need{"second_step_clear", "Inspect the advisory in the immediate comparison"}
	needProvider    = need{"provider_evidence", "Inspect the providing package"}
	needAlias       = need{"alias_evidence", "Inspect the linked advisory IDs"}
	needPublisher   = need{"publisher_check", "Run both sides with --publisher-advisories until the package is checked"}
	// needUnmapped is the group of inconclusive rows whose reasons are all annotations; the
	// completeness test fails on it.
	needUnmapped = need{"unmapped", "Report the row's reasons: no mapping exists"}
)

// unmappedReason names the group of inconclusive rows without a mapped reason.
const unmappedReason = "unmapped"

// inconclusiveNeeds maps each reason that can leave an advisory row inconclusive to its need.
var inconclusiveNeeds = map[string]need{
	compare.ReasonBindingUnbound:               needContext,
	compare.ReasonBindingBoundWithReasons:      needContext,
	compare.ReasonBindingConflict:              needContext,
	compare.ReasonDetectionNotComparable:       needDetection,
	compare.ReasonFeedOmissionSameVersion:      needFrozenFeed,
	compare.ReasonPredicateChanged:             needFrozenFeed,
	compare.ReasonPredicateUnavailable:         needFrozenFeed,
	compare.ReasonPredicateUnsupported:         needRange,
	compare.ReasonPredicateContradictsDetector: needReconcile,
	compare.ReasonDetectorVersionChanged:       needDetectorVer,
	compare.ReasonPrereleaseSuccessor:          needStable,
	compare.ReasonAmbiguousLineage:             needLineage,
	compare.ReasonAmbiguousReplacement:         needLineage,
	compare.ReasonBaselineIncomplete:           needGraph,
	compare.ReasonAfterGraphIncomplete:         needGraph,
	compare.ReasonBeforeUnitUnknown:            needUnitStatus,
	compare.ReasonAfterUnitUnknown:             needUnitStatus,
	compare.ReasonEnvironmentChanged:           needRuntimeStep,
	compare.ReasonAuditPythonDiffers:           needAuditPython,
	compare.ReasonPinDroppedByMarker:           needPinRemoved,
	compare.ReasonEnvironmentUnobserved:        needEnvironment,
	compare.ReasonPublisherIncomplete:          needPublisher,
	compare.ReasonFirstStepIncomplete:          needRuntimeStep,
	compare.ReasonFirstStepDetector:            needRuntimeStep,
	compare.ReasonFirstStepScope:               needRuntimeStep,
	compare.ReasonFirstStepPackages:            needRuntimeStep,
	compare.ReasonFirstStepAdvisories:          needRuntimeStep,
	compare.ReasonSecondStepNotCleared:         needSecondStep,
	compare.ReasonDiscoveryIncomplete:          needDiscovery,
	compare.ReasonReplacedOrProvided:           needProvider,
	compare.ReasonAliasConflict:                needAlias,
	compare.ReasonIdentityAmbiguous:            needAlias,
}

// annotationReasons describe a row and never decide it; a prefix ends in a colon.
var annotationReasons = []string{
	compare.ReasonSuccessorOutsideBeforePredicate, compare.ReasonSeverityUnknown, compare.ReasonBeforePredicateClears,
	compare.ReasonReachGained, compare.ReasonReachLost, compare.ReasonEnrichmentChanged, compare.ReasonAliasAdded,
	compare.ReasonAliasRemoved,
}

// rowLabels are the other reasons an advisory row can carry without being inconclusive: the
// details of a clear or a new row and the objective association labels. Like annotations,
// they are never mapped.
var rowLabels = []string{
	compare.ReasonRouteRemoved, compare.ReasonNewInstall, compare.ReasonRemediationRegression, compare.ReasonNewlyReported,
	compare.ReasonSelectedExclusive, compare.ReasonSelectedShared, compare.ReasonSharedToExclusive, compare.ReasonExclusiveToShared,
}

// otherReasons are the comparator's codes that never reach an advisory row: binding statuses
// and reasons, project, status, objective, coverage and movement reasons, and match bases.
var otherReasons = []string{
	compare.ReasonBindingPrefix, compare.BindingBound, compare.BindingBoundWithReasons, compare.BindingUnbound, compare.BindingConflict,
	compare.ReasonCaptureAbsentBefore, compare.ReasonCaptureAbsentAfter, compare.ReasonLineageConflict,
	compare.ReasonBaselineRevisionDiffers, compare.ReasonInputsChangedPrefix, compare.ReasonRootUnobservedPrefix,
	compare.ReasonWeakProvenance, compare.ReasonProjectAbsentBefore, compare.ReasonProjectAbsentAfter,
	compare.ReasonLockRoleChanged, compare.ReasonNoProjectOnBothSides,
	compare.ReasonInconclusiveRows, compare.ReasonLegacyEvidence, compare.ReasonIncomparable, compare.ReasonCopyProofRequired,
	compare.ReasonTargetRowsDisagree, compare.ReasonTargetInconclusive, compare.ReasonMemberAttribution,
	compare.ReasonSelectedUnresolved, compare.ReasonObjectiveInconclusive, compare.ReasonResidualAffectedUnits,
	compare.ReasonDescriptive, compare.ReasonDetectorChanged, compare.ReasonMemberUniverseChanged,
	compare.ReasonReleaseAgeChanged, compare.ReasonReleaseAgeNotCaptured, compare.ReasonEnrichmentSources,
	compare.ReasonEvaluatorChanged, compare.ReasonCandidateEvalNotRun, compare.ReasonNoCommonFrozenSource,
	compare.ReasonFlatDirectnessUnknown, compare.ReasonAfterMissingPassPrefix, compare.ReasonBeforeMissingPassPrefix,
	compare.ReasonPackageAdded, compare.ReasonPackageRemoved, compare.ReasonVersionChanged, compare.ReasonPlacementMoved,
	compare.ReasonByteOnlyChange, compare.ReasonDeclarationAdded, compare.ReasonDeclarationRemoved, compare.ReasonRangeChanged,
	compare.ReasonInputAdded, compare.ReasonInputRemoved, compare.ReasonInputChanged,
	compare.BasisAnchor, compare.BasisLineage, compare.BasisRouteRemoved, compare.BasisUnmatched, compare.BasisNewInstall,
	compare.BasisAmbiguous, compare.BasisSameVersion, compare.BasisInventoryUnavailable, compare.BasisRecordRemoved,
	compare.BasisReplacement, compare.BasisRecordAmbiguous, compare.BasisSameVersionNewReport,
	compare.BasisSuffixFrozenSource, compare.BasisSuffixCommonPredicate, compare.BasisSuffixBeforePredicate,
	compare.BasisPartRuntimeSteps,
}

// undecidedReasons returns the values that have no decision: neither mapped, an annotation, a
// row label nor a reason outside advisory rows. A mapped value must not also be an annotation.
func undecidedReasons(values []string) []string {
	var out []string
	for _, v := range values {
		_, mapped := inconclusiveNeeds[v]
		annotated := slices.Contains(annotationReasons, v) || slices.Contains(rowLabels, v)
		switch {
		case mapped && annotated:
			out = append(out, v+" (mapped and annotation)")
		case mapped, annotated, slices.Contains(otherReasons, v):
		default:
			out = append(out, v)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// mappedReasons are a row's reasons that have a need, sorted.
func mappedReasons(reasons []string) []string {
	var out []string
	for _, r := range reasons {
		if _, ok := inconclusiveNeeds[r]; ok {
			out = append(out, r)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// rowIDLimit bounds a group's row IDs.
const rowIDLimit = 50

// inconclusiveGroups groups inconclusive advisory rows by mapped reason. A row with several
// mapped reasons counts in each group, so group counts are not additive; the second result is
// the distinct row count.
func inconclusiveGroups(rows []*compare.Row) ([]InconclusiveGroup, int) {
	groups := map[string]*InconclusiveGroup{}
	shared := map[string]bool{}
	total := 0
	for _, r := range rows {
		if r.Kind != compare.KindAdvisory || r.Outcome != compare.OutcomeInconclusive {
			continue
		}
		total++
		reasons := mappedReasons(r.Reasons)
		if len(reasons) == 0 {
			reasons = []string{unmappedReason}
		}
		for _, reason := range reasons {
			g := groups[reason]
			if g == nil {
				n, ok := inconclusiveNeeds[reason]
				if !ok {
					n = needUnmapped
				}
				g = &InconclusiveGroup{Reason: reason, RowIDs: []string{}, EvidenceNeeded: n.evidence, NextStep: n.step}
				groups[reason] = g
			}
			g.Count++
			if len(g.RowIDs) < rowIDLimit {
				g.RowIDs = append(g.RowIDs, r.ID)
			} else {
				g.RowIDsOmitted++
			}
			if len(reasons) > 1 {
				shared[reason] = true
			}
		}
	}
	out := []InconclusiveGroup{}
	for _, reason := range slices.Sorted(maps.Keys(groups)) {
		g := *groups[reason]
		g.NonAdditive = shared[reason]
		out = append(out, g)
	}
	return out, total
}
