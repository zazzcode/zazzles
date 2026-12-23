package report

import (
	"cmp"
	"crypto/sha256"
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

type Review struct {
	Counts     reviewCounts
	Rows       []*htmlRow
	Run        *analysis.RunManifest
	FullLabels []reviewFullLabel
	// Settings is the settings part, nil when the report records no setting
	// beyond one entry and the run was not limited to selected entries.
	Settings *htmlSettings
	// SettingUses are the uses whose records the settings part shows.
	SettingUses map[string]bool
	// Cards are the rows of the shared code part, in repair order.
	Cards []*htmlCard
	// Homes is the home index the page is built from.
	Homes *analysis.Homes
	words *homeWords
	reg   *registered
	// links are the shared places of each use.
	links map[string][]htmlSharedLink
	// Start is the Start here panel, or nil when no item asks for a repair
	// or an investigation.
	Start *htmlStart
}

type reviewCounts struct {
	ContextualRecords, DisplayedGroups             int
	PracticeObservations, ReportGaps, UsesWithGaps int
	// Records counts every evidence record by its outcome. Groups counts
	// every displayed group once, by its representative.
	Records, Groups analysis.OutcomeCounts
}

// highestTotal is the records and groups of one of the two highest outcomes.
type highestTotal struct {
	Key, Words      string
	Records, Groups int
}

// Highest are the whole-report totals of a confirmed vulnerability and of a
// confirmed data exposure, each apart and zero included.
func (c reviewCounts) Highest() []highestTotal {
	return []highestTotal{
		{"confirmed", analysis.OutcomeConfirmed.Words(), c.Records.Vulnerable, c.Groups.Vulnerable},
		{"exposure", analysis.OutcomeExposed.Words(), c.Records.Exposed, c.Groups.Exposed},
	}
}

type reviewLink struct {
	Anchor, Label, RepresentativeAnchor string
}

type reviewCaller struct {
	Finding                                   *analysis.Finding
	Use                                       *analysis.CandidateUse
	Anchor                                    string
	EntryAnchor                               string
	EntryLabel                                string
	Registration, CallableLocation, Operation reviewLocation
	Links                                     []reviewLink
	GapSections                               []reviewGapSection
	Judgment                                  *analysis.JudgmentUse
	Answers                                   modelAnswerView
	// Carrier marks a record shown in the settings part: its entry carries
	// the record and is not the setting's cause.
	Carrier bool
	// Note says why the record stays at its entry, when the home index
	// names a reason (analysis.Homes.Notes).
	Note string
	// Registered says that the operation lies in a registered function, for a record at an
	// entry: what hands the function over, and that its routes are not established.
	Registered factLine
}

// BuildReview projects the saved presentation without rewriting findings or
// using array positions as implicit joins. Every record is shown once, at its
// home (analysis.BuildHomes): a setting group, a card of the shared code
// part, or an entry. A saved fold groups records only within one home.
func BuildReview(r *analysis.AnalysisReport, run *analysis.RunManifest) (Review, error) {
	homes, err := analysis.BuildHomes(r)
	return buildReview(r, run, homes, err)
}

// buildReview projects a report whose homes are built.
func buildReview(r *analysis.AnalysisReport, run *analysis.RunManifest, homes *analysis.Homes, err error) (Review, error) {
	if err != nil {
		return Review{}, err
	}
	v := Review{Run: run, Homes: homes, words: newHomeWords(r, homes),
		Counts: reviewCounts{ContextualRecords: len(r.Uses), PracticeObservations: len(r.Practice), ReportGaps: len(r.Gaps)}}
	v.reg = newRegistered(v.words)
	labels := reviewLabels{refs: map[string]reviewLabel{}}
	callables := indexReviewCallables(r, &labels)
	rows := buildReviewEntries(r, &labels, callables)
	for i := range r.Uses {
		if len(r.Uses[i].Gaps) > 0 {
			v.Counts.UsesWithGaps++
		}
	}
	findings := make(map[string]*reviewCaller, len(r.Findings))
	byUse := make(map[string]*reviewCaller, len(r.Findings))
	first := make(map[string]int, len(r.Findings))
	callers := make([]*reviewCaller, len(r.Findings))
	ctx := make(map[string]analysis.InvocationContext, len(r.InvocationContexts))
	for _, c := range r.InvocationContexts {
		ctx[c.ID] = c
	}
	bindings := make(map[string]analysis.DispatchBinding, len(r.DispatchBindings))
	for _, b := range r.DispatchBindings {
		bindings[b.ID] = b
	}
	regs := make(map[string]analysis.Span, len(r.Registrations))
	for _, reg := range r.Registrations {
		regs[reg.ID] = reg.Origin.Span
	}
	claims := map[string]*analysis.RunClaim{}
	judgments := map[string]*analysis.JudgmentUse{}
	if run != nil {
		for i := range run.Claims {
			claim := &run.Claims[i]
			claims[claim.FindingID] = claim
		}
		if run.Judgment != nil {
			for i := range run.Judgment.Uses {
				outcome := &run.Judgment.Uses[i]
				judgments[outcome.UseID] = outcome
			}
		}
	}
	for i := range r.Findings {
		f := &r.Findings[i]
		u := &r.Uses[homes.Use[i]]
		row := ensureReviewEntry(rows, u.EntryID, &labels)
		call := &reviewCaller{Finding: f, Use: u, Anchor: reviewAnchor("finding", f.ID),
			EntryAnchor: row.Anchor, EntryLabel: row.EntryLabel.Text, Registration: row.DisplayLocation,
			Operation: labels.location(u.Sink.Span, "")}
		claim := claims[f.ID]
		if run != nil && run.Claims != nil && (claim == nil || claim.UseID != u.ID) {
			return Review{}, fmt.Errorf("finding lacks its matching saved claim")
		}
		gaps, err := reviewClaimGaps(call, claim)
		if err != nil {
			return Review{}, err
		}
		call.GapSections, call.Judgment = gaps, judgments[u.ID]
		call.Note = homeNoteWords(homes.NoteOf(i))
		call.Answers = modelAnswers(f, u)
		dispatch := bindings[ctx[u.InvocationContextID].DispatchBindingID]
		call.CallableLocation = callables[dispatch.CallableID].Location
		if loc := regs[dispatch.RegistrationID]; loc.File != "" {
			call.Registration = labels.location(loc, "")
		}
		if findings[f.ID] == nil {
			findings[f.ID], first[f.ID] = call, i
		}
		if byUse[u.ID] == nil {
			byUse[u.ID] = call
		}
		callers[i] = call
	}
	v.links = sharedPlaceLinks(r)
	b := &reviewBuilder{r: r, homes: homes, callers: callers, words: v.words, labels: &labels, rows: rows, counts: &v.Counts, links: v.links, reg: v.reg}
	// A saved fold stays a group only within one home. A member whose home is
	// not its representative's is shown in its own home, with a link to the
	// representative's record.
	members := map[int][]int{}
	split := make([]bool, len(callers))
	for i, call := range callers {
		f := call.Finding
		call.Links = reviewClaimLinks(call, findings, byUse)
		v.Counts.Records.Add(analysis.OutcomeOf(*f))
		if f.GroupedInto == "" {
			continue
		}
		owner := findings[f.GroupedInto]
		if owner == nil || owner.Finding.GroupedInto != "" {
			return Review{}, fmt.Errorf("group member lacks its representative")
		}
		o := first[f.GroupedInto]
		if homes.Of[i] != homes.Of[o] {
			call.Links = append(call.Links, reviewLink{Anchor: owner.Anchor, Label: boundedReviewText(owner.Finding.ID)})
			split[i] = true
			continue
		}
		members[o] = append(members[o], i)
	}
	for i, call := range callers {
		home := homes.Of[i]
		if home.Kind != analysis.HomeEntry && home.Kind != analysis.HomePage {
			continue
		}
		if call.Finding.GroupedInto != "" && !split[i] {
			continue
		}
		list := append([]int{i}, members[i]...)
		slices.SortStableFunc(list[1:], func(a, b int) int { return strings.Compare(callers[a].Anchor, callers[b].Anchor) })
		row := ensureReviewEntry(rows, home.ID, &labels)
		// The members of a group repeat the sentence only for another function.
		for _, n := range list {
			if n == list[0] || v.reg.at(n) != v.reg.at(list[0]) {
				callers[n].Registered = v.reg.atEntry(n)
			}
		}
		row.Items = append(row.Items, b.item(list))
	}
	v.Settings = b.settings(sharedEntryScoped(r))
	v.SettingUses = map[string]bool{}
	for i, home := range homes.Of {
		if home.Kind == analysis.HomeSetting {
			v.SettingUses[r.Uses[homes.Use[i]].ID] = true
		}
	}
	v.Cards = b.cards()
	b.entryLinks()
	v.Start = b.start()
	v.Rows = make([]*htmlRow, 0, len(rows))
	for _, row := range rows {
		sort.SliceStable(row.SettingLinks, func(i, j int) bool {
			return row.SettingLinks[i].Label+row.SettingLinks[i].Anchor < row.SettingLinks[j].Label+row.SettingLinks[j].Anchor
		})
		sort.SliceStable(row.Items, func(i, j int) bool {
			a, b := row.Items[i], row.Items[j]
			if c := cmp.Compare(itemOutcome(a.Finding).Priority(), itemOutcome(b.Finding).Priority()); c != 0 {
				return c < 0
			}
			return a.Finding.ID < b.Finding.ID
		})
		row.Types = rowTypePills(row.Items)
		row.Registered, row.OnObjects = v.reg.routeFacts(row.ID)
		v.Rows = append(v.Rows, row)
	}
	sort.Slice(labels.full, func(i, j int) bool { return labels.full[i].Anchor < labels.full[j].Anchor })
	v.FullLabels = labels.full
	return v, nil
}

// rosters gives the rosters of the registered functions with the links of their entries.
func (v *Review) rosters() ([]htmlRoster, []htmlRosterLine, string) {
	anchors := make(map[string]string, len(v.Rows))
	for _, row := range v.Rows {
		anchors[row.ID] = row.Anchor
	}
	links := func(ids []string) []reviewLink {
		out := make([]reviewLink, 0, len(ids))
		for _, id := range ids {
			out = append(out, reviewLink{Anchor: anchors[id], Label: boundedReviewText(v.words.label(id))})
		}
		return out
	}
	lines := func(all []rosterLine) []htmlRosterLine {
		var out []htmlRosterLine
		for _, l := range all {
			out = append(out, htmlRosterLine{rosterLine: l, Links: links(l.Entries)})
		}
		return out
	}
	var out []htmlRoster
	rosters, rest := v.reg.rosters()
	for _, r := range rosters {
		out = append(out, htmlRoster{roster: r, Links: links(r.Entries), Lines: lines(r.Functions)})
	}
	return out, lines(rest), noRouteHead(rest)
}

func reviewAnchor(kind, id string) string {
	return fmt.Sprintf("review-%s-%x", kind, sha256.Sum256([]byte(id)))
}

func reviewClaimLinks(caller *reviewCaller, findings, uses map[string]*reviewCaller) []reviewLink {
	seen := map[string]bool{}
	var links []reviewLink
	add := func(other *reviewCaller) {
		if other != nil && other != caller && !seen[other.Anchor] {
			links = append(links, reviewLink{Anchor: other.Anchor, Label: boundedReviewText(other.Finding.ID)})
			seen[other.Anchor] = true
		}
	}
	for _, id := range caller.Finding.RelatedFindings {
		add(findings[id])
	}
	for _, id := range caller.Finding.LinkedUseIDs {
		add(uses[id])
	}
	return links
}

func ensureReviewEntry(rows map[string]*htmlRow, id string, labels *reviewLabels) *htmlRow {
	if rows[id] == nil {
		signature := "Entry association unavailable: " + id
		rows[id] = &htmlRow{ID: id, Anchor: reviewAnchor("entry", id), SourceType: "Unresolved entry", Signature: signature, Path: id,
			IDLabel: labels.label(id), EntryLabel: labels.label(signature), PathLabel: labels.label(id)}
	}
	return rows[id]
}

func buildReviewEntries(r *analysis.AnalysisReport, labels *reviewLabels, callables map[string]reviewCallable) map[string]*htmlRow {
	// The entry presentation helper can reuse indexed, entry-local catalogs.
	perEntry := map[string]*analysis.AnalysisReport{}
	for _, entry := range r.Entries {
		perEntry[entry.ID] = &analysis.AnalysisReport{Entries: []analysis.EntryPoint{entry}}
	}
	for _, reg := range r.Registrations {
		if bucket := perEntry[reg.EntryID]; bucket != nil {
			bucket.Registrations = append(bucket.Registrations, reg)
		}
	}
	for _, ctx := range r.InvocationContexts {
		if bucket := perEntry[ctx.EntryID]; bucket != nil {
			bucket.InvocationContexts = append(bucket.InvocationContexts, ctx)
		}
	}
	calledBy := make(map[string][]reviewCallable)
	type entryCallable struct{ entry, callable string }
	seen := map[entryCallable]bool{}
	for _, b := range r.DispatchBindings {
		if bucket := perEntry[b.EntryID]; bucket != nil {
			bucket.DispatchBindings = append(bucket.DispatchBindings, b)
			key := entryCallable{b.EntryID, b.CallableID}
			if c, ok := callables[b.CallableID]; ok && !seen[key] {
				calledBy[b.EntryID] = append(calledBy[b.EntryID], c)
				seen[key] = true
			}
		}
	}
	rows := make(map[string]*htmlRow, len(r.Entries))
	for _, e := range r.Entries {
		bucket := perEntry[e.ID]
		view := entryDetails(bucket, e)
		row := &htmlRow{ID: e.ID, Anchor: reviewAnchor("entry", e.ID), SourceType: e.Kind,
			Signature: view.Label, Path: view.Label, DisplayLocation: labels.location(e.Location.Span, ""), Gaps: bucket.EntryGaps(e.ID)}
		if e.Kind == "http" && e.HTTP != nil {
			row.SourceType, row.Path, row.Method = "HTTP route", e.HTTP.Path, e.HTTP.Method
		} else if e.Kind == "browser" {
			row.SourceType = "Browser entry"
		} else if e.Kind == analysis.FunctionEntryKind {
			row.SourceType = "Function"
		}
		row.IDLabel, row.EntryLabel, row.PathLabel = labels.label(e.ID), labels.label(row.Signature), labels.label(row.Path)
		for _, detail := range view.Details {
			row.Details = append(row.Details, reviewEntryDetail{Label: detail.Label, Value: labels.label(detail.Value)})
		}
		for _, loc := range view.Locations {
			row.Locations = append(row.Locations, labels.location(loc.Span, loc.Kind))
		}
		if list := calledBy[e.ID]; len(list) > 0 {
			// The remaining details already have entryDetails' label ordering.
			i := sort.Search(len(row.Details), func(i int) bool { return row.Details[i].Label > "Callable" })
			slices.SortFunc(list, func(a, b reviewCallable) int { return a.Rank - b.Rank })
			details := make([]reviewEntryDetail, 0, len(list))
			for _, callable := range list {
				details = append(details, callable.Detail)
				row.Locations = append(row.Locations, callable.Location)
			}
			row.Details = slices.Insert(row.Details, i, details...)
		}
		rows[e.ID] = row
	}
	return rows
}

type reviewCallable struct {
	Detail   reviewEntryDetail
	Location reviewLocation
	Rank     int
}

func indexReviewCallables(r *analysis.AnalysisReport, labels *reviewLabels) map[string]reviewCallable {
	referenced := make(map[string]bool, len(r.DispatchBindings))
	for _, binding := range r.DispatchBindings {
		referenced[binding.CallableID] = true
	}

	type namedCallable struct {
		id, display string
		definition  analysis.Evidence
	}
	sorted := make([]namedCallable, 0, len(r.Callables))
	for _, c := range r.Callables {
		if referenced[c.ID] {
			sorted = append(sorted, namedCallable{c.ID, c.Name + " " + c.ID, c.Definition})
		}
	}
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].display == sorted[j].display {
			return sorted[i].id < sorted[j].id
		}
		return sorted[i].display < sorted[j].display
	})
	index := make(map[string]reviewCallable, len(sorted))
	for rank, c := range sorted {
		index[c.id] = reviewCallable{Detail: reviewEntryDetail{Label: "Callable", Value: labels.label(c.display)},
			Location: labels.location(c.definition.Span, c.definition.Kind), Rank: rank}
	}
	return index
}

type reviewGapSection struct {
	Kind, Label string
	Gaps        []analysis.Gap
}

func reviewClaimGaps(c *reviewCaller, claim *analysis.RunClaim) ([]reviewGapSection, error) {
	if claim == nil {
		return unboundReviewGaps(c), nil
	}
	partitions := []struct {
		label, kind string
		refs        []analysis.ClaimGapRef
	}{
		{"Active blockers", "active", claim.Blockers},
		{"Resolved gaps", "resolved", claim.ResolvedGaps},
		{"Coverage gaps", "coverage", claim.CoverageGaps},
		{"Unclassified gaps", "unclassified", claim.UnclassifiedGaps},
	}
	var sections []reviewGapSection
	for _, part := range partitions {
		var section reviewGapSection
		section.Kind, section.Label = part.kind, part.label
		seen := map[analysis.Gap]bool{}
		for _, ref := range part.refs {
			gap, ok := reviewGapAt(c, ref)
			if !ok {
				return nil, fmt.Errorf("claim gap reference is unavailable")
			}
			if !seen[gap] {
				seen[gap] = true
				section.Gaps = append(section.Gaps, gap)
			}
		}
		if len(section.Gaps) > 0 {
			sections = append(sections, section)
		}
	}
	return sections, nil
}

func reviewGapAt(c *reviewCaller, ref analysis.ClaimGapRef) (analysis.Gap, bool) {
	if ref.Index < 0 {
		return analysis.Gap{}, false
	}
	u := c.Use
	var gaps []analysis.Gap
	switch ref.Ledger {
	case "finding_blocking_evidence":
		if ref.Index >= len(c.Finding.BlockingEvidence) {
			return analysis.Gap{}, false
		}
		return recordedReviewGap(c.Finding.BlockingEvidence[ref.Index]), true
	case "use_gaps":
		gaps = u.Gaps
	case "assessment_blocking_gaps":
		gaps = u.Assessment.BlockingGaps
	default:
		if u.Completeness != nil {
			switch ref.Ledger {
			case "completeness_blockers":
				gaps = u.Completeness.Blockers
			case "completeness_resolved_gaps":
				gaps = u.Completeness.Resolved
			case "completeness_coverage":
				gaps = u.Completeness.Coverage
			case "completeness_judged_limits":
				gaps = u.Completeness.Judged
			}
		}
	}
	if ref.Index >= len(gaps) {
		return analysis.Gap{}, false
	}
	return gaps[ref.Index], true
}

func recordedReviewGap(reason analysis.BlockingReason) analysis.Gap {
	g := analysis.Gap{Kind: reason.Kind, Detail: reason.Detail}
	if reason.At != nil {
		g.At = *reason.At
	}
	return g
}

func unboundReviewGaps(c *reviewCaller) []reviewGapSection {
	section := reviewGapSection{Label: "Recorded gaps and blocking evidence", Kind: "recorded"}
	seen := map[analysis.Gap]bool{}
	add := func(gap analysis.Gap) {
		if !seen[gap] {
			seen[gap] = true
			section.Gaps = append(section.Gaps, gap)
		}
	}
	for _, reason := range c.Finding.BlockingEvidence {
		add(recordedReviewGap(reason))
	}
	for _, gap := range c.Use.Gaps {
		add(gap)
	}
	for _, gap := range c.Use.Assessment.BlockingGaps {
		add(gap)
	}
	if complete := c.Use.Completeness; complete != nil {
		for _, group := range [][]analysis.Gap{complete.Blockers, complete.Coverage, complete.Judged, complete.Resolved} {
			for _, gap := range group {
				add(gap)
			}
		}
	}
	if len(section.Gaps) == 0 {
		return nil
	}
	return []reviewGapSection{section}
}

const reviewLabelLimit = 120

type reviewLabel struct{ Text, Reference string }
type reviewFullLabel struct{ Text, Anchor string }
type reviewLocation struct {
	Path      reviewLabel
	StartLine int
	Kind      reviewLabel
}
type reviewEntryDetail struct {
	Label string
	Value reviewLabel
}
type reviewLabels struct {
	refs map[string]reviewLabel
	full []reviewFullLabel
}

func boundedReviewText(value string) string {
	if len(value) <= reviewLabelLimit {
		return value
	}
	end := reviewLabelLimit
	for end > 0 && !utf8.RuneStart(value[end]) {
		end--
	}
	return value[:end] + "…"
}

func (labels *reviewLabels) label(value string) reviewLabel {
	if len(value) <= reviewLabelLimit {
		return reviewLabel{Text: value}
	}
	if prior, ok := labels.refs[value]; ok {
		return prior
	}
	anchor := reviewAnchor("label", value)
	label := reviewLabel{Text: boundedReviewText(value), Reference: anchor}
	labels.refs[value] = label
	labels.full = append(labels.full, reviewFullLabel{Text: value, Anchor: anchor})
	return label
}

func (labels *reviewLabels) location(span analysis.Span, kind string) reviewLocation {
	return reviewLocation{Path: labels.label(span.File), StartLine: span.StartLine, Kind: labels.label(kind)}
}
