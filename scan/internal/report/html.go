package report

import (
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"html/template"
	"io"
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
	CallerLinks                       []reviewLink
	// SettingLinks lead to settings in the settings part whose records this
	// entry carries; the entry is not their cause.
	SettingLinks                               []reviewLink
	Types                                      []htmlTypePill
	Gaps                                       []analysis.Gap
	Findings, Review, Protected, NotApplicable int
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
	SharedCode                                     *htmlSharedCode
	SharedCodeMissing                              bool
	SensitiveFields                                []string
	EntryCount                                     int
	Findings, Review, Protected, NotApplicable     int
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
	shared, links, more := buildSharedCodeView(r, review.SettingUses)
	// Settings come first. Their counts are part of the report's totals.
	v.Settings = review.Settings
	if s := v.Settings; s != nil {
		v.Findings, v.Review, v.Protected, v.NotApplicable = s.Findings, s.Review, s.Protected, s.NotApplicable
		for _, set := range s.all() {
			for i := range set.Items {
				set.Items[i].SharedLinks, set.Items[i].SharedMore = links[set.Items[i].Use.ID], more[set.Items[i].Use.ID]
			}
		}
	}
	v.SharedCode = shared
	v.SharedCodeMissing = shared == nil && mode == "saved"
	v.SensitiveFields = sensitiveFieldLines(r.SensitiveFields)
	for _, row := range v.Rows {
		for i := range row.Items {
			row.Items[i].SharedLinks, row.Items[i].SharedMore = links[row.Items[i].Use.ID], more[row.Items[i].Use.ID]
		}
		for _, item := range row.Items {
			countItem(item.Finding, &row.Findings, &row.Review, &row.Protected, &row.NotApplicable)
			countItem(item.Finding, &v.Findings, &v.Review, &v.Protected, &v.NotApplicable)
		}
	}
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
