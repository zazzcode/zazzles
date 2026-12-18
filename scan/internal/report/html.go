package report

import (
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"html/template"
	"io"
	"slices"
	"sort"
	"strings"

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
	"score":              score,
	"strategy":           strategyTitle,
	"answerMeaningsNote": func() string { return analysispacks.AnswerMeaningsNote },
	"settingKind":        settingKindWords,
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
	// card, a page or a setting group; Elsewhere counts them, each once.
	ElsewhereLinks []htmlElsewhere
	Elsewhere      int
	// Pages are, on a page's row, the included files that another entry
	// opens directly.
	Pages                                      []*htmlPageNote
	Types                                      []htmlTypePill
	Gaps                                       []analysis.Gap
	Findings, Review, Protected, NotApplicable int
}

// htmlFigures are the figures at the top of the page: problems to check, each
// counted once, by part, and the entries and records they stand for.
type htmlFigures struct {
	Problems, Settings, Shared, Places, Cards, Single int
	Entries, Server, Browser, Records                 int
	Protected, NotApplicable                          int
}

// htmlShared is the shared code part: its cards in repair order and the
// other shared places of rule 1, as facts.
type htmlShared struct {
	Cards                     []*htmlCard
	Places                    int
	Findings, Review, Protect int
	Functions, EntryScoped    bool
	OtherVersion, NotRecorded bool
	Skipped, Only             []string
	Facts                     []htmlPlace
}

type htmlView struct {
	Counts                                         reviewCounts
	Run                                            *analysis.RunManifest
	PresentationVersion, SourcePresentationVersion int
	PresentationMode                               string
	RendererProducer                               analysis.RunProducer
	FullLabels                                     []reviewFullLabel
	Discovery                                      []analysis.DiscoveryProposal
	SortScript                                     template.JS
	ScriptHash                                     string
	Glossary                                       []analysis.FindingType
	CheckMatches                                   []analysis.CheckMatch
	Root                                           string
	Rows                                           []*htmlRow
	ClientRows                                     []*htmlRow
	Gaps                                           []analysis.Gap
	Limitations                                    []string
	LimitedRun, LimitedRunTitle                    string
	Practice                                       []analysis.PracticeObservation
	Skipped                                        []string
	Only                                           []string
	Settings                                       *htmlSettings
	Shared                                         *htmlShared
	SensitiveFields                                []string
	EntryCount                                     int
	Figures                                        htmlFigures
	// Start leads to the first row with an open result: a card, else a
	// setting group.
	Start                                      *reviewLink
	Findings, Review, Protected, NotApplicable int
	// HasNotApplicable is true when any record is Not applicable, so the page
	// offers the filter that shows them.
	HasNotApplicable bool
}

// HTML renders an in-memory report. Bare pre-v3 callers still receive their
// presentation alongside the HTML, as they did before the review renderer.
func HTML(w io.Writer, r *analysis.AnalysisReport) error {
	if r.SchemaVersion < 3 && r.SourceSchemaVersion == 0 {
		Enrich(r)
		return renderReviewHTML(w, r, nil, "regenerated", 0)
	}
	if r.SchemaVersion == analysis.ReportSchemaVersion && r.SourceSchemaVersion == 0 && r.PresentationVersion == 0 {
		copy := *r
		Enrich(&copy)
		return HTMLSaved(w, &copy, nil)
	}
	return HTMLStandaloneSaved(w, r)
}

// HTMLStandaloneSaved renders a decoded saved file without a run manifest.
// Use its native presentation when available, otherwise regenerate on a copy.
func HTMLStandaloneSaved(w io.Writer, r *analysis.AnalysisReport) error {
	if r.SchemaVersion == analysis.ReportSchemaVersion && r.SourceSchemaVersion == 0 &&
		r.PresentationVersion == 7 && len(r.Uses) == len(r.Findings) {
		return HTMLSaved(w, r, nil)
	}
	copy := *r
	Enrich(&copy)
	return renderReviewHTML(w, &copy, nil, "regenerated", r.PresentationVersion)
}

// HTMLSaved renders the supplied presentation and optional already validated
// run context without recomputing findings, groups or authority.
func HTMLSaved(w io.Writer, r *analysis.AnalysisReport, run *analysis.RunManifest) error {
	return renderReviewHTML(w, r, run, "saved", r.PresentationVersion)
}

func renderReviewHTML(w io.Writer, r *analysis.AnalysisReport, run *analysis.RunManifest, mode string, sourcePresentation int) error {
	review, err := BuildReview(r, run)
	if err != nil {
		return err
	}
	v := htmlView{Counts: review.Counts, Run: review.Run, Rows: review.Rows, PresentationVersion: r.PresentationVersion, PresentationMode: mode, SourcePresentationVersion: sourcePresentation,
		RendererProducer: currentRunProducer(), FullLabels: review.FullLabels,
		Discovery: r.Discovery, CheckMatches: r.CheckMatches, Glossary: r.FindingTypes, Root: r.Root,
		Gaps: r.Gaps, Limitations: r.Limitations, LimitedRun: analysis.LimitedRunNotice(r), LimitedRunTitle: limitedRunTitle(r), Practice: r.Practice, Skipped: r.SkippedFamilies, Only: r.OnlyFamilies}
	hash := sha256.Sum256([]byte(sortSource))
	v.ScriptHash = base64.StdEncoding.EncodeToString(hash[:])
	// Trust only the compiled-in script. Report/source values stay escaped.
	v.SortScript = template.JS(sortSource)
	h := review.Homes
	links, more := sharedPlaceLinks(r)
	attach := func(items []htmlItem) {
		for i := range items {
			items[i].SharedLinks, items[i].SharedMore = links[items[i].Use.ID], more[items[i].Use.ID]
		}
	}
	// Settings come first, then shared code, then the entries. Each part
	// counts the problems whose home it is, each once.
	v.Settings = review.Settings
	if s := v.Settings; s != nil {
		for _, set := range s.all() {
			attach(set.Items)
		}
	}
	v.Shared = &htmlShared{Cards: review.Cards, Places: h.Totals.Places, Functions: h.Functions, EntryScoped: sharedEntryScoped(r),
		Skipped: r.SkippedFamilies, Only: r.OnlyFamilies, NotRecorded: r.SharedCode == nil && mode == "saved",
		Findings: h.Totals.Shared.Findings, Review: h.Totals.Shared.Review, Protect: h.Totals.Shared.Protected}
	if r.SharedCode != nil {
		v.Shared.OtherVersion = r.SharedCode.Version != analysis.SharedCodeRuleVersion
		v.Shared.Facts = buildSharedFacts(r, h)
	}
	for _, c := range review.Cards {
		for _, op := range c.Operations {
			for _, p := range op.Problems {
				attach(p.Items)
			}
		}
	}
	v.SensitiveFields = sensitiveFieldLines(r.SensitiveFields)
	for _, row := range v.Rows {
		attach(row.Items)
	}
	for i := range r.Findings {
		if r.Findings[i].Status == "not_applicable" {
			v.HasNotApplicable = true
			break
		}
	}
	t := h.Totals
	all := t.Settings.Plus(t.Shared).Plus(t.Entries)
	v.Findings, v.Review, v.Protected, v.NotApplicable = all.Findings, all.Review, all.Protected, all.NotApplicable
	sort.SliceStable(v.Rows, func(i, j int) bool {
		a, b := v.Rows[i], v.Rows[j]
		if a.Findings != b.Findings {
			return a.Findings > b.Findings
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
	v.EntryCount = len(v.Rows)
	serverRows := make([]*htmlRow, 0, len(v.Rows))
	for _, row := range v.Rows {
		if strings.HasPrefix(row.SourceType, "Browser ") {
			v.ClientRows = append(v.ClientRows, row)
		} else {
			serverRows = append(serverRows, row)
		}
	}
	v.Rows = serverRows
	v.Figures = htmlFigures{Problems: all.Active(), Settings: t.Settings.Active(), Shared: t.Shared.Active(), Places: t.Places, Cards: t.Cards,
		Single: t.Entries.Active(), Entries: v.EntryCount, Server: len(serverRows), Browser: len(v.ClientRows), Records: t.Records,
		Protected: all.Protected, NotApplicable: all.NotApplicable}
	for _, c := range review.Cards {
		if c.Active > 0 {
			v.Start = &reviewLink{Anchor: c.Anchor, Label: c.Place}
			break
		}
	}
	if v.Start == nil && v.Settings != nil {
		for _, g := range v.Settings.Groups {
			if slices.ContainsFunc(g.Settings, func(s *htmlSetting) bool { return s.Findings+s.Review > 0 }) {
				v.Start = &reviewLink{Anchor: g.Anchor, Label: "Settings"}
				break
			}
		}
	}
	return htmlReport.Execute(w, v)
}
func displayLabel(value string) string {
	switch value {
	case "confirmed_vulnerability":
		return "Confirmed vulnerability · static analysis"
	case "poor_practice":
		return "Poor practice · remediate"
	case "observed_pattern":
		return "Legacy observation · review evidence"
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

// itemRank orders a route's records: established vulnerabilities, other findings, Review, Protected.
func itemRank(f analysis.Finding) int {
	switch {
	case f.RecordType == "finding" && f.Status == "confirmed_vulnerability":
		return 0
	case f.RecordType == "finding":
		return 1
	case f.RecordType == "protection":
		return 3
	default:
		return 2
	}
}

// limitedRunTitle heads the limited-run notice: a run with --judge-limit is a
// limited test run; an older report whose records a request limit left
// unjudged is a limited run.
func limitedRunTitle(r *analysis.AnalysisReport) string {
	if strings.HasPrefix(analysis.LimitedRunNotice(r), analysis.LimitedTestRunPrefix) {
		return "Limited test run"
	}
	return "Limited run"
}
