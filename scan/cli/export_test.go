package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestExportSavedMatrix(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "missing-source")
	input := []byte(strings.ReplaceAll(`{
		"schema_version":3,"root":"/missing-source",
		"entries":[{"id":"e","kind":"http","name":"GET /saved","instance_id":"app","location":{"sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","span":{"file":"missing.ts","start_line":1,"end_line":1,"start_byte":1,"end_byte":2}},"http":{"method":"GET","path":"/saved"}}],
		"registrations":[{"id":"r","entry_id":"e","origin":{"sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","span":{"file":"missing.ts","start_line":1,"end_line":1,"start_byte":1,"end_byte":2}}}],
		"dispatch_bindings":[{"id":"d","entry_id":"e","registration_id":"r","callable_id":"c","mechanism":"direct_registration","resolution":"resolved"}],
		"callables":[{"id":"c","name":"handle","language":"typescript","definition":{"sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","span":{"file":"missing.ts","start_line":1,"end_line":1,"start_byte":1,"end_byte":2}}}],
		"invocation_contexts":[{"id":"i","entry_id":"e","dispatch_binding_id":"d"}],
		"uses":[{"id":"u","entry_id":"e","invocation_context_id":"i","kind":"outbound_http_candidate",
			"sink":{"kind":"call","text":"saved evidence","span":{"file":"missing.ts","start_line":1,"end_line":1,"start_byte":1,"end_byte":2}},
			"assessment":{"status":"completed","answers":{"protection":"sufficient"},"finding_status":"protected_for_claim"}}]
	}`, `"/missing-source"`, `"`+root+`"`))
	var decoded analysis.AnalysisReport
	if err := json.Unmarshal(input, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.SchemaVersion != 3 || decoded.SourceSchemaVersion != 0 || decoded.Uses[0].Assessment.Answers["protection"] != "sufficient" {
		t.Fatal("lost historical provenance or raw answer")
	}
	checkSavedExportsWithLabel(t, input, true, "GET /saved")
	for _, version := range []int{1, 2} {
		versionText := strconv.Itoa(version)
		t.Run("v"+versionText, func(t *testing.T) {
			old := []byte(`{"schema_version":` + versionText + `,"root":` + strconv.Quote(root) + `,"entries":[{"route":{"id":"e","method":"GET","path_pattern":"/saved"}}],"uses":[{"id":"u","route_id":"e","kind":"outbound_http_candidate","assessment":{"status":"completed","answers":{"protection":"sufficient"}}}]}`)
			legacy, err := analysis.ReadSaved(old)
			if err != nil || legacy.SchemaVersion != 4 || legacy.SourceSchemaVersion != version ||
				len(legacy.Uses) != 1 || legacy.Uses[0].Assessment.Answers["protection"] != "sufficient" {
				t.Fatalf("legacy conversion lost provenance or raw evidence: %v", err)
			}
			checkSavedExportsWithLabel(t, old, true, "GET /saved")
			legacy.PresentationVersion = 7
			converted, err := json.Marshal(legacy)
			if err != nil {
				t.Fatal(err)
			}
			again, err := analysis.ReadSaved(converted)
			if err != nil || again.SourceSchemaVersion != version || again.Uses[0].Assessment.Answers["protection"] != "sufficient" {
				t.Fatalf("converted input lost provenance or raw evidence: %v", err)
			}
			checkSavedExportsWithLabel(t, converted, true, "GET /saved")
		})
	}
	t.Run("v4", func(t *testing.T) {
		current, err := os.ReadFile("../../docs/samples/python-insecure-app/findings.json")
		if err != nil {
			t.Fatal(err)
		}
		native, err := analysis.ReadSaved(current)
		if err != nil || native.SchemaVersion != 4 || native.SourceSchemaVersion != 0 ||
			native.Uses[0].Assessment.Answers["xss_exposure"] != "vulnerable" {
			t.Fatalf("native input lost provenance or raw evidence: %v", err)
		}
		checkSavedExportsWithLabel(t, current, true, "GET /")
	})
	t.Run("v4 other presentation", func(t *testing.T) {
		input := bytes.Replace(input, []byte(`"schema_version":3`), []byte(`"schema_version":4,"presentation_version":6`), 1)
		checkSavedExportsWithLabel(t, input, true, "GET /saved")
	})
	for name, invalid := range map[string]string{
		"route inventory": `{"schema_version":1,"routes":[]}`,
		"null uses":       `{"schema_version":4,"uses":null}`,
		"wrong uses type": `{"schema_version":4,"uses":{}}`,
		"unsupported":     `{"schema_version":5,"uses":[]}`,
		"malformed":       `{"schema_version":4,"uses":[}`,
		"trailing value":  `{"schema_version":4,"uses":[]}[]`,
	} {
		t.Run(name, func(t *testing.T) { checkSavedExports(t, []byte(invalid), false) })
	}
	t.Run("oversized", func(t *testing.T) {
		file, err := os.Create(filepath.Join(t.TempDir(), "oversized.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Truncate(maxSavedReportBytes + 1); err != nil {
			file.Close()
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
		for _, mode := range []string{"--export-html", "--export-sarif"} {
			t.Run(mode, func(t *testing.T) {
				var out, stderr bytes.Buffer
				code := Run([]string{mode, file.Name()}, &out, &stderr)
				if code != exitError || out.Len() != 0 || !strings.Contains(stderr.String(), "exceeds 512 MiB") {
					t.Fatalf("exit = %d, stdout bytes = %d, stderr = %s", code, out.Len(), stderr.String())
				}
			})
		}
	})
}

func TestSavedReportReferences(t *testing.T) {
	baseline, err := os.ReadFile("../../docs/samples/python-insecure-app/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		edit func(map[string]any, []any, []any)
	}{
		{"dangling join", func(_ map[string]any, _ []any, f []any) { f[1].(map[string]any)["use_id"] = "private-canary" }},
		{"duplicate finding", func(_ map[string]any, _ []any, f []any) { f[1].(map[string]any)["id"] = f[0].(map[string]any)["id"] }},
		{"conflicting caller", func(_ map[string]any, _ []any, f []any) { f[1].(map[string]any)["entry_id"] = "private-canary" }},
		{"missing linked use", func(_ map[string]any, _ []any, f []any) {
			f[0].(map[string]any)["linked_use_ids"] = []string{"private-canary"}
		}},
		{"alias key", func(_ map[string]any, _ []any, f []any) {
			f[0].(map[string]any)["USE_ID"] = f[0].(map[string]any)["use_id"]
		}},
		{"explicit zero origin", func(r map[string]any, _, _ []any) { r["source_schema_version"] = 0 }},
		{"explicit null origin", func(r map[string]any, _, _ []any) { r["source_schema_version"] = nil }},
		{"null raw answer", func(_ map[string]any, u []any, _ []any) {
			u[0].(map[string]any)["assessment"].(map[string]any)["answers"] = map[string]any{"private-canary": nil}
		}},
		{"null usage counter", func(_ map[string]any, u []any, _ []any) {
			u[0].(map[string]any)["assessment"].(map[string]any)["usage"] = map[string]any{"private-canary": nil}
		}},
		{"self fold", func(_ map[string]any, _ []any, f []any) {
			f[0].(map[string]any)["grouped_into"] = f[0].(map[string]any)["id"]
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var wire map[string]any
			if err := json.Unmarshal(baseline, &wire); err != nil {
				t.Fatal(err)
			}
			tc.edit(wire, wire["uses"].([]any), wire["findings"].([]any))
			input, err := json.Marshal(wire)
			if err != nil {
				t.Fatal(err)
			}
			checkSavedExports(t, input, false)
		})
	}
}

func checkSavedExports(t *testing.T, input []byte, valid bool) {
	t.Helper()
	checkSavedExportsWithLabel(t, input, valid, "")
}

func checkSavedExportsWithLabel(t *testing.T, input []byte, valid bool, label string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "saved.json")
	if err := os.WriteFile(path, input, 0600); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"--export-html", "--export-sarif"} {
		t.Run(mode, func(t *testing.T) {
			var out, stderr bytes.Buffer
			code := Run([]string{mode, path}, &out, &stderr)
			if valid {
				if code != exitOK || out.Len() == 0 || (mode == "--export-sarif" && !json.Valid(out.Bytes())) {
					t.Fatalf("exit = %d, stdout bytes = %d, stderr = %s", code, out.Len(), stderr.String())
				}
				if label != "" && !strings.Contains(out.String(), label) {
					t.Fatalf("saved entry label %q disappeared", label)
				}
				return
			}
			if code != exitError || out.Len() != 0 || stderr.Len() == 0 || strings.Contains(stderr.String(), "private-canary") {
				t.Fatalf("exit = %d, stdout bytes = %d, stderr = %s", code, out.Len(), stderr.String())
			}
		})
	}
	actual, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(input, actual) {
		t.Fatalf("saved report changed: %v", err)
	}
}

func TestSavedReportControlMutations(t *testing.T) {
	threat, err := os.ReadFile("../../docs/samples/ThreatByte/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	python, err := os.ReadFile("../../docs/samples/python-insecure-app/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	object := func(row map[string]any, field string) map[string]any {
		return row[field].(map[string]any)
	}
	first := func(row map[string]any, field string) map[string]any {
		return row[field].([]any)[0].(map[string]any)
	}
	for _, tc := range []struct {
		name   string
		sample []byte
		edit   func(uses, findings []any)
	}{
		{"unproved raw protection behind review", python, func(u, f []any) {
			u[1].(map[string]any)["assessment"] = map[string]any{"status": "completed", "finding_status": "protected_for_claim"}
			f[1].(map[string]any)["assessment_state"] = "completed"
		}},
		{"raw path under protected XSS", threat, func(u, _ []any) { first(object(u[27].(map[string]any), "xss"), "paths")["protection"] = "raw" }},
		{"open rendering options under protected XSS", threat, func(u, _ []any) {
			u[27].(map[string]any)["gaps"] = []any{map[string]any{"kind": "render_options_unresolved", "detail": "open options", "at": map[string]any{"file": "", "start_line": 0, "end_line": 0, "start_byte": 0, "end_byte": 0}}}
		}},
		{"completed XSS needs evidence", threat, func(u, _ []any) { object(u[27].(map[string]any), "assessment")["finding_status"] = "needs_evidence" }},
		{"path control out of bounds", threat, func(u, _ []any) { first(object(u[46].(map[string]any), "path"), "paths")["controls"] = []int{1000000} }},
		{"missing path dependency", threat, func(u, _ []any) { delete(first(object(u[46].(map[string]any), "path"), "paths"), "dependency") }},
		{"null input dependency", threat, func(u, _ []any) { first(object(u[0].(map[string]any), "input_facts"), "values")["dependency"] = nil }},
		{"unknown path group state", python, func(u, _ []any) {
			object(u[1].(map[string]any), "assessment")["path_groups"] = []any{map[string]any{"status": "private-canary", "key": "test", "group": 0, "dependencies": []int{}}}
		}},
		{"unknown path group result", python, func(u, _ []any) {
			object(u[1].(map[string]any), "assessment")["path_groups"] = []any{map[string]any{"status": "not_run", "finding_status": "private-canary", "key": "test", "group": 0, "dependencies": []int{}}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var wire map[string]any
			if err := json.Unmarshal(tc.sample, &wire); err != nil {
				t.Fatal(err)
			}
			tc.edit(wire["uses"].([]any), wire["findings"].([]any))
			data, err := json.Marshal(wire)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := analysis.ReadSaved(data); err == nil || strings.Contains(err.Error(), "private-canary") {
				t.Errorf("expected redacted reader rejection, got %v", err)
			}
			checkSavedExports(t, data, false)
		})
	}
}

func TestSavedExportUnreadConfiguration(t *testing.T) {
	t.Setenv("SCAN_FINDINGS_DIR", "")
	base := "../internal/langphp/testdata/symfony/exposure"
	var out, stderr bytes.Buffer
	if code := Run([]string{"--analyze", "--json", base}, &out, &stderr); code != exitOK {
		t.Fatalf("fresh PHP scan: exit = %d, stderr = %s", code, stderr.String())
	}
	data := out.Bytes()
	var r analysis.AnalysisReport
	if err := json.Unmarshal(data, &r); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, entry := range r.Entries {
		if entry.Access == nil {
			continue
		}
		for _, gap := range entry.Access.Gaps {
			if gap.Kind == "symfony_config_unread" && gap.At.StartLine == 1 && gap.At.EndLine == 0 {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("fresh report omitted the unread configuration fixture")
	}
	checkSavedExports(t, data, true)
}

func TestSavedRegeneratedProtection(t *testing.T) {
	threat, err := os.ReadFile("../../docs/samples/ThreatByte/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	juice, err := os.ReadFile("../../docs/samples/juice-shop/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	object := func(row map[string]any, key string) map[string]any { return row[key].(map[string]any) }
	first := func(row map[string]any, key string) map[string]any { return row[key].([]any)[0].(map[string]any) }
	for _, tc := range []struct {
		name  string
		raw   []byte
		index int
		valid bool
		edit  func(u, f map[string]any)
	}{
		{"supported unjudged XSS", threat, 27, true, func(u, f map[string]any) { savedReviewOnly(u, f) }},
		{"contradictory unjudged XSS", threat, 27, false, func(u, f map[string]any) {
			savedReviewOnly(u, f)
			first(object(u, "xss"), "paths")["protection"] = "raw"
		}},
		{"path type check is not containment", juice, 47, false, func(u, f map[string]any) {
			first(object(u, "path"), "guards")["kind"] = analysis.PathGuardPresenceOrType
		}},
		{"path decoded after containment", juice, 47, false, func(u, f map[string]any) {
			first(object(u, "path"), "paths")["decoded_after_guard"] = true
		}},
		{"contradictory validation answer", threat, 12, false, func(u, f map[string]any) {
			object(object(u, "assessment"), "answers")["validation"] = "insufficient"
		}},
		{"contradictory injection answer", threat, 0, false, func(u, f map[string]any) {
			object(object(u, "assessment"), "answers")["injection_protection"] = "vulnerable"
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var wire map[string]any
			if err := json.Unmarshal(tc.raw, &wire); err != nil {
				t.Fatal(err)
			}
			u := wire["uses"].([]any)[tc.index].(map[string]any)
			f := wire["findings"].([]any)[tc.index].(map[string]any)
			tc.edit(u, f)
			input, err := json.Marshal(wire)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := analysis.ReadSaved(input); (err == nil) != tc.valid {
				t.Errorf("reader accepted = %t, want %t, err = %v", err == nil, tc.valid, err)
			}
			checkSavedExports(t, input, tc.valid)
		})
	}
}

func savedReviewOnly(use, finding map[string]any) {
	use["assessment"] = map[string]any{"status": "not_run"}
	finding["status"] = "needs_review"
	finding["record_type"] = "analysis"
	finding["assessment_state"] = "not_run"
}

// writeCounter counts the write calls it receives.
type writeCounter struct {
	bytes.Buffer
	writes int
}

func (w *writeCounter) Write(p []byte) (int, error) {
	w.writes++
	return w.Buffer.Write(p)
}

// TestExportWritesBuffered (PR 348 review pass 4): an HTML export reaches
// stdout in buffer-sized writes, not one write for each part of the page
// template, from a saved report and from a run's findings and manifest.
func TestExportWritesBuffered(t *testing.T) {
	check := func(t *testing.T, name string, run func(out, stderr *writeCounter) int) {
		t.Helper()
		var out, stderr writeCounter
		if code := run(&out, &stderr); code != exitOK {
			t.Fatalf("%s: exit %d: %s", name, code, stderr.String())
		}
		if want := out.Len()/exportBuffer + 2; out.Len() == 0 || out.writes > want {
			t.Errorf("%s: %d bytes in %d writes, want at most %d", name, out.Len(), out.writes, want)
		}
	}
	check(t, "saved report", func(out, stderr *writeCounter) int {
		return runExport("../../docs/samples/python-insecure-app/findings.json", true, out, stderr)
	})
	_, _, bundle := buildCoverageTestRun(t, "../internal/langjs/testdata/javascript/path-traversal")
	check(t, "run pair", func(out, stderr *writeCounter) int {
		return runExportRunHTML(filepath.Join(bundle, "findings.json"), filepath.Join(bundle, "scan-run.json"), out, stderr)
	})
	// A failed export still flushes what it wrote and keeps its exit.
	var out, stderr writeCounter
	if code := runExport(filepath.Join(t.TempDir(), "missing.json"), true, &out, &stderr); code != exitError || out.Len() != 0 {
		t.Errorf("missing report: exit %d, %d bytes", code, out.Len())
	}
}
