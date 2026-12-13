package cli

import (
	"cmp"
	"encoding/json"
	"fmt"
	"html"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/report"
)

// reportRuntimeRow is one row of the report's runtime lifecycle section: its key and status
// from the row's data attributes and its cells as text.
type reportRuntimeRow struct {
	Project, Runtime, Environment, Context, Status string
	Cells                                          []string
}

var (
	runtimeRowPattern  = regexp.MustCompile(`(?s)<tr data-runtime-row data-project="([^"]*)" data-runtime="([^"]*)" data-environment="([^"]*)" data-context="([^"]*)" data-status="([^"]*)">(.*?)</tr>`)
	runtimeCellPattern = regexp.MustCompile(`(?s)<td[^>]*>(.*?)</td>`)
	markupPattern      = regexp.MustCompile(`<[^>]+>`)
)

// htmlText is markup reduced to its text.
func htmlText(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(markupPattern.ReplaceAllString(s, " "))), " ")
}

// reportSection is the section of report.html with the data-section name.
func reportSection(t *testing.T, doc, name string) string {
	t.Helper()
	start := strings.Index(doc, `data-section="`+name+`"`)
	if start < 0 {
		t.Fatalf("report has no %s section", name)
	}
	end := strings.Index(doc[start:], "</section>")
	if end < 0 {
		t.Fatalf("%s section is not closed", name)
	}
	return doc[start : start+end]
}

func reportRuntimeRows(t *testing.T, doc string) []reportRuntimeRow {
	t.Helper()
	var rows []reportRuntimeRow
	for _, m := range runtimeRowPattern.FindAllStringSubmatch(reportSection(t, doc, "runtime"), -1) {
		row := reportRuntimeRow{Project: html.UnescapeString(m[1]), Runtime: html.UnescapeString(m[2]),
			Environment: html.UnescapeString(m[3]), Context: html.UnescapeString(m[4]), Status: html.UnescapeString(m[5])}
		for _, cell := range runtimeCellPattern.FindAllStringSubmatch(m[6], -1) {
			row.Cells = append(row.Cells, htmlText(cell[1]))
		}
		rows = append(rows, row)
	}
	return rows
}

// reportRowFor is the report row of a findings.runtimes summary row.
func reportRowFor(t *testing.T, rows []reportRuntimeRow, want model.RuntimeRow) reportRuntimeRow {
	t.Helper()
	for _, row := range rows {
		if row.Project == want.Project && row.Runtime == want.Runtime && row.Environment == want.Environment && row.Context == want.Context {
			return row
		}
	}
	t.Fatalf("report has no row for %s %s %s %q", want.Project, want.Runtime, want.Environment, want.Context)
	return reportRuntimeRow{}
}

// TestReportRuntimeZeroPackages: a project on an end-of-life runtime with no package finding
// renders its end-of-life rows with their declaration source and end date, and no package row.
func TestReportRuntimeZeroPackages(t *testing.T) {
	check := func(t *testing.T, out string) {
		t.Helper()
		f := findings(t, out)
		doc := reportDoc(t, out)
		if strings.Contains(doc, `class="library-row"`) {
			t.Error("report lists a package row")
		}
		rows := reportRuntimeRows(t, doc)
		if len(rows) != len(f.Runtimes.Summary) {
			t.Fatalf("%d report rows for %d summary rows", len(rows), len(f.Runtimes.Summary))
		}
		eol := 0
		for _, want := range f.Runtimes.Summary {
			if want.Status != "eol" {
				continue
			}
			eol++
			row := reportRowFor(t, rows, want)
			text := strings.Join(row.Cells, " | ")
			if row.Status != "eol" || !strings.Contains(text, "eol") {
				t.Errorf("%s row: status %q, cells %s", want.Environment, row.Status, text)
			}
			for _, d := range rowDeclarations(f, want) {
				if !strings.Contains(text, d.File) {
					t.Errorf("%s row does not name its source %s: %s", want.Environment, d.File, text)
				}
			}
			for _, line := range want.Lines {
				if line.End != "" && !strings.Contains(text, line.End) {
					t.Errorf("%s row does not show the end %s: %s", want.Environment, line.End, text)
				}
			}
		}
		if eol == 0 {
			t.Fatal("fixture has no end-of-life row")
		}
	}
	t.Run("php", func(t *testing.T) {
		fakeTools(t)
		dir := t.TempDir()
		target := cloneFixture(t, dir, "runtime/eol-php")
		out := filepath.Join(dir, "out")
		clean := composerFakePass{stdout: composerClean}
		installFakeComposer(t, target, "", target, clean, clean)
		expect(t, 0, lifecycleEnv(), "run", "--target", target, "--out", out, "--no-input")
		check(t, out)
	})
	t.Run("node", func(t *testing.T) {
		_, out := lifecycleRun(t, "eol-node", 0)
		check(t, out)
	})
	t.Run("python", func(t *testing.T) {
		_, out := lifecycleRun(t, "eol-python", 0)
		check(t, out)
	})
}

// replayMarker matches the lifecycle assessment marker of a replayed bundle in report.html and
// summary.md.
var replayMarker = regexp.MustCompile("<code>replayed</code> by <code>[a-z_]+</code>|`replayed` by `[a-z_]+`")

// withoutReplayMarker reads a report or summary as its fresh run shows it: a replay differs from
// the fresh assessment only by the lifecycle assessment marker.
func withoutReplayMarker(data []byte) []byte {
	return replayMarker.ReplaceAllFunc(data, func(m []byte) []byte {
		if m[0] == '<' {
			return []byte("<code>fresh</code>")
		}
		return []byte("`fresh`")
	})
}

// runtimeBlockText is the first-screen runtime block of report.html and summary.md's runtime
// block, each as text.
func runtimeBlockText(t *testing.T, out string) (string, string) {
	t.Helper()
	doc := reportDoc(t, out)
	_, block, ok := strings.Cut(doc, `data-block="runtime"`)
	block, _, _ = strings.Cut(block, "</div>")
	if !ok {
		t.Fatalf("%s has no runtime block", out)
	}
	_, md, ok := strings.Cut(string(get(t, filepath.Join(out, "summary.md"))), "\n## Runtime lifecycle\n")
	if !ok {
		t.Fatalf("%s summary.md has no runtime block", out)
	}
	md, _, _ = strings.Cut(md, "\nDetail: ")
	md, _, _ = strings.Cut(md, "\n"+attentionHeading)
	return htmlText(block), md
}

// attentionHeading opens the rows needing attention that summary.md lists below its runtime
// block.
const attentionHeading = "Rows needing attention (`eol`, `ending` or `unknown`): "

// summaryAttentionLines are the rows needing attention summary.md lists, with the line that
// counts the rest when there is one.
func summaryAttentionLines(t *testing.T, out string) []string {
	t.Helper()
	_, rows, ok := strings.Cut(string(get(t, filepath.Join(out, "summary.md"))), "\n"+attentionHeading)
	if !ok {
		return nil
	}
	_, rows, _ = strings.Cut(rows, "\n\n")
	rows, _, _ = strings.Cut(rows, "\n\n")
	return strings.Split(rows, "\n")
}

// TestReportRuntimeAvailability: every view states what the lifecycle evidence lacks and why:
// recommendations or package freshness not requested, a failed or skipped (offline)
// recommendation provider, a bundle written before lifecycle capture, and a replayed assessment
// with both times.
func TestReportRuntimeAvailability(t *testing.T) {
	statements := []string{recommendationsNotRequestedText, providerFailedText, providerSkippedText, freshnessNotRequestedText, notRecordedText}
	check := func(t *testing.T, out string, want ...string) (string, string) {
		t.Helper()
		block, md := runtimeBlockText(t, out)
		section := htmlText(reportSection(t, reportDoc(t, out), "runtime"))
		header := queryRuntimeLines(t, out)[0]
		for _, s := range statements {
			wanted := slices.Contains(want, s)
			for view, text := range map[string]string{"block": block, "summary": md, "section": section, "query": header} {
				if strings.Contains(text, s) != wanted {
					t.Errorf("%s: %q present %v, want %v:\n%s", view, s, !wanted, wanted, text)
				}
			}
		}
		return block, md
	}
	t.Run("no flags", func(t *testing.T) {
		_, out := lifecycleRun(t, "eol-node", 0)
		block, _ := check(t, out, recommendationsNotRequestedText, freshnessNotRequestedText)
		if !strings.Contains(block, "fresh") || strings.Contains(block, "replayed") {
			t.Errorf("marker: %s", block)
		}
	})
	t.Run("failing provider", func(t *testing.T) {
		failing := adviceTransport(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 500, Body: http.NoBody}, nil
		})
		out := nodeFixtureRunOn(t, "node-floor", failing, nil)
		check(t, out, providerFailedText, freshnessNotRequestedText)
	})
	t.Run("timed-out provider", func(t *testing.T) {
		timedOut := adviceTransport(func(*http.Request) (*http.Response, error) { return nil, os.ErrDeadlineExceeded })
		out := nodeFixtureRunOn(t, "node-floor", timedOut, nil)
		if companion := string(get(t, filepath.Join(out, companionName))); !strings.Contains(companion, `"metadata_timeout"`) ||
			strings.Contains(companion, `"metadata_unavailable"`) {
			t.Fatal("the companion does not record only timed-out lookups")
		}
		check(t, out, providerFailedText, freshnessNotRequestedText)
	})
	t.Run("offline provider", func(t *testing.T) {
		out := nodeFixtureRun(t, "node-ordering", nil, "--offline")
		if companion := string(get(t, filepath.Join(out, companionName))); !strings.Contains(companion, `"metadata_missing"`) {
			t.Fatal("the companion records no skipped lookup")
		}
		check(t, out, providerSkippedText, freshnessNotRequestedText)
	})
	t.Run("package freshness requested", func(t *testing.T) {
		_, out := lifecycleRun(t, "eol-python", 0, "--package-freshness")
		check(t, out, recommendationsNotRequestedText)
	})
	t.Run("scope prod", func(t *testing.T) {
		_, all := lifecycleRun(t, "eol-node", 0)
		_, prod := lifecycleRun(t, "eol-node", 0, "--scope", "prod")
		blockAll, _ := check(t, all, recommendationsNotRequestedText, freshnessNotRequestedText)
		blockProd, _ := check(t, prod, recommendationsNotRequestedText, freshnessNotRequestedText)
		if blockAll != blockProd {
			t.Errorf("scope changed the block:\n%s\n%s", blockAll, blockProd)
		}
		if !slices.Equal(queryRuntimeLines(t, all)[1:], queryRuntimeLines(t, prod)[1:]) {
			t.Error("scope changed the runtime rows")
		}
		if header := queryRuntimeLines(t, prod)[0]; !strings.Contains(header, `"scope":"prod"`) {
			t.Errorf("header does not state the scope: %s", header)
		}
	})
	t.Run("pre-19 bundle", func(t *testing.T) {
		out := filepath.Join(t.TempDir(), "legacy10")
		copyTree(t, "../testdata/recommendations/legacy10", out)
		expect(t, 0, testEnv(), "report", "--out", out)
		block, _ := check(t, out, notRecordedText, freshnessNotRequestedText)
		if strings.Contains(block, "Runtime status") {
			t.Errorf("a pre-19 bundle shows lifecycle rows: %s", block)
		}
		if strings.Contains(queryRuntimeLines(t, out)[0], `"lifecycle":"recorded"`) {
			t.Error("query states a lifecycle for a pre-19 bundle")
		}
	})
	t.Run("enriched raw bundle", func(t *testing.T) {
		out := nodeFixtureRun(t, "node-floor", nil)
		env := lifecycleEnv()
		later := lifecycleTime.Add(48 * time.Hour)
		env.Now = func() time.Time { return later }
		env.advisoryTransport = adviceTransport(noAdvisoryLookup)
		env.packageTransport = runtimeFixtureRegistry(t, "node-floor")
		expect(t, 0, env, "enrich", "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0")
		block, md := check(t, out, freshnessNotRequestedText)
		for _, want := range []string{"replayed by enrich", "2026-12-12T00:00:00Z", "2026-12-14T00:00:00Z"} {
			if !strings.Contains(block, want) || !strings.Contains(strings.ReplaceAll(md, "`", ""), want) {
				t.Errorf("block lacks %q:\n%s\n%s", want, block, md)
			}
		}
		header := queryRuntimeLines(t, out)[0]
		if !strings.Contains(header, `"assessment":"replayed","replayed_by":"enrich"`) || !strings.Contains(header, `"candidate_assessed_at":"2026-12-14T00:00:00Z"`) {
			t.Errorf("query header: %s", header)
		}
	})
}

const (
	recommendationsNotRequestedText = "recommendations not requested"
	providerFailedText              = "recommendation provider failed"
	providerSkippedText             = "recommendation provider skipped"
	freshnessNotRequestedText       = "package freshness not requested"
	notRecordedText                 = "lifecycle not recorded (older bundle)"
)

// queryRuntimeLines runs audit query runtime on a bundle and returns its lines.
func queryRuntimeLines(t *testing.T, out string, extra ...string) []string {
	t.Helper()
	return strings.Split(strings.TrimSuffix(queryOK(t, append([]string{"runtime", "--bundle", out}, extra...)...), "\n"), "\n")
}

// runtimeQueryRow is the key and values of one runtime line of audit query runtime.
type runtimeQueryRow struct {
	Kind, Project, Runtime, Environment, Context, Status, Suggested string
	Baseline                                                        *struct {
		Evaluated string `json:"evaluated"`
	} `json:"baseline"`
}

// parityFixtures audits every runtime lifecycle fixture as its own test does.
func parityFixtures(t *testing.T) map[string]string {
	t.Helper()
	outs := map[string]string{}
	for fixture, code := range map[string]int{"eol-node": 0, "eol-python": 0, "multi": 0, "hostile": 3} {
		_, outs[fixture] = lifecycleRun(t, fixture, code)
	}
	// The Agent's standard capture: a project whose copies are not computed (pinned Python)
	// still has a runtime baseline the digest states.
	_, outs["eol-python facts"] = lifecycleRun(t, "eol-python", 0, "--remediation-facts", "--offline")
	fakeTools(t)
	dir := t.TempDir()
	for name, extra := range map[string][]string{"eol-php": nil, "eol-php facts": {"--remediation-facts", "--offline"}} {
		target := cloneFixture(t, filepath.Join(dir, strings.ReplaceAll(name, " ", "-")), "runtime/eol-php")
		outs[name] = filepath.Join(dir, strings.ReplaceAll(name, " ", "-"), "out")
		clean := composerFakePass{stdout: composerClean}
		installFakeComposer(t, target, "", target, clean, clean)
		expect(t, 0, lifecycleEnv(), append([]string{"run", "--target", target, "--out", outs[name], "--no-input"}, extra...)...)
	}
	for _, fixture := range []string{"node-floor", "node-ordering"} {
		outs[fixture] = nodeFixtureRun(t, fixture, nil)
	}
	outs["php-conflict"] = phpFixtureRun(t, "php-conflict", nil)
	for _, fixture := range []string{"python-eol-plan", "python-markers", "python-unbound"} {
		outs[fixture] = pythonFixtureRun(t, fixture, pythonFixtureRegistry(t, fixture, nil), nil)
	}
	// Floating, file-reference, disabled, undeclared and conflicting bindings, audited as
	// TestLifecycleBindings does.
	pythonTool(t, "pip-audit", "2.10.1", "", get(t, "../testdata/pip-audit/outputs/clean.json"), 0)
	target := cloneFixture(t, dir, "runtime/bindings")
	outs["bindings"] = filepath.Join(dir, "bindings-out")
	expect(t, 3, lifecycleEnv(), "run", "--target", target, "--out", outs["bindings"], "--no-input", "--ecosystems", "npm,python,php")
	return outs
}

// TestRuntimeLifecycleParity: findings.runtimes, the report section, the first-screen block,
// summary.md, the digest condition and audit query runtime state the same rows, statuses,
// suggested lines and evaluation runtimes on every lifecycle fixture.
func TestRuntimeLifecycleParity(t *testing.T) {
	for fixture, out := range parityFixtures(t) {
		t.Run(fixture, func(t *testing.T) {
			f := findings(t, out)
			baselines, moves := map[string]string{}, map[string]*facts.RuntimeBaseline{}
			if f.Remediation != nil && f.Remediation.Path != "" {
				for _, entry := range companionCandidates(t, out) {
					if entry.Runtime != nil {
						baselines[entry.Dir], moves[entry.Dir] = entry.Runtime.Evaluated, entry.Runtime
					}
				}
			}
			checkRowParity(t, out, f.Runtimes, baselines)
			checkBlockTallies(t, out, f.Runtimes)
			checkDigestCondition(t, out, f, moves)
			checkSummaryRows(t, out, f, moves)
		})
	}
}

// checkSummaryRows: summary.md lists the rows needing attention in summary order with their
// key, status, conflict mark, ends, suggested line, first declaration source, evaluation runtime,
// blockers and missing evidence, at most 10, and counts the rest.
func checkSummaryRows(t *testing.T, out string, f model.Findings, baselines map[string]*facts.RuntimeBaseline) {
	t.Helper()
	r := f.Runtimes
	var want []model.RuntimeRow
	for _, row := range r.Summary {
		if row.Status != "supported" {
			want = append(want, row)
		}
	}
	got := summaryAttentionLines(t, out)
	if len(want) == 0 {
		if got != nil {
			t.Errorf("summary.md lists rows needing attention: %v", got)
		}
		return
	}
	shown := min(len(want), 10)
	if rest := len(want) - shown; rest > 0 {
		if len(got) != shown+1 || got[shown] != fmt.Sprintf("- %d more: `audit query runtime --bundle <this folder>`.", rest) {
			t.Fatalf("summary.md shows %d lines for %d rows needing attention: %v", len(got), len(want), got)
		}
	} else if len(got) != shown {
		t.Fatalf("summary.md shows %d lines for %d rows needing attention: %v", len(got), len(want), got)
	}
	for i, row := range want[:shown] {
		line := strings.ReplaceAll(got[i], "`", "")
		parts := []string{row.Project + " " + row.Runtime + " " + row.Environment, ": " + row.Status, "; end "}
		if len(row.Reasons) > 0 {
			parts = append(parts, ": "+row.Status+" ("+strings.Join(row.Reasons, ", ")+"); end ")
		}
		if row.Context != "" {
			parts = append(parts, " "+row.Context+": ")
		}
		for _, l := range row.Lines {
			parts = append(parts, l.Line+": ")
			if l.End != "" {
				parts = append(parts, l.End)
			}
		}
		if row.Suggested != "" {
			parts = append(parts, "; suggested "+row.Suggested)
		}
		if row.Conflict {
			parts = append(parts, ", conflict; end ")
		}
		if declarations := rowDeclarations(f, row); len(declarations) > 0 {
			parts = append(parts, "; source "+declarations[0].File)
		}
		if base := baselines[row.Project]; base != nil && base.Runtime == row.Runtime {
			parts = append(parts, "; evaluated "+row.Runtime+" "+cmp.Or(base.Evaluated, "none")+" (current ", "blockers")
		} else {
			parts = append(parts, "; not evaluated")
		}
		for _, limit := range row.Limits {
			parts = append(parts, limit)
		}
		if len(row.Limits) > 0 {
			parts = append(parts, "; missing ")
		}
		for _, part := range parts {
			if !strings.Contains(line, part) {
				t.Errorf("summary row %d lacks %q: %s", i, part, got[i])
			}
		}
	}
}

// checkRowParity: the report section and the query state each summary row's key, status,
// suggested line and evaluation runtime, in summary order.
func checkRowParity(t *testing.T, out string, r *model.Runtimes, baselines map[string]string) {
	t.Helper()
	rows := reportRuntimeRows(t, reportDoc(t, out))
	var queried []runtimeQueryRow
	for _, line := range queryRuntimeLines(t, out)[1:] {
		var row runtimeQueryRow
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			t.Fatal(err)
		}
		queried = append(queried, row)
	}
	if len(rows) != len(r.Summary) || len(queried) != len(r.Summary) {
		t.Fatalf("%d summary rows, %d report rows, %d query rows", len(r.Summary), len(rows), len(queried))
	}
	for i, want := range r.Summary {
		row, q := rows[i], queried[i]
		key := []string{want.Project, want.Runtime, want.Environment, want.Context, want.Status}
		if !slices.Equal([]string{row.Project, row.Runtime, row.Environment, row.Context, row.Status}, key) ||
			!slices.Equal([]string{q.Project, q.Runtime, q.Environment, q.Context, q.Status}, key) || q.Kind != "runtime" {
			t.Errorf("row %d: summary %v, report %+v, query %+v", i, key, row, q)
		}
		if q.Suggested != want.Suggested || want.Suggested != "" && !strings.Contains(row.Cells[6], want.Suggested) {
			t.Errorf("row %d suggested %q: report %q, query %q", i, want.Suggested, row.Cells[6], q.Suggested)
		}
		evaluated, evaluatedOK := baselines[want.Project]
		switch {
		case evaluatedOK && evaluated != "" && !strings.Contains(row.Cells[7], evaluated):
			t.Errorf("row %d evaluation runtime %q, want %s", i, row.Cells[7], evaluated)
		case evaluatedOK && (q.Baseline == nil || q.Baseline.Evaluated != evaluated):
			t.Errorf("row %d query baseline %+v, want %s", i, q.Baseline, evaluated)
		case !evaluatedOK && (row.Cells[7] != "not evaluated" || q.Baseline != nil):
			t.Errorf("row %d without a baseline: report %q, query %+v", i, row.Cells[7], q.Baseline)
		}
	}
}

// checkBlockTallies: the first-screen block and summary.md state each runtime's worst status
// and its row count per status.
func checkBlockTallies(t *testing.T, out string, r *model.Runtimes) {
	t.Helper()
	worst, counts := map[string]string{}, map[string]map[string]int{}
	for _, want := range r.Summary {
		if counts[want.Runtime] == nil {
			counts[want.Runtime], worst[want.Runtime] = map[string]int{}, want.Status
		}
		counts[want.Runtime][want.Status]++
		if model.RuntimeStatusRank(want.Status) > model.RuntimeStatusRank(worst[want.Runtime]) {
			worst[want.Runtime] = want.Status
		}
	}
	block, md := runtimeBlockText(t, out)
	plain := strings.ReplaceAll(md, "`", "")
	for runtime, status := range worst {
		n := 0
		for _, c := range counts[runtime] {
			n += c
		}
		clause := runtime + " " + status + " ("
		if !strings.Contains(block, clause) || !strings.Contains(plain, clause) {
			t.Errorf("block or summary lacks %q:\n%s\n%s", clause, block, md)
		}
		for s, c := range counts[runtime] {
			if part := fmt.Sprintf("%d %s", c, s); !strings.Contains(block, part) || !strings.Contains(plain, part) {
				t.Errorf("block or summary lacks %q for %s", part, runtime)
			}
		}
		if of := fmt.Sprintf("of %d row", n); !strings.Contains(block, of) || !strings.Contains(plain, of) {
			t.Errorf("block or summary lacks %q for %s", of, runtime)
		}
	}
}

// checkDigestCondition: the digest names a project's worst lifecycle status when it has runtime
// declarations and no runtime baseline, and states the baseline (runtime, current release and
// status, the line the targets assume) on the project's run conditions line whenever there is
// one, whether or not its copies were computed; never both.
func checkDigestCondition(t *testing.T, out string, f model.Findings, baselines map[string]*facts.RuntimeBaseline) {
	t.Helper()
	digest := string(get(t, filepath.Join(out, digestName)))
	for _, p := range f.Projects {
		projectWorst, declared, runtime := "", false, ""
		for _, want := range f.Runtimes.Summary {
			if want.Project == p.Dir && want.Ecosystem == p.Ecosystem {
				runtime, declared = want.Runtime, declared || len(want.Declarations) > 0
				if projectWorst == "" || model.RuntimeStatusRank(want.Status) > model.RuntimeStatusRank(projectWorst) {
					projectWorst = want.Status
				}
			}
		}
		base := baselines[p.Dir]
		// The digest leaves out a disabled-platform baseline, which never moves.
		hasBaseline := base != nil && base.CurrentSource != "platform-disabled"
		condition := "`" + runtime + "` lifecycle `" + projectWorst + "`"
		// A project whose copies were not computed (Composer, pinned Python) gets the condition
		// or the baseline too, on its own run conditions line.
		_, line, _ := strings.Cut(digest, "- Project `"+p.Dir+"` (")
		line, _, _ = strings.Cut(line, "\n")
		if declared && !hasBaseline && !strings.Contains(line, condition) {
			t.Errorf("digest lacks %s for %s: %s", condition, p.Dir, line)
		}
		if base != nil && strings.Contains(digest, condition) {
			t.Errorf("digest states the lifecycle condition beside the baseline of %s", p.Dir)
		}
		if !hasBaseline {
			continue
		}
		want := "Runtime: `" + base.Runtime + "` "
		if base.Current != "" {
			want += "`" + base.Current + "` (" + base.CurrentStatus + ")"
		} else {
			want += "not bound by the project"
		}
		if !strings.Contains(line, want) {
			t.Errorf("digest lacks the baseline %q for %s: %s", want, p.Dir, line)
		}
		if base.Recommended != "" && !strings.Contains(line, "targets assume `"+base.Recommended+"`") {
			t.Errorf("digest lacks the recommended line %s for %s: %s", base.Recommended, p.Dir, line)
		}
	}
}

// TestRuntimeReportDisclosureAndCaps: hostile declaration text is escaped and the local-path
// sentinel never reaches a view; 31 runtime rows show 30 and collapse the rest; the first screen
// with its runtime block stays within its budget.
func TestRuntimeReportDisclosureAndCaps(t *testing.T) {
	t.Run("hostile fixture", func(t *testing.T) {
		_, out := lifecycleRun(t, "hostile", 3)
		views := map[string]string{"report.html": reportDoc(t, out), "summary.md": string(get(t, filepath.Join(out, "summary.md"))),
			"digest.md": string(get(t, filepath.Join(out, digestName))), "query": queryOK(t, "runtime", "--bundle", out, "--declarations")}
		for name, view := range views {
			for _, leak := range []string{"zz-sentinel", "<script>alert", "\x1b", "\a"} {
				// The query prints JSON strings, which carry markup as text, as every query does.
				if strings.Contains(view, leak) && !(name == "query" && leak == "<script>alert") {
					t.Errorf("%s holds %q", name, leak)
				}
			}
		}
		if !strings.Contains(views["query"], `"declaration_oversized"`) {
			t.Error("the query omits the oversized declaration's limit")
		}
	})
	hostile := "<img src=x onerror=alert(1)> /Users/zz-sentinel/secret"
	rows := make([]model.RuntimeRow, 31)
	for i := range rows {
		rows[i] = model.RuntimeRow{Project: fmt.Sprintf("app-%02d", i), Ecosystem: "npm", Runtime: "node", Environment: "project",
			Status: "eol", Governing: "floor", Reasons: []string{}, Listed: []model.RuntimeListed{}, Declarations: []string{"rd:1"},
			Limits: []string{}, Lines: []model.RuntimeLine{{Line: "16", Status: "eol", End: "2023-09-11", Precision: "day"}}}
	}
	f := model.Findings{Target: "caps", GeneratedAt: "2026-12-12T00:00:00Z", Scope: "all", Layout: "single",
		Runtimes: &model.Runtimes{Algorithm: "audit-lifecycle-1", AssessedAt: "2026-12-12T00:00:00Z",
			Schedule: model.RuntimeScheduleState{ID: "runtime-schedules", SHA256: strings.Repeat("a", 64)}, Summary: rows,
			Declarations: []model.RuntimeDeclaration{{ID: "rd:1", Project: "app-00", Runtime: "node", Source: "engines", File: "package.json",
				Line: 1, Field: "engines.node", Environment: "project", Binding: "direct", Declaration: hostile, Kind: "floor", Limits: []string{}}},
			Limits: []string{}}}
	var doc, md strings.Builder
	if err := report.WriteHTML(&doc, f); err != nil {
		t.Fatal(err)
	}
	if err := report.WriteSummary(&md, f); err != nil {
		t.Fatal(err)
	}
	t.Run("escaping", func(t *testing.T) {
		if strings.Contains(doc.String(), "<img") || !strings.Contains(doc.String(), "&lt;img src=x onerror=alert(1)&gt;") {
			t.Error("the declaration text is not escaped")
		}
	})
	t.Run("30-row rule", func(t *testing.T) {
		section := reportSection(t, doc.String(), "runtime")
		shown, rest, ok := strings.Cut(section, "<details><summary>1 more runtime rows</summary>")
		if !ok || strings.Count(shown, "data-runtime-row") != 30 || strings.Count(rest, "data-runtime-row") != 1 {
			t.Errorf("rows are not capped at 30: %d shown", strings.Count(shown, "data-runtime-row"))
		}
		if lines := strings.Count(md.String(), "\n- ") - strings.Count(md.String(), "\n- Limits"); !strings.Contains(md.String(), "`node` `eol` (31 `eol` of 31 rows)") {
			t.Errorf("summary block does not count the rows (%d lines):\n%s", lines, md.String())
		}
	})
	t.Run("summary rows needing attention", func(t *testing.T) {
		_, rows, ok := strings.Cut(md.String(), "\n"+attentionHeading+"31 of 31 rows.\n\n")
		rows, _, _ = strings.Cut(rows, "\n\n")
		listed := strings.Split(rows, "\n")
		if !ok || len(listed) != 11 || listed[0] != "- `app-00` `node` `project`: `eol`; end `16: 2023-09-11`; no suggested line; "+
			"source `package.json:1 engines.node (engines, direct)`; not evaluated." ||
			listed[10] != "- 21 more: `audit query runtime --bundle <this folder>`." {
			t.Errorf("rows needing attention are not capped at 10:\n%s", md.String())
		}
	})
	t.Run("first screen budget", func(t *testing.T) {
		// A project beyond the first has its own allowance; one project keeps the fixed budget.
		if got := report.FirstScreenBudget(0, 0, 3) - report.FirstScreenBudget(0, 0, 1); got != 2*report.FirstScreenPerProject ||
			report.FirstScreenBudget(0, 0, 0) != report.FirstScreenFixed || report.FirstScreenBudget(0, 0, 1) != report.FirstScreenFixed {
			t.Errorf("per-project allowance: two more projects add %d", got)
		}
		for name, out := range map[string]string{"eol-node": lifecycleOut(t, "eol-node"), "php-conflict": phpFixtureRun(t, "php-conflict", nil),
			"two-controllers": queryTwoControllers(t), "multi": lifecycleOut(t, "multi")} {
			doc := reportDoc(t, out)
			s := screenOffsets(t, doc)
			if want := map[string]int{"multi": 3}[name]; want != 0 && s.projects != want {
				t.Errorf("%s: %d projects counted, want %d", name, s.projects, want)
			}
			if s.leftEnd > s.budgetFor() {
				t.Errorf("%s: Left open ends at byte %d, over the budget %d", name, s.leftEnd, s.budgetFor())
			}
			block, _ := runtimeBlockText(t, out)
			_, html, _ := strings.Cut(doc, `data-block="runtime"`)
			html, _, _ = strings.Cut(html, "</div>")
			if lines := strings.Count(html, "<li>"); lines > 4 {
				t.Errorf("the runtime block has %d lines: %s", lines, block)
			}
		}
	})
}

// lifecycleOut is the bundle of a lifecycle fixture audited at lifecycleTime.
func lifecycleOut(t *testing.T, fixture string) string {
	t.Helper()
	_, out := lifecycleRun(t, fixture, 0)
	return out
}

// swapRunObject replaces one inline object of a bundle's raw/run.json with another bundle's.
func swapRunObject(t *testing.T, bundle, from, key string) {
	t.Helper()
	var source map[string]json.RawMessage
	if err := json.Unmarshal(get(t, filepath.Join(from, "raw", "run.json")), &source); err != nil {
		t.Fatal(err)
	}
	editJSON(t, filepath.Join(bundle, "raw", "run.json"), func(doc map[string]any) {
		var value any
		if err := json.Unmarshal(source[key], &value); err != nil {
			t.Fatal(err)
		}
		doc[key] = value
	})
}

// TestQueryRuntime: audit query runtime prints a header and the summary rows its filters key,
// refuses an unknown project, runtime, --scope and a table format, prints the measured-release
// schema, and a swapped inline lifecycle object or schedule fails validation with exit 3.
func TestQueryRuntime(t *testing.T) {
	out := lifecycleOut(t, "multi")
	f := findings(t, out)
	rowsOf := func(args ...string) []runtimeQueryRow {
		t.Helper()
		lines := queryRuntimeLines(t, out, args...)
		if !strings.Contains(lines[0], `"kind":"header","scope":"all","lifecycle":"recorded"`) {
			t.Fatalf("header: %s", lines[0])
		}
		var rows []runtimeQueryRow
		for _, line := range lines[1:] {
			var row runtimeQueryRow
			if err := json.Unmarshal([]byte(line), &row); err != nil {
				t.Fatal(err)
			}
			rows = append(rows, row)
		}
		return rows
	}
	for _, tc := range []struct {
		name string
		args []string
		keep func(model.RuntimeRow) bool
	}{
		{"all", nil, func(model.RuntimeRow) bool { return true }},
		{"project", []string{"--project", "services/api"}, func(r model.RuntimeRow) bool { return r.Project == "services/api" }},
		{"runtime", []string{"--runtime", "node"}, func(r model.RuntimeRow) bool { return r.Runtime == "node" }},
		{"environment", []string{"--environment", "ci"}, func(r model.RuntimeRow) bool { return r.Environment == "ci" }},
		{"combined", []string{"--project", ".", "--environment", "runtime"}, func(r model.RuntimeRow) bool {
			return r.Project == "." && r.Environment == "runtime"
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var want []string
			for _, row := range f.Runtimes.Summary {
				if tc.keep(row) {
					want = append(want, row.Project+"|"+row.Environment+"|"+row.Context)
				}
			}
			var got []string
			for _, row := range rowsOf(tc.args...) {
				got = append(got, row.Project+"|"+row.Environment+"|"+row.Context)
			}
			if len(want) == 0 || !slices.Equal(got, want) {
				t.Errorf("rows %v, want %v", got, want)
			}
		})
	}
	t.Run("declarations", func(t *testing.T) {
		line := queryRuntimeLines(t, out, "--project", "services/api", "--environment", "local", "--declarations")[1]
		if !strings.Contains(line, `"file":"services/api/.python-version"`) || !strings.Contains(line, `"source":"python_version_file"`) {
			t.Errorf("declarations not expanded: %s", line)
		}
	})
	t.Run("usage", func(t *testing.T) {
		for _, tc := range []struct {
			args []string
			want string
		}{
			{[]string{"--project", "nowhere"}, `"error":"unknown_project"`},
			{[]string{"--runtime", "ruby"}, "--runtime must be node, python or php"},
			{[]string{"--scope", "prod"}, "--scope does not apply to runtime"},
			{[]string{"--format", "table"}, "--format must be jsonl for runtime"},
		} {
			r := queryRun(append([]string{"runtime", "--bundle", out}, tc.args...)...)
			if r.code != 2 || !strings.Contains(r.stderr, tc.want) {
				t.Errorf("%v: exit %d, stderr %s", tc.args, r.code, r.stderr)
			}
		}
		if got := queryOK(t, "schema", "runtime-evidence"); !strings.Contains(got, "zazzles.audit.runtime-observation/v1") {
			t.Errorf("schema runtime-evidence: %.200s", got)
		}
	})
	t.Run("swapped objects", func(t *testing.T) {
		other := lifecycleOut(t, "eol-node")
		useSnapshot(t, freshness.Embedded())
		otherSchedule := lifecycleOut(t, "multi")
		for _, tc := range []struct{ key, from string }{{"runtime_lifecycle", other}, {"runtime_schedules", otherSchedule}} {
			bundle := filepath.Join(t.TempDir(), "bundle")
			copyTree(t, out, bundle)
			queryOK(t, "validate", "--bundle", bundle)
			swapRunObject(t, bundle, tc.from, tc.key)
			for _, sub := range []string{"validate", "runtime"} {
				if r := queryRun(sub, "--bundle", bundle); r.code != 3 || !strings.Contains(r.stdout+r.stderr, "runtime") {
					t.Errorf("%s swapped, query %s: exit %d\n%s%s", tc.key, sub, r.code, r.stdout, r.stderr)
				}
			}
		}
	})
	t.Run("tampered object naming another algorithm", func(t *testing.T) {
		bundle := filepath.Join(t.TempDir(), "bundle")
		copyTree(t, out, bundle)
		editLifecycle(t, bundle, func(raw map[string]any) {
			raw["declarations"] = raw["declarations"].([]any)[1:]
			raw["assessed_at"], raw["algorithm"] = "2020-01-01T00:00:00Z", "audit-lifecycle-0"
		})
		for _, sub := range []string{"validate", "runtime"} {
			if r := queryRun(sub, "--bundle", bundle); r.code != 3 || !strings.Contains(r.stdout+r.stderr, "algorithm") {
				t.Errorf("query %s: exit %d\n%s%s", sub, r.code, r.stdout, r.stderr)
			}
		}
	})
	t.Run("genuine older algorithm", func(t *testing.T) {
		bundle := filepath.Join(t.TempDir(), "bundle")
		copyTree(t, out, bundle)
		editLifecycle(t, bundle, func(raw map[string]any) { raw["algorithm"] = "audit-lifecycle-0" })
		q, err := openQuery(bundle)
		if err != nil {
			t.Fatal(err)
		}
		defer q.close()
		saved, err := q.loadFindings()
		if err != nil {
			t.Fatal(err)
		}
		// findings.runtimes of the same older algorithm is the saved derivation and stays as saved.
		older := *saved.Runtimes
		older.Algorithm = "audit-lifecycle-0"
		saved.Runtimes = &older
		if err := q.lifecycleMismatch(saved); err != nil {
			t.Errorf("an older-algorithm bundle is refused: %v", err)
		}
	})
}

// TestReevaluateMigrationIntoNewFolder: the evaluator migration docs/audit documents,
// `audit ingest --raw <bundle>/raw --reevaluate --out <new folder>`, run on a copy of the frozen
// evaluator-10 bundle offline, writes an evaluator-11 bundle into the new folder and leaves every
// byte of the source unchanged.
func TestReevaluateMigrationIntoNewFolder(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "legacy10")
	copyTree(t, "../testdata/recommendations/legacy10", source)
	before := treeDigests(t, source)
	env := replayEnv(t, fixedTime.AddDate(1, 0, 0))
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	migrated := filepath.Join(dir, "migrated")
	expect(t, 0, env, "ingest", "--raw", filepath.Join(source, "raw"), "--reevaluate", "--out", migrated)
	if after := treeDigests(t, source); !maps.Equal(before, after) {
		t.Fatal("the migration changed the source bundle")
	}
	var m manifest
	if err := json.Unmarshal(get(t, filepath.Join(migrated, "raw", "run.json")), &m); err != nil {
		t.Fatal(err)
	}
	if m.CandidateEvaluationVersion == nil || *m.CandidateEvaluationVersion != recommendationEvaluator || recommendationEvaluator != 11 ||
		m.ReevaluatedFrom == nil {
		t.Fatalf("migrated run.json: evaluator %v, reevaluated from %+v", m.CandidateEvaluationVersion, m.ReevaluatedFrom)
	}
	companion := companionDocument(t, migrated)
	if v, _ := companion["candidate_evaluation_version"].(float64); v != 11 {
		t.Fatalf("migrated companion evaluator %v", companion["candidate_evaluation_version"])
	}
	queryOK(t, "validate", "--bundle", migrated)
}
