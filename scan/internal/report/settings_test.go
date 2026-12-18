package report

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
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
				for _, item := range set.Items {
					shown[item.Use.ID]++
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
				if f.GroupedInto == "" && shown[u.ID] != 1 {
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
				if !strings.Contains(out, "carrier="+u.EntryID+"\n") || !strings.Contains(out, " configuration_candidate "+u.Sink.Span.File+":") {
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

// TestSettingsCompatibility reads the published Symfony and Juice Shop
// reports, written before settings had a scope: the Symfony project and
// deployment settings are application settings, its directory listing has
// no recorded scope, and every Juice Shop listing stays with its mount.
func TestSettingsCompatibility(t *testing.T) {
	for _, c := range []struct {
		sample                          string
		total, apps, scoped, unrecorded int
	}{{"vuln-symfony", 4, 3, 0, 1}, {"juice-shop", 0, 0, 0, 0}} {
		t.Run(c.sample, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "samples", c.sample, "findings.json"))
			if err != nil {
				t.Fatal(err)
			}
			r, err := analysis.ReadSaved(raw)
			if err != nil {
				t.Fatal(err)
			}
			v, err := BuildReview(r, nil)
			if err != nil {
				t.Fatal(err)
			}
			var page bytes.Buffer
			if err := HTMLStandaloneSaved(&page, r); err != nil {
				t.Fatal(err)
			}
			if c.total == 0 {
				if v.Settings != nil || strings.Contains(page.String(), `id="settings"`) {
					t.Fatal("a report whose settings all belong to one entry has a settings part")
				}
				return
			}
			s := v.Settings
			if s.Total != c.total || s.AppCount != c.apps || s.ScopedCount != c.scoped || s.UnrecordedCount != c.unrecorded || !s.Derived {
				t.Fatalf("settings %d (%d, %d, %d), derived %v", s.Total, s.AppCount, s.ScopedCount, s.UnrecordedCount, s.Derived)
			}
			if !strings.Contains(page.String(), "Settings · 4") || !strings.Contains(page.String(), `data-settings="derived"`) {
				t.Fatal("the page does not show the derived settings part")
			}
		})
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
	if err := HTMLStandaloneSaved(&page, r); err != nil {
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
// the eight-column header with "Entries behind it", and its chips are pills.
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
	r := readSettingCapture(t, "php", nil)
	var out bytes.Buffer
	if err := HTMLStandaloneSaved(&out, r); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	part := html[strings.Index(html, `id="settings"`):]
	if !regexp.MustCompile(`^[^>]*>\s*<h2>Settings · 10</h2><p class="sub">`).MatchString(part) {
		t.Fatal("the settings part does not open with a heading and one muted line")
	}
	head := regexp.MustCompile(`<div class="grid-head">(.*?)</div>`).FindStringSubmatch(part)
	if head == nil || strings.Count(head[1], "<span") != 9 || !strings.Contains(head[1], "Entries behind it") {
		t.Fatalf("settings header: %v", head)
	}
	for _, want := range []string{`class="pill s-review"`, `<span class="behind">6 entries of the application</span>`, `<span class="behind">2 entries of the application</span>`, `<span class="behind">under public</span>`} {
		if !strings.Contains(part, want) {
			t.Fatalf("settings part lacks %s", want)
		}
	}
}
