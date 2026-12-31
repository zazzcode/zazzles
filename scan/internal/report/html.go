package report

import (
	"cmp"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"fmt"
	"html/template"
	"io"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

//go:embed report.html
var htmlSource string

//go:embed report-sort.js
var sortSource string

var htmlReport = template.Must(template.New("report").Funcs(template.FuncMap{
	"label":              displayLabel,
	"assess":             assessmentLabel,
	"applies":            claimApplies,
	"score":              score,
	"strategy":           strategyTitle,
	"answerMeaningsNote": func() string { return analysispacks.AnswerMeaningsNote },
	"settingKind":        settingKindWords,
	"outcomes":           func() []outcomeCount { return outcomeCounts(analysis.OutcomeCounts{}) },
	"counts":             outcomeCounts,
	"cells":              rowCells,
	"alsoKeys":           alsoKeys,
	"plural":             plural,
	"join":               strings.Join,
	"savedTextHead":      func() string { return savedTextHead },
	"savedTextNote":      func() string { return savedTextNote },
	"noObjectHead":       func() string { return noObjectHead },
	"registeredIntro":    func() string { return registeredIntro },
	"first":              func(l []reviewLink) []reviewLink { return l[:min(len(l), registeredEntryLimit)] },
	"rest":               func(l []reviewLink) []reviewLink { return l[min(len(l), registeredEntryLimit):] },
	"firstFacts":         func(l []factLine) []factLine { return l[:min(len(l), registeredEntryLimit)] },
	"restFacts":          func(l []factLine) []factLine { return l[min(len(l), registeredEntryLimit):] },
	"filterBar": func(table, unit, heading string) map[string]string {
		return map[string]string{"Table": table, "Unit": unit, "Heading": heading}
	},
}).Parse(htmlSource))

type htmlItem struct {
	Finding analysis.Finding
	Use     analysis.CandidateUse
	Caller  *reviewCaller
	Anchor  string
	Callers []*reviewCaller
	// Aliases are anchors of the saved groups of a former presentation that
	// now lead to this item.
	Aliases []string
	// SavedText marks a summary written for a saved group whose records are
	// not the records shown here: its counts are not current.
	SavedText bool
	// SharedLinks name the shared places of the item's use, at most five,
	// and SharedMore counts the rest.
	SharedLinks []htmlSharedLink
	SharedMore  int
}
type htmlRow struct {
	ID, Anchor, SourceType, Signature string
	Path, Method                      string
	DisplayLocation                   reviewLocation
	IDLabel, EntryLabel, PathLabel    reviewLabel
	Details                           []reviewEntryDetail
	Locations                         []reviewLocation
	Items                             []htmlItem
	// SettingLinks lead to settings in the settings part whose records this
	// entry carries without being a member; the entry is not their cause.
	SettingLinks []reviewLink
	// ElsewhereLinks lead to the problems this entry reaches whose home is a
	// card, a page or a setting group and where its own result asks for a
	// repair: its shared findings, which Shared counts, each once.
	// OtherLinks lead to the other problems elsewhere, with their own
	// result. Elsewhere counts both, each problem once: a row with either
	// stays in sight.
	ElsewhereLinks, OtherLinks []htmlElsewhere
	Elsewhere, Shared          int
	// Pages are, on a page's row, the included files that another entry
	// opens directly.
	Pages []*htmlPageNote
	// Registered name the functions of the entry's own registration, and OnObjects count,
	// for each object that it stands on, the functions that only the object ties.
	Registered, OnObjects []factLine
	Types                 []htmlTypePill
	Gaps                  []analysis.Gap
	analysis.OutcomeCounts
	// Repair is the repair rank and impact of the entry's own problems, nil
	// for an entry without any, and RankLabel its rank label
	// (homeWords.rankLabel).
	Repair    *analysis.RankedHome
	RankLabel string
	// AffectedBy lists the repair ranks of the cards whose repair affects
	// the entry, for the route filter.
	AffectedBy string
	// Mixed are the mixed problems among the counted ones.
	Mixed []mixedMark
}

// outcomeCount is one of the six counts of a row or of the whole report: its
// column word, its key, the name its column sorts by, and the number. Also
// names, on a row, the outcomes shown beside the count of a mixed problem
// ("Exposed" beside Vulnerable), each once; it adds no count.
type outcomeCount struct {
	Column, Key, Sort string
	N                 int
	Also              []string
}

// mixedMark is one mixed problem of a row: the outcome it counts in and an
// outcome shown beside it (analysis.Problem.Also).
type mixedMark struct {
	At, Also analysis.Outcome
}

// mixedMarks are the distinct marks of a row's problems, in column order.
func mixedMarks(h *analysis.Homes, problems []int) []mixedMark {
	var out []mixedMark
	for _, p := range problems {
		pr := &h.Problems[p]
		for _, o := range pr.Also {
			if m := (mixedMark{pr.Worst, o}); !slices.Contains(out, m) {
				out = append(out, m)
			}
		}
	}
	slices.SortFunc(out, func(a, b mixedMark) int {
		return cmp.Or(scanmeaning.CompareOutcomes(a.At, b.At), scanmeaning.CompareOutcomes(a.Also, b.Also))
	})
	return out
}

// rowCells are a row's six counts with the words of its mixed problems
// beside the count each is counted in.
func rowCells(c analysis.OutcomeCounts, marks []mixedMark) []outcomeCount {
	out := outcomeCounts(c)
	for _, m := range marks {
		for i := range out {
			if out[i].Key == m.At.Key() && !slices.Contains(out[i].Also, m.Also.Column()) {
				out[i].Also = append(out[i].Also, m.Also.Column())
			}
		}
	}
	return out
}

// alsoKeys are the keys of the outcomes a row's mixed problems show beside
// their count, for data-also: the Exposed sort finds a row whose exposure is
// counted as Vulnerable.
func alsoKeys(marks []mixedMark) string {
	var keys []string
	for _, m := range marks {
		if k := m.Also.Key(); !slices.Contains(keys, k) {
			keys = append(keys, k)
		}
	}
	return strings.Join(keys, " ")
}

// outcomeCounts lists six counts in column order, with the words of the
// columns: the headers, the cells and the summary line all read it.
func outcomeCounts(c analysis.OutcomeCounts) []outcomeCount {
	n := map[analysis.Outcome]int{analysis.OutcomeConfirmed: c.Vulnerable, analysis.OutcomeExposed: c.Exposed, analysis.OutcomePoorPractice: c.PoorPractice,
		analysis.OutcomeReview: c.Review, analysis.OutcomeProtected: c.Protected, analysis.OutcomeNotApplicable: c.NotApplicable}
	out := make([]outcomeCount, 0, len(n))
	for _, o := range scanmeaning.Outcomes() {
		// The script reads data-poor-practice as dataset.poorPractice.
		first, second, two := strings.Cut(o.Key(), "_")
		if two {
			first += strings.ToUpper(second[:1]) + second[1:]
		}
		out = append(out, outcomeCount{Column: o.Column(), Key: o.Key(), Sort: first, N: n[o]})
	}
	return out
}

// htmlFigures are the figures at the top of the page, read from the totals of
// the home index: confirmed findings (Vulnerable and Exposed, each once) by
// part and by result, Poor practice as its own separate category, the Review,
// Protected and Not applicable problems, and the entry points.
type htmlFigures struct {
	Findings, Entry, Shared, Settings int
	Vulnerable, Exposed, PoorPractice int
	ReviewClaims, ReviewObservations  int
	Protected, NotApplicable          int
	Entries, Server, Browser          int
}

type htmlReviewRow struct {
	Category    string
	Kind        string
	Observation bool
	Reason      string
	Count       int
	Share       string
}

type htmlReviewSummary struct {
	Total           int
	Claims          int
	ClaimsPct       string
	Observations    int
	ObservationsPct string
	Rows            []htmlReviewRow
}

func classifyReviewRecord(u analysis.CandidateUse, ok bool) (bucket string, observation bool) {
	if !ok {
		return "not_assessed", false
	}
	if u.Assessment.Status == "completed" {
		if u.Completeness != nil && len(u.Completeness.Judged) > 0 {
			return "judged_limits", false
		}
		return "judged_plain", false
	}
	if u.Assessment.Status == "failed" {
		return "failed", false
	}
	reason := strings.TrimSpace(u.Assessment.Reason)
	switch {
	case strings.HasPrefix(reason, "validation_evidence_missing") || (u.Kind == "input_validation_candidate" && reason == ""):
		return "obs_validation", true
	case strings.HasPrefix(reason, "configured_destination_credential_role_unresolved"):
		return "configured_dest", false
	case strings.HasPrefix(reason, "blocker_unresolvable"):
		return "blocked", false
	case u.Kind == "xss_data_candidate" && (reason == "" || strings.Contains(reason, "rendering claim") || strings.Contains(reason, "observation_only")):
		return "obs_xss_data", true
	case analysispacks.ObservationOnly(u.Kind) && (reason == "" || strings.Contains(reason, "observation")):
		return "obs_outbound", true
	default:
		return "not_assessed", false
	}
}

func buildReviewSummary(r *analysis.AnalysisReport, h *analysis.Homes) (*htmlReviewSummary, int, int) {
	uses := make(map[string]analysis.CandidateUse, len(r.Uses))
	for _, u := range r.Uses {
		uses[u.ID] = u
	}
	counts := map[string]int{}
	total := 0
	for _, f := range r.Findings {
		if analysis.OutcomeOf(f) != analysis.OutcomeReview {
			continue
		}
		u, ok := uses[f.UseID]
		b, _ := classifyReviewRecord(u, ok)
		counts[b]++
		total++
	}
	var probClaims, probObs int
	for i := range h.Problems {
		p := &h.Problems[i]
		if p.Worst != analysis.OutcomeReview {
			continue
		}
		allObs := len(p.Records) > 0
		for _, idx := range p.Records {
			if idx < 0 || idx >= len(r.Findings) {
				allObs = false
				break
			}
			u, ok := uses[r.Findings[idx].UseID]
			if _, obs := classifyReviewRecord(u, ok); !obs {
				allObs = false
				break
			}
		}
		if allObs {
			probObs++
		} else {
			probClaims++
		}
	}
	if total == 0 {
		return nil, probClaims, probObs
	}
	pct := func(n int) string { return fmt.Sprintf("%.1f%%", float64(n)*100/float64(total)) }
	var rows []htmlReviewRow
	add := func(key, cat, kind string, obs bool, reason string) {
		if n := counts[key]; n > 0 {
			rows = append(rows, htmlReviewRow{Category: cat, Kind: kind, Observation: obs, Reason: reason, Count: n, Share: pct(n)})
		}
	}
	add("judged_plain", "Judged — inconclusive or below protection threshold", "Security claim", false,
		"Model assessment completed, but evidence or confidence did not settle the claim as Vulnerable or Protected.")
	add("judged_limits", "Judged — unread helper, callback or control flow", "Security claim", false,
		"Protection would rest on code the scanner did not follow itself (judged_limits).")
	add("blocked", "Scanner coverage blocker", "Security claim", false,
		"Not sent to the decision model because an unresolvable scanner blocker fixes the outcome (blocker_unresolvable).")
	add("configured_dest", "Configured destination role unresolved", "Security claim", false,
		"Configured logging destination requires deployment context to know whether it is sensitive (configured_destination_credential_role_unresolved).")
	add("failed", "Assessment failed or incomplete", "Security claim", false,
		"Decision-model assessment failed or did not complete.")
	add("not_assessed", "Not assessed (offline, filtered or stopped)", "Security claim", false,
		"Semantic assessment did not run (offline scan, family filter, scan limit, or unlinked use).")
	add("obs_validation", "Ingress reads without validation or declared policy", "Observation", true,
		"Request field read without a recognized validator or declared field policy (validation_evidence_missing).")
	add("obs_xss_data", "Unlinked API data responses", "Observation", true,
		"API data producer recorded for cross-tier linking with no linked HTML rendering sink (observation_only).")
	add("obs_outbound", "Outbound call observations", "Observation", true,
		"Outbound HTTP call recorded as an observation without model questions (observation_only).")
	obs := counts["obs_validation"] + counts["obs_xss_data"] + counts["obs_outbound"]
	claims := total - obs
	return &htmlReviewSummary{
		Total:           total,
		Claims:          claims,
		ClaimsPct:       pct(claims),
		Observations:    obs,
		ObservationsPct: pct(obs),
		Rows:            rows,
	}, probClaims, probObs
}

// figuresOf reads the figures from the totals of a home index.
func figuresOf(t analysis.HomeTotals) htmlFigures {
	confirmed := func(c analysis.OutcomeCounts) int { return c.Vulnerable + c.Exposed }
	all := t.Settings.Plus(t.Shared).Plus(t.Entries)
	return htmlFigures{Findings: confirmed(all), Entry: confirmed(t.Entries), Shared: confirmed(t.Shared), Settings: confirmed(t.Settings),
		Vulnerable: all.Vulnerable, Exposed: all.Exposed, PoorPractice: all.PoorPractice, Protected: all.Protected, NotApplicable: all.NotApplicable}
}

// htmlShared is the shared code part: its cards in repair order and the
// other listed shared places (ListedPlaces), as facts.
type htmlShared struct {
	Cards                  []*htmlCard
	Places                 int
	Functions, EntryScoped bool
	NotRecorded            bool
	Skipped, Only          []string
	Facts                  []htmlPlace
	// Objects are the rosters of the registered functions, and Registered the sentences
	// about the whole scan.
	Objects    []htmlRoster
	Registered []factLine
	// NoRoute are the lines of the functions with a problem inside and without a recorded route.
	NoRoute     []htmlRosterLine
	NoRouteHead string
	// RegisteredFunctions counts the registered functions of the scan.
	RegisteredFunctions int
}

// htmlRoster is a roster with the links of its entries.
type htmlRoster struct {
	roster
	Links []reviewLink
	Lines []htmlRosterLine
}

type htmlRosterLine struct {
	rosterLine
	Links []reviewLink
}

type htmlView struct {
	Counts              reviewCounts
	Run                 *analysis.RunManifest
	PresentationVersion int
	RendererProducer    analysis.RunProducer
	FullLabels          []reviewFullLabel
	Discovery           []analysis.DiscoveryProposal
	SortScript          template.JS
	ScriptHash          string
	Glossary            []analysis.FindingType
	CheckMatches        []analysis.CheckMatch
	Root                string
	Target              string
	TargetRevision      string
	Rows                []*htmlRow
	ClientRows          []*htmlRow
	Gaps                []analysis.Gap
	Limitations         []string
	LimitedRun          string
	Practice            []analysis.PracticeObservation
	Skipped             []string
	Only                []string
	Settings            *htmlSettings
	Shared              *htmlShared
	SensitiveFields     []string
	EntryCount          int
	RecordCount         int
	Figures             htmlFigures
	ReviewSummary       *htmlReviewSummary
	// Start is the Start here panel: the first repairs in rank order
	// (analysis.Homes.Repair) and the findings of every other item.
	Start *htmlStart
	// ServerUnit names the rows of the server table in the route filter:
	// "routes" when each is a route, else "entries".
	ServerUnit string
	// Previous is the safe link to the previous report, if any.
	Previous      *PreviousReport
	NotApplicable int
	// HasNotApplicable is true when any record is Not applicable, so the page
	// offers the filter that shows them.
	HasNotApplicable bool
}

// HTML renders a report without a run manifest, by its presentation, as
// SARIF does: a report without one is a report of this run and is prepared
// fresh, in place; any other is read as saved.
func HTML(w io.Writer, r *analysis.AnalysisReport) error {
	return HTMLPrepared(w, prepareInPlace(r), nil)
}

// HTMLSaved renders the supplied presentation and optional already validated
// run context without recomputing findings, groups or authority.
func HTMLSaved(w io.Writer, r *analysis.AnalysisReport, run *analysis.RunManifest) error {
	p, _ := PrepareSaved(r)
	return HTMLPrepared(w, p, run)
}

// HTMLOptions are inputs of the page that the saved report does not hold.
type HTMLOptions struct {
	// Previous is the report of the run before this one, resolved by its
	// caller from the project's history; nil when none is known.
	Previous *PreviousReport
	// Self is this report's own address, never its own predecessor.
	Self string
}

// PreviousReport is the link to the report of the run before this one: a
// sibling file name or a host-less project route, and a title for it.
type PreviousReport struct {
	Href, Title string
}

var (
	// siblingReport is a file name beside this report: no scheme, slash,
	// "..", query, fragment or space.
	siblingReport = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._-]*\.html$`)
	// projectReport is a project-scoped route of the application, with no
	// host, query or fragment.
	projectReport = regexp.MustCompile(`^/projects(/[A-Za-z0-9_][A-Za-z0-9._-]*)+$`)
)

// previousLink is the previous report the page links to: only a safe
// address, never this report itself, with a bounded title. Anything else is
// dropped, not repaired.
func previousLink(o HTMLOptions) *PreviousReport {
	p := o.Previous
	if p == nil || strings.Contains(p.Href, "..") || !siblingReport.MatchString(p.Href) && !projectReport.MatchString(p.Href) {
		return nil
	}
	if p.Href == o.Self || p.Href == path.Base(o.Self) {
		return nil
	}
	return &PreviousReport{Href: p.Href, Title: boundedReviewText(p.Title)}
}

// HTMLPrepared renders a prepared report and optional already validated run
// context. A report of this run is shown as its saved presentation.
func HTMLPrepared(w io.Writer, p *Prepared, run *analysis.RunManifest) error {
	return HTMLPreparedWith(w, p, run, HTMLOptions{})
}

// HTMLPreparedWith is HTMLPrepared with the inputs the saved report does not
// hold: the link to the previous report.
func HTMLPreparedWith(w io.Writer, p *Prepared, run *analysis.RunManifest, opts HTMLOptions) error {
	r := p.Report
	review, err := buildReview(r, run, p.Homes, p.HomesErr)
	if err != nil {
		return err
	}
	v := htmlView{Counts: review.Counts, Run: review.Run, Rows: review.Rows, PresentationVersion: r.PresentationVersion,
		RendererProducer: currentRunProducer(), FullLabels: review.FullLabels,
		Discovery: r.Discovery, CheckMatches: r.CheckMatches, Glossary: r.FindingTypes, Root: r.Root,
		Target: reportTargetTitle(r.Root, review.Run), TargetRevision: reportTargetRevision(review.Run),
		Gaps: r.Gaps, Limitations: r.Limitations, LimitedRun: analysis.LimitedRunNotice(r), Practice: r.Practice, Skipped: r.SkippedFamilies, Only: r.OnlyFamilies}
	v.Previous = previousLink(opts)
	hash := sha256.Sum256([]byte(sortSource))
	v.ScriptHash = base64.StdEncoding.EncodeToString(hash[:])
	// Trust only the compiled-in script. Report/source values stay escaped.
	v.SortScript = template.JS(sortSource)
	h := review.Homes
	attach := func(items []htmlItem) {
		for i := range items {
			items[i].SharedLinks, items[i].SharedMore = capSharedLinks(review.links[items[i].Use.ID], nil)
		}
	}
	// Settings come first, then shared code, then the entries. Each part
	// counts the problems whose home it is, each once.
	v.Settings = review.Settings
	v.Shared = &htmlShared{Cards: review.Cards, Places: h.Totals.Places, Functions: h.Functions, EntryScoped: sharedEntryScoped(r),
		Skipped: r.SkippedFamilies, Only: r.OnlyFamilies, NotRecorded: r.SharedCode == nil}
	if r.SharedCode != nil {
		v.Shared.Facts = buildSharedFacts(r, h)
	}
	v.Shared.Objects, v.Shared.NoRoute, v.Shared.NoRouteHead = review.rosters()
	v.Shared.Registered = review.reg.scanWords()
	v.Shared.RegisteredFunctions = len(review.reg.v.Definitions)
	v.SensitiveFields = sensitiveFieldLines(r.SensitiveFields)
	// Each entry row names the ranks of the cards whose repair affects it:
	// the route filter of "View N routes" reads them. Together they are as
	// long as the impacts, which the caller lists already print.
	affectedBy := map[string][]string{}
	for _, it := range h.Repair {
		if it.Kind == scanmeaning.HomeCard {
			for _, id := range it.Affected {
				affectedBy[id] = append(affectedBy[id], strconv.Itoa(it.Rank))
			}
		}
	}
	for _, row := range v.Rows {
		row.AffectedBy = strings.Join(affectedBy[row.ID], " ")
		attach(row.Items)
		row.Repair = h.RankOf(scanmeaning.HomeRoute, row.ID)
		row.RankLabel = review.words.rankLabel(row.Repair)
	}
	for i := range r.Findings {
		if analysis.OutcomeOf(r.Findings[i]) == analysis.OutcomeNotApplicable {
			v.HasNotApplicable = true
			break
		}
	}
	t := h.Totals
	all := t.Settings.Plus(t.Shared).Plus(t.Entries)
	v.NotApplicable = all.NotApplicable
	sort.SliceStable(v.Rows, func(i, j int) bool {
		a, b := v.Rows[i], v.Rows[j]
		if x, y := a.Vulnerable+a.Exposed, b.Vulnerable+b.Exposed; x != y {
			return x > y
		}
		if a.PoorPractice != b.PoorPractice {
			return a.PoorPractice > b.PoorPractice
		}
		if a.Review != b.Review {
			return a.Review > b.Review
		}
		if a.Protected != b.Protected {
			return a.Protected > b.Protected
		}
		if a.Elsewhere != b.Elsewhere {
			return a.Elsewhere > b.Elsewhere
		}
		if (a.Path == "") != (b.Path == "") {
			return a.Path != ""
		}
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.Method != b.Method {
			return a.Method < b.Method
		}
		return a.ID < b.ID
	})
	v.EntryCount, v.RecordCount = len(v.Rows), len(r.Findings)
	serverRows := make([]*htmlRow, 0, len(v.Rows))
	for _, row := range v.Rows {
		if strings.HasPrefix(row.SourceType, "Browser ") {
			v.ClientRows = append(v.ClientRows, row)
		} else {
			serverRows = append(serverRows, row)
		}
	}
	v.Rows = serverRows
	ids := make([]string, len(serverRows))
	for n, row := range serverRows {
		ids[n] = row.ID
	}
	_, v.ServerUnit = review.words.unit(ids)
	v.Figures = figuresOf(t)
	v.ReviewSummary, v.Figures.ReviewClaims, v.Figures.ReviewObservations = buildReviewSummary(r, h)
	v.Figures.Entries, v.Figures.Server, v.Figures.Browser = v.EntryCount, len(serverRows), len(v.ClientRows)
	v.Start = review.Start
	return htmlReport.Execute(w, v)
}
func reportTargetTitle(root string, run *analysis.RunManifest) string {
	if run != nil && run.Target != nil && run.Target.RepositoryID != nil {
		if id := strings.TrimSpace(*run.Target.RepositoryID); id != "" {
			return id
		}
	}
	clean := strings.TrimRight(strings.ReplaceAll(strings.TrimSpace(root), "\\", "/"), "/")
	if base := path.Base(clean); base != "" && base != "." && base != "/" {
		return base
	}
	return "Source findings"
}

func reportTargetRevision(run *analysis.RunManifest) string {
	if run != nil && run.Target != nil && run.Target.Revision != nil {
		return strings.TrimSpace(*run.Target.Revision)
	}
	return ""
}

func displayLabel(value string) string {
	switch value {
	case "confirmed_vulnerability":
		return analysis.OutcomeConfirmed.Words() + " · static analysis"
	case "confirmed_data_exposure":
		return analysis.OutcomeExposed.Words() + " · static analysis"
	case "poor_practice":
		return analysis.OutcomePoorPractice.Words() + " · remediate"
	case "supported_potential":
		return "Potential vulnerability · review"
	case "needs_review":
		return "Analysis needs review"
	case "protected_for_claim":
		return "Protection supported for this claim"
	case "not_applicable":
		return "Not applicable to this claim"
	case "unknown", "uncertain", "needs_evidence":
		return "Inconclusive"
	case "not_run", "":
		return "Not assessed"
	case "completed":
		return "Assessment completed"
	case "failed":
		return "Assessment failed"
	}
	return value
}

// claimApplies reports whether the claim of a record applies to its code:
// its outcome is not Not applicable. Where it does not apply, nothing remains
// to resolve and nothing is repaired, so the page prints no "what remains"
// for the record and its guidance proposes no remediation. The template
// reads it as "applies".
func claimApplies(f analysis.Finding) bool {
	return analysis.OutcomeOf(f) != analysis.OutcomeNotApplicable
}

// itemOutcome is the outcome whose place a record takes in a route's order,
// which sorts by its priority: a repair or Protected keeps its own, and Not
// applicable stands with Review.
func itemOutcome(f analysis.Finding) analysis.Outcome {
	if o := analysis.OutcomeOf(f); o.Repair() || o == analysis.OutcomeProtected {
		return o
	}
	return analysis.OutcomeReview
}
