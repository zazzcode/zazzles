package comparison

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	auditcli "github.com/zazzcode/zazzles/audit/cli"
)

const algorithm = "audit-compare-1"
const summaryCap = 16 << 10
const detailCap = 64 << 20

var summaryLimitPattern = regexp.MustCompile(`^the reconciled summary is ([0-9]+) bytes, over its 16384-byte cap$`)
var errSummaryOverflow = errors.New("Audit v1 comparison summary exceeds 16 KiB")

// Transitions counts the whole comparison’s observed advisory outcomes.
type Transitions struct {
	Cleared      int `json:"cleared"`
	Remaining    int `json:"remaining"`
	New          int `json:"new"`
	Inconclusive int `json:"inconclusive"`
}

// Coverage records a comparison dimension and Audit’s reasons.
type Coverage struct {
	Project   string   `json:"project"`
	Dimension string   `json:"dimension"`
	Status    string   `json:"status"`
	Reasons   []string `json:"reasons"`
}

// TargetResult binds one expected target to its exact Audit transition.
type TargetResult struct {
	Key     string `json:"key"`
	Outcome string `json:"outcome"`
	RowID   string `json:"row_id"`
}

type objectiveVerdict struct {
	Kind        string         `json:"kind"`
	Result      string         `json:"result"`
	Reasons     []string       `json:"reasons"`
	Targets     []TargetResult `json:"targets"`
	Regressions int            `json:"regressions"`
	Collateral  int            `json:"collateral"`
}

// binding says whether Audit proved that both captures describe one project lineage.
type binding struct {
	Status           string   `json:"status"`
	Reasons          []string `json:"reasons"`
	BeforeProvenance string   `json:"before_provenance"`
	AfterProvenance  string   `json:"after_provenance"`
	BeforeDowngrades []string `json:"before_downgrades"`
	AfterDowngrades  []string `json:"after_downgrades"`
}

type summary struct {
	Schema        string     `json:"schema"`
	Kind          string     `json:"kind"`
	Algorithm     string     `json:"algorithm"`
	BeforeID      string     `json:"before_id"`
	AfterID       string     `json:"after_id"`
	ObjectiveID   string     `json:"objective_id"`
	ComparisonID  string     `json:"comparison_id"`
	Status        string     `json:"status"`
	StatusReasons []string   `json:"status_reasons"`
	Binding       binding    `json:"binding"`
	Coverage      []Coverage `json:"coverage"`
	Counts        struct {
		Transitions struct {
			Whole    *Transitions `json:"whole"`
			Selected *Transitions `json:"selected"`
		} `json:"advisory_transitions"`
	} `json:"counts"`
	Verdict  *objectiveVerdict `json:"objective_result"`
	Projects []struct {
		Project string `json:"project"`
		Rows    int    `json:"rows"`
	} `json:"projects"`
	ProjectsOmitted int    `json:"projects_omitted"`
	DetailCount     int    `json:"detail_count"`
	DetailSHA256    string `json:"detail_sha256"`
}

type detailRow struct {
	Schema      string   `json:"schema"`
	Kind        string   `json:"kind"`
	ID          string   `json:"id"`
	Project     project  `json:"project"`
	Precision   string   `json:"precision"`
	Association string   `json:"association"`
	Keys        []string `json:"objective_keys"`
	Outcome     string   `json:"outcome"`
	MatchBasis  string   `json:"match_basis"`
	Subject     string   `json:"subject"`
	Reasons     []string `json:"reasons"`
	Before      struct {
		Present bool   `json:"present"`
		Value   string `json:"value"`
		Units   []struct {
			ID      string `json:"id"`
			Version string `json:"version"`
		} `json:"units"`
	} `json:"before"`
	After struct {
		Present  bool        `json:"present"`
		Value    string      `json:"value"`
		Units    []afterUnit `json:"units"`
		Affected []string    `json:"affected"`
	} `json:"after"`
	Advisory *struct {
		Key    string       `json:"key"`
		Before *advisoryIDs `json:"before"`
		After  *advisoryIDs `json:"after"`
	} `json:"advisory"`
	Refs []struct {
		Side   string `json:"side"`
		File   string `json:"file"`
		SHA256 string `json:"sha256"`
		Key    string `json:"key"`
	} `json:"refs"`
}

type advisoryIDs struct {
	IDs []string `json:"ids"`
}

type afterUnit struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Version  string `json:"version"`
	Location string `json:"location"`
	Scope    string `json:"scope"`
}

type parsedStream struct {
	summary          summary
	wholeDigest      string
	holds            []string
	clearRows        []string
	afterTransitions map[afterCopy][]afterTransition
	undecided        undecided
}

func runPublic(before, after, objective string) ([]byte, error) {
	args := []string{"compare", "--before", before, "--after", after, "--format", "jsonl"}
	if objective != "" {
		args = append(args, "--objective", objective)
	}
	var stdout, stderr bytes.Buffer
	exit := auditcli.Run(args, auditcli.Env{}, &stdout, &stderr)
	if exit == 0 && stderr.Len() == 0 {
		return stdout.Bytes(), nil
	}
	var failure struct {
		Error   string `json:"error"`
		Message string `json:"message"`
	}
	if exit == 3 && stdout.Len() == 0 && json.Unmarshal(stderr.Bytes(), &failure) == nil && failure.Error == "comparison_limit" {
		if m := summaryLimitPattern.FindStringSubmatch(failure.Message); m != nil {
			if size, err := strconv.Atoi(m[1]); err == nil && size > summaryCap {
				return nil, errSummaryOverflow
			}
		}
	}
	return nil, fmt.Errorf("public Audit comparison exited %d: %s", exit, strings.TrimSpace(stderr.String()))
}

func parseStream(data, canonical []byte, o *objective, beforeID, afterID string, snapshots [2]snapshot) (parsedStream, error) {
	var p parsedStream
	header, details, ok := bytes.Cut(data, []byte{'\n'})
	if !ok || len(header) > summaryCap || len(details) > detailCap {
		return p, errors.New("invalid comparison stream bounds")
	}
	s := &p.summary
	if err := uniqueJSON(json.NewDecoder(bytes.NewReader(header)), 0); err != nil {
		return p, fmt.Errorf("invalid Audit summary: %w", err)
	}
	if err := json.Unmarshal(header, s); err != nil {
		return p, err
	}
	if s.Schema != comparisonSchema || s.Algorithm != algorithm || s.Kind != "summary" ||
		!validID(s.BeforeID, "s-") || !validID(s.AfterID, "s-") || !validID(s.ComparisonID, "x-") ||
		(beforeID != "" && s.BeforeID != beforeID) || (afterID != "" && s.AfterID != afterID) {
		return p, errors.New("Audit comparison side identity or schema changed")
	}
	if s.Status != "complete" && s.Status != "partial" && s.Status != "incomparable" {
		return p, errors.New("unknown Audit comparison status")
	}
	coverage, err := coverageIdentity(s.Coverage)
	if err != nil {
		return p, err
	}
	if s.DetailCount < 0 || s.DetailCount > 100_000 || sum(details) != s.DetailSHA256 {
		return p, errors.New("Audit detail count or SHA-256 is invalid")
	}
	if o == nil {
		if s.ObjectiveID != "" || s.Verdict != nil {
			return p, errors.New("descriptive comparison unexpectedly contains an objective")
		}
		canonical = []byte(comparisonSchema + " whole-scope")
	} else if s.ObjectiveID != "o-"+framedHash(comparisonSchema+" objective", canonical) || s.Verdict == nil || s.Verdict.Kind != "bounded" {
		return p, errors.New("Audit objective identity or kind changed")
	}
	check := rowCheck{
		rows: map[string]detailRow{}, expected: map[string]target{}, keys: map[string][]string{},
		projectRows: map[string]int{}, snapshots: snapshots,
	}
	if o != nil {
		for _, t := range o.Targets {
			check.expected[t.key()] = t
		}
	}
	for len(details) != 0 {
		var line []byte
		line, details, ok = bytes.Cut(details, []byte{'\n'})
		if !ok {
			return p, errors.New("unterminated Audit detail row")
		}
		if err := check.add(line); err != nil {
			return p, err
		}
	}
	if err := check.finish(s, canonical); err != nil {
		return p, err
	}
	p.holds = check.holds
	p.clearRows = check.clearRows
	if o != nil {
		p.afterTransitions = check.currentTransitions()
		p.undecided = check.undecidedRows()
	}
	// Each child projects different keys. Every other detail field remains comparable.
	whole, err := canonicalJSON(struct {
		Status   string
		Reasons  []string
		Binding  any
		Rows     []string
		Counts   Transitions
		Coverage []string
	}{s.Status, s.StatusReasons, s.Binding, check.wholeRows, check.whole, coverage})
	if err != nil {
		return p, err
	}
	p.wholeDigest = sum(whole)
	return p, nil
}

func coverageIdentity(coverage []Coverage) ([]string, error) {
	seen := map[string]bool{}
	var outcomes []string
	for _, c := range coverage {
		if c.Project != "*" || c.Dimension == "" || seen[c.Dimension] {
			return nil, errors.New("invalid or duplicate whole-project Audit coverage dimension")
		}
		switch c.Status {
		case "complete", "partial", "changed", "unavailable":
		default:
			return nil, fmt.Errorf("unknown Audit coverage status %q", c.Status)
		}
		seen[c.Dimension] = true
		outcomes = append(outcomes, c.Dimension+"="+c.Status)
	}
	slices.Sort(outcomes)
	return outcomes, nil
}

type rowCheck struct {
	rows        map[string]detailRow
	expected    map[string]target
	keys        map[string][]string
	projectRows map[string]int
	snapshots   [2]snapshot
	rawRows     []string
	wholeRows   []string
	whole       Transitions
	selected    Transitions
	collateral  int
	clearRows   []string
	holds       []string
}

func (c *rowCheck) add(line []byte) error {
	if len(line) == 0 || len(line) > 1<<20 {
		return errors.New("invalid Audit detail row size")
	}
	var row detailRow
	if err := uniqueJSON(json.NewDecoder(bytes.NewReader(line)), 0); err != nil {
		return fmt.Errorf("invalid Audit detail row: %w", err)
	}
	if err := json.Unmarshal(line, &row); err != nil {
		return err
	}
	if row.Schema != comparisonSchema || !validID(row.ID, "r-") || c.rows[row.ID].ID != "" {
		return fmt.Errorf("foreign, invalid, or duplicate Audit detail row %q", row.ID)
	}
	switch row.Kind {
	case "advisory", "movement", "scope", "policy", "source", "coverage":
	default:
		return fmt.Errorf("unknown Audit detail kind %q", row.Kind)
	}
	for _, ref := range row.Refs {
		var side int
		switch ref.Side {
		case "before":
		case "after":
			side = 1
		default:
			return fmt.Errorf("invalid side in Audit detail row %s", row.ID)
		}
		if !safePath(ref.File) || !validDigest(ref.SHA256) || c.snapshots[side].digests[ref.File] != ref.SHA256 || ref.Key == "" {
			return fmt.Errorf("invalid evidence reference %q in Audit detail row %s", ref.File, row.ID)
		}
	}
	c.rows[row.ID] = row
	if row.Project.Ecosystem != "" {
		c.projectRows[projectKey(row.Project.Dir, row.Project.Ecosystem)]++
	}
	c.rawRows = append(c.rawRows, sum(line))
	var whole map[string]json.RawMessage
	if err := json.Unmarshal(line, &whole); err != nil {
		return err
	}
	delete(whole, "association")
	delete(whole, "objective_keys")
	encoded, err := canonicalJSON(whole)
	if err != nil {
		return err
	}
	c.wholeRows = append(c.wholeRows, sum(encoded))

	switch row.Kind {
	case "advisory":
		if err := c.addAdvisory(row); err != nil {
			return err
		}
	case "movement":
		if row.Association == "collateral" {
			c.collateral++
		}
		if row.Precision == "inconclusive" && !capturedDependencyInputChange(row) {
			c.holds = append(c.holds, "movement_inconclusive:"+row.ID)
		}
	case "scope", "policy", "source":
		c.holds = append(c.holds, row.Kind+"_change:"+row.ID)
	}
	return nil
}

// Audit marks captured input changes as inconclusive precision because they are neither
// copy nor record rows. The digest change itself is proven for these dependency inputs.
func capturedDependencyInputChange(row detailRow) bool {
	_, role, _ := strings.Cut(row.Subject, "|")
	return strings.HasPrefix(row.Subject, "input:") &&
		(role == "root_manifest" || role == "member_manifest" || role == "lock") &&
		slices.Equal(row.Reasons, []string{"input_changed"}) && row.Before.Present &&
		row.After.Present && row.Before.Value != row.After.Value && validDigest(row.Before.Value) && validDigest(row.After.Value)
}

func (c *rowCheck) addAdvisory(row detailRow) error {
	if row.Advisory == nil {
		return fmt.Errorf("missing advisory for detail row %s", row.ID)
	}
	if err := c.whole.add(row.Outcome); err != nil {
		return err
	}
	if row.Outcome == "cleared" {
		c.clearRows = append(c.clearRows, row.ID)
	}
	if row.Association == "objective" {
		if len(row.Keys) == 0 {
			return fmt.Errorf("objective advisory row %s has no target keys", row.ID)
		}
		if err := c.selected.add(row.Outcome); err != nil {
			return err
		}
	} else if len(row.Keys) != 0 {
		return fmt.Errorf("non-objective row %s has target keys", row.ID)
	}
	for _, key := range row.Keys {
		t, ok := c.expected[key]
		if !ok || !row.namesTarget(t) || slices.Contains(c.keys[key], row.ID) {
			return fmt.Errorf("foreign, mismatched, or repeated target %q in row %s", key, row.ID)
		}
		c.keys[key] = append(c.keys[key], row.ID)
	}
	return nil
}

func (t *Transitions) add(outcome string) error {
	switch outcome {
	case "cleared":
		t.Cleared++
	case "remaining":
		t.Remaining++
	case "new":
		t.New++
	case "inconclusive":
		t.Inconclusive++
	default:
		return fmt.Errorf("unknown Audit advisory outcome %q", outcome)
	}
	return nil
}

func (r detailRow) namesTarget(t target) bool {
	if r.Project.Dir != t.Dir || r.Project.Ecosystem != t.Ecosystem || r.Advisory.Before == nil || !r.Before.Present {
		return false
	}
	if r.Outcome == "cleared" && (r.Precision != t.Unit || len(r.Refs) == 0) {
		return false
	}
	if !namesAdvisory(r.Advisory.Before.IDs, t.Ecosystem, r.Subject, t.Advisory) {
		return false
	}
	for _, unit := range r.Before.Units {
		if unit.ID == t.ID {
			return true
		}
	}
	return false
}

func namesAdvisory(ids []string, ecosystem, name, advisory string) bool {
	return slices.ContainsFunc(ids, func(id string) bool {
		return advisory == id || advisory == id+"@"+ecosystem+"/"+name
	})
}

// currentTransitions uses the after side's facts and canonical affected set: a copy
// can appear in a cleared row, and advisory aliases can span both sides of a pair.
func (c *rowCheck) currentTransitions() map[afterCopy][]afterTransition {
	indexed := map[afterCopy][]afterTransition{}
	for _, row := range c.rows {
		if row.Kind != "advisory" || row.Outcome == "cleared" || !row.After.Present || row.Advisory.After == nil ||
			row.Advisory.Key == "" || !slices.Contains(row.After.Affected, row.Advisory.Key) {
			continue
		}
		project := projectKey(row.Project.Dir, row.Project.Ecosystem)
		transition := afterTransition{CurrentTransition: CurrentTransition{
			Outcome: row.Outcome, RowID: row.ID, AdvisoryKey: row.Advisory.Key, MatchBasis: row.MatchBasis, Reasons: row.Reasons,
		}, advisoryIDs: row.Advisory.After.IDs}
		for _, unit := range row.After.Units {
			if !strings.HasPrefix(unit.ID, "c-") || !row.referencesAfterCopy(project, c.snapshots[1].findings, unit) {
				continue
			}
			copyIdentity := afterCopy{project, unit.ID, unit.Name, unit.Version, unit.Location, unit.Scope}
			indexed[copyIdentity] = append(indexed[copyIdentity], transition)
		}
	}
	return indexed
}

func (r detailRow) referencesAfterCopy(project, findings string, unit afterUnit) bool {
	recordKey := "projects/" + project + "/libraries/" + unit.Name + "@" + unit.Version
	for _, ref := range r.Refs {
		if ref.Side == "after" && ref.File == findings && ref.Key == recordKey {
			return true
		}
	}
	return false
}

func (c *rowCheck) finish(s *summary, canonical []byte) error {
	if len(c.rows) != s.DetailCount || s.Counts.Transitions.Whole == nil || c.whole != *s.Counts.Transitions.Whole {
		return errors.New("whole-project Audit detail count or outcomes changed")
	}
	projectSeen := map[string]bool{}
	for _, p := range s.Projects {
		if projectSeen[p.Project] || p.Rows != c.projectRows[p.Project] {
			return fmt.Errorf("invalid row count for Audit project %s", p.Project)
		}
		projectSeen[p.Project] = true
	}
	if s.ProjectsOmitted < 0 ||
		(s.ProjectsOmitted == 0 && len(projectSeen) < len(c.projectRows)) ||
		(s.ProjectsOmitted > 0 && (len(projectSeen) != 0 || s.ProjectsOmitted < len(c.projectRows))) {
		return errors.New("Audit project summary omitted detail")
	}
	slices.Sort(c.rawRows)
	parts := [][]byte{[]byte("1"), []byte(algorithm), []byte(s.BeforeID), []byte(s.AfterID), canonical}
	for _, digest := range c.rawRows {
		parts = append(parts, []byte(digest))
	}
	if "x-"+framedHash(comparisonSchema+" comparison", parts...) != s.ComparisonID {
		return errors.New("Audit comparison identity disagrees with detail")
	}
	if s.Verdict == nil {
		return nil
	}
	v := s.Verdict
	if len(v.Targets) != len(c.expected) || v.Regressions != c.whole.New || v.Collateral != c.collateral ||
		(s.Counts.Transitions.Selected != nil && *s.Counts.Transitions.Selected != c.selected) {
		return errors.New("Audit verdict disagrees with exact targets or transitions")
	}
	seen := map[string]bool{}
	for _, t := range v.Targets {
		if seen[t.Key] || !slices.Contains(c.keys[t.Key], t.RowID) || c.rows[t.RowID].Outcome != t.Outcome {
			return fmt.Errorf("missing, duplicate or inconsistent verdict row for %s", t.Key)
		}
		seen[t.Key] = true
		for _, id := range c.keys[t.Key] {
			if c.rows[id].Outcome != t.Outcome {
				return fmt.Errorf("conflicting Audit outcomes for %s", t.Key)
			}
		}
	}
	return nil
}
