package cli_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const reportGolden = "testdata/review/REPORT.md"

// codeSpan matches one Markdown code span: a run of backticks, the text and
// the same run.
var codeSpan = regexp.MustCompile("(`+)")

// outsideCode returns the report without its code spans, as CommonMark
// closes them: by the next backtick run of the same length.
func outsideCode(t *testing.T, text string) string {
	t.Helper()
	var out strings.Builder
	for text != "" {
		loc := codeSpan.FindStringIndex(text)
		if loc == nil {
			out.WriteString(text)
			break
		}
		out.WriteString(text[:loc[0]])
		fence := text[loc[0]:loc[1]]
		rest := text[loc[1]:]
		end := -1
		for i := 0; i+len(fence) <= len(rest); i++ {
			if strings.HasPrefix(rest[i:], fence) && (i+len(fence) == len(rest) || rest[i+len(fence)] != '`') && (i == 0 || rest[i-1] != '`') {
				end = i
				break
			}
		}
		if end < 0 {
			t.Fatalf("unclosed code span at %q", text[loc[0]:min(len(text), loc[0]+40)])
		}
		if strings.Contains(rest[:end], "\n") {
			t.Fatalf("a code span crosses a line: %q", rest[:end])
		}
		text = rest[end+len(fence):]
	}
	return out.String()
}

// TestReviewReport is AC-6: totals add up to the selected items, unverified
// claims never stand under the verifier's heading, a log item no selected
// packet matches is listed in section 7, hostile text stays inside code spans,
// and the whole report equals the golden file.
func TestReviewReport(t *testing.T) {
	sc := runScenario(t)
	report := readReport(t, sc)
	if *updateGolden {
		if err := os.WriteFile(reportGolden, []byte(report), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(reportGolden)
	if err != nil || string(want) != report {
		t.Fatalf("REPORT.md differs from %s; run go test ./agent/cli -run TestReviewReport -update and review the diff:\n%s", reportGolden, report)
	}
	section := func(title string) string {
		_, rest, ok := strings.Cut(report, "\n## "+title+"\n")
		if !ok {
			t.Fatalf("missing section %s", title)
		}
		body, _, _ := strings.Cut(rest, "\n## ")
		return body
	}
	total := 0
	for _, row := range regexp.MustCompile(`(?m)^\| [^|]+ \| (\d+) \|`).FindAllStringSubmatch(section("1. Totals"), -1) {
		if !strings.HasPrefix(row[0], "| Total") {
			n := 0
			for _, c := range row[1] {
				n = n*10 + int(c-'0')
			}
			total += n
		}
	}
	if total != 9 || !strings.Contains(section("1. Totals"), "| Total | 9 |") {
		t.Errorf("totals add up to %d, want the 8 log items and the one selected result without one", total)
	}
	if v := section("5. Safe according to the verifier"); !strings.Contains(v, "item-1") || strings.Contains(v, "item-2") || strings.Contains(v, "item-8") {
		t.Errorf("verified section:\n%s", v)
	}
	if v := section("6. Safe according to the agent, not yet verified"); !strings.Contains(v, "item-2") || strings.Contains(v, "item-1") || strings.Contains(v, "item-8") {
		t.Errorf("unverified section:\n%s", v)
	}
	if v := section("4. Rejected by the verifier"); !strings.Contains(v, "item-8") || !strings.Contains(v, "two dots") || !strings.Contains(v, "second reviewer") {
		t.Errorf("rejected section:\n%s", v)
	}
	if !strings.Contains(section("1. Totals"), "| Rejected by the verifier, to be done again | 1 |") {
		t.Error("the rejection has no row in the totals")
	}
	if !strings.Contains(section("6. Safe according to the agent, not yet verified"), "earlier attempts on this item changed code") {
		t.Error("no_change after a code change is not marked")
	}
	if v := section("10. Items not matched to a result of this scan"); !strings.Contains(v, "item-6, item-7") {
		t.Errorf("section 7 does not list the items no packet selected:\n%s", v)
	}
	plain := outsideCode(t, report)
	for _, bad := range []string{"<", "](", "![", "http", "www.", "\n# Not", "verified: false", "4b", "build unknown", "Scanner build"} {
		if strings.Contains(plain, bad) {
			t.Errorf("report text outside code spans holds %q", bad)
		}
	}
	for _, l := range strings.Split(report, "\n") {
		if strings.HasPrefix(l, "|") && strings.Count(l, "|") != 4 {
			t.Errorf("table row with a broken cell count: %q", l)
		}
	}
	info, err := os.Stat(filepath.Join(sc.dir, "REPORT.md"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("REPORT.md mode: %v %v", info, err)
	}
}

// TestReviewReportEmpty is the rest of AC-6: a report is written when nothing
// waits and the log has no item.
func TestReviewReportEmpty(t *testing.T) {
	dir := newReviewLog(t, "first_log")
	app := synthApp(t, map[string]string{"src/app.js": appSource})
	packet := writeSynthPacket(t, app)
	result, _ := runReview(t, 0, "report", dir, map[string]any{"packets": []any{map[string]any{"packet": packet}}})
	if result["selected"] != float64(0) {
		t.Fatalf("report = %v", result)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "REPORT.md"))
	if err != nil || !strings.Contains(string(raw), "No question is waiting.") || !strings.Contains(string(raw), "| Total | 0 |") {
		t.Fatalf("empty report: %v\n%s", err, raw)
	}
}
