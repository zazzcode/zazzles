package analysis_test

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestSavedDependencyCoordinates(t *testing.T) {
	for _, tc := range []struct {
		field, rows string
	}{
		{"path", "paths"}, {"command", "paths"}, {"xss", "paths"}, {"input_facts", "values"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			for _, v := range []struct {
				name  string
				put   bool
				value any
			}{
				{"valid zero", true, 0}, {"missing", false, nil}, {"null", true, nil}, {"wrong type", true, "0"},
				{"negative", true, -1}, {"above bound", true, 1},
			} {
				t.Run(v.name, func(t *testing.T) {
					ref := map[string]any{}
					if v.put {
						ref["dependency"] = v.value
					}
					wire := savedControlVector(t, tc.field, map[string]any{tc.rows: []any{ref}})
					data := marshalSavedControlVector(t, wire)
					_, err := analysis.ReadSaved(data)
					if v.name == "valid zero" && err != nil || v.name != "valid zero" && (err == nil || !strings.Contains(err.Error(), "dependency")) {
						t.Fatalf("dependency %s: %v", v.name, err)
					}
				})
			}
		})
	}
	for _, tc := range []struct {
		name, section, key string
	}{
		{"command path controls", "paths", "controls"},
		{"command operand context", "operands", "context"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wire := savedControlVector(t, "command", map[string]any{tc.section: []any{map[string]any{"dependency": 0, tc.key: []int{0}}}})
			if _, err := analysis.ReadSaved(marshalSavedControlVector(t, wire)); err != nil {
				t.Fatal(err)
			}
			for _, i := range []int{-1, 3} {
				wire = savedControlVector(t, "command", map[string]any{tc.section: []any{map[string]any{"dependency": 0, tc.key: []int{i}}}})
				if _, err := analysis.ReadSaved(marshalSavedControlVector(t, wire)); err == nil || !strings.Contains(err.Error(), tc.key) {
					t.Fatalf("index %d, expected path %s, got %v", i, tc.key, err)
				}
			}
		})
	}
}

func TestSavedControlCoordinateCeiling(t *testing.T) {
	const prefix = `{"schema_version":4,"presentation_version":7,"uses":[{"id":"u","entry_id":"e","invocation_context_id":"i","kind":"example","sink":{"kind":"operation","text":"","sha256":"","span":{"file":"src.js","start_line":1,"end_line":1,"start_byte":0,"end_byte":1}},"assessment":{"status":"not_run"},"command":{"paths":[{"dependency":0,"controls":[`
	const suffix = `0]}]}}]}`
	for _, tc := range []struct {
		n      int
		reason string
	}{
		{999998, "one finding per use"}, {999999, "indexed records or references"},
	} {
		_, err := analysis.ReadSaved([]byte(prefix + strings.Repeat("0,", tc.n-1) + suffix))
		if err == nil || !strings.Contains(err.Error(), tc.reason) {
			t.Fatalf("%d control refs: %v", tc.n, err)
		}
	}
}

func TestSavedDischargeGapReferences(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/saved-reports/python-insecure-app/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	r, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatal(err)
	}
	u := &r.Uses[1]
	u.Gaps = append(u.Gaps, analysis.Gap{Kind: "final-source-gap", Detail: "last ledger item"})
	for _, question := range []string{"q1", "q2", "q3"} {
		u.Assessment.Resolutions = append(u.Assessment.Resolutions, analysis.Resolution{
			Question: question, QuestionVersion: "p", Answer: "a", Citation: []string{"g0"}, Verified: true,
			Discharged: true, Blocker: &u.Gaps[len(u.Gaps)-1],
		})
	}
	if err := analysis.ValidateSaved(r); err != nil {
		t.Fatalf("last known gap rejected: %v", err)
	}
	unknown := analysis.Gap{Kind: "not-in-gap-ledger"}
	u.Assessment.Resolutions[2].Blocker = &unknown
	if err := analysis.ValidateSaved(r); err == nil || !strings.Contains(err.Error(), "resolutions[2].discharged") {
		t.Fatalf("expected unresolved blocker diagnostic, got %v", err)
	}
}

func TestSavedGapLocationPlaceholders(t *testing.T) {
	for _, kind := range []string{"symfony_config_unread", "config_file_unread", "work_limit", "unrelated"} {
		t.Run(kind, func(t *testing.T) {
			raw := []byte(`{"schema_version":4,"presentation_version":7,"uses":[],"gaps":[{"kind":"` + kind + `","detail":"unlocated","at":{"file":"config.yaml","start_line":1,"end_line":0,"start_byte":0,"end_byte":0}}]}`)
			got, err := analysis.ReadSaved(raw)
			if kind == "unrelated" {
				if err == nil {
					t.Fatal("reversed line range accepted outside unread-gap kinds")
				}
				return
			}
			if err != nil || got.Gaps[0].At.StartLine != 1 || got.Gaps[0].At.EndLine != 0 {
				t.Fatalf("placeholder absent or changed: %v", err)
			}
			for _, edit := range [][2]string{{"config.yaml", "../config.yaml"}, {`"end_byte":0`, `"end_byte":1`}} {
				if _, err := analysis.ReadSaved([]byte(strings.Replace(string(raw), edit[0], edit[1], 1))); err == nil {
					t.Fatalf("invalid gap placeholder accepted after changing %q", edit[0])
				}
			}
		})
	}
}

func savedControlVector(t *testing.T, section string, value any) map[string]any {
	t.Helper()
	data, err := os.ReadFile("../../testdata/saved-reports/python-insecure-app/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]any
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	wire["uses"].([]any)[1].(map[string]any)[section] = value
	return wire
}

func marshalSavedControlVector(t *testing.T, wire map[string]any) []byte {
	t.Helper()
	data, err := json.Marshal(wire)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestSavedScalarControlContext(t *testing.T) {
	schema := readSchemaJSON(t, "../../../docs/scan/schema/zazzles.scan.findings.v4.schema.json").(map[string]any)
	defs := schema["$defs"].(map[string]any)
	for _, tc := range []struct {
		name, section, field string
		list                 bool
	}{
		{"path guard", "path", "guards", true},
		{"path extractor", "path", "extractor", false},
		{"upload control", "upload", "type_controls", true},
		{"deserialization control", "deserialization", "controls", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, v := range []struct {
				name  string
				put   bool
				value any
			}{
				{"first", true, 0}, {"last", true, 2}, {"missing", false, nil}, {"null", true, nil},
				{"negative", true, -1}, {"upper bound", true, 3},
			} {
				t.Run(v.name, func(t *testing.T) {
					ref := map[string]any{}
					if v.put {
						ref["context"] = v.value
					}
					var value any = ref
					if tc.list {
						value = []any{ref}
					}
					wire := savedControlVector(t, tc.section, map[string]any{tc.field: value})
					data := marshalSavedControlVector(t, wire)
					var valueForSchema any
					if err := json.Unmarshal(data, &valueForSchema); err != nil {
						t.Fatal(err)
					}
					schemaErr := checkSchemaValue(schema, valueForSchema, defs, "$")
					valid := v.name == "first" || v.name == "last"
					// The schema checks shape. The reader also checks the target
					// array length in the owning use.
					validShape := valid || v.name == "upper bound"
					if (schemaErr == nil) != validShape {
						t.Fatalf("context shape %s (valid = %t): %v", v.name, validShape, schemaErr)
					}
					_, err := analysis.ReadSaved(data)
					if valid && err != nil || !valid && (err == nil || !strings.Contains(err.Error(), ".context")) {
						t.Fatalf("context index %s (valid = %t): %v", v.name, valid, err)
					}
				})
			}
		})
	}
}

func TestSavedAllInterpreterPathControls(t *testing.T) {
	for _, section := range []string{"redirect", "upload", "deserialization", "pollution"} {
		t.Run(section, func(t *testing.T) {
			wire := savedControlVector(t, "code", map[string]any{"paths": []any{map[string]any{"dependency": 0, "controls": []int{0}}}})
			u := wire["uses"].([]any)[1].(map[string]any)
			p := map[string]any{"dependency": 0, "controls": []int{2}}
			u[section] = map[string]any{"paths": []any{p}}
			if _, err := analysis.ReadSaved(marshalSavedControlVector(t, wire)); err != nil {
				t.Fatal(err)
			}
			for _, i := range []int{-1, 3} {
				p["controls"] = []int{i}
				if _, err := analysis.ReadSaved(marshalSavedControlVector(t, wire)); err == nil || !strings.Contains(err.Error(), section+".paths[0].controls") {
					t.Fatalf("hidden %s control %d: %v", section, i, err)
				}
			}
		})
	}
}

func savedDVWA(t *testing.T) *analysis.AnalysisReport {
	t.Helper()
	file, err := os.Open("../../testdata/saved-reports/dvwa/findings.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	compressed, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer compressed.Close()
	const decodedSize = 49_200_555
	const decodedDigest = "1140c419db7206501cdb651857c273c55619cb0f97dddc28c93bba5b1af034c5"
	data, err := io.ReadAll(io.LimitReader(compressed, decodedSize+1))
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != decodedSize {
		t.Fatalf("decoded DVWA fixture size = %d, want %d", len(data), decodedSize)
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != decodedDigest {
		t.Fatalf("decoded DVWA fixture SHA-256 = %s, want %s", got, decodedDigest)
	}
	r, err := analysis.ReadSaved(data)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestSavedDVWAProtection(t *testing.T) {
	r := savedDVWA(t)
	t.Run("injection-specific answer takes precedence", func(t *testing.T) {
		checkSavedInjectionProtection(t, r)
	})
	t.Run("identified command guard bypass is rejected", func(t *testing.T) {
		checkSavedCommandGuardBypass(t, r)
	})
}

func checkSavedInjectionProtection(t *testing.T, r *analysis.AnalysisReport) {
	t.Helper()
	contrastingChoices := 0
	for _, u := range r.Uses {
		a := u.Assessment
		if a.FindingStatus != "protected_for_claim" {
			continue
		}
		if !analysis.SavedProtectionSupported(u) {
			t.Errorf("%s: protected assessment did not retain support", u.Kind)
		}
		if a.Answers["injection_protection"] == "protected" && a.Answers["protection"] == "insufficient" {
			contrastingChoices++
		}
	}
	if contrastingChoices == 0 {
		t.Fatal("fixture did not retain its independent injection and generic answers")
	}
}

func checkSavedCommandGuardBypass(t *testing.T, r *analysis.AnalysisReport) {
	t.Helper()
	for i := range r.Uses {
		u := &r.Uses[i]
		if u.Kind != "command_execution_candidate" || u.Assessment.FindingStatus != "protected_for_claim" {
			continue
		}
		paths := u.Command.Paths
		control := paths[0].Controls
		paths[0].Controls = []int{0}
		if err := analysis.ValidateSaved(r); err == nil || !strings.Contains(err.Error(), "status") {
			t.Fatalf("protected status with unrelated command evidence was accepted: %v", err)
		}
		paths[0].Controls = control
		u.Assessment.Answers["guard_bypass"] = "bypass_identified"
		if err := analysis.ValidateSaved(r); err == nil || !strings.Contains(err.Error(), "status") {
			t.Fatalf("protected status with identified guard bypass was accepted: %v", err)
		}
		return
	}
	t.Fatal("expected protected command in DVWA fixture")
}

func TestSavedRequiredRoleCeiling(t *testing.T) {
	const header = `{"schema_version":4,"presentation_version":7,"uses":[{"id":"u","entry_id":"e","invocation_context_id":"i","kind":"example","sink":{"kind":"operation","text":"","sha256":"","span":{"file":"src.js","start_line":1,"end_line":1,"start_byte":0,"end_byte":1}},"assessment":{"status":"not_run"},`
	const role = `"rule",`
	for _, tc := range []struct {
		name          string
		first, second int
		reason        string
	}{
		{"completeness boundary", 999999, 0, "one finding per use"},
		{"completeness above", 1000000, 0, "indexed records or references"},
		{"components boundary", 0, 999999, "one finding per use"},
		{"components above", 0, 1000000, "indexed records or references"},
		{"combined boundary", 499999, 500000, "one finding per use"},
		{"combined above", 500000, 500000, "indexed records or references"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := header + `"completeness":{"required":[` + strings.TrimSuffix(strings.Repeat(role, tc.first), ",") +
				`]},"analysis_components":{"required":[` + strings.TrimSuffix(strings.Repeat(role, tc.second), ",") + `]}}]}`
			if _, err := analysis.ReadSaved([]byte(data)); err == nil || !strings.Contains(err.Error(), tc.reason) {
				t.Fatalf("expected %q, got %v", tc.reason, err)
			}
		})
	}
}

func TestSavedRepeatedRequiredRoles(t *testing.T) {
	data, err := os.ReadFile("../../testdata/saved-reports/vuln-nextjs/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	r, err := analysis.ReadSaved(data)
	if err != nil {
		t.Fatal(err)
	}
	u := &r.Uses[33]
	c := u.Completeness
	if c == nil || u.Components == nil || !analysis.SavedProtectionSupported(*u) {
		t.Fatal("fixture lacks its protected SSRF assessment")
	}
	const role = "destination_operand"
	known := c.Evidence[role]
	if len(known) == 0 {
		t.Fatal("fixture lacks destination evidence")
	}
	delayed := make([]analysis.Evidence, 4096)
	c.Evidence[role] = append(delayed, known...)
	for i := 0; i < 1024; i++ {
		u.Components.Required = append(u.Components.Required, role)
	}
	if !analysis.SavedProtectionSupported(*u) {
		t.Fatal("repeated roles lost source-backed evidence at the end of the array")
	}
	c.Evidence[role] = delayed
	if analysis.SavedProtectionSupported(*u) {
		t.Fatal("repeated roles were accepted without source-backed evidence")
	}
	c.Evidence[role] = append(delayed, known...)
	c.Required = append(c.Required, role)
	if analysis.SavedProtectionSupported(*u) {
		t.Fatal("duplicate completeness obligation was accepted for protection")
	}
}
