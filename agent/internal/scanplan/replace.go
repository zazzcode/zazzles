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
	"strings"
	"time"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// MakeReplace replaces an existing plan with a new scan, archiving the previous
// plan, phases, and work file together under done/YYYY-MM-DD/ and carrying over
// any findings that the new scan missed while neither gone nor settled.
func MakeReplace(opts MakeOptions, now time.Time) (MakeResult, error) {
	if opts.FindingsPath == "" {
		return MakeResult{}, errors.New("--findings FILE is required")
	}
	target := opts.TargetDir
	if target == "" {
		target = "."
	}
	appName := opts.Name
	if appName == "" {
		absTarget, err := filepath.Abs(filepath.Clean(target))
		if err != nil {
			return MakeResult{}, fmt.Errorf("cannot resolve target directory: %w", err)
		}
		appName = filepath.Base(absTarget)
	}
	loaded, err := loadValidatedPlanSet(target, opts.PlansDir)
	if err != nil {
		return MakeResult{}, err
	}
	if err := refuseOpenFixes(loaded.work, loaded.hasWork); err != nil {
		return MakeResult{}, err
	}

	src, err := codescan.LoadPlanSource(opts.FindingsPath)
	if err != nil {
		return MakeResult{}, err
	}
	newPlan, err := Build(src, appName)
	if err != nil {
		return MakeResult{}, err
	}

	carriedPlan := carryMissingFindings(loaded.plan, loaded.phases, loaded.work, newPlan)
	data, err := MarshalPlan(carriedPlan)
	if err != nil {
		return MakeResult{}, err
	}
	if err := archivePlanFiles(loaded.plansDir, loaded.phases != nil, loaded.hasWork, now); err != nil {
		return MakeResult{}, err
	}

	planPath := filepath.Join(loaded.plansDir, PlanFileName)
	if err := writeAtomicReplace(planPath, data); err != nil {
		return MakeResult{}, err
	}
	return summarizePlan(planPath, data, carriedPlan), nil
}

func refuseOpenFixes(work Work, hasWork bool) error {
	if !hasWork {
		return nil
	}
	var openFixes []string
	for _, wi := range work.Items {
		for _, fx := range wi.Fixes {
			if isPendingState(fx.State) {
				openFixes = append(openFixes, fmt.Sprintf("cannot replace plan while %s %s is %s", wi.Item, fx.Unit, fx.State))
			}
		}
	}
	if len(openFixes) > 0 {
		return &RefusalError{Lines: openFixes}
	}
	return nil
}

func archivePlanFiles(plansDir string, hasPhases, hasWork bool, now time.Time) error {
	archiveDir, err := chooseArchiveDir(filepath.Join(plansDir, "done"), now.UTC().Format("2006-01-02"))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(archiveDir, 0o755); err != nil {
		return err
	}
	filesToMove := []string{PlanFileName}
	if hasPhases {
		filesToMove = append(filesToMove, PhasesFileName)
	}
	if hasWork {
		filesToMove = append(filesToMove, WorkFileName)
	}
	for _, name := range filesToMove {
		if err := os.Rename(filepath.Join(plansDir, name), filepath.Join(archiveDir, name)); err != nil {
			return fmt.Errorf("cannot archive %s: %w", name, err)
		}
	}
	return nil
}

func chooseArchiveDir(doneRoot, day string) (string, error) {
	candidate := filepath.Join(doneRoot, day)
	for n := 1; ; n++ {
		if n > 1 {
			candidate = filepath.Join(doneRoot, fmt.Sprintf("%s-%d", day, n))
		}
		_, err := os.Lstat(candidate)
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, os.ErrNotExist) {
			return candidate, nil
		}
		if err != nil {
			return "", err
		}
	}
}

type findingPlace struct {
	typ        string
	file       string
	codeSHA256 string
	entryName  string
}

func placeOf(itemKind, itemName string, f PlanFinding) findingPlace {
	ep := ""
	if itemKind == KindEntry {
		ep = itemName
	}
	return findingPlace{typ: f.Type, file: f.File, codeSHA256: f.CodeSHA256, entryName: ep}
}

func carryMissingFindings(oldPlan Plan, phases *Phases, oldWork Work, newPlan Plan) Plan {
	st := ComputeState(oldPlan, phases, oldWork)
	newCounts, newItemIdx, maxF, maxR := indexNewPlan(newPlan)

	oldFiles := fileDigestMap(oldPlan.Files)
	newFiles := fileDigestMap(newPlan.Files)
	usedNew := map[findingPlace]int{}

	for _, oldIt := range oldPlan.Items {
		if oldIt.Kind == KindProtection {
			continue
		}
		var toCarry []PlanFinding
		for _, f := range oldIt.Findings {
			if st.Gone[f.ID] || st.FindingSettlement[f.ID] != "" {
				continue
			}
			pl := placeOf(oldIt.Kind, oldIt.Name, f)
			if usedNew[pl] < newCounts[pl] {
				usedNew[pl]++
				continue
			}
			cp := carryFinding(f, &maxF, &maxR)
			toCarry = append(toCarry, cp)
			if cp.File != "" {
				if _, exists := newFiles[cp.File]; !exists {
					newFiles[cp.File] = oldFiles[cp.File]
				}
			}
		}
		if len(toCarry) == 0 {
			continue
		}
		appendCarriedItem(&newPlan, oldIt, toCarry, newItemIdx)
	}

	newPlan.Files = sortedPlanFiles(newFiles)
	syncCarriedPartsAndEntries(oldPlan, &newPlan)
	return newPlan
}

func syncCarriedPartsAndEntries(oldPlan Plan, newPlan *Plan) {
	oldPartByID := map[string]PlanPart{}
	for _, p := range oldPlan.Parts {
		oldPartByID[p.ID] = p
	}
	partPresent := map[string]bool{}
	for _, p := range newPlan.Parts {
		partPresent[p.ID] = true
	}
	ensurePart := func(partID string) {
		if partPresent[partID] {
			return
		}
		if p, ok := oldPartByID[partID]; ok {
			newPlan.Parts = append(newPlan.Parts, p)
			partPresent[partID] = true
		}
	}
	for _, it := range newPlan.Items {
		ensurePart(it.Part)
	}

	// Update or add entry_points for every carried finding using each entry point's
	// own Part and Kind from oldPlan.EntryPoints (not it.Part, which differs for cross-part shared functions).
	type epKey struct{ part, name string }
	newEPIdx := map[epKey][]int{}
	for i, ep := range newPlan.EntryPoints {
		k := epKey{part: ep.Part, name: ep.Name}
		newEPIdx[k] = append(newEPIdx[k], i)
	}
	for _, it := range newPlan.Items {
		if it.Kind == KindProtection || isApplicationSetting(it) {
			continue
		}
		for _, f := range it.Findings {
			if !f.Carried {
				continue
			}
			for _, fep := range f.EntryPoints {
				worst := worstFromStatus(fep.Status)
				targets := oldEntryPointsFor(oldPlan.EntryPoints, it.ID, it.Part, fep.Name)
				for _, target := range targets {
					ensurePart(target.Part)
					k := epKey{part: target.Part, name: target.Name}
					indices := newEPIdx[k]
					if len(indices) == 0 {
						newPlan.EntryPoints = append(newPlan.EntryPoints, PlanEntryPoint{
							Name:  target.Name,
							Kind:  target.Kind,
							Part:  target.Part,
							Worst: worst,
							Items: []string{it.ID},
						})
						newEPIdx[k] = []int{len(newPlan.EntryPoints) - 1}
						continue
					}
					for _, idx := range indices {
						ep := &newPlan.EntryPoints[idx]
						ep.Worst = worseLabel(ep.Worst, worst)
						if !slices.Contains(ep.Items, it.ID) {
							ep.Items = append(ep.Items, it.ID)
							slices.Sort(ep.Items)
						}
					}
				}
			}
		}
	}

	slices.SortFunc(newPlan.Parts, func(a, b PlanPart) int {
		sideOrder := func(s string) int {
			if s == SideServer {
				return 0
			}
			return 1
		}
		return cmp.Or(cmp.Compare(sideOrder(a.Side), sideOrder(b.Side)), strings.Compare(a.Folder, b.Folder), strings.Compare(a.ID, b.ID))
	})
	slices.SortFunc(newPlan.EntryPoints, func(a, b PlanEntryPoint) int {
		return cmp.Or(strings.Compare(a.Part, b.Part), strings.Compare(a.Name, b.Name), strings.Compare(a.Kind, b.Kind))
	})
}

func isApplicationSetting(it PlanItem) bool {
	if it.Kind != KindSetting {
		return false
	}
	base := "setting:" + it.Part + ":application"
	return it.ID == base || strings.HasPrefix(it.ID, base+" #")
}

func oldEntryPointsFor(oldEPs []PlanEntryPoint, itemID, fallbackPart, epName string) []PlanEntryPoint {
	var matched []PlanEntryPoint
	for _, ep := range oldEPs {
		if ep.Name == epName && slices.Contains(ep.Items, itemID) {
			matched = append(matched, ep)
		}
	}
	if len(matched) > 0 {
		return matched
	}
	for _, ep := range oldEPs {
		if ep.Name == epName && ep.Part == fallbackPart {
			matched = append(matched, ep)
		}
	}
	if len(matched) > 0 {
		return matched
	}
	return []PlanEntryPoint{{Name: epName, Kind: "http", Part: fallbackPart}}
}

func worstFromStatus(status string) string {
	o, _, ok := scanmeaning.FinalStatus(status)
	if !ok {
		return WorstNone
	}
	return worstLabel(o)
}

func worseLabel(a, b string) string {
	rank := func(s string) int {
		switch s {
		case WorstConfirmed:
			return 0
		case WorstPoorPractice:
			return 1
		case WorstReview:
			return 2
		default:
			return 3
		}
	}
	if rank(b) < rank(a) {
		return b
	}
	return a
}

func indexNewPlan(p Plan) (map[findingPlace]int, map[string]int, int, int) {
	counts := map[findingPlace]int{}
	idx := map[string]int{}
	maxF, maxR := 0, 0
	for i, it := range p.Items {
		idx[it.ID] = i
		for _, f := range it.Findings {
			counts[placeOf(it.Kind, it.Name, f)]++
			if rest, ok := strings.CutPrefix(f.ID, "F-"); ok {
				if n, err := strconv.Atoi(rest); err == nil && n > maxF {
					maxF = n
				}
			} else if rest, ok := strings.CutPrefix(f.ID, "R-"); ok {
				if n, err := strconv.Atoi(rest); err == nil && n > maxR {
					maxR = n
				}
			}
		}
	}
	return counts, idx, maxF, maxR
}

func carryFinding(f PlanFinding, maxF, maxR *int) PlanFinding {
	cp := f
	cp.Carried = true
	if strings.HasPrefix(f.ID, "F-") {
		*maxF++
		cp.ID = "F-" + strconv.Itoa(*maxF)
	} else {
		*maxR++
		cp.ID = "R-" + strconv.Itoa(*maxR)
	}
	return cp
}

func appendCarriedItem(newPlan *Plan, oldIt PlanItem, carried []PlanFinding, newItemIdx map[string]int) {
	if idx, ok := newItemIdx[oldIt.ID]; ok {
		newPlan.Items[idx].Findings = append(newPlan.Items[idx].Findings, carried...)
		return
	}
	cp := oldIt
	cp.Number = len(newPlan.Items) + 1
	cp.Findings = carried
	cp.StandsOn = nonNilSlice(nil)
	cp.SameFunction = nonNilSlice(nil)
	cp.Covers = nonNilSlice(nil)
	newItemIdx[cp.ID] = len(newPlan.Items)
	newPlan.Items = append(newPlan.Items, cp)
}

func fileDigestMap(files []PlanFile) map[string]string {
	out := make(map[string]string, len(files))
	for _, f := range files {
		out[f.Path] = f.SHA256
	}
	return out
}

func sortedPlanFiles(m map[string]string) []PlanFile {
	paths := make([]string, 0, len(m))
	for p := range m {
		paths = append(paths, p)
	}
	slices.Sort(paths)
	out := make([]PlanFile, len(paths))
	for i, p := range paths {
		out[i] = PlanFile{Path: p, SHA256: m[p]}
	}
	return out
}

func summarizePlan(planPath string, data []byte, plan Plan) MakeResult {
	repairCount, reviewCount := 0, 0
	for _, it := range plan.Items {
		for _, f := range it.Findings {
			if len(f.ID) > 0 && f.ID[0] == 'F' {
				repairCount++
			} else {
				reviewCount++
			}
		}
	}
	return MakeResult{
		Kind:        "plan",
		Path:        planPath,
		PlanSHA256:  SHA256(data),
		Application: plan.Application,
		Items:       len(plan.Items),
		Findings:    repairCount,
		ReviewItems: reviewCount,
	}
}
