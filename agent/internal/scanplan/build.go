package scanplan

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

const protectionStrategy = "limit-records-to-the-caller"

var strategyRework = map[string]string{
	// Likely rework: stored data or login changes.
	"store-passwords-with-a-slow-hash": ReworkLikely,
	"protect-account-recovery":         ReworkLikely,
	"parse-plain-data":                 ReworkLikely,
	// Not known: depends on application rules only the owner knows.
	"limit-records-to-the-caller": ReworkNotKnown,
	"remove-dynamic-code":         ReworkNotKnown,
	// None expected: local fix at the place.
	"bind-values":                ReworkNoneExpected,
	"build-structure-in-code":    ReworkNoneExpected,
	"constrain-the-process-call": ReworkNoneExpected,
	"contain-file-paths":         ReworkNoneExpected,
	"copy-named-fields":          ReworkNoneExpected,
	"encode-for-the-output":      ReworkNoneExpected,
	"enforce-the-field-policy":   ReworkNoneExpected,
	"escape-or-compare-patterns": ReworkNoneExpected,
	"guard-object-keys":          ReworkNoneExpected,
	"hide-account-existence":     ReworkNoneExpected,
	"keep-secrets-out-of-output": ReworkNoneExpected,
	"map-names-to-a-list":        ReworkNoneExpected,
	"restrict-destination":       ReworkNoneExpected,
	"restrict-stored-files":      ReworkNoneExpected,
	"secure-the-setting":         ReworkNoneExpected,
}

// ReworkForStrategy returns the rework classification for a known strategy ID.
// ok is false when strategyID is unknown.
func ReworkForStrategy(strategyID string) (string, bool) {
	rw, ok := strategyRework[strategyID]
	return rw, ok
}

// CodeSHA256 computes the whitespace-normalized SHA-256 of a weak operation's
// source text so a later scan can recognize the same code even if its line moved.
func CodeSHA256(text string) string {
	norm := strings.Join(strings.Fields(text), " ")
	sum := sha256.Sum256([]byte(norm))
	return hex.EncodeToString(sum[:])
}

type draftFinding struct {
	plan       PlanFinding
	worst      scanmeaning.Outcome
	functionID string
	callers    []codescan.PlanCaller
	startByte  int
}

type draftItem struct {
	homeKind     string
	homeID       string
	entryID      string
	kind         string
	shared       bool
	registered   bool
	settingApp   bool
	settingScope string
	partID       string
	folder       string
	side         string
	name         string
	idBase       string
	id           string
	file         string
	line         int
	startByte    int
	findings     []draftFinding
	alsoFor      []string
	covers       []string
	standsOn     []string
	sameFunction []string
	phase        int
	rework       string
	// repairFuncIDs tracks enclosing function IDs of findings to repair in this item.
	repairFuncIDs map[string]bool
	// repairCallers tracks entry IDs with a finding to repair in this item.
	repairCallers map[string]bool
}

// Build constructs a deterministic Plan from a validated codescan.PlanSource.
func Build(src codescan.PlanSource, application string) (Plan, error) {
	entriesByID := make(map[string]codescan.PlanEntry, len(src.Entries))
	for _, e := range src.Entries {
		entriesByID[e.ID] = e
	}

	partsRecorded := src.PackageFolders != nil
	packageFolders := src.PackageFolders
	if !partsRecorded {
		packageFolders = []string{"."}
	}

	// Track which folders have server and browser entry points for part assignment
	// of settings and standalone functions without routes.
	folderHasServer := map[string]bool{}
	folderHasBrowser := map[string]bool{}
	entryFolder := make(map[string]string, len(src.Entries))
	entryPart := make(map[string]string, len(src.Entries))
	for _, e := range src.Entries {
		folder := nearestPackageFolder(e.File, packageFolders)
		entryFolder[e.ID] = folder
		if e.Kind == "function" {
			continue
		}
		if e.Kind == "browser" {
			folderHasBrowser[folder] = true
			entryPart[e.ID] = partIDOf(folder, SideBrowser)
		} else {
			folderHasServer[folder] = true
			entryPart[e.ID] = partIDOf(folder, SideServer)
		}
	}

	// Build draft items from homes that have at least one open finding or Review item.
	var items []*draftItem
	for _, h := range src.Homes {
		openProblems := openProblemsOf(h.Problems)
		if len(openProblems) == 0 {
			continue
		}
		it, err := makeDraftItem(h, openProblems, entriesByID, packageFolders, folderHasServer, folderHasBrowser)
		if err != nil {
			return Plan{}, err
		}
		items = append(items, it)
	}

	// Apply D-2 poor practice exception: an entry item whose findings to repair
	// are all poor_practice moves them to the first entry item (in order of file
	// and line) that has a confirmed finding in the same file.
	items = movePoorPractice(items, entriesByID)

	// Sort findings within each item deterministically after any D-2 moves.
	for _, it := range items {
		slices.SortFunc(it.findings, func(a, b draftFinding) int {
			return cmp.Or(
				strings.Compare(a.plan.File, b.plan.File),
				cmp.Compare(a.plan.Line, b.plan.Line),
				cmp.Compare(a.startByte, b.startByte),
				strings.Compare(a.plan.Type, b.plan.Type),
				strings.Compare(a.plan.Status, b.plan.Status),
			)
		})
	}

	// Assign unique item IDs (appending " #2", " #3", ... for collisions in file/line order).
	assignItemIDs(items)

	// Recompute repair callers and repair function IDs after moves.
	for _, it := range items {
		it.repairFuncIDs = map[string]bool{}
		it.repairCallers = map[string]bool{}
		for _, f := range it.findings {
			if !isRepairOutcome(f.worst) {
				continue
			}
			if f.functionID != "" {
				it.repairFuncIDs[f.functionID] = true
			}
			for _, c := range f.callers {
				if isRepairOutcome(c.Outcome) {
					it.repairCallers[c.EntryID] = true
				}
			}
		}
	}

	// Compute stands_on (D-4): an entry item stands on each shared function item
	// in which that entry point has a finding to repair.
	itemByEntry := map[string]*draftItem{}
	for _, it := range items {
		if it.kind == KindEntry && it.entryID != "" {
			itemByEntry[it.entryID] = it
		}
	}
	standsOnSet := map[string]map[string]bool{}
	for _, shared := range items {
		if !shared.shared {
			continue
		}
		for eid := range shared.repairCallers {
			if entryItem, ok := itemByEntry[eid]; ok {
				if standsOnSet[entryItem.id] == nil {
					standsOnSet[entryItem.id] = map[string]bool{}
				}
				standsOnSet[entryItem.id][shared.id] = true
			}
		}
	}
	for _, it := range items {
		it.standsOn = sortedKeys(standsOnSet[it.id])
	}

	// Compute same_function (D-4): two items with findings to repair in the same
	// enclosing function, when neither stands on the other.
	byFunc := map[string][]*draftItem{}
	for _, it := range items {
		for fnID := range it.repairFuncIDs {
			byFunc[fnID] = append(byFunc[fnID], it)
		}
	}
	sameFuncSet := map[string]map[string]bool{}
	for _, group := range byFunc {
		if len(group) < 2 {
			continue
		}
		for i := range group {
			for j := range group {
				if i == j {
					continue
				}
				a, b := group[i], group[j]
				if standsOnSet[a.id][b.id] || standsOnSet[b.id][a.id] {
					continue
				}
				if sameFuncSet[a.id] == nil {
					sameFuncSet[a.id] = map[string]bool{}
				}
				sameFuncSet[a.id][b.id] = true
			}
		}
	}
	for _, it := range items {
		it.sameFunction = sortedKeys(sameFuncSet[it.id])
	}

	// Create offered protection items (D-5): >= 3 entry items in one part with a
	// confirmed finding of the same weakness type and strategy limit-records-to-the-caller.
	items = append(items, buildProtectionOffers(items)...)

	// Compute suggested_phase and rework (D-6).
	for _, it := range items {
		it.phase = computeSuggestedPhase(it)
		it.rework = computeRework(it)
	}

	// Sort items deterministically and assign sequential item numbers and F-/R- IDs.
	slices.SortFunc(items, compareDraftItems)

	// Build parts list from all entry points and items.
	parts := buildParts(src.Entries, entryFolder, entryPart, items)

	// Build entry_points summary (D-7).
	entryPoints := buildEntryPoints(src.Entries, entryPart, items)

	// Assign numbers and short finding IDs, and collect referenced files.
	fileDigests := make(map[string]string, len(src.Files))
	for _, f := range src.Files {
		fileDigests[f.Path] = f.SHA256
	}
	usedFiles := map[string]bool{}

	planItems := make([]PlanItem, len(items))
	fNum, rNum := 0, 0
	for i, it := range items {
		findings := make([]PlanFinding, len(it.findings))
		for j, df := range it.findings {
			pf := df.plan
			if isRepairOutcome(df.worst) {
				fNum++
				pf.ID = "F-" + strconv.Itoa(fNum)
			} else {
				rNum++
				pf.ID = "R-" + strconv.Itoa(rNum)
			}
			if pf.File != "" {
				usedFiles[pf.File] = true
			}
			findings[j] = pf
		}
		planItems[i] = PlanItem{
			ID:             it.id,
			Number:         i + 1,
			Kind:           it.kind,
			Shared:         it.shared,
			Part:           it.partID,
			Name:           it.name,
			Findings:       findings,
			AlsoFor:        nonNilSlice(it.alsoFor),
			Covers:         nonNilSlice(it.covers),
			StandsOn:       nonNilSlice(it.standsOn),
			SameFunction:   nonNilSlice(it.sameFunction),
			SuggestedPhase: it.phase,
			Rework:         it.rework,
		}
	}

	planFilePaths := sortedKeys(usedFiles)
	planFiles := make([]PlanFile, len(planFilePaths))
	for i, p := range planFilePaths {
		planFiles[i] = PlanFile{Path: p, SHA256: fileDigests[p]}
	}

	return Plan{
		Schema:      PlanSchema,
		Algorithm:   PlanAlgorithm,
		Application: application,
		Scan: ScanInfo{
			FindingsSHA256: src.FindingsSHA256,
			Commit:         src.Commit,
			PartsRecorded:  partsRecorded,
		},
		Parts:       parts,
		EntryPoints: entryPoints,
		Items:       planItems,
		Files:       planFiles,
	}, nil
}

func openProblemsOf(problems []codescan.PlanProblem) []codescan.PlanProblem {
	var out []codescan.PlanProblem
	for _, p := range problems {
		if isOpenOutcome(p.Worst) {
			out = append(out, p)
		}
	}
	return out
}

func isOpenOutcome(o scanmeaning.Outcome) bool {
	return o == scanmeaning.OutcomeConfirmed ||
		o == scanmeaning.OutcomeExposed ||
		o == scanmeaning.OutcomePoorPractice ||
		o == scanmeaning.OutcomeReview
}

func isConfirmedOutcome(o scanmeaning.Outcome) bool {
	return o == scanmeaning.OutcomeConfirmed || o == scanmeaning.OutcomeExposed
}

func isRepairOutcome(o scanmeaning.Outcome) bool {
	return o == scanmeaning.OutcomeConfirmed ||
		o == scanmeaning.OutcomeExposed ||
		o == scanmeaning.OutcomePoorPractice
}

func makeDraftItem(
	h codescan.PlanHome,
	problems []codescan.PlanProblem,
	entriesByID map[string]codescan.PlanEntry,
	packageFolders []string,
	folderHasServer, folderHasBrowser map[string]bool,
) (*draftItem, error) {
	it := &draftItem{
		homeKind: h.Kind,
		homeID:   h.ID,
		entryID:  h.EntryID,
	}

	firstFile, firstLine, firstByte := firstProblemLocation(problems)
	switch h.Kind {
	case scanmeaning.HomeSetting:
		it.kind = KindSetting
		it.settingApp = h.SettingKind == string(scanmeaning.SettingApplication)
		it.settingScope = h.SettingScope
		it.file, it.line, it.startByte = firstFile, firstLine, firstByte
		folder := nearestPackageFolder(firstFile, packageFolders)
		if h.SettingAppRoot != "" {
			folder = nearestPackageFolder(h.SettingAppRoot, packageFolders)
		}
		it.folder = folder
		it.side = fallbackSide(folder, folderHasServer, folderHasBrowser)
		it.partID = partIDOf(it.folder, it.side)
		settingKey := settingIDKey(h)
		it.idBase = fmt.Sprintf("setting:%s:%s", it.partID, settingKey)
		it.name = settingDisplayName(h, problems)

	case scanmeaning.HomeCard:
		it.kind = KindFunction
		it.shared = true
		it.file, it.line, it.startByte = firstFile, firstLine, firstByte
		if h.FunctionFile != "" {
			it.file = h.FunctionFile
			it.line = h.FunctionLine
		}
		it.folder = nearestPackageFolder(it.file, packageFolders)
		it.side = cardSide(problems, entriesByID)
		it.partID = partIDOf(it.folder, it.side)
		it.idBase = fmt.Sprintf("function:%s:%s:%s", it.partID, it.file, h.FunctionName)
		if h.FunctionName != "" {
			it.name = h.FunctionName
		} else {
			it.name = fmt.Sprintf("code in %s:%d", it.file, it.line)
		}

	case scanmeaning.HomeRoute:
		e := entriesByID[h.EntryID]
		if e.Kind == "function" {
			it.kind = KindFunction
			it.registered = e.FunctionRegistered
			it.file, it.line, it.startByte = e.File, e.Line, e.StartByte
			if it.file == "" {
				it.file, it.line, it.startByte = firstFile, firstLine, firstByte
			}
			it.folder = nearestPackageFolder(it.file, packageFolders)
			it.side = fallbackSide(it.folder, folderHasServer, folderHasBrowser)
			it.partID = partIDOf(it.folder, it.side)
			it.idBase = fmt.Sprintf("function:%s:%s:%s", it.partID, it.file, e.FunctionName)
			if e.FunctionName != "" {
				it.name = e.FunctionName
			} else if e.Name != "" {
				it.name = e.Name
			} else {
				it.name = fmt.Sprintf("code in %s:%d", it.file, it.line)
			}
		} else {
			it.kind = KindEntry
			it.file, it.line, it.startByte = e.File, e.Line, e.StartByte
			if it.file == "" {
				it.file, it.line, it.startByte = firstFile, firstLine, firstByte
			}
			it.folder = nearestPackageFolder(it.file, packageFolders)
			if e.Kind == "browser" {
				it.side = SideBrowser
			} else {
				it.side = SideServer
			}
			it.partID = partIDOf(it.folder, it.side)
			it.idBase = fmt.Sprintf("entry:%s:%s", it.partID, e.Name)
			it.name = e.Name
		}
	default:
		return nil, fmt.Errorf("unknown home kind %q for home %q", h.Kind, h.ID)
	}

	it.findings = make([]draftFinding, 0, len(problems))
	for _, p := range problems {
		eps := make([]FindingEntryPoint, 0, len(p.Callers))
		var openCallers []codescan.PlanCaller
		for _, c := range p.Callers {
			if !isOpenOutcome(c.Outcome) {
				continue
			}
			openCallers = append(openCallers, c)
			epName := c.EntryID
			if e, ok := entriesByID[c.EntryID]; ok {
				if e.Kind == "function" {
					continue
				}
				epName = e.Name
			}
			eps = append(eps, FindingEntryPoint{Name: epName, Status: c.Status})
		}
		slices.SortFunc(eps, func(a, b FindingEntryPoint) int {
			return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.Status, b.Status))
		})
		it.findings = append(it.findings, draftFinding{
			plan: PlanFinding{
				ScanIDs:     slices.Clone(p.ScanIDs),
				Type:        p.Type,
				Status:      p.Status,
				Strategy:    p.Strategy,
				File:        p.File,
				Line:        p.Line,
				Function:    p.FunctionName,
				CodeSHA256:  CodeSHA256(p.SinkText),
				EntryPoints: eps,
			},
			worst:      p.Worst,
			functionID: p.FunctionID,
			callers:    openCallers,
			startByte:  p.StartByte,
		})
	}
	return it, nil
}

func firstProblemLocation(problems []codescan.PlanProblem) (string, int, int) {
	if len(problems) == 0 {
		return "", 0, 0
	}
	best := problems[0]
	for _, p := range problems[1:] {
		if cmp.Or(strings.Compare(p.File, best.File), cmp.Compare(p.Line, best.Line), cmp.Compare(p.StartByte, best.StartByte)) < 0 {
			best = p
		}
	}
	return best.File, best.Line, best.StartByte
}

func settingIDKey(h codescan.PlanHome) string {
	switch h.SettingKind {
	case string(scanmeaning.SettingApplication):
		return "application"
	case string(scanmeaning.SettingGroup):
		if h.SettingScope != "" {
			return "group:" + h.SettingScope
		}
		return "group"
	default:
		if h.SettingScope != "" {
			return "unknown:" + h.SettingScope
		}
		return "unknown"
	}
}

func settingDisplayName(h codescan.PlanHome, problems []codescan.PlanProblem) string {
	fileSet := map[string]bool{}
	for _, p := range problems {
		if p.File != "" {
			fileSet[p.File] = true
		}
	}
	files := sortedKeys(fileSet)
	prefix := "Application settings"
	if h.SettingKind == string(scanmeaning.SettingGroup) {
		if h.SettingScope != "" {
			prefix = "Settings (" + h.SettingScope + ")"
		} else {
			prefix = "Route group settings"
		}
	}
	if len(files) == 0 {
		return prefix
	}
	return prefix + " (" + strings.Join(files, ", ") + ")"
}

func cardSide(problems []codescan.PlanProblem, entriesByID map[string]codescan.PlanEntry) string {
	seenEntry := false
	for _, p := range problems {
		for _, c := range p.Callers {
			e, ok := entriesByID[c.EntryID]
			if !ok || e.Kind == "function" {
				continue
			}
			seenEntry = true
			if e.Kind != "browser" {
				return SideServer
			}
		}
	}
	if seenEntry {
		return SideBrowser
	}
	return SideServer
}

func fallbackSide(folder string, folderHasServer, folderHasBrowser map[string]bool) string {
	if !folderHasServer[folder] && folderHasBrowser[folder] {
		return SideBrowser
	}
	return SideServer
}

func nearestPackageFolder(file string, packageFolders []string) string {
	best := "."
	bestLen := -1
	for _, pf := range packageFolders {
		if pf == "." {
			if bestLen < 0 {
				best = "."
				bestLen = 0
			}
			continue
		}
		if file == pf || strings.HasPrefix(file, pf+"/") {
			if len(pf) > bestLen {
				best = pf
				bestLen = len(pf)
			}
		}
	}
	return best
}

func partIDOf(folder, side string) string {
	if side == SideBrowser {
		return folder + "@browser"
	}
	return folder
}

func movePoorPractice(items []*draftItem, entriesByID map[string]codescan.PlanEntry) []*draftItem {
	// Index the first entry item (by file, line, startByte, entryID) that has a
	// confirmed finding in each file.
	type candidate struct {
		item *draftItem
		file string
		line int
		pos  int
	}
	confirmedInFile := map[string]candidate{}
	for _, it := range items {
		if it.kind != KindEntry {
			continue
		}
		for _, f := range it.findings {
			if !isConfirmedOutcome(f.worst) || f.plan.File == "" {
				continue
			}
			e := entriesByID[it.entryID]
			c := candidate{item: it, file: e.File, line: e.Line, pos: e.StartByte}
			if prev, ok := confirmedInFile[f.plan.File]; !ok ||
				cmp.Or(strings.Compare(c.file, prev.file), cmp.Compare(c.line, prev.line), cmp.Compare(c.pos, prev.pos), strings.Compare(it.entryID, prev.item.entryID)) < 0 {
				confirmedInFile[f.plan.File] = c
			}
		}
	}

	var kept []*draftItem
	for _, it := range items {
		if it.kind != KindEntry {
			kept = append(kept, it)
			continue
		}
		hasConfirmed, hasPoor := false, false
		for _, f := range it.findings {
			if isConfirmedOutcome(f.worst) {
				hasConfirmed = true
			} else if f.worst == scanmeaning.OutcomePoorPractice {
				hasPoor = true
			}
		}
		if hasConfirmed || !hasPoor {
			kept = append(kept, it)
			continue
		}
		var remaining []draftFinding
		for _, f := range it.findings {
			if f.worst == scanmeaning.OutcomePoorPractice {
				if target, ok := confirmedInFile[f.plan.File]; ok && target.item != it {
					target.item.findings = append(target.item.findings, f)
					if !slices.Contains(target.item.alsoFor, it.name) {
						target.item.alsoFor = append(target.item.alsoFor, it.name)
						slices.Sort(target.item.alsoFor)
					}
					continue
				}
			}
			remaining = append(remaining, f)
		}
		it.findings = remaining
		if len(it.findings) > 0 {
			kept = append(kept, it)
		}
	}
	return kept
}

func assignItemIDs(items []*draftItem) {
	byBase := map[string][]*draftItem{}
	for _, it := range items {
		byBase[it.idBase] = append(byBase[it.idBase], it)
	}
	for base, group := range byBase {
		if len(group) == 1 {
			group[0].id = base
			continue
		}
		slices.SortFunc(group, func(a, b *draftItem) int {
			return cmp.Or(
				strings.Compare(a.file, b.file),
				cmp.Compare(a.line, b.line),
				cmp.Compare(a.startByte, b.startByte),
				strings.Compare(a.homeID, b.homeID),
			)
		})
		for i, it := range group {
			if i == 0 {
				it.id = base
			} else {
				it.id = fmt.Sprintf("%s #%d", base, i+1)
			}
		}
	}
}

func buildProtectionOffers(items []*draftItem) []*draftItem {
	type key struct {
		partID   string
		folder   string
		side     string
		weakness string
	}
	grouped := map[key][]string{}
	for _, it := range items {
		if it.kind != KindEntry {
			continue
		}
		seenType := map[string]bool{}
		for _, f := range it.findings {
			if !isConfirmedOutcome(f.worst) || f.plan.Strategy != protectionStrategy {
				continue
			}
			if seenType[f.plan.Type] {
				continue
			}
			seenType[f.plan.Type] = true
			k := key{partID: it.partID, folder: it.folder, side: it.side, weakness: f.plan.Type}
			grouped[k] = append(grouped[k], it.id)
		}
	}
	var offers []*draftItem
	for k, covered := range grouped {
		if len(covered) < 3 {
			continue
		}
		slices.Sort(covered)
		id := fmt.Sprintf("protection:%s:%s", k.partID, k.weakness)
		offers = append(offers, &draftItem{
			kind:   KindProtection,
			partID: k.partID,
			folder: k.folder,
			side:   k.side,
			name:   "Shared protection: " + k.weakness,
			idBase: id,
			id:     id,
			covers: covered,
			rework: ReworkNotKnown,
			homeID: id,
			file:   "",
			line:   0,
		})
	}
	return offers
}

func computeSuggestedPhase(it *draftItem) int {
	if it.kind == KindProtection {
		return 0
	}
	hasConfirmed, hasPoor := false, false
	for _, f := range it.findings {
		if isConfirmedOutcome(f.worst) {
			hasConfirmed = true
		} else if f.worst == scanmeaning.OutcomePoorPractice {
			hasPoor = true
		}
	}
	if hasConfirmed {
		if it.kind == KindSetting || it.shared || (it.kind == KindFunction && it.registered) {
			return 1
		}
		return 2
	}
	if hasPoor {
		return 3
	}
	return 4
}

func computeRework(it *draftItem) string {
	if it.kind == KindProtection {
		return ReworkNotKnown
	}
	hasRepair := false
	rework := ReworkNoneExpected
	for _, f := range it.findings {
		if !isRepairOutcome(f.worst) {
			continue
		}
		hasRepair = true
		rw, ok := ReworkForStrategy(f.plan.Strategy)
		if !ok {
			rw = ReworkNotKnown
		}
		if rw == ReworkLikely {
			return ReworkLikely
		}
		if rw == ReworkNotKnown {
			rework = ReworkNotKnown
		}
	}
	if !hasRepair {
		return ReworkNotKnown
	}
	return rework
}

func compareDraftItems(a, b *draftItem) int {
	phaseOrder := func(p int) int {
		if p == 0 {
			return 5 // protections after suggested phases 1..4
		}
		return p
	}
	kindOrder := func(it *draftItem) int {
		switch {
		case it.kind == KindSetting:
			return 0
		case it.shared:
			return 1
		case it.kind == KindEntry:
			return 2
		case it.kind == KindFunction:
			return 3
		default:
			return 4
		}
	}
	return cmp.Or(
		cmp.Compare(phaseOrder(a.phase), phaseOrder(b.phase)),
		cmp.Compare(kindOrder(a), kindOrder(b)),
		strings.Compare(a.partID, b.partID),
		strings.Compare(a.file, b.file),
		cmp.Compare(a.line, b.line),
		cmp.Compare(a.startByte, b.startByte),
		strings.Compare(a.id, b.id),
	)
}

func buildParts(entries []codescan.PlanEntry, entryFolder, entryPart map[string]string, items []*draftItem) []PlanPart {
	type partMeta struct {
		folder string
		side   string
	}
	seen := map[string]partMeta{}
	for _, e := range entries {
		if e.Kind == "function" {
			continue
		}
		side := SideServer
		if e.Kind == "browser" {
			side = SideBrowser
		}
		pid := entryPart[e.ID]
		seen[pid] = partMeta{folder: entryFolder[e.ID], side: side}
	}
	for _, it := range items {
		seen[it.partID] = partMeta{folder: it.folder, side: it.side}
	}
	serverCount, browserCount := 0, 0
	for _, m := range seen {
		if m.side == SideBrowser {
			browserCount++
		} else {
			serverCount++
		}
	}
	parts := make([]PlanPart, 0, len(seen))
	for pid, m := range seen {
		name := m.folder
		if m.side == SideServer && serverCount == 1 {
			name = "Backend"
		} else if m.side == SideBrowser && browserCount == 1 {
			name = "Frontend"
		} else if m.folder == "." {
			if m.side == SideBrowser {
				name = "Frontend (.)"
			} else {
				name = "Backend (.)"
			}
		} else if m.side == SideBrowser {
			if _, hasServer := seen[m.folder]; hasServer {
				name = m.folder + " (browser)"
			}
		}
		parts = append(parts, PlanPart{
			ID:     pid,
			Folder: m.folder,
			Side:   m.side,
			Name:   name,
		})
	}
	slices.SortFunc(parts, func(a, b PlanPart) int {
		sideOrder := func(s string) int {
			if s == SideServer {
				return 0
			}
			return 1
		}
		return cmp.Or(
			cmp.Compare(sideOrder(a.Side), sideOrder(b.Side)),
			strings.Compare(a.Folder, b.Folder),
			strings.Compare(a.ID, b.ID),
		)
	})
	return parts
}

func buildEntryPoints(entries []codescan.PlanEntry, entryPart map[string]string, items []*draftItem) []PlanEntryPoint {
	worstByEntry := map[string]scanmeaning.Outcome{}
	itemsByEntry := map[string]map[string]bool{}
	for _, it := range items {
		if it.kind == KindProtection || it.settingApp {
			continue
		}
		for _, f := range it.findings {
			for _, c := range f.callers {
				if !isOpenOutcome(c.Outcome) {
					continue
				}
				if prev, ok := worstByEntry[c.EntryID]; !ok || c.Outcome.Priority() < prev.Priority() {
					worstByEntry[c.EntryID] = c.Outcome
				}
				if itemsByEntry[c.EntryID] == nil {
					itemsByEntry[c.EntryID] = map[string]bool{}
				}
				itemsByEntry[c.EntryID][it.id] = true
			}
		}
	}

	type epRow struct {
		entry codescan.PlanEntry
		plan  PlanEntryPoint
	}
	var rows []epRow
	for _, e := range entries {
		if e.Kind == "function" {
			continue
		}
		kind := e.Kind
		if e.Kind == "browser" && e.BrowserCategory != "" {
			kind = "browser " + e.BrowserCategory
		}
		worst := WorstNone
		if o, ok := worstByEntry[e.ID]; ok {
			switch {
			case isConfirmedOutcome(o):
				worst = WorstConfirmed
			case o == scanmeaning.OutcomePoorPractice:
				worst = WorstPoorPractice
			case o == scanmeaning.OutcomeReview:
				worst = WorstReview
			}
		}
		rows = append(rows, epRow{
			entry: e,
			plan: PlanEntryPoint{
				Name:  e.Name,
				Kind:  kind,
				Part:  entryPart[e.ID],
				Worst: worst,
				Items: sortedKeys(itemsByEntry[e.ID]),
			},
		})
	}
	slices.SortFunc(rows, func(a, b epRow) int {
		return cmp.Or(
			strings.Compare(a.plan.Part, b.plan.Part),
			strings.Compare(a.plan.Name, b.plan.Name),
			strings.Compare(a.entry.File, b.entry.File),
			cmp.Compare(a.entry.Line, b.entry.Line),
			cmp.Compare(a.entry.StartByte, b.entry.StartByte),
			strings.Compare(a.entry.ID, b.entry.ID),
		)
	})
	out := make([]PlanEntryPoint, len(rows))
	for i, r := range rows {
		out[i] = r.plan
	}
	return out
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func nonNilSlice(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
