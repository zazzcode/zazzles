// Package comparison verifies and reconciles bounded public Dependency Audit comparisons.
package comparison

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/agent/internal/intake"
)

// Request pins one immutable evidence pair and a complete bounded Audit objective.
type Request struct {
	BeforeBundle    string   `json:"before_bundle"`
	AfterBundle     string   `json:"after_bundle"`
	ObjectiveFile   string   `json:"objective_file"`
	BeforeID        string   `json:"before_id"`
	AfterID         string   `json:"after_id"`
	ObjectiveID     string   `json:"objective_id"`
	ExpectedTargets []string `json:"expected_targets"`
	Context         *Context `json:"context,omitempty"`
}

// Context pins the common frozen feed expected in the original Audit captures.
type Context struct {
	FeedFixture       string `json:"feed_fixture"`
	FeedFixtureSHA256 string `json:"feed_fixture_sha256"`
}

// Part identifies a successful public Audit stream and its exact target verdicts.
type Part struct {
	ObjectiveID  string         `json:"objective_id"`
	ComparisonID string         `json:"comparison_id"`
	DetailSHA256 string         `json:"detail_sha256"`
	DetailCount  int            `json:"detail_count"`
	Targets      []TargetResult `json:"targets"`
	Verdict      string         `json:"verdict"`
	Reasons      []string       `json:"reasons"`
}

// Result is a reconciled Agent receipt. Cleared records exact Audit observations;
// Qualified says whether they may serve as clearance proof.
type Result struct {
	Schema                string      `json:"schema"`
	BeforeID              string      `json:"before_id"`
	AfterID               string      `json:"after_id"`
	ObjectiveID           string      `json:"objective_id"`
	ComparisonID          string      `json:"comparison_id"`
	BeforeFindingsSHA256  string      `json:"before_findings_sha256"`
	AfterFindingsSHA256   string      `json:"after_findings_sha256"`
	BeforeManifestSHA256  string      `json:"before_manifest_sha256"`
	AfterManifestSHA256   string      `json:"after_manifest_sha256"`
	WholeDetailSHA256     string      `json:"whole_detail_sha256"`
	Coverage              []Coverage  `json:"coverage"`
	WholeTransitions      Transitions `json:"whole_transitions"`
	Parts                 []Part      `json:"parts"`
	Cleared               []string    `json:"cleared"`
	CollateralClearedRows []string    `json:"collateral_cleared_rows"`
	Qualified             bool        `json:"qualified"`
	Holds                 []string    `json:"holds"`
	Context               *Context    `json:"context,omitempty"`
	afterTransitions      map[afterCopy][]afterTransition
	unpaired              []detailRow
	saved                 []SavedAdvisory
	savedErr              error
}

// CurrentTransition describes an intake association's link to the whole Audit detail.
type CurrentTransition struct {
	Outcome         string   `json:"outcome"`
	RowID           string   `json:"row_id,omitempty"`
	AdvisoryKey     string   `json:"advisory_key,omitempty"`
	MatchBasis      string   `json:"match_basis,omitempty"`
	Reasons         []string `json:"reasons,omitempty"`
	CandidateRowIDs []string `json:"candidate_row_ids,omitempty"`
}

type afterCopy struct {
	project, id, name, version, location, scope string
}

type afterTransition struct {
	CurrentTransition
	advisoryIDs []string
}

// CurrentTransition matches the copy and advisory on the current side of a live comparison.
// The projection is deliberately absent from the signed receipt and unavailable on replay.
func (r Result) CurrentTransition(a intake.Association) CurrentTransition {
	copyIdentity := afterCopy{a.ProjectID, a.CopyID, a.Name, a.Version, a.Location, a.PackageScope}
	ecosystem, _, _ := strings.Cut(a.ProjectID, ":")
	var match CurrentTransition
	var candidates []string
	for _, row := range r.afterTransitions[copyIdentity] {
		if !namesAdvisory(row.advisoryIDs, ecosystem, a.Name, a.AdvisoryID) {
			continue
		}
		if match.RowID == "" {
			match = row.CurrentTransition
		} else {
			candidates = append(candidates, row.RowID)
		}
	}
	if len(candidates) != 0 {
		candidates = append(candidates, match.RowID)
		slices.Sort(candidates)
		return CurrentTransition{Outcome: "ambiguous", Reasons: []string{"multiple_matching_audit_transitions"}, CandidateRowIDs: candidates}
	}
	if match.RowID == "" {
		return CurrentTransition{Outcome: "unmapped", Reasons: []string{"no_matching_audit_transition"}}
	}
	return match
}

const receiptSchema = "zazzles.agent.comparison/v1"

type auditRunner func(before, after, objective string) ([]byte, error)

// Compare verifies a public Audit report and splits only after a confirmed summary overflow.
func Compare(req Request) (Result, error) {
	return compare(req, runPublic)
}

func compare(req Request, run auditRunner) (Result, error) {
	o, err := readObjective(req.ObjectiveFile)
	if err != nil {
		return Result{}, err
	}
	pin, err := checkedPin(o, req.BeforeID, req.ObjectiveID, req.ExpectedTargets)
	if err != nil {
		return Result{}, err
	}
	if !validID(req.AfterID, "s-") {
		return Result{}, errors.New("after_id must pin an Audit side")
	}
	dir, err := os.MkdirTemp("", "zazzles-comparison-")
	if err != nil {
		return Result{}, err
	}
	defer os.RemoveAll(dir)
	pair, err := capturePair(dir, req.BeforeBundle, req.AfterBundle)
	if err != nil {
		return Result{}, err
	}
	if req.Context != nil {
		for i, label := range []string{"before", "after"} {
			if err := confirmContext(pair[i], *req.Context); err != nil {
				return Result{}, fmt.Errorf("%s bundle: %w", label, err)
			}
		}
	}
	state := comparator{dir: dir, pair: pair, beforeID: req.BeforeID, afterID: req.AfterID, run: run}
	if req.Context == nil {
		for i, label := range []string{"before", "after"} {
			if err := checkFrozenEvidence(pair[i], nil); err != nil {
				state.holds = append(state.holds, "invalid_frozen_evidence:"+label)
			}
		}
	}
	if err := state.collect(o); err != nil {
		return Result{}, err
	}
	return state.receipt(o, pin, req.Context)
}

// Discover obtains both side IDs through the public descriptive Audit comparison.
func Discover(before, after string) (beforeID, afterID string, err error) {
	dir, err := os.MkdirTemp("", "zazzles-comparison-discovery-")
	if err != nil {
		return "", "", err
	}
	defer os.RemoveAll(dir)
	pair, err := capturePair(dir, before, after)
	if err != nil {
		return "", "", err
	}
	data, err := runPublic(pair[0].dir, pair[1].dir, "")
	if err != nil {
		return "", "", err
	}
	p, err := parseStream(data, nil, nil, "", "", pair)
	if err != nil {
		return "", "", err
	}
	return p.summary.BeforeID, p.summary.AfterID, nil
}

func checkedPin(o objective, before, identity string, keys []string) (ObjectivePin, error) {
	pin, err := o.pin()
	if err != nil {
		return pin, err
	}
	ordered := slices.Clone(keys)
	slices.Sort(ordered)
	if pin.BeforeID != before || pin.ObjectiveID != identity || !slices.Equal(pin.ExpectedTargets, ordered) {
		return pin, errors.New("objective identity, baseline, or exact target set does not match request pins")
	}
	return pin, nil
}

func capturePair(dir, before, after string) ([2]snapshot, error) {
	var pair [2]snapshot
	for i, name := range []string{"before", "after"} {
		input := []string{before, after}[i]
		s, err := captureBundle(input, filepath.Join(dir, name))
		if err != nil {
			return pair, fmt.Errorf("%s bundle: %w", name, err)
		}
		pair[i] = s
	}
	return pair, nil
}

type comparator struct {
	dir           string
	pair          [2]snapshot
	beforeID      string
	afterID       string
	run           auditRunner
	relationIndex *relationships
	first         parsedStream
	parts         []Part
	holds         []string
}

func (c *comparator) collect(o objective) error {
	body, err := canonicalJSON(o)
	if err != nil {
		return err
	}
	if len(body) > objectiveLimit {
		return errors.New("canonical Audit objective exceeds the byte limit")
	}
	objectivePath := filepath.Join(c.dir, "objective.json")
	if err := os.WriteFile(objectivePath, body, 0600); err != nil {
		return err
	}
	data, err := c.run(c.pair[0].dir, c.pair[1].dir, objectivePath)
	if errors.Is(err, errSummaryOverflow) {
		return c.split(o)
	}
	if err != nil {
		return err
	}
	p, err := parseStream(data, body, &o, c.beforeID, c.afterID, c.pair)
	if err != nil {
		return err
	}
	if len(c.parts) == 0 {
		c.first = p
	} else if p.wholeDigest != c.first.wholeDigest {
		return errors.New("Audit children disagree on whole-project detail, binding or outcomes")
	}
	s := p.summary
	c.parts = append(c.parts, Part{s.ObjectiveID, s.ComparisonID, s.DetailSHA256, s.DetailCount, s.Verdict.Targets, s.Verdict.Result, s.Verdict.Reasons})
	c.holds = append(c.holds, p.holds...)
	return nil
}

func (c *comparator) split(o objective) error {
	if len(o.Targets) < 2 {
		return fmt.Errorf("singleton target %s remains held: %w", o.Targets[0].key(), errSummaryOverflow)
	}
	if c.relationIndex == nil {
		r, err := loadRelations(c.pair[0], o)
		if err != nil {
			return err
		}
		c.relationIndex = &r
	}
	left, right := partition(o.Targets, *c.relationIndex)
	for _, subset := range [][]target{left, right} {
		child := o
		child.Targets = subset
		if err := c.collect(child); err != nil {
			return err
		}
	}
	return nil
}

func (c *comparator) receipt(o objective, pin ObjectivePin, context *Context) (Result, error) {
	s := c.first.summary
	r := Result{
		Schema: receiptSchema, BeforeID: c.beforeID, AfterID: c.afterID, ObjectiveID: pin.ObjectiveID,
		BeforeFindingsSHA256: c.pair[0].digests[c.pair[0].findings], AfterFindingsSHA256: c.pair[1].digests[c.pair[1].findings],
		BeforeManifestSHA256: c.pair[0].digests["raw/run.json"], AfterManifestSHA256: c.pair[1].digests["raw/run.json"],
		WholeDetailSHA256: c.first.wholeDigest, WholeTransitions: *s.Counts.Transitions.Whole, Coverage: s.Coverage,
		Parts: c.parts, Context: context, Cleared: []string{}, Holds: []string{},
		afterTransitions: c.first.afterTransitions, unpaired: c.first.unpaired,
	}
	r.saved, r.savedErr = savedAdvisories(c.pair)
	var union []string
	targetedRows := map[string]bool{}
	holds := append(r.Holds, c.holds...)
	for _, p := range c.parts {
		for _, outcome := range p.Targets {
			union = append(union, outcome.Key)
			targetedRows[outcome.RowID] = true
			if outcome.Outcome == "cleared" {
				r.Cleared = append(r.Cleared, outcome.Key)
			} else {
				holds = append(holds, "target_"+outcome.Outcome+":"+outcome.Key)
			}
		}
		if p.Verdict != "met_in_compared_state" {
			holds = append(holds, "objective_"+p.Verdict+":"+p.ObjectiveID)
		}
	}
	slices.Sort(union)
	if !slices.Equal(union, pin.ExpectedTargets) {
		return Result{}, errors.New("Audit children do not cover the exact disjoint objective")
	}
	slices.Sort(r.Cleared)
	r.CollateralClearedRows = []string{}
	for _, row := range c.first.clearRows {
		if !targetedRows[row] {
			r.CollateralClearedRows = append(r.CollateralClearedRows, row)
		}
	}
	slices.Sort(r.CollateralClearedRows)
	holds = append(holds, qualificationHolds(s)...)
	if context == nil && slices.ContainsFunc(s.Coverage, func(dim Coverage) bool {
		return dim.Dimension == "source" && dim.Status == "complete"
	}) {
		holds = append(holds, "frozen_source_pin_required")
	}
	holds = append(holds, c.pair[0].scopeHolds("before", o.Projects)...)
	holds = append(holds, c.pair[1].scopeHolds("after", o.Projects)...)
	slices.Sort(holds)
	r.Holds = slices.Compact(holds)
	r.Qualified = len(r.Holds) == 0
	body, err := canonicalJSON(r)
	if err != nil {
		return Result{}, err
	}
	r.ComparisonID = "ac-" + framedHash(receiptSchema+" receipt", body)
	return r, nil
}

func qualificationHolds(s summary) []string {
	var holds []string
	if s.Status != "complete" {
		holds = append(holds, "comparison_"+s.Status)
	}
	if s.Binding.Status != "bound" || s.Binding.BeforeProvenance != "manifest" || s.Binding.AfterProvenance != "manifest" ||
		len(s.Binding.BeforeDowngrades) != 0 || len(s.Binding.AfterDowngrades) != 0 {
		holds = append(holds, "manifest_lineage_unproven")
	}
	if s.Counts.Transitions.Whole.New != 0 {
		holds = append(holds, "new_advisory_transitions")
	}
	if s.Counts.Transitions.Whole.Inconclusive != 0 {
		holds = append(holds, "inconclusive_advisory_transitions")
	}
	return append(holds, coverageHolds(s.Coverage)...)
}
func coverageHolds(coverage []Coverage) []string {
	var holds []string
	required := map[string]bool{"detection": true, "graph": true, "member_reach": true, "enrichment": true, "source": true}
	for _, dim := range coverage {
		if dim.Status != "complete" && (required[dim.Dimension] || dim.Status != "unavailable") {
			holds = append(holds, "coverage_"+dim.Dimension+":"+dim.Status)
			for _, reason := range dim.Reasons {
				holds = append(holds, "coverage_"+dim.Dimension+":"+reason)
			}
		}
		delete(required, dim.Dimension)
	}
	for dim := range required {
		holds = append(holds, "coverage_"+dim+":missing")
	}
	return holds
}
