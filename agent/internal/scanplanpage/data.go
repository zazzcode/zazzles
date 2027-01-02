package scanplanpage

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/agent/internal/scanplan"
)

type pageView struct {
	Title        string
	PlanSHA12    string
	CommitShort  string
	PlansFolder  string
	Parts        []partSummaryView
	IntroTargets string
	StaticItems  []staticItemView
	Progress     *progressView
	DataJSON     string
}

type partSummaryView struct {
	Name              string
	Side              string
	Heading           string
	Where             string
	ConfirmedCount    int
	ConfirmedLabel    string
	PoorCount         int
	PoorLabel         string
	ReviewOnlyCount   int
	ReviewOnlyLabel   string
	CleanCount        int
	CleanLabel        string
	ReviewFindings    int
	ReviewFindingsStr string
	ReviewScope       string
	Progress          partProgressView
}

type staticItemView struct {
	Number     int
	Name       string
	PartName   string
	KindLabel  string
	PhaseLabel string
	Rework     string
	Weaknesses []string
	Files      []string
	Work       *clientWorkItem
}

type clientData struct {
	Schema      string           `json:"schema"`
	Application string           `json:"application"`
	PlanSHA256  string           `json:"plan_sha256"`
	PlansFolder string           `json:"plans_folder"`
	HasWork     bool             `json:"has_work,omitempty"`
	Parts       []clientPart     `json:"parts"`
	Items       []clientItem     `json:"items"`
	SavedPhases []clientPhaseRef `json:"saved_phases,omitempty"`
}

type clientPhaseRef struct {
	Phase int      `json:"phase"`
	Items []string `json:"items"`
}

type clientPart struct {
	ID    string          `json:"id"`
	Side  string          `json:"side"`
	Name  string          `json:"name"`
	Where string          `json:"where"`
	Need  []clientNeedRow `json:"need"`
}

type clientNeedRow struct {
	Kind  string `json:"kind"`
	Items []int  `json:"items"`
}

type clientItem struct {
	Part    int         `json:"part"`
	Number  int         `json:"n"`
	Phase   int         `json:"p"`
	Kind    string      `json:"kind"`
	ID      string      `json:"id"`
	Name    string      `json:"name"`
	EK      string      `json:"ek"`
	Kinds   []string    `json:"kinds"`
	Rework  string      `json:"rw"`
	Files   []string    `json:"files"`
	Hits    [][2]string `json:"hits"`
	On      []int       `json:"on"`
	Same    []int       `json:"same"`
	Covers  []int       `json:"covers,omitempty"`
	AlsoFor []string        `json:"also_for,omitempty"`
	Review  int             `json:"review"`
	Repair  int             `json:"repair"`
	Work    *clientWorkItem `json:"work,omitempty"`
}

type epLookupKey struct {
	part string
	name string
}

type entryPointIndex struct {
	partIdx      map[string]int
	partName     map[string]string
	itemNumByID  map[string]int
	epKindByKey  map[epLookupKey]string
	epHitsByItem map[string][][2]string
	allKinds     []string
	reviewByPart map[string]int
}

func buildPageView(plan scanplan.Plan, planBytes []byte, phases *scanplan.Phases, work *scanplan.Work, opts Options) (pageView, error) {
	planSHA := scanplan.SHA256(planBytes)
	plansFolder := strings.TrimSpace(opts.PlansFolder)
	if plansFolder == "" {
		plansFolder = ".zazzles/plans/scan"
	}
	plansFolder = strings.TrimRight(plansFolder, "/") + "/"

	progView, partProg, itemWork, err := buildProgress(plan, phases, work)
	if err != nil {
		return pageView{}, err
	}
	idx := indexPlanEntries(plan)
	partViews, clientParts := buildPartSummaries(plan, idx, partProg)
	clientItems, staticItems := buildItemViews(plan, phases, idx, itemWork)

	var savedPhases []clientPhaseRef
	if phases != nil {
		for _, g := range phases.Phases {
			savedPhases = append(savedPhases, clientPhaseRef{
				Phase: g.Phase,
				Items: slices.Clone(g.Items),
			})
		}
	}

	payload := clientData{
		Schema:      scanplan.PhasesSchema,
		Application: plan.Application,
		PlanSHA256:  planSHA,
		PlansFolder: plansFolder,
		HasWork:     work != nil,
		Parts:       clientParts,
		Items:       clientItems,
		SavedPhases: savedPhases,
	}
	rawJSON, err := json.Marshal(payload)
	if err != nil {
		return pageView{}, fmt.Errorf("marshal scan plan page data: %w", err)
	}

	introUnits := []string{"shared function"}
	for _, k := range orderedKinds(idx.allKinds) {
		s, _ := unitFor(k)
		introUnits = append(introUnits, s)
	}

	commitShort := plan.Scan.Commit
	if len(commitShort) > 12 {
		commitShort = commitShort[:12]
	}

	return pageView{
		Title:        plan.Application,
		PlanSHA12:    planSHA[:12],
		CommitShort:  commitShort,
		PlansFolder:  plansFolder,
		Parts:        partViews,
		IntroTargets: joinWords(introUnits, "or"),
		StaticItems:  staticItems,
		Progress:     progView,
		DataJSON:     string(rawJSON),
	}, nil
}

func indexPlanEntries(plan scanplan.Plan) entryPointIndex {
	idx := entryPointIndex{
		partIdx:      make(map[string]int, len(plan.Parts)),
		partName:     make(map[string]string, len(plan.Parts)),
		itemNumByID:  make(map[string]int, len(plan.Items)),
		epKindByKey:  map[epLookupKey]string{},
		epHitsByItem: map[string][][2]string{},
		allKinds:     make([]string, 0, len(plan.EntryPoints)),
		reviewByPart: map[string]int{},
	}
	for i, p := range plan.Parts {
		idx.partIdx[p.ID] = i
		idx.partName[p.ID] = p.Name
	}
	for _, it := range plan.Items {
		idx.itemNumByID[it.ID] = it.Number
		for _, f := range it.Findings {
			if strings.HasPrefix(f.ID, "R-") {
				idx.reviewByPart[it.Part]++
			}
		}
	}
	for _, ep := range plan.EntryPoints {
		idx.allKinds = append(idx.allKinds, ep.Kind)
		key := epLookupKey{part: ep.Part, name: ep.Name}
		if _, exists := idx.epKindByKey[key]; !exists {
			idx.epKindByKey[key] = ep.Kind
		}
		for _, itemID := range ep.Items {
			idx.epHitsByItem[itemID] = append(idx.epHitsByItem[itemID], [2]string{ep.Name, ep.Kind})
		}
	}
	return idx
}

func buildPartSummaries(plan scanplan.Plan, idx entryPointIndex, partProg map[string]partProgressView) ([]partSummaryView, []clientPart) {
	partViews := make([]partSummaryView, len(plan.Parts))
	clientParts := make([]clientPart, len(plan.Parts))
	for i, p := range plan.Parts {
		var allPartKinds, confKinds, poorKinds, revKinds, cleanKinds []string
		var need []clientNeedRow
		for _, ep := range plan.EntryPoints {
			if ep.Part != p.ID {
				continue
			}
			allPartKinds = append(allPartKinds, ep.Kind)
			switch ep.Worst {
			case scanplan.WorstConfirmed:
				confKinds = append(confKinds, ep.Kind)
				if nums := mapItemNumbers(ep.Items, idx.itemNumByID); len(nums) > 0 {
					need = append(need, clientNeedRow{Kind: ep.Kind, Items: nums})
				}
			case scanplan.WorstPoorPractice:
				poorKinds = append(poorKinds, ep.Kind)
			case scanplan.WorstReview:
				revKinds = append(revKinds, ep.Kind)
			default:
				cleanKinds = append(cleanKinds, ep.Kind)
			}
		}
		where := folderSentence(p.Folder)
		partViews[i] = partSummaryView{
			Name:              p.Name,
			Side:              p.Side,
			Heading:           fmt.Sprintf("%s: %s", p.Name, formatCountedKinds(allPartKinds)),
			Where:             where,
			ConfirmedCount:    len(confKinds),
			ConfirmedLabel:    bucketLabel(confKinds, allPartKinds, "with a confirmed finding"),
			PoorCount:         len(poorKinds),
			PoorLabel:         bucketLabel(poorKinds, allPartKinds, "with only poor practice"),
			ReviewOnlyCount:   len(revKinds),
			ReviewOnlyLabel:   bucketLabel(revKinds, allPartKinds, "with only Review items"),
			CleanCount:        len(cleanKinds),
			CleanLabel:        bucketLabel(cleanKinds, allPartKinds, "with no open finding"),
			ReviewFindings:    idx.reviewByPart[p.ID],
			ReviewFindingsStr: formatMany(idx.reviewByPart[p.ID], "Review item", "Review items"),
			ReviewScope:       formatUnitNames(allPartKinds, 1, "or"),
			Progress:          partProg[p.ID],
		}
		clientParts[i] = clientPart{
			ID:    p.ID,
			Side:  p.Side,
			Name:  p.Name,
			Where: where,
			Need:  need,
		}
	}
	return partViews, clientParts
}

func buildItemViews(plan scanplan.Plan, phases *scanplan.Phases, idx entryPointIndex, itemWork map[string]*clientWorkItem) ([]clientItem, []staticItemView) {
	phaseByItem := scanplan.PhaseByItem(phases)
	clientItems := make([]clientItem, 0, len(plan.Items))
	staticItems := make([]staticItemView, 0, len(plan.Items))
	for _, it := range plan.Items {
		kind := itemClientKind(it)
		ek := ""
		if it.Kind == scanplan.KindEntry {
			ek = idx.epKindByKey[epLookupKey{part: it.Part, name: it.Name}]
		}
		weaknesses := collectFindingTypes(it.Findings)
		files := collectFindingFiles(it.Findings)
		hits := collectItemHits(it, idx.epHitsByItem[it.ID], idx.epKindByKey)
		repair, review := countFindingRoles(it.Findings)

		clientItems = append(clientItems, clientItem{
			Part:    idx.partIdx[it.Part],
			Number:  it.Number,
			Phase:   it.SuggestedPhase,
			Kind:    kind,
			ID:      it.ID,
			Name:    it.Name,
			EK:      ek,
			Kinds:   weaknesses,
			Rework:  reworkLabel(it.Rework),
			Files:   files,
			Hits:    hits,
			On:      mapItemNumbers(it.StandsOn, idx.itemNumByID),
			Same:    mapItemNumbers(it.SameFunction, idx.itemNumByID),
			Covers:  mapItemNumbers(it.Covers, idx.itemNumByID),
			AlsoFor: it.AlsoFor,
			Review:  review,
			Repair:  repair,
			Work:    itemWork[it.ID],
		})

		phaseLabel := "No phase yet"
		if ph := phaseByItem[it.ID]; ph > 0 {
			phaseLabel = fmt.Sprintf("Phase %d", ph)
		}
		staticItems = append(staticItems, staticItemView{
			Number:     it.Number,
			Name:       it.Name,
			PartName:   idx.partName[it.Part],
			KindLabel:  staticKindLabel(kind),
			PhaseLabel: phaseLabel,
			Rework:     reworkLabel(it.Rework),
			Weaknesses: weaknesses,
			Files:      files,
			Work:       itemWork[it.ID],
		})
	}
	return clientItems, staticItems
}

func bucketLabel(bucketKinds, fallbackKinds []string, suffix string) string {
	n := len(bucketKinds)
	kinds := bucketKinds
	if n == 0 {
		kinds = fallbackKinds
	}
	return formatUnitNames(kinds, n, "or") + " " + suffix
}

func itemClientKind(it scanplan.PlanItem) string {
	switch it.Kind {
	case scanplan.KindSetting:
		return "setting"
	case scanplan.KindEntry:
		return "route"
	case scanplan.KindProtection:
		return "protection"
	case scanplan.KindFunction:
		if it.Shared {
			return "shared"
		}
		return "function"
	default:
		return "function"
	}
}

func staticKindLabel(kind string) string {
	switch kind {
	case "shared":
		return "Shared function"
	case "setting":
		return "Setting"
	case "route":
		return "Entry point"
	case "protection":
		return "Shared protection offer"
	default:
		return "Standalone code"
	}
}

func mapItemNumbers(ids []string, byID map[string]int) []int {
	out := make([]int, 0, len(ids))
	for _, id := range ids {
		if n := byID[id]; n > 0 {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func collectFindingTypes(findings []scanplan.PlanFinding) []string {
	seen := map[string]bool{}
	for _, f := range findings {
		if f.Type != "" {
			seen[f.Type] = true
		}
	}
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func collectFindingFiles(findings []scanplan.PlanFinding) []string {
	seen := map[string]bool{}
	for _, f := range findings {
		if f.File == "" {
			continue
		}
		loc := f.File
		if f.Line > 0 {
			loc = fmt.Sprintf("%s:%d", f.File, f.Line)
		}
		seen[loc] = true
	}
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func collectItemHits(it scanplan.PlanItem, fromPlan [][2]string, epKindByKey map[epLookupKey]string) [][2]string {
	seen := map[[2]string]bool{}
	var out [][2]string
	add := func(name, kind string) {
		if name == "" {
			return
		}
		pair := [2]string{name, kind}
		if !seen[pair] {
			seen[pair] = true
			out = append(out, pair)
		}
	}
	for _, h := range fromPlan {
		add(h[0], h[1])
	}
	if len(out) == 0 && it.Kind == scanplan.KindEntry {
		k := epKindByKey[epLookupKey{part: it.Part, name: it.Name}]
		add(it.Name, k)
	}
	if len(out) == 0 {
		for _, f := range it.Findings {
			for _, ep := range f.EntryPoints {
				k := epKindByKey[epLookupKey{part: it.Part, name: ep.Name}]
				add(ep.Name, k)
			}
		}
	}
	slices.SortFunc(out, func(a, b [2]string) int {
		return cmp.Or(strings.Compare(a[0], b[0]), strings.Compare(a[1], b[1]))
	})
	if out == nil {
		return [][2]string{}
	}
	return out
}

func countFindingRoles(findings []scanplan.PlanFinding) (repair, review int) {
	for _, f := range findings {
		if strings.HasPrefix(f.ID, "F-") {
			repair++
		} else if strings.HasPrefix(f.ID, "R-") {
			review++
		}
	}
	return repair, review
}
