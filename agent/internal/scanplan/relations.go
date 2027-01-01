package scanplan

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

const protectionStrategy = "limit-records-to-the-caller"

// movePoorPractice moves poor-practice findings from an entry item whose repair
// findings are all poor_practice to the first confirmed entry item (in file and
// line order) within the same part and file. Review items remain with the
// original entry item.
func movePoorPractice(items []*draftItem, entriesByID map[string]codescan.PlanEntry) []*draftItem {
	type partFile struct {
		partID string
		file   string
	}
	type candidate struct {
		item *draftItem
		file string
		line int
		pos  int
	}
	confirmedInFile := map[partFile]candidate{}
	for _, it := range items {
		if it.kind != KindEntry {
			continue
		}
		for _, f := range it.findings {
			if !isConfirmedOutcome(f.worst) || f.plan.File == "" {
				continue
			}
			e := entriesByID[it.entryID]
			key := partFile{partID: it.partID, file: f.plan.File}
			c := candidate{item: it, file: e.File, line: e.Line, pos: e.StartByte}
			if prev, ok := confirmedInFile[key]; !ok ||
				cmp.Or(strings.Compare(c.file, prev.file), cmp.Compare(c.line, prev.line), cmp.Compare(c.pos, prev.pos), strings.Compare(it.entryID, prev.item.entryID)) < 0 {
				confirmedInFile[key] = c
			}
		}
	}

	var kept []*draftItem
	for _, it := range items {
		if it.kind != KindEntry || !hasOnlyPoorPracticeRepairs(it.findings) {
			kept = append(kept, it)
			continue
		}
		var remaining []draftFinding
		for _, f := range it.findings {
			if f.worst == scanmeaning.OutcomePoorPractice {
				key := partFile{partID: it.partID, file: f.plan.File}
				if target, ok := confirmedInFile[key]; ok && target.item != it {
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

func hasOnlyPoorPracticeRepairs(findings []draftFinding) bool {
	hasPoor := false
	for _, f := range findings {
		if isConfirmedOutcome(f.worst) {
			return false
		}
		if f.worst == scanmeaning.OutcomePoorPractice {
			hasPoor = true
		}
	}
	return hasPoor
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

func populateRepairIndexes(items []*draftItem) {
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
}

// computeStandsOn records each shared function item in which an entry point has
// a finding to repair. A browser item never stands on a server item.
func computeStandsOn(items []*draftItem) map[string]map[string]bool {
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
			entryItem, ok := itemByEntry[eid]
			if !ok {
				continue
			}
			if entryItem.side == SideBrowser && shared.side == SideServer {
				continue
			}
			if standsOnSet[entryItem.id] == nil {
				standsOnSet[entryItem.id] = map[string]bool{}
			}
			standsOnSet[entryItem.id][shared.id] = true
		}
	}
	for _, it := range items {
		it.standsOn = sortedKeys(standsOnSet[it.id])
	}
	return standsOnSet
}

// computeSameFunction records pairs of items that share an enclosing function
// for repair findings when neither item stands on the other.
func computeSameFunction(items []*draftItem, standsOnSet map[string]map[string]bool) {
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
		})
	}
	return offers
}
