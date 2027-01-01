package scanplan

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// WorkSchema is the schema identifier of remediation-work.json.
const WorkSchema = "zazzles.scan.plan-work/v1"

// WorkFileName is the canonical filename for saved Code Scan remediation work.
const WorkFileName = "remediation-work.json"

// Answer values for FindingAnswer.Answer.
const (
	AnswerRepair   = "repair"
	AnswerNoChange = "no_change"
	AnswerNoRepair = "no_repair"
	AnswerLeftOpen = "left_open"
)

// Scope values for Decision.For.
const (
	DecisionForItem    = "item"
	DecisionForProject = "project"
)

// Work records the remediation progress and later scan results for one Plan.
type Work struct {
	Schema     string       `json:"schema"`
	PlanSHA256 string       `json:"plan_sha256"`
	ReadAt     string       `json:"read_at"`
	Items      []WorkItem   `json:"items"`
	Scans      []ScanRecord `json:"scans"`
}

// WorkItem records specifications, owner approval, fixes, finding answers, and
// decisions for one item of the plan.
type WorkItem struct {
	Item      string                    `json:"item"`
	SpecFile  string                    `json:"spec_file"`
	Spec      remediationplan.Request   `json:"spec"`
	Approved  Approval                  `json:"approved"`
	Fixes     []remediationplan.Request `json:"fixes"`
	Answers   []FindingAnswer           `json:"answers"`
	Decisions []Decision                `json:"decisions"`
}

// Approval pins the owner's yes to a specific date and specification SHA-256.
type Approval struct {
	Date       string `json:"date"`
	SpecSHA256 string `json:"spec_sha256"`
}

// IsValid reports whether both approval date and spec SHA-256 are recorded.
func (a Approval) IsValid() bool {
	return a.Date != "" && remediationplan.ValidSHA256(a.SpecSHA256)
}

// FindingAnswer records the disposition of one finding or Review item.
type FindingAnswer struct {
	Finding string `json:"finding"`
	Answer  string `json:"answer"`
	By      string `json:"by"`
	Note    string `json:"note"`
}

// Decision records one owner question and answer for an item or the project.
type Decision struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
	Date     string `json:"date"`
	For      string `json:"for"`
}

// ScanRecord captures the result of one follow-up scan recorded in remediation-work.json.
type ScanRecord struct {
	ReadAt         string       `json:"read_at"`
	Commit         string       `json:"commit"`
	FindingsSHA256 string       `json:"findings_sha256"`
	Whole          bool         `json:"whole"`
	Files          []PlanFile   `json:"files"`
	Merged         []MergedFix  `json:"merged"`
	Found          []string     `json:"found"`
	Missing        []string     `json:"missing"`
	Fewer          []FewerGroup `json:"fewer"`
	Looked         []LookRecord `json:"looked"`
	New            []NewFinding `json:"new"`
}

// MergedFix identifies one merged fix pull request present when a scan ran.
type MergedFix struct {
	Item string `json:"item"`
	Unit string `json:"unit"`
}

// FewerGroup records equal-line findings where a scan found fewer than before.
type FewerGroup struct {
	Findings []string `json:"findings"`
	Found    int      `json:"found"`
}

// LookRecord records the Agent's verification of missing findings for one item.
type LookRecord struct {
	Item       string   `json:"item"`
	StillThere []string `json:"still_there"`
	Note       string   `json:"note"`
}

// NewFinding records a finding reported by a later scan that was not in the plan.
type NewFinding struct {
	Type       string `json:"type"`
	Status     string `json:"status"`
	Item       string `json:"item"`
	Name       string `json:"name"`
	File       string `json:"file"`
	Line       int    `json:"line"`
	CodeSHA256 string `json:"code_sha256"`
}

// EmptyWork returns an initialized, empty Work record bound to planBytes.
func EmptyWork(planBytes []byte, now time.Time) Work {
	return Work{
		Schema:     WorkSchema,
		PlanSHA256: SHA256(planBytes),
		ReadAt:     now.UTC().Format(time.RFC3339),
		Items:      []WorkItem{},
		Scans:      []ScanRecord{},
	}
}

// MarshalWork encodes Work as deterministic, indented JSON.
func MarshalWork(w Work) ([]byte, error) {
	return marshalIndentedJSON(w)
}

// DecodeWork strictly decodes remediation-work.json bytes.
func DecodeWork(data []byte) (Work, error) {
	var w Work
	if err := decodeStrictJSON(data, &w); err != nil {
		return Work{}, err
	}
	if w.Schema != WorkSchema {
		return Work{}, fmt.Errorf("work schema is %q, want %q", w.Schema, WorkSchema)
	}
	if w.Items == nil || w.Scans == nil {
		return Work{}, errors.New("work items or scans list is missing")
	}
	for i, it := range w.Items {
		if it.Fixes == nil || it.Answers == nil || it.Decisions == nil {
			return Work{}, fmt.Errorf("work items[%d] is missing fixes, answers, or decisions list", i)
		}
	}
	for i, s := range w.Scans {
		if s.Files == nil || s.Merged == nil || s.Found == nil || s.Missing == nil || s.Fewer == nil || s.Looked == nil || s.New == nil {
			return Work{}, fmt.Errorf("work scans[%d] is missing a required list field", i)
		}
		for j, fg := range s.Fewer {
			if fg.Findings == nil {
				return Work{}, fmt.Errorf("work scans[%d].fewer[%d] is missing findings list", i, j)
			}
		}
		for j, lr := range s.Looked {
			if lr.StillThere == nil {
				return Work{}, fmt.Errorf("work scans[%d].looked[%d] is missing still_there list", i, j)
			}
		}
	}
	return w, nil
}

// LoadOptionalWork reads remediation-work.json from plansDir when present.
func LoadOptionalWork(plansDir string) (Work, []byte, bool, error) {
	path := filepath.Join(plansDir, WorkFileName)
	data, err := readRegularFile(path)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, os.ErrNotExist) {
		return Work{}, nil, false, nil
	}
	if err != nil {
		return Work{}, nil, false, err
	}
	w, err := DecodeWork(data)
	if err != nil {
		return Work{}, nil, false, err
	}
	return w, data, true, nil
}

// ValidateWork checks all structural and workflow invariants of work against
// plan, planBytes, and optional phases. Every violation is returned as one line.
func ValidateWork(plan Plan, planBytes []byte, phases *Phases, work Work) []string {
	var errs []string
	if work.Schema != WorkSchema {
		errs = append(errs, fmt.Sprintf("work schema is %q, want %q", work.Schema, WorkSchema))
	}
	wantSHA := SHA256(planBytes)
	if !remediationplan.ValidSHA256(work.PlanSHA256) {
		errs = append(errs, "work plan_sha256 is not a lowercase 64-hex SHA-256")
	} else if work.PlanSHA256 != wantSHA {
		errs = append(errs, fmt.Sprintf("work belongs to plan %s, but remediation-plan.json is %s", work.PlanSHA256[:12], wantSHA[:12]))
	}
	if !remediationplan.ValidTime(work.ReadAt) {
		errs = append(errs, "work read_at is not an RFC 3339 timestamp in UTC")
	}

	itemsByID := make(map[string]PlanItem, len(plan.Items))
	findingsByItem := make(map[string]map[string]bool, len(plan.Items))
	allFindings := map[string]string{}
	for _, it := range plan.Items {
		itemsByID[it.ID] = it
		fm := make(map[string]bool, len(it.Findings))
		for _, f := range it.Findings {
			fm[f.ID] = true
			allFindings[f.ID] = it.ID
		}
		findingsByItem[it.ID] = fm
	}
	activeProtections := ActiveProtections(plan, phases)

	seenItems := map[string]bool{}
	takenPRs := map[string]string{}
	for _, wi := range work.Items {
		it, ok := itemsByID[wi.Item]
		if !ok {
			errs = append(errs, fmt.Sprintf("work names unknown item %q", wi.Item))
			continue
		}
		if seenItems[wi.Item] {
			errs = append(errs, fmt.Sprintf("work item %q is given twice", wi.Item))
			continue
		}
		seenItems[wi.Item] = true
		errs = append(errs, validateWorkItem(it, wi, findingsByItem[wi.Item], activeProtections[wi.Item], takenPRs)...)
	}

	for i, s := range work.Scans {
		errs = append(errs, validateScanRecord(i, s, itemsByID, allFindings)...)
	}
	return errs
}

func validateWorkItem(it PlanItem, wi WorkItem, itemFindings map[string]bool, coveringProtections []string, takenPRs map[string]string) []string {
	var errs []string
	prefix := fmt.Sprintf("item %q", wi.Item)

	if wi.Spec.Unit != "spec" {
		errs = append(errs, fmt.Sprintf("%s: specification unit must be \"spec\", got %q", prefix, wi.Spec.Unit))
	}
	if p := wi.Spec.Problem(); p != "" {
		errs = append(errs, fmt.Sprintf("%s, unit \"spec\": %s", prefix, p))
	}
	errs = append(errs, checkUniquePR(prefix, "spec", wi.Spec, takenPRs)...)

	hasApproval := wi.Approved.Date != "" || wi.Approved.SpecSHA256 != ""
	if hasApproval {
		if !validDate(wi.Approved.Date) {
			errs = append(errs, fmt.Sprintf("%s: approved date %q is not YYYY-MM-DD", prefix, wi.Approved.Date))
		}
		if !remediationplan.ValidSHA256(wi.Approved.SpecSHA256) {
			errs = append(errs, fmt.Sprintf("%s: approved spec_sha256 is not a lowercase 64-hex SHA-256", prefix))
		}
	}

	errs = append(errs, validateFixes(prefix, wi, takenPRs)...)
	errs = append(errs, validateAnswers(prefix, it, wi.Answers, itemFindings, coveringProtections)...)
	errs = append(errs, validateDecisions(prefix, wi.Decisions)...)
	return errs
}

func validateFixes(prefix string, wi WorkItem, takenPRs map[string]string) []string {
	var errs []string
	seenUnits := map[string]bool{}
	openBefore := false
	for i, fx := range wi.Fixes {
		wantUnit := "fix-" + strconv.Itoa(i+1)
		if fx.Unit != wantUnit {
			errs = append(errs, fmt.Sprintf("%s: fix %d must have unit %q, got %q", prefix, i+1, wantUnit, fx.Unit))
		}
		if seenUnits[fx.Unit] {
			errs = append(errs, fmt.Sprintf("%s: fix unit %q is given twice", prefix, fx.Unit))
		}
		seenUnits[fx.Unit] = true
		if p := fx.Problem(); p != "" {
			errs = append(errs, fmt.Sprintf("%s, unit %q: %s", prefix, fx.Unit, p))
		}
		errs = append(errs, checkUniquePR(prefix, fx.Unit, fx, takenPRs)...)
		if fx.State == remediationplan.WorkMerged && openBefore {
			errs = append(errs, fmt.Sprintf("%s, unit %q: cannot be merged while an earlier fix is planned, open or ready", prefix, fx.Unit))
		}
		if fx.State == remediationplan.WorkPlanned || fx.State == remediationplan.WorkOpen || fx.State == remediationplan.WorkReady {
			openBefore = true
		}
	}
	return errs
}

func validateAnswers(prefix string, it PlanItem, answers []FindingAnswer, itemFindings map[string]bool, coveringProtections []string) []string {
	var errs []string
	seen := map[string]bool{}
	for _, a := range answers {
		if !itemFindings[a.Finding] {
			errs = append(errs, fmt.Sprintf("%s: answer names unknown finding %q", prefix, a.Finding))
			continue
		}
		if seen[a.Finding] {
			errs = append(errs, fmt.Sprintf("%s: answer for finding %q is given twice", prefix, a.Finding))
			continue
		}
		seen[a.Finding] = true
		switch a.Answer {
		case AnswerRepair:
			if a.By != "" && !slices.Contains(it.StandsOn, a.By) && !slices.Contains(coveringProtections, a.By) {
				errs = append(errs, fmt.Sprintf("%s, finding %q: by %q is neither in stands_on nor an active protection covering this item", prefix, a.Finding, a.By))
			}
		case AnswerNoChange, AnswerNoRepair, AnswerLeftOpen:
			if a.By != "" {
				errs = append(errs, fmt.Sprintf("%s, finding %q: %s answer cannot set by", prefix, a.Finding, a.Answer))
			}
			if !remediationplan.HasVisibleText(a.Note) {
				errs = append(errs, fmt.Sprintf("%s, finding %q: %s requires a note explaining why", prefix, a.Finding, a.Answer))
			}
		default:
			errs = append(errs, fmt.Sprintf("%s, finding %q: unknown answer %q", prefix, a.Finding, a.Answer))
		}
	}
	return errs
}

func validateDecisions(prefix string, decisions []Decision) []string {
	var errs []string
	seen := map[string]bool{}
	for _, d := range decisions {
		if !remediationplan.HasVisibleText(d.Question) {
			errs = append(errs, fmt.Sprintf("%s: decision question cannot be empty", prefix))
			continue
		}
		if seen[d.Question] {
			errs = append(errs, fmt.Sprintf("%s: decision question %q is given twice", prefix, d.Question))
		}
		seen[d.Question] = true
		if d.For != DecisionForItem && d.For != DecisionForProject {
			errs = append(errs, fmt.Sprintf("%s: decision for %q must be \"item\" or \"project\"", prefix, d.For))
		}
		if d.Date != "" && !validDate(d.Date) {
			errs = append(errs, fmt.Sprintf("%s: decision date %q is not YYYY-MM-DD", prefix, d.Date))
		}
	}
	return errs
}

func validateScanRecord(idx int, s ScanRecord, itemsByID map[string]PlanItem, allFindings map[string]string) []string {
	var errs []string
	prefix := fmt.Sprintf("scan %d", idx+1)
	if !remediationplan.ValidTime(s.ReadAt) {
		errs = append(errs, fmt.Sprintf("%s: read_at is not an RFC 3339 timestamp in UTC", prefix))
	}
	if !remediationplan.ValidSHA256(s.FindingsSHA256) {
		errs = append(errs, fmt.Sprintf("%s: findings_sha256 is not a lowercase 64-hex SHA-256", prefix))
	}
	if !s.Whole && len(s.Missing) > 0 {
		errs = append(errs, fmt.Sprintf("%s: limited scan cannot have missing findings", prefix))
	}
	for _, m := range s.Merged {
		if _, ok := itemsByID[m.Item]; !ok {
			errs = append(errs, fmt.Sprintf("%s: merged names unknown item %q", prefix, m.Item))
		}
	}
	seenFound := map[string]bool{}
	for _, fid := range s.Found {
		if _, ok := allFindings[fid]; !ok {
			errs = append(errs, fmt.Sprintf("%s: found names unknown finding %q", prefix, fid))
		} else if seenFound[fid] {
			errs = append(errs, fmt.Sprintf("%s: found names finding %q twice", prefix, fid))
		}
		seenFound[fid] = true
	}
	seenMissing := map[string]bool{}
	for _, fid := range s.Missing {
		if _, ok := allFindings[fid]; !ok {
			errs = append(errs, fmt.Sprintf("%s: missing names unknown finding %q", prefix, fid))
		} else if seenMissing[fid] {
			errs = append(errs, fmt.Sprintf("%s: missing names finding %q twice", prefix, fid))
		}
		seenMissing[fid] = true
	}
	for _, fg := range s.Fewer {
		if len(fg.Findings) < 2 {
			errs = append(errs, fmt.Sprintf("%s: fewer group must have at least 2 findings, got %d", prefix, len(fg.Findings)))
		}
		if fg.Found < 0 || fg.Found >= len(fg.Findings) {
			errs = append(errs, fmt.Sprintf("%s: fewer group has invalid found count %d for %d findings", prefix, fg.Found, len(fg.Findings)))
		}
		seenFG := map[string]bool{}
		for _, fid := range fg.Findings {
			if _, ok := allFindings[fid]; !ok {
				errs = append(errs, fmt.Sprintf("%s: fewer names unknown finding %q", prefix, fid))
			} else if seenFG[fid] {
				errs = append(errs, fmt.Sprintf("%s: fewer group names finding %q twice", prefix, fid))
			}
			seenFG[fid] = true
		}
	}
	seenLookedItems := map[string]bool{}
	for _, lr := range s.Looked {
		if _, ok := itemsByID[lr.Item]; !ok {
			errs = append(errs, fmt.Sprintf("%s: looked names unknown item %q", prefix, lr.Item))
		} else if seenLookedItems[lr.Item] {
			errs = append(errs, fmt.Sprintf("%s: looked names item %q twice", prefix, lr.Item))
		}
		seenLookedItems[lr.Item] = true
		seenStill := map[string]bool{}
		for _, fid := range lr.StillThere {
			if allFindings[fid] != lr.Item {
				errs = append(errs, fmt.Sprintf("%s: looked for %q names finding %q that does not belong to it", prefix, lr.Item, fid))
			} else if seenStill[fid] {
				errs = append(errs, fmt.Sprintf("%s: looked for %q names finding %q twice", prefix, lr.Item, fid))
			}
			seenStill[fid] = true
		}
	}
	return errs
}

func checkUniquePR(prefix, unit string, r remediationplan.Request, taken map[string]string) []string {
	var errs []string
	label := fmt.Sprintf("%s, unit %q", prefix, unit)
	for _, name := range r.Names() {
		if prev, dup := taken[name]; dup {
			errs = append(errs, fmt.Sprintf("%s: another unit (%s) already has its %s", label, prev, name))
			continue
		}
		taken[name] = label
	}
	return errs
}

func validDate(s string) bool {
	if len(s) != len("2006-01-02") || strings.ContainsFunc(s, func(r rune) bool { return (r < '0' || r > '9') && r != '-' }) {
		return false
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}
