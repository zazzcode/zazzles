package report

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func readSettingCapture(t *testing.T, name string, change func(doc map[string]any)) *analysis.AnalysisReport {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "cli", "testdata", "setting-scope", "capture-"+name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	if change != nil {
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		change(doc)
		if raw, err = json.Marshal(doc); err != nil {
			t.Fatal(err)
		}
	}
	r, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// TestSettingsHomes shows each setting record once: an application or scope
// setting in the settings part, with a link from the entry it was recorded
// on, and an entry setting with its entry. Totals count every record once,
// and the text report writes the settings first without repeating them.
func TestSettingsHomes(t *testing.T) {
	for _, name := range []string{"php", "express"} {
		t.Run(name, func(t *testing.T) {
			r := readSettingCapture(t, name, nil)
			v, err := BuildReview(r, nil)
			if err != nil {
				t.Fatal(err)
			}
			shown := map[string]int{}
			for _, set := range v.Settings.all() {
				for _, rec := range set.Body.records() {
					shown[rec.Use.ID]++
				}
				if len(set.Carriers) == 0 {
					t.Fatalf("setting %s names no entry it was recorded on", set.Check)
				}
			}
			links := 0
			for _, row := range v.Rows {
				links += len(row.SettingLinks)
				for _, item := range row.Items {
					shown[item.Use.ID]++
				}
			}
			for _, u := range r.Uses {
				f := findingOfUse(r, u.ID)
				if (f.GroupedInto == "" || v.SettingUses[u.ID]) && shown[u.ID] != 1 {
					t.Fatalf("use %s shown %d times", u.ID, shown[u.ID])
				}
				if u.Configuration != nil && u.SettingScope.Kind != analysis.SettingEntry && !v.SettingUses[u.ID] {
					t.Fatalf("setting %s of kind %s is not in the settings part", u.ID, u.SettingScope.Kind)
				}
			}
			if links == 0 {
				t.Fatal("no entry links to the settings recorded on it")
			}
			var text bytes.Buffer
			Text(&text, r)
			out := text.String()
			if strings.Index(out, "settings: ") > strings.Index(out, "\nentry ") && strings.Contains(out, "\nentry ") {
				t.Fatal("text does not write settings first")
			}
			for id := range v.SettingUses {
				u := r.Uses[useIndex(r, id)]
				if !strings.Contains(out, " carriers=") || !strings.Contains(out, u.EntryID) || !strings.Contains(out, " configuration_candidate "+u.Sink.Span.File+":") {
					t.Fatalf("setting %s is missing from the text", id)
				}
			}
		})
	}
}

func findingOfUse(r *analysis.AnalysisReport, id string) analysis.Finding {
	return r.Findings[useIndex(r, id)]
}

func useIndex(r *analysis.AnalysisReport, id string) int {
	for i, u := range r.Uses {
		if u.ID == id {
			return i
		}
	}
	return -1
}

// stripScopes removes setting_scope and applications, as a build before
// setting scopes wrote the report.
func stripScopes(doc map[string]any) {
	delete(doc, "applications")
	for _, u := range doc["uses"].([]any) {
		delete(u.(map[string]any), "setting_scope")
	}
}

// TestSettingsCompatibilityLegacy reads synthetic reports without the scope
// fields: a project or deployment setting is app-wide; a directory listing
// keeps its directory, even one named deployment, under Scope not recorded;
// a mount whose scope evidence is its own entry's registration stays with
// that entry; the part says the reach was derived. The published sample
// replays are a recorded measurement, not a test.
func TestSettingsCompatibilityLegacy(t *testing.T) {
	php := readSettingCapture(t, "php", func(doc map[string]any) {
		stripScopes(doc)
		for _, u := range doc["uses"].([]any) {
			c, _ := u.(map[string]any)["configuration"].(map[string]any)
			if c != nil && c["check"] == analysis.CheckDirectoryListing && c["scope"] == "docs" {
				c["scope"] = "deployment"
			}
		}
	})
	homes := analysis.PartitionSettings(php)
	kinds := map[string]string{}
	for _, u := range php.Uses {
		if h, ok := homes[u.ID]; ok {
			kinds[u.Configuration.Check+" "+u.Configuration.Scope] = h.Kind
		}
	}
	for key, want := range map[string]string{"csrf_disabled project": analysis.SettingApplication, "debug_enabled deployment": analysis.SettingApplication,
		"directory_listing public": analysis.SettingUnknown, "directory_listing deployment": analysis.SettingUnknown} {
		if kinds[key] != want {
			t.Fatalf("%s: %s, want %s (%v)", key, kinds[key], want, kinds)
		}
	}
	v, err := BuildReview(php, nil)
	if err != nil {
		t.Fatal(err)
	}
	if s := v.Settings; s.Total != 10 || s.AppCount != 8 || s.UnrecordedCount != 2 || !s.Derived {
		t.Fatalf("settings %d (%d app, %d not recorded), derived %v", s.Total, s.AppCount, s.UnrecordedCount, s.Derived)
	}
	express := readSettingCapture(t, "express", stripScopes)
	mounts := 0
	for _, u := range express.Uses {
		if u.Configuration != nil && u.Configuration.Check == analysis.CheckDirectoryListing && u.Configuration.Scope == "/ftp" {
			mounts++
			if h := analysis.PartitionSettings(express)[u.ID]; h.Kind != analysis.SettingEntry {
				t.Fatalf("the old mount /ftp is %s, want entry", h.Kind)
			}
		}
	}
	if mounts != 1 {
		t.Fatalf("old mounts: %d", mounts)
	}
}

// TestSettingsHostileLabels shows a qualifier and a root of hostile text as
// text, and the settings part without its script.
func TestSettingsHostileLabels(t *testing.T) {
	r := readSettingCapture(t, "php", func(doc map[string]any) {
		for _, u := range doc["uses"].([]any) {
			if s, _ := u.(map[string]any)["setting_scope"].(map[string]any); s != nil && s["kind"] == "group" {
				s["qualifier"] = `<script>alert(1)</script>`
			}
		}
	})
	var page bytes.Buffer
	if err := HTML(&page, r); err != nil {
		t.Fatal(err)
	}
	html := page.String()
	if strings.Contains(html, "<script>alert(1)") || !strings.Contains(html, "&lt;script&gt;alert(1)") {
		t.Fatal("a hostile qualifier is not escaped")
	}
	// Without the script, the part is plain HTML: the cards and their
	// records are in the page, not drawn by code.
	noScript := regexp.MustCompile(`(?s)<script>.*?</script>`).ReplaceAllString(html, "")
	if strings.Count(noScript, `class="entry setting"`) != 10 {
		t.Fatalf("settings cards without script: %d", strings.Count(noScript, `class="entry setting"`))
	}
}

// TestSettingsPalette checks the look of the settings part: every color its
// rules use is a variable declared in :root, no rule of the part writes a
// color value itself, the part opens with a heading and one muted line, uses
// the eight-column header with "Entries behind it", whose cell wraps a long
// word, and its chips are pills.
func TestSettingsPalette(t *testing.T) {
	page := htmlSource
	root := regexp.MustCompile(`:root\{([^}]*)\}`).FindStringSubmatch(page)
	if root == nil {
		t.Fatal("no :root")
	}
	declared := map[string]bool{}
	for _, m := range regexp.MustCompile(`(--[a-z0-9-]+):`).FindAllStringSubmatch(root[1], -1) {
		declared[m[1]] = true
	}
	rules := regexp.MustCompile(`([^{}]+)\{([^{}]*)\}`).FindAllStringSubmatch(page, -1)
	seen := 0
	for _, r := range rules {
		sel := r[1]
		if !strings.Contains(sel, ".settings") && !strings.Contains(sel, ".pill") && !strings.Contains(sel, ".linkrow") && !strings.Contains(sel, ".where") {
			continue
		}
		seen++
		if regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b|rgba?\(|\b(white|black)\b`).MatchString(r[2]) {
			t.Errorf("settings rule %q writes a color value: %s", strings.TrimSpace(sel), r[2])
		}
		for _, v := range regexp.MustCompile(`var\((--[a-z0-9-]+)\)`).FindAllStringSubmatch(r[2], -1) {
			if !declared[v[1]] {
				t.Errorf("settings rule %q uses undeclared %s", strings.TrimSpace(sel), v[1])
			}
		}
	}
	if seen < 8 {
		t.Fatalf("found %d settings rules", seen)
	}
	if !regexp.MustCompile(`\.settings \.behind\{[^}]*overflow-wrap:anywhere`).MatchString(page) {
		t.Error("a long word in Entries behind it does not wrap")
	}
	r := readSettingCapture(t, "php", nil)
	var out bytes.Buffer
	if err := HTML(&out, r); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	part := html[strings.Index(html, `id="settings"`):]
	if !regexp.MustCompile(`^[^>]*>\s*<h2>Settings · 10</h2><p class="sub">`).MatchString(part) {
		t.Fatal("the settings part does not open with a heading and one muted line")
	}
	head := regexp.MustCompile(`<div class="grid-head">(.*?)</div>`).FindStringSubmatch(part)
	if head == nil || strings.Count(head[1], "<span") != 11 || !strings.Contains(head[1], "Entries behind it") {
		t.Fatalf("settings header: %v", head)
	}
	for _, want := range []string{`class="pill s-review"`, `<span class="behind">6 entries of the application</span>`, `<span class="behind">2 entries of the application</span>`, `<span class="behind">under public</span>`} {
		if !strings.Contains(part, want) {
			t.Fatalf("settings part lacks %s", want)
		}
	}
}

// settingsPage renders a report and returns the settings part of the page
// and the text output.
func settingsPage(t *testing.T, r *analysis.AnalysisReport) (string, string) {
	t.Helper()
	var page, text bytes.Buffer
	if err := HTML(&page, r); err != nil {
		t.Fatal(err)
	}
	Text(&text, r)
	html := page.String()
	start := strings.Index(html, `id="settings"`)
	if start < 0 {
		t.Fatal("no settings part")
	}
	return html[start : start+strings.Index(html[start:], "</section>")], text.String()
}

var settingRowPattern = regexp.MustCompile(`(?s)<summary class="row-summary"><span class="source">([^<]*)</span><span class="signature"><code>([^<]*)</code></span><span class="location">([^:<]*):(\d+).*?<span class="behind">([^<]*)</span>`)

// settingRows reads, for each row of the settings part, its reach word and
// its "Entries behind it" cell, keyed by check and place.
func settingRows(part string) map[string][2]string {
	rows := map[string][2]string{}
	for _, m := range settingRowPattern.FindAllStringSubmatch(part, -1) {
		rows[m[2]+" "+m[3]+":"+m[4]] = [2]string{m[1], m[5]}
	}
	return rows
}

// TestSettingsColumns checks criterion 01.7: the eleven columns in order, and
// "Entries behind it" for an application, a group with members, a scope
// without members, a reach not recorded and a run of selected entries; the
// text line of each setting gives the same figure, and both count the same
// rows.
func TestSettingsColumns(t *testing.T) {
	r := readSettingCapture(t, "php", nil)
	part, text := settingsPage(t, r)
	head := regexp.MustCompile(`<div class="grid-head">(.*?)</div>`).FindStringSubmatch(part)
	var cols []string
	for _, m := range regexp.MustCompile(`<span(?: class="[^"]*")?>([^<]+)</span>`).FindAllStringSubmatch(head[1], -1) {
		cols = append(cols, m[1])
	}
	if want := []string{"Reach", "Setting", "Where", "Vulnerable", "Exposed", "Poor practice", "Review", "Protected", "Not applicable", "Entries behind it", "Status"}; !slices.Equal(cols, want) {
		t.Fatalf("columns %q, want %q", cols, want)
	}
	express := readSettingCapture(t, "express", func(doc map[string]any) {
		var ids []string
		for _, e := range doc["entries"].([]any) {
			ids = append(ids, e.(map[string]any)["id"].(string))
		}
		slices.Sort(ids)
		for _, u := range doc["uses"].([]any) {
			if s, _ := u.(map[string]any)["setting_scope"].(map[string]any); s != nil && s["kind"] == "group" {
				s["entry_ids"] = []any{ids[0], ids[1]}
			}
		}
	})
	expressPart, expressText := settingsPage(t, express)
	if !strings.Contains(expressPart, "For these entries:") {
		t.Fatal("a group with members does not list them")
	}
	selected := readSettingCapture(t, "php", nil)
	keep := map[string]bool{}
	for _, u := range selected.Uses {
		if u.Configuration != nil {
			keep[u.EntryID] = true
		}
	}
	// A scan of one route selects its entries before the records are
	// prepared: the selection is prepared as a report of this run.
	selected.SelectEntries(keep)
	selected.SelectedRoute, selected.PresentationVersion = "/posts", 0
	selectedPart, selectedText := settingsPage(t, selected)
	for _, c := range []struct {
		part, text string
		want       map[string][2]string
	}{
		{part, text, map[string][2]string{
			"csrf_disabled config/packages/framework.yaml:2":      {"App-wide", "6 entries of the application"},
			"csrf_disabled blog/config/packages/framework.yaml:2": {"App-wide", "2 entries of the application"},
			"directory_listing deploy/site.conf:2":                {"Scope", "under public"},
		}},
		{expressPart, expressText, map[string][2]string{
			"session_cookie_insecure_transport server.js:10": {"Entries", "2 entries"},
			"session_cookie_script_readable server.js:8":     {"App-wide", "not recorded"},
		}},
		{selectedPart, selectedText, map[string][2]string{
			"csrf_disabled config/packages/framework.yaml:2":      {"App-wide", "none of its entries in this selection"},
			"csrf_disabled blog/config/packages/framework.yaml:2": {"App-wide", "1 entry recorded in this selection"},
		}},
	} {
		rows := settingRows(c.part)
		for key, want := range c.want {
			if rows[key] != want {
				t.Errorf("%s: %q, want %q", key, rows[key], want)
			}
			check, place, _ := strings.Cut(key, " ")
			line := regexp.MustCompile(`(?m)^setting \S+( \S+)? ` + regexp.QuoteMeta(check+" "+place) + ` .*behind="([^"]*)"`).FindStringSubmatch(c.text)
			if line == nil || line[2] != want[1] {
				t.Errorf("text line of %s: %v, want behind=%q", key, line, want[1])
			}
		}
		total := regexp.MustCompile(`<h2>Settings · (\d+)</h2>`).FindStringSubmatch(c.part)
		if total == nil || !strings.Contains(c.text, "settings: "+total[1]+" ") || len(rows) != mustAtoi(t, total[1]) {
			t.Errorf("HTML total %v, rows %d, text %q", total, len(rows), firstLine(c.text, "settings: "))
		}
	}
	// A scope at the label limit prints as its bounded label, as under Where.
	long := strings.Repeat("é", 120)
	wide := readSettingCapture(t, "php", func(doc map[string]any) {
		for _, u := range doc["uses"].([]any) {
			if s, _ := u.(map[string]any)["setting_scope"].(map[string]any); s != nil && s["kind"] == "group" {
				s["qualifier"] = long
			}
		}
	})
	widePart, wideText := settingsPage(t, wide)
	bounded := "under " + boundedReviewText(long)
	if !strings.HasSuffix(bounded, "…") || !strings.Contains(widePart, `<span class="behind">`+bounded+`</span>`) || !strings.Contains(wideText, `behind="`+bounded+`"`) ||
		strings.Contains(widePart, `<span class="behind">under `+long) {
		t.Error("a long scope is not printed as its bounded label in Entries behind it")
	}
	if !strings.Contains(selectedPart, "Application at the scan root · none of its entries in this selection</p>") || !strings.Contains(selectedPart, "1 entry recorded in this selection</p>") ||
		strings.Contains(selectedPart, `class="behind">not recorded</span>`) || strings.Contains(selectedPart, "· not recorded</p>") {
		t.Error("the application lines of a selected run do not say what the selection recorded")
	}
}

// TestSettingsFolding: two checks read at one place of one application are
// one setting problem, one row whose checks are its details; HTML and text
// count the same rows and the text keeps a line for each record. A saved
// fold of a setting into a record shown at an entry is split: the setting is
// a row of its own that links to its representative.
func TestSettingsFolding(t *testing.T) {
	r := readSettingCapture(t, "php", nil)
	// The settings of the application with the most of them, and the
	// records that are no setting.
	byApp := map[string][]int{}
	var app, xss []int
	for i, u := range r.Uses {
		switch {
		case u.Configuration != nil && u.SettingScope.Kind == analysis.SettingApplication:
			id := u.SettingScope.ApplicationID
			if byApp[id] = append(byApp[id], i); len(byApp[id]) > len(app) {
				app = byApp[id]
			}
		case u.Configuration == nil:
			xss = append(xss, i)
		}
	}
	if len(app) < 3 || len(xss) == 0 {
		t.Fatalf("capture lacks records: %d settings, %d others", len(app), len(xss))
	}
	r.Uses[app[1]].Sink = r.Uses[app[0]].Sink
	Enrich(r)
	if r.Findings[app[1]].GroupedInto == "" && r.Findings[app[0]].GroupedInto == "" {
		t.Fatal("the two checks at one place did not fold")
	}
	v, err := BuildReview(r, nil)
	if err != nil {
		t.Fatal(err)
	}
	if v.Settings.Total != 9 {
		t.Fatalf("rows %d, want 9: one folded", v.Settings.Total)
	}
	var two *htmlSetting
	for _, set := range v.Settings.all() {
		if len(set.Checks) == 2 {
			two = set
		}
	}
	if two == nil || two.Body.Groups != 2 || len(two.Body.records()) != 2 {
		t.Fatal("the two checks at one place are not the details of one row")
	}
	var text bytes.Buffer
	Text(&text, r)
	if !strings.Contains(text.String(), "settings: 9 ") {
		t.Fatalf("text: %q", firstLine(text.String(), "settings: "))
	}
	for i, u := range r.Uses {
		if u.Configuration != nil && !strings.Contains(text.String(), "context="+u.InvocationContextID+" ") && !strings.Contains(text.String(), "finding="+r.Findings[i].ID+" ") {
			t.Fatalf("the text has no line for setting %s", u.ID)
		}
	}
	// A setting folded into a record shown at an entry is split from it.
	r.Findings[app[2]].GroupedInto = r.Findings[xss[0]].ID
	if v, err = BuildReview(r, nil); err != nil {
		t.Fatal(err)
	}
	if v.Settings.Total != 9 {
		t.Fatalf("rows %d after the split, want 9", v.Settings.Total)
	}
	split := false
	for _, set := range v.Settings.all() {
		for _, rec := range set.Body.records() {
			if rec.Use.ID == r.Uses[app[2]].ID {
				split = slices.ContainsFunc(rec.Links, func(l reviewLink) bool { return l.Label == boundedReviewText(r.Findings[xss[0]].ID) })
			}
		}
	}
	if !split {
		t.Fatal("the split setting is not a row of its own with a link to its representative")
	}
}

func mustAtoi(t *testing.T, s string) int {
	t.Helper()
	n, err := strconv.Atoi(s)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func firstLine(text, prefix string) string {
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(l, prefix) {
			return l
		}
	}
	return ""
}
