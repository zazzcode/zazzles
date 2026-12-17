package cli

import (
	"bytes"
	"encoding/json"
	"html"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/sensitivefields"
	"github.com/zazzcode/zazzles/internal/sensitivefields/fieldstest"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	reportpkg "github.com/zazzcode/zazzles/scan/internal/report"
)

const loggingApp = "const express = require('express');\nconst app = express();\napp.post('/a', (req, res) => { console.log(req.body.password); res.end('ok'); });\n"

// TestScanSaysWhichListItUsed scans with each project file of the shared table.
// Every scan ends normally and says what it did with the file, and no output has
// a part of a file that cannot be used.
func TestScanSaysWhichListItUsed(t *testing.T) {
	for _, tc := range fieldstest.Cases(t) {
		t.Run(tc.Name, func(t *testing.T) {
			root := t.TempDir()
			tc.Write(t, root)
			writeCoverageFixture(t, root, "app.js", loggingApp)
			_, findings, bundle := buildCoverageTestRun(t, root)
			if _, err := reportpkg.ValidateRun(bundle); err != nil {
				t.Fatalf("saved run: %v", err)
			}
			report, err := analysis.ReadSaved(findings)
			if err != nil {
				t.Fatal(err)
			}
			s := report.SensitiveFields
			if s == nil || s.Source != tc.Source || !strings.HasSuffix(s.Problem, tc.Problem) || (s.IgnoredPath != "") != tc.Ignored {
				t.Fatalf("summary %+v", s)
			}
			var text, stderr bytes.Buffer
			if code := Run([]string{"--analyze", root}, &text, &stderr); code != 0 {
				t.Fatalf("exit %d: %s", code, &stderr)
			}
			var saved bytes.Buffer
			if code := Run([]string{"--analyze", "--output-dir", t.TempDir(), root}, &saved, &stderr); code != 0 {
				t.Fatalf("exit %d: %s", code, &stderr)
			}
			if strings.Count(stderr.String(), "scan: sensitive fields: ") != strings.Count(text.String(), " was not used: ")+strings.Count(text.String(), " is ignored, ") ||
				!strings.Contains(stderr.String(), s.Problem) {
				t.Errorf("standard error: %s", &stderr)
			}
			page, err := os.ReadFile(filepath.Join(bundle, "findings.html"))
			if err != nil {
				t.Fatal(err)
			}
			want := append([]string{s.SHA256, s.Path, s.Problem, s.IgnoredPath}, s.Missing...)
			for _, u := range report.Uses {
				want = append(want, u.SensitiveFieldEntries...)
			}
			for name, output := range map[string]string{"text": text.String(), "HTML": html.UnescapeString(string(page))} {
				for _, part := range want {
					if !strings.Contains(output, part) {
						t.Errorf("the %s output does not say %q", name, part)
					}
				}
			}
			if tc.Problem != "" {
				err := filepath.WalkDir(bundle, func(path string, d os.DirEntry, err error) error {
					if err != nil || d.IsDir() {
						return err
					}
					raw, err := os.ReadFile(path)
					if bytes.Contains(raw, []byte(fieldstest.Marker)) {
						t.Errorf("%s shows a part of the file", d.Name())
					}
					return err
				})
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(text.String()+stderr.String(), fieldstest.Marker) {
					t.Error("the output shows a part of the file")
				}
			}
		})
	}
}

// TestSensitiveFieldsPageExample scans with the example of the user page.
func TestSensitiveFieldsPageExample(t *testing.T) {
	page, err := os.ReadFile("../../docs/scan/detection-capabilities/sensitive-data-logging.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(page), "```yaml\n")
	example, _, ok := strings.Cut(rest, "```")
	if !ok {
		t.Fatal("the page has no example")
	}
	root := t.TempDir()
	fieldstest.Case{New: example}.Write(t, root)
	writeCoverageFixture(t, root, "app.js", strings.NewReplacer("password", "memberPin", "/a", "/pin").Replace(loggingApp)+
		"app.post('/code', (req, res) => { console.log(req.body.memberCode); res.end('ok'); });\n"+
		"app.post('/other', (req, res) => { console.log(req.body.shoppin); res.end('ok'); });\n")
	_, findings, _ := buildCoverageTestRun(t, root)
	var report struct {
		Uses []struct {
			Kind    string
			Entries []string `json:"sensitive_field_entries"`
		}
		List sensitivefields.Summary `json:"sensitive_fields"`
	}
	if err := json.Unmarshal(findings, &report); err != nil {
		t.Fatal(err)
	}
	found := map[string]int{}
	for _, u := range report.Uses {
		if u.Kind == "log_sink_candidate" {
			found[strings.Join(u.Entries, " ")]++
		}
	}
	if report.List.Source != sensitivefields.FromProject || len(found) != 2 || found["*_pin"] != 1 || found["member_code"] != 1 {
		t.Fatalf("list %+v, records %v", report.List, found)
	}
}
