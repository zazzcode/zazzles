package intake

import (
	"encoding/json"
	"slices"
	"strconv"
)

// RecommendationEvidence describes planning inputs only. It never authorizes an
// action or changes which detector observations qualify for signed verification.
type RecommendationEvidence struct {
	Status          string   `json:"status"`
	Reasons         []string `json:"reasons"`
	Recovery        string   `json:"recovery"`
	CaptureScope    string   `json:"capture_scope,omitempty"`
	CompanionSHA256 string   `json:"companion_sha256,omitempty"`
	Evaluator       int      `json:"candidate_evaluation_version,omitempty"`
	// Runtime preserves the companion baseline, including the target reason and nested fallback evidence.
	Runtime         json.RawMessage  `json:"runtime,omitempty"`
	Recommendations []recommendation `json:"recommendations"`
	Plan            *recommendedPlan `json:"plan,omitempty"`
	// Groups preserves the companion's exact-release groups, as written, for a project with no
	// controller to recommend from, such as flat Python requirements. Each names a package,
	// its current and target release and the locations it covers.
	Groups []json.RawMessage `json:"groups,omitempty"`
	// Lifecycle holds the project's findings.runtimes summary rows as saved, in summary order.
	Lifecycle    []json.RawMessage `json:"lifecycle,omitempty"`
	RuntimeLayer *runtimeLayer     `json:"runtime_layer,omitempty"`
	// lineDecision marks a partial result whose only gap is recommended_below_locked_minimum.
	lineDecision bool
}

// planningReady reports evidence a plan can start from: an available assessment, or a partial
// one whose only reason is that the recommended runtime line is below a locked package's
// minimum. Choosing a higher line is a planning decision, not missing evidence, so it never
// holds recommendations_available.
func (r RecommendationEvidence) planningReady() bool {
	return r.Status == "available" || r.lineDecision
}

// Keep the action order and identities. The digest-bound companion owns
// selectors, release evidence, alternatives and per-copy coverage details.
type recommendation struct {
	ID                 string              `json:"id"`
	Status             string              `json:"status"`
	Reason             string              `json:"reason,omitempty"`
	RequiresResolution bool                `json:"requires_resolution"`
	Eligibility        string              `json:"eligibility,omitempty"`
	RuntimeOption      json.RawMessage     `json:"runtime_option,omitempty"`
	Actions            []recommendedAction `json:"actions"`
}

// The plan keeps the companion's conflicts and exclusions as written.
type recommendedPlan struct {
	Actions         []recommendedAction `json:"actions"`
	Recommendations []string            `json:"recommendations"`
	Conflicts       json.RawMessage     `json:"conflicts,omitempty"`
	Excluded        json.RawMessage     `json:"excluded,omitempty"`
}

// A plan action keeps the companion's basis and prerequisite. Layer is intake's own: runtime
// for the runtime move, dependent for an action that holds until that move is verified, and
// independent for one planned on the base revision.
type recommendedAction struct {
	Action             string   `json:"action"`
	Package            string   `json:"package"`
	Location           string   `json:"location,omitempty"`
	Current            string   `json:"current,omitempty"`
	Target             string   `json:"target,omitempty"`
	Recommendations    []string `json:"recommendations,omitempty"`
	Basis              string   `json:"basis,omitempty"`
	Prerequisite       string   `json:"prerequisite,omitempty"`
	PrerequisiteReason string   `json:"prerequisite_reason,omitempty"`
	Layer              string   `json:"layer,omitempty"`
}

// Plan action layers.
const (
	layerRuntime     = "runtime"
	layerDependent   = "dependent"
	layerIndependent = "independent"
)

// layered returns a copy of the plan with each action's layer. A basis intake does not know, a
// prerequisite naming no action of the plan, or a projected action without a prerequisite or a
// reason makes the plan unreadable: every non-runtime action is then dependent, and valid is false.
// An action with only a reason is dependent too: Audit judged it on a line of the runtime, and does not
// know today's version, so its plan has no action to name.
func layered(plan *recommendedPlan) (out *recommendedPlan, valid bool) {
	if plan == nil {
		return nil, true
	}
	copied := *plan
	copied.Actions = slices.Clone(plan.Actions)
	valid = true
	for _, a := range copied.Actions {
		named := a.Prerequisite == "" || slices.ContainsFunc(copied.Actions, func(b recommendedAction) bool {
			return b.Action == a.Prerequisite && b.Prerequisite == ""
		})
		if !slices.Contains([]string{"", "runtime", "projected"}, a.Basis) || !named || a.Basis == "projected" && a.Prerequisite == "" && a.PrerequisiteReason == "" {
			valid = false
		}
	}
	for i := range copied.Actions {
		a := &copied.Actions[i]
		switch {
		case a.Action == "runtime-upgrade":
			a.Layer = layerRuntime
		case a.Prerequisite != "" || a.PrerequisiteReason != "" || !valid:
			a.Layer = layerDependent
		default:
			a.Layer = layerIndependent
		}
	}
	return &copied, valid
}

type candidateAssessment struct {
	Status          string            `json:"status"`
	Reasons         []string          `json:"reasons"`
	Limits          []string          `json:"limits"`
	Runtime         json.RawMessage   `json:"runtime"`
	Recommendations []recommendation  `json:"recommendations"`
	Plan            *recommendedPlan  `json:"plan"`
	Groups          []json.RawMessage `json:"groups"`
}

func missingRecommendations(reason string) RecommendationEvidence {
	return RecommendationEvidence{Status: "missing", Reasons: []string{reason}, Recovery: "recapture"}
}

// recommendations reads a project's evidence without the committed files, as Inspect does: a
// Yarn project is held with yarn_line_unconfirmed.
func (s *capture) recommendations(id string, bound bool) RecommendationEvidence {
	held := ""
	if p := s.reports[id]; p != nil && p.Ecosystem == "yarn" {
		held = yarnLineUnconfirmed
	}
	return s.evidence(id, bound, held)
}

// evidence reads a project's evidence. held is the second reason that holds a Yarn project
// (Audit 22 D-11), "" for any other project and for an admitted Yarn project, whose
// recommendations are read as an npm project's.
func (s *capture) evidence(id string, bound bool, held string) RecommendationEvidence {
	p := s.reports[id]
	if p == nil || s.projects[id] == nil {
		return missingRecommendations("project_missing")
	}
	r := RecommendationEvidence{CaptureScope: s.manifest.Scope, Evaluator: s.evaluator}
	if ref := s.manifest.Remediation; ref != nil {
		r.CompanionSHA256 = ref.SHA256
	}
	c, assessed := s.assessments[id]
	rows := s.lifecycle[id]
	r.Lifecycle = rows
	// base is the companion's runtime baseline, read only from an assessment intake uses.
	var base *runtimeBaseline
	switch {
	case held != "":
		// A Yarn project whose line, Yarn release or install layout the gate does not admit
		// (Audit 22 D-11) is bound and its recommendations are held, whichever evaluator wrote
		// them. Its affected copies stay in the objective.
		r.Status, r.Recovery = "unsupported", "review_capability"
		r.Reasons = append([]string{yarnCommandsUnverified, held}, c.Reasons...)
	case assessed && s.outdated != 0:
		// The companion's evaluator is older than this build's. Its assessment is never read as
		// recommendation evidence; an offline reevaluation of a private copy replaces it.
		r.Status, r.Recovery = "missing", "reevaluate_copy"
		r.Reasons = []string{"candidate_evaluator_outdated:" + strconv.Itoa(s.outdated)}
	case assessed && s.newer != 0:
		// The companion's evaluator is newer than this build's. Reevaluating would downgrade it;
		// only a capture with a matching Audit build gives recommendation evidence.
		r.Status, r.Recovery = "missing", "recapture"
		r.Reasons = []string{"candidate_evaluator_newer:" + strconv.Itoa(s.newer)}
	case !slices.Contains([]string{"npm", "pnpm", "yarn", "php", "python"}, p.Ecosystem) || c.Status == "unsupported":
		r.Status, r.Recovery = "unsupported", "review_capability"
		r.Reasons = append([]string{"unsupported_assessment"}, c.Reasons...)
	case c.Recommendations == nil || r.Evaluator == 0:
		r.Status, r.Recovery = "missing", "enrich_copy"
		r.Reasons = []string{"recommendations_not_collected"}
	default:
		plan, valid := layered(c.Plan)
		r.Runtime, r.Recommendations, r.Plan = c.Runtime, c.Recommendations, plan
		if len(c.Recommendations) == 0 {
			r.Groups = c.Groups
		}
		r.Reasons = append(slices.Clone(c.Reasons), c.Limits...)
		if !valid {
			r.Reasons = append(r.Reasons, "plan_prerequisite_invalid")
		}
		base = readBaseline(c.Runtime)
		if base == nil && len(rows) == 0 {
			r.Reasons = append(r.Reasons, "runtime_evidence_missing")
		}
		if base != nil {
			for _, limit := range base.Limits {
				switch limit {
				case limitBelowLockedMinimum, "every_maintained_line_excluded", "no_compatible_maintained_line":
					if !slices.Contains(r.Reasons, limit) {
						r.Reasons = append(r.Reasons, limit)
					}
				}
			}
		}
		r.Status, r.Recovery = "available", "none"
		if c.Status != "computed" || len(r.Reasons) > 0 {
			r.Status, r.Recovery = "partial", "review_gaps"
			if len(r.Reasons) == 0 {
				r.Reasons = []string{"assessment_incomplete"}
			}
			r.lineDecision = c.Status == "computed" && slices.Equal(r.Reasons, []string{limitBelowLockedMinimum})
		}
	}
	layer := readRuntimeLayer(r.Plan, base, rows)
	r.RuntimeLayer = &layer
	if !bound || p.Status != "audited" || s.projects[id].Outcome != "audited" {
		r.Reasons = append(r.Reasons, "capture_or_inputs_incomplete")
		r.lineDecision = false
		if r.Status == "available" {
			r.Status = "partial"
		}
		if r.Status != "unsupported" {
			r.Recovery = "recapture"
		}
	}
	return r
}
