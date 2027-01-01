package scanplan

import (
	"cmp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

func newPartContext(entries []codescan.PlanEntry, packageFolders []string) partContext {
	ctx := partContext{
		packageFolders:   packageFolders,
		entriesByID:      make(map[string]codescan.PlanEntry, len(entries)),
		entryFolder:      make(map[string]string, len(entries)),
		entryPart:        make(map[string]string, len(entries)),
		folderHasServer:  map[string]bool{},
		folderHasBrowser: map[string]bool{},
	}
	for _, e := range entries {
		ctx.entriesByID[e.ID] = e
		folder := nearestPackageFolder(e.File, packageFolders)
		ctx.entryFolder[e.ID] = folder
		if e.Kind == "function" {
			continue
		}
		if e.Kind == "browser" {
			ctx.folderHasBrowser[folder] = true
			ctx.entryPart[e.ID] = partIDOf(folder, SideBrowser)
		} else {
			ctx.folderHasServer[folder] = true
			ctx.entryPart[e.ID] = partIDOf(folder, SideServer)
		}
	}
	return ctx
}

// cardSide assigns a shared function to the browser side only when every entry
// point reaching it (across all problems, open or closed) is a browser entry point.
func cardSide(h codescan.PlanHome, entriesByID map[string]codescan.PlanEntry) string {
	seenEntry := false
	checkEntry := func(entryID string) bool {
		e, ok := entriesByID[entryID]
		if !ok || e.Kind == "function" {
			return false
		}
		seenEntry = true
		return e.Kind != "browser"
	}
	for _, id := range h.Entries {
		if checkEntry(id) {
			return SideServer
		}
	}
	for _, p := range h.Problems {
		for _, c := range p.Callers {
			if checkEntry(c.EntryID) {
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
		seen[entryPart[e.ID]] = partMeta{folder: entryFolder[e.ID], side: side}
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
		parts = append(parts, PlanPart{
			ID:     pid,
			Folder: m.folder,
			Side:   m.side,
			Name:   partDisplayName(m.folder, m.side, serverCount, browserCount, seen[m.folder].folder != ""),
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

func partDisplayName(folder, side string, serverCount, browserCount int, hasServerInSameFolder bool) string {
	if side == SideServer && serverCount == 1 {
		return "Backend"
	}
	if side == SideBrowser && browserCount == 1 {
		return "Frontend"
	}
	if folder == "." {
		if side == SideBrowser {
			return "Frontend (.)"
		}
		return "Backend (.)"
	}
	if side == SideBrowser && hasServerInSameFolder {
		return folder + " (browser)"
	}
	return folder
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
				if prev, ok := worstByEntry[c.EntryID]; !ok {
					worstByEntry[c.EntryID] = c.Outcome
				} else {
					worstByEntry[c.EntryID] = scanmeaning.Worst(prev, c.Outcome)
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
			worst = worstLabel(o)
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

func worstLabel(o scanmeaning.Outcome) string {
	switch {
	case isConfirmedOutcome(o):
		return WorstConfirmed
	case o == scanmeaning.OutcomePoorPractice:
		return WorstPoorPractice
	case o == scanmeaning.OutcomeReview:
		return WorstReview
	default:
		return WorstNone
	}
}
