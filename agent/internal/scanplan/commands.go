package scanplan

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
)

// ShowOptions configures Show.
type ShowOptions struct {
	TargetDir string
	PlansDir  string
	Phase     string // "", "next", or positive integer string
	Item      string
}

// ShowHeader is the first JSON line emitted by remediate scan-plan show.
type ShowHeader struct {
	Kind         string `json:"kind"`
	PlanSHA256   string `json:"plan_sha256"`
	PhasesSHA256 string `json:"phases_sha256"`
	WorkSHA256   string `json:"work_sha256"`
}

// ShowFinding is one finding entry emitted inside ShowItem when --item is set.
type ShowFinding struct {
	ID         string `json:"id"`
	Type       string `json:"type"`
	Status     string `json:"status"`
	Strategy   string `json:"strategy"`
	File       string `json:"file"`
	Line       int    `json:"line"`
	Function   string `json:"function"`
	CodeSHA256 string `json:"code_sha256"`
	Settled    string `json:"settled,omitempty"`
	Carried    bool   `json:"carried,omitempty"`
}

// ShowItem is one JSON line emitted by remediate scan-plan show.
type ShowItem struct {
	Kind         string        `json:"kind"`
	ID           string        `json:"id"`
	Number       int           `json:"number"`
	ItemKind     string        `json:"item_kind"`
	Part         string        `json:"part"`
	Name         string        `json:"name"`
	Phase        int           `json:"phase"`
	StandsOn     []string      `json:"stands_on"`
	SameFunction []string      `json:"same_function"`
	Covers       []string      `json:"covers"`
	State        string        `json:"state"`
	Work         *WorkItem     `json:"work,omitempty"`
	Findings     []ShowFinding `json:"findings,omitempty"`
}

// ShowResult holds the header and filtered item lines for Show.
type ShowResult struct {
	Header ShowHeader
	Items  []ShowItem
}

type loadedPlanSet struct {
	plansDir  string
	plan      Plan
	planBytes []byte
	phases    *Phases
	phasesSHA string
	work      Work
	workSHA   string
	hasWork   bool
}

func loadValidatedPlanSet(targetDir, plansDirFlag string) (loadedPlanSet, error) {
	plansDir, err := ResolvePlansFolder(targetDir, plansDirFlag)
	if err != nil {
		return loadedPlanSet{}, err
	}
	plan, planBytes, err := LoadPlan(plansDir)
	if err != nil {
		return loadedPlanSet{}, err
	}
	out := loadedPlanSet{plansDir: plansDir, plan: plan, planBytes: planBytes}
	if ph, phBytes, ok, err := LoadOptionalPhases(plansDir); err != nil {
		return loadedPlanSet{}, &RefusalError{Lines: []string{err.Error()}}
	} else if ok {
		if errs := CheckPhases(plan, planBytes, ph); len(errs) > 0 {
			return loadedPlanSet{}, &RefusalError{Lines: errs}
		}
		out.phases = &ph
		out.phasesSHA = SHA256(phBytes)
	}
	if w, wBytes, ok, err := LoadOptionalWork(plansDir); err != nil {
		return loadedPlanSet{}, &RefusalError{Lines: []string{err.Error()}}
	} else if ok {
		if errs := ValidateWork(plan, planBytes, out.phases, w); len(errs) > 0 {
			return loadedPlanSet{}, &RefusalError{Lines: errs}
		}
		out.work = w
		out.workSHA = SHA256(wBytes)
		out.hasWork = true
	}
	return out, nil
}

// Show loads plan, optional phases, and optional work, computes item states,
// and returns the filtered JSON lines in phase order.
func Show(opts ShowOptions) (ShowResult, error) {
	loaded, err := loadValidatedPlanSet(opts.TargetDir, opts.PlansDir)
	if err != nil {
		return ShowResult{}, err
	}
	st := ComputeState(loaded.plan, loaded.phases, loaded.work)
	phaseByItem := PhaseByItem(loaded.phases)
	activeProtections := ActiveProtections(loaded.plan, loaded.phases)
	workByItem := map[string]*WorkItem{}
	for i := range loaded.work.Items {
		wi := loaded.work.Items[i]
		workByItem[wi.Item] = &wi
	}

	filterPhase, err := resolvePhaseFilter(opts.Phase, loaded.plan, phaseByItem, st.ItemState)
	if err != nil {
		return ShowResult{}, err
	}

	if opts.Item != "" {
		if _, ok := findPlanItem(loaded.plan, opts.Item); !ok {
			return ShowResult{}, &RefusalError{Lines: []string{fmt.Sprintf("unknown item %q", opts.Item)}}
		}
	}

	var rows []ShowItem
	for _, it := range orderItemsByPhase(loaded.plan.Items, phaseByItem) {
		ph := phaseByItem[it.ID]
		if opts.Item != "" && it.ID != opts.Item {
			continue
		}
		if opts.Phase != "" && (filterPhase == 0 || ph != filterPhase) {
			continue
		}
		rows = append(rows, buildShowItem(it, ph, activeProtections[it.ID], st, workByItem[it.ID], opts.Item != ""))
	}
	return ShowResult{
		Header: ShowHeader{
			Kind:         "plan",
			PlanSHA256:   SHA256(loaded.planBytes),
			PhasesSHA256: loaded.phasesSHA,
			WorkSHA256:   loaded.workSHA,
		},
		Items: rows,
	}, nil
}

func resolvePhaseFilter(phaseFlag string, plan Plan, phaseByItem map[string]int, itemState map[string]string) (int, error) {
	if phaseFlag == "" {
		return 0, nil
	}
	if phaseFlag == "next" {
		return nextOpenPhase(plan, phaseByItem, itemState), nil
	}
	n, err := strconv.Atoi(phaseFlag)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("invalid --phase %q: expected \"next\" or a positive integer", phaseFlag)
	}
	return n, nil
}

func buildShowItem(it PlanItem, phase int, covering []string, st PlanState, wi *WorkItem, includeFindings bool) ShowItem {
	standsOn := slices.Clone(it.StandsOn)
	for _, prot := range covering {
		if !slices.Contains(standsOn, prot) {
			standsOn = append(standsOn, prot)
		}
	}
	slices.Sort(standsOn)
	row := ShowItem{
		Kind:         "item",
		ID:           it.ID,
		Number:       it.Number,
		ItemKind:     it.Kind,
		Part:         it.Part,
		Name:         it.Name,
		Phase:        phase,
		StandsOn:     nonNilSlice(standsOn),
		SameFunction: nonNilSlice(it.SameFunction),
		Covers:       nonNilSlice(it.Covers),
		State:        st.ItemState[it.ID],
		Work:         wi,
	}
	if includeFindings {
		row.Findings = make([]ShowFinding, len(it.Findings))
		for i, f := range it.Findings {
			row.Findings[i] = ShowFinding{
				ID:         f.ID,
				Type:       f.Type,
				Status:     f.Status,
				Strategy:   f.Strategy,
				File:       f.File,
				Line:       f.Line,
				Function:   f.Function,
				CodeSHA256: f.CodeSHA256,
				Settled:    st.FindingSettlement[f.ID],
				Carried:    f.Carried,
			}
		}
	}
	return row
}

func nextOpenPhase(plan Plan, phaseByItem map[string]int, itemState map[string]string) int {
	best := 0
	for _, it := range plan.Items {
		ph := phaseByItem[it.ID]
		if ph < 1 {
			continue
		}
		s := itemState[it.ID]
		if s == StateDone || s == StateLeftOpen {
			continue
		}
		if best == 0 || ph < best {
			best = ph
		}
	}
	return best
}

func orderItemsByPhase(items []PlanItem, phaseByItem map[string]int) []PlanItem {
	out := slices.Clone(items)
	slices.SortStableFunc(out, func(a, b PlanItem) int {
		pa, pb := phaseByItem[a.ID], phaseByItem[b.ID]
		if pa == 0 {
			pa = 1 << 30
		}
		if pb == 0 {
			pb = 1 << 30
		}
		return cmp.Or(cmp.Compare(pa, pb), cmp.Compare(a.Number, b.Number))
	})
	return out
}

// CheckOptions configures Check.
type CheckOptions struct {
	TargetDir string
	PlansDir  string
	SourceDir string
}

// CheckResult reports validation and optional source/spec drift findings.
type CheckResult struct {
	Kind          string   `json:"kind"`
	OK            bool     `json:"ok"`
	PlanSHA256    string   `json:"plan_sha256"`
	Unphased      []string `json:"unphased"`
	ChangedSource []string `json:"changed_source"`
	NoDigest      []string `json:"no_digest"`
	ChangedSpec   []string `json:"changed_spec"`
	NotHere       []string `json:"not_here"`
	Errors        []string `json:"errors"`
}

// Check verifies plan, phases, and work consistency, plus optional --source
// file-digest and post-approval specification drift checks.
func Check(opts CheckOptions) (CheckResult, error) {
	plansDir, err := ResolvePlansFolder(opts.TargetDir, opts.PlansDir)
	if err != nil {
		return CheckResult{}, err
	}
	plan, planBytes, err := LoadPlan(plansDir)
	if err != nil {
		return CheckResult{}, err
	}

	res := CheckResult{
		Kind:          "check",
		PlanSHA256:    SHA256(planBytes),
		Unphased:      []string{},
		ChangedSource: []string{},
		NoDigest:      []string{},
		ChangedSpec:   []string{},
		NotHere:       []string{},
		Errors:        []string{},
	}

	var phasesPtr *Phases
	if ph, _, ok, err := LoadOptionalPhases(plansDir); err != nil {
		res.Errors = append(res.Errors, err.Error())
	} else if ok {
		res.Errors = append(res.Errors, CheckPhases(plan, planBytes, ph)...)
		phasesPtr = &ph
	}

	var work Work
	hasWork := false
	if w, _, ok, err := LoadOptionalWork(plansDir); err != nil {
		res.Errors = append(res.Errors, err.Error())
	} else if ok {
		res.Errors = append(res.Errors, ValidateWork(plan, planBytes, phasesPtr, w)...)
		work = w
		hasWork = true
	}

	res.Unphased = nonNilSlice(UnphasedItems(plan, phasesPtr))

	if opts.SourceDir != "" {
		if err := checkSource(plan, work, hasWork, opts.SourceDir, &res); err != nil {
			return CheckResult{}, err
		}
	}

	res.OK = len(res.Errors) == 0
	if !res.OK {
		return res, &RefusalError{Lines: res.Errors}
	}
	return res, nil
}

func checkSource(plan Plan, work Work, hasWork bool, sourceDir string, res *CheckResult) error {
	absSource, err := canonicalDir(sourceDir)
	if err != nil {
		return fmt.Errorf("cannot resolve --source directory: %w", err)
	}
	root, err := os.OpenRoot(absSource)
	if err != nil {
		return fmt.Errorf("cannot open --source directory: %w", err)
	}
	defer root.Close()

	digests := latestRecordedDigests(plan, work, hasWork)
	changedSet := map[string]bool{}
	noDigestSet := map[string]bool{}
	for _, it := range plan.Items {
		for _, f := range it.Findings {
			if f.File == "" {
				continue
			}
			want := digests[f.File]
			if want == "" {
				noDigestSet[it.ID] = true
				continue
			}
			data, err := readRootRegular(root, filepath.FromSlash(f.File))
			if err != nil || SHA256(data) != want {
				changedSet[it.ID] = true
			}
		}
	}
	res.ChangedSource = sortedKeys(changedSet)
	res.NoDigest = sortedKeys(noDigestSet)

	if hasWork {
		checkApprovedSpecs(root, work.Items, res)
	}
	return nil
}

func latestRecordedDigests(plan Plan, work Work, hasWork bool) map[string]string {
	digests := make(map[string]string, len(plan.Files))
	for _, f := range plan.Files {
		digests[f.Path] = f.SHA256
	}
	if hasWork {
		for _, s := range work.Scans {
			for _, f := range s.Files {
				if f.Path != "" {
					digests[f.Path] = f.SHA256
				}
			}
		}
	}
	return digests
}

func checkApprovedSpecs(root *os.Root, items []WorkItem, res *CheckResult) {
	changedSpecSet := map[string]bool{}
	notHereSet := map[string]bool{}
	for _, wi := range items {
		if !wi.Approved.IsValid() || wi.SpecFile == "" {
			continue
		}
		rel := filepath.FromSlash(wi.SpecFile)
		if !filepath.IsLocal(rel) {
			notHereSet[wi.Item] = true
			continue
		}
		data, err := readRootRegular(root, rel)
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, os.ErrNotExist) {
			notHereSet[wi.Item] = true
			continue
		}
		if err != nil || SHA256(data) != wi.Approved.SpecSHA256 {
			changedSpecSet[wi.Item] = true
		}
	}
	res.ChangedSpec = sortedKeys(changedSpecSet)
	res.NotHere = sortedKeys(notHereSet)
}

func readRootRegular(root *os.Root, rel string) ([]byte, error) {
	info, err := root.Lstat(rel)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("%s is a symlink", rel)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", rel)
	}
	return root.ReadFile(rel)
}
