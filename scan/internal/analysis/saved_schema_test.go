package analysis_test

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestSavedReportSchema(t *testing.T) {
	const samples = "../../../docs/samples"
	const pythonSample = "../../../docs/samples/python-insecure-app/findings.json"
	schema := readSchemaJSON(t, "../../../docs/scan/schema/zazzles.scan.findings.v4.schema.json").(map[string]any)
	defs := schema["$defs"].(map[string]any)
	checkSchemaKeywords(t, schema, defs)

	const empty = `{"schema_version":4,"presentation_version":7,"uses":[]}`
	const row = `{
		"schema_version":4,"presentation_version":7,
		"uses":[{"id":"u","entry_id":"e","invocation_context_id":"i","kind":"example",
			"sink":{"kind":"operation","text":"","span":{"file":"src.js","start_line":1,"end_line":1,"start_byte":0,"end_byte":4},"sha256":""},
			"assessment":{"status":"not_run","finding_status":"needs_evidence"}}],
		"findings":[{"id":"opaque","use_id":"u","entry_id":"e","invocation_context_id":"i",
			"record_type":"finding","status":"poor_practice","assessment_state":"not_run"}]
	}`
	for _, tc := range []struct {
		name     string
		data     string
		rejectAt string
	}{
		{name: "zero uses and omitted findings", data: empty},
		{name: "empty arrays", data: strings.Replace(empty, `"uses":[]`, `"uses":[],"findings":[],"entries":[]`, 1)},
		{name: "nullable catalog", data: strings.Replace(empty, `"uses":[]`, `"uses":[],"callables":null`, 1)},
		{name: "open analyzer metadata", data: strings.Replace(empty, `"uses":[]`, `"uses":[],"future":{"status":42}`, 1)},
		{name: "nonempty projection and separate statuses", data: row},
		{name: "null uses", data: strings.Replace(empty, `"uses":[]`, `"uses":null`, 1), rejectAt: "$.uses"},
		{name: "missing uses", data: strings.Replace(empty, `,"uses":[]`, "", 1), rejectAt: "$.uses"},
		{name: "null findings", data: strings.Replace(empty, `"uses":[]`, `"uses":[],"findings":null`, 1), rejectAt: "$.findings"},
		{name: "uses without findings", data: strings.Split(row, ",\n\t\t\"findings\"")[0] + "}", rejectAt: "$.findings"},
		{name: "legacy wire", data: strings.Replace(empty, `"schema_version":4`, `"schema_version":3`, 1), rejectAt: "$.schema_version"},
		{name: "legacy origin on re-encoded v4", data: strings.Replace(empty, `"uses":[]`, `"uses":[],"source_schema_version":2`, 1), rejectAt: "$.source_schema_version"},
		{name: "explicit null origin", data: strings.Replace(empty, `"uses":[]`, `"uses":[],"source_schema_version":null`, 1), rejectAt: "$.source_schema_version"},
		{name: "explicit zero origin", data: strings.Replace(empty, `"uses":[]`, `"uses":[],"source_schema_version":0`, 1), rejectAt: "$.source_schema_version"},
		{name: "other presentation", data: strings.Replace(empty, `"presentation_version":7`, `"presentation_version":6`, 1), rejectAt: "$.presentation_version"},
		{name: "null presentation", data: strings.Replace(empty, `"presentation_version":7`, `"presentation_version":null`, 1), rejectAt: "$.presentation_version"},
		{name: "legacy association", data: strings.Replace(row, `"id":"u"`, `"id":"u","route_id":"r"`, 1), rejectAt: "$.uses[0].route_id"},
		{name: "empty use ID", data: strings.Replace(row, `"id":"u"`, `"id":""`, 1), rejectAt: "$.uses[0].id"},
		{name: "unknown assessment state", data: strings.Replace(row, `"status":"not_run"`, `"status":"protected_for_claim"`, 1), rejectAt: "$.uses[0].assessment.status"},
		{name: "unknown raw status", data: strings.Replace(row, `"finding_status":"needs_evidence"`, `"finding_status":"vulnerable"`, 1), rejectAt: "$.uses[0].assessment.finding_status"},
		{name: "unknown presented status", data: strings.Replace(row, `"status":"poor_practice"`, `"status":"completed"`, 1), rejectAt: "$.findings[0].status"},
		{name: "unknown record type", data: strings.Replace(row, `"record_type":"finding"`, `"record_type":"Review"`, 1), rejectAt: "$.findings[0].record_type"},
		{name: "null source span", data: strings.Replace(row, `"span":{"file":"src.js","start_line":1,"end_line":1,"start_byte":0,"end_byte":4}`, `"span":null`, 1), rejectAt: "$.uses[0].sink.span"},
		{name: "negative byte offset", data: strings.Replace(row, `"end_byte":4`, `"end_byte":-1`, 1), rejectAt: "$.uses[0].sink.span.end_byte"},
		{name: "invalid hash", data: strings.Replace(row, `"sha256":""`, `"sha256":"123"`, 1), rejectAt: "$.uses[0].sink.sha256"},
		{name: "bad member ID", data: strings.Replace(row, `"id":"opaque"`, `"id":"opaque","grouped_use_ids":[2]`, 1), rejectAt: "$.findings[0].grouped_use_ids[0]"},
		{name: "saved strategy", data: strings.Replace(row, `"id":"opaque"`, `"id":"opaque","strategy":{"primary":"bind-values","also":["map-names-to-a-list"],"established":true,"basis":"answer","matched":{"injection_protection":"vulnerable"},"reason":null}`, 1)},
		{name: "strategy ID of a later build", data: strings.Replace(row, `"id":"opaque"`, `"id":"opaque","strategy":{"primary":"a-later-strategy","also":[],"established":true,"basis":"kind","matched":{},"reason":null}`, 1)},
		{name: "strategy basis outside the list", data: strings.Replace(row, `"id":"opaque"`, `"id":"opaque","strategy":{"primary":"bind-values","also":[],"established":true,"basis":"guess","matched":{},"reason":null}`, 1), rejectAt: "$.findings[0].strategy.basis"},
		{name: "strategy ID with other characters", data: strings.Replace(row, `"id":"opaque"`, `"id":"opaque","strategy":{"primary":"Bind_Values","also":[],"established":true,"basis":"kind","matched":{},"reason":null}`, 1), rejectAt: "$.findings[0].strategy.primary"},
		{name: "three strategies beside the primary", data: strings.Replace(row, `"id":"opaque"`, `"id":"opaque","strategy":{"primary":"bind-values","also":["a","b","c"],"established":true,"basis":"kind","matched":{},"reason":null}`, 1), rejectAt: "$.findings[0].strategy.also"},
		{name: "null strategy", data: strings.Replace(row, `"id":"opaque"`, `"id":"opaque","strategy":null`, 1), rejectAt: "$.findings[0].strategy"},
		{name: "unknown strategy member", data: strings.Replace(row, `"id":"opaque"`, `"id":"opaque","strategy":{"primary":"bind-values","also":[],"established":true,"basis":"kind","matched":{},"reason":null,"note":"x"}`, 1), rejectAt: "$.findings[0].strategy.note"},
		{name: "strategy member missing", data: strings.Replace(row, `"id":"opaque"`, `"id":"opaque","strategy":{"primary":"bind-values","also":[],"established":true,"basis":"kind","reason":null}`, 1), rejectAt: "$.findings[0].strategy.matched"},
		{name: "list of sensitive fields", data: strings.Replace(empty, `"uses":[]`, `"uses":[],"sensitive_fields":{"source":"project_file","path":".zazzles/policies/pii-redacted-fields.yaml","entries":{"credentials":["*token"]},"sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","ignored_path":".zazzles/policies/redacted-fields.yaml","missing_foundation_entries":["*token"]}`, 1)},
		{name: "problem text of a later build", data: strings.Replace(empty, `"uses":[]`, `"uses":[],"sensitive_fields":{"source":"foundation","entries":{"credentials":["*token"]},"sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","problem":"a later text"}`, 1)},
		{name: "null list of sensitive fields", data: strings.Replace(empty, `"uses":[]`, `"uses":[],"sensitive_fields":null`, 1), rejectAt: "$.sensitive_fields"},
		{name: "list of sensitive fields without a digest", data: strings.Replace(empty, `"uses":[]`, `"uses":[],"sensitive_fields":{"source":"foundation","entries":{"credentials":["*token"]}}`, 1), rejectAt: "$.sensitive_fields.sha256"},
		{name: "unknown source of the list", data: strings.Replace(empty, `"uses":[]`, `"uses":[],"sensitive_fields":{"source":"other","entries":{"credentials":["*token"]},"sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}`, 1), rejectAt: "$.sensitive_fields.source"},
		{name: "invalid missing entry", data: strings.Replace(empty, `"uses":[]`, `"uses":[],"sensitive_fields":{"source":"project_file","path":".zazzles/policies/pii-redacted-fields.yaml","entries":{"credentials":["*token"]},"sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","missing_foundation_entries":["<b>"]}`, 1), rejectAt: "$.sensitive_fields.missing_foundation_entries[0]"},
		{name: "entries of a log record", data: strings.Replace(row, `"id":"u"`, `"id":"u","sensitive_field_entries":["*token","e-mail"]`, 1)},
		{name: "null entries of a log record", data: strings.Replace(row, `"id":"u"`, `"id":"u","sensitive_field_entries":null`, 1), rejectAt: "$.uses[0].sensitive_field_entries"},
		{name: "invalid entry of a log record", data: strings.Replace(row, `"id":"u"`, `"id":"u","sensitive_field_entries":["a b"]`, 1), rejectAt: "$.uses[0].sensitive_field_entries[0]"},
		{name: "bad discharge reference type", data: strings.Replace(row, `"status":"not_run"`, `"status":"not_run","resolutions":[{"question":"q","question_version":"v1","answer":"a","verified":true,"dependency":"zero"}]`, 1), rejectAt: "$.uses[0].assessment.resolutions[0].dependency"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var value any
			if err := json.Unmarshal([]byte(tc.data), &value); err != nil {
				t.Fatal(err)
			}
			err := checkSchemaValue(schema, value, defs, "$")
			if tc.rejectAt == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.HasPrefix(err.Error(), tc.rejectAt+":") {
				t.Fatalf("expected schema rejection at %s, got %v", tc.rejectAt, err)
			}
		})
	}

	t.Run("scanner output with strategies", func(t *testing.T) {
		raw, err := os.ReadFile("../../cli/testdata/strategy-capture/findings.json")
		if err != nil {
			t.Fatal(err)
		}
		var value any
		if err := json.Unmarshal(raw, &value); err != nil {
			t.Fatal(err)
		}
		if err := checkSchemaValue(schema, value, defs, "$"); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("path group status parity", func(t *testing.T) {
		baseline, err := os.ReadFile(pythonSample)
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			name, state, outcome, path string
		}{
			{name: "recorded outcomes", state: "completed", outcome: "needs_evidence"},
			{name: "unknown completion", state: "unknown_state", outcome: "needs_evidence", path: ".status"},
			{name: "unknown outcome", state: "failed", outcome: "unknown_result", path: ".finding_status"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				var value map[string]any
				if err := json.Unmarshal(baseline, &value); err != nil {
					t.Fatal(err)
				}
				use := value["uses"].([]any)[1].(map[string]any)
				assessment := use["assessment"].(map[string]any)
				assessment["path_groups"] = []any{map[string]any{"group": 0.0, "key": "example", "dependencies": []any{0.0}, "status": tc.state, "finding_status": tc.outcome}}
				data, err := json.Marshal(value)
				if err != nil {
					t.Fatal(err)
				}
				for _, err := range []error{checkSchemaValue(schema, value, defs, "$"), firstSavedReadError(data)} {
					if tc.path == "" && err != nil || tc.path != "" && (err == nil || !strings.Contains(err.Error(), "path_groups[0]"+tc.path)) {
						t.Fatalf("path group outcome rejected at %q, got %v", tc.path, err)
					}
				}
			})
		}
	})

	t.Run("reader agreement", func(t *testing.T) {
		for _, tc := range []struct {
			name       string
			data       string
			eligible   bool
			provenance int
		}{
			{name: "native", data: empty, eligible: true},
			{name: "native with empty findings", data: strings.Replace(empty, `"uses":[]`, `"uses":[],"findings":[]`, 1), eligible: true},
			{name: "original v2", data: `{"schema_version":2,"uses":[]}`, provenance: 2},
			{name: "converted v4/p7", data: strings.Replace(empty, `"uses":[]`, `"uses":[],"source_schema_version":2`, 1), provenance: 2},
			{name: "original v3", data: strings.Replace(empty, `"schema_version":4`, `"schema_version":3`, 1)},
			{name: "other presentation", data: strings.Replace(empty, `"presentation_version":7`, `"presentation_version":6`, 1)},
		} {
			t.Run(tc.name, func(t *testing.T) {
				data := []byte(tc.data)
				var value any
				if err := json.Unmarshal(data, &value); err != nil {
					t.Fatal(err)
				}
				if err := checkSchemaValue(schema, value, defs, "$"); (err == nil) != tc.eligible {
					t.Fatalf("schema eligibility = %t, want %t (%v)", err == nil, tc.eligible, err)
				}
				report, err := analysis.ReadSaved(data)
				if err != nil {
					t.Fatalf("compatible report was unreadable: %v", err)
				}
				if report.SourceSchemaVersion != tc.provenance {
					t.Fatalf("legacy provenance = %d, want %d", report.SourceSchemaVersion, tc.provenance)
				}
				if err := analysis.ValidateSaved(report); (err == nil) != tc.eligible {
					t.Fatalf("native reader eligibility = %t, want %t (%v)", err == nil, tc.eligible, err)
				}
			})
		}
	})

	t.Run("optional nullability agreement", func(t *testing.T) {
		path := pythonSample
		original, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := analysis.ReadSaved(original); err != nil {
			t.Fatalf("nonempty control was rejected: %v", err)
		}
		for _, tc := range []struct {
			key          string
			atAssessment bool
		}{
			{key: "grouped_into"},
			{key: "grouped_use_ids"},
			{key: "linked_use_ids"},
			{key: "related_findings"},
			{key: "deduplicated_from", atAssessment: true},
			{key: "request_digest", atAssessment: true},
			{key: "finding_status", atAssessment: true},
		} {
			t.Run(tc.key, func(t *testing.T) {
				var report map[string]any
				if err := json.Unmarshal(original, &report); err != nil {
					t.Fatal(err)
				}
				row := report["findings"].([]any)[0].(map[string]any)
				field := "$.findings[0]." + tc.key
				if tc.atAssessment {
					use := report["uses"].([]any)[0].(map[string]any)
					row = use["assessment"].(map[string]any)
					field = "$.uses[0].assessment." + tc.key
				}
				row[tc.key] = nil
				if err := checkSchemaValue(schema, report, defs, "$"); err == nil || !strings.HasPrefix(err.Error(), field+":") {
					t.Fatalf("expected schema rejection at %s, got %v", field, err)
				}
				mutated, err := json.Marshal(report)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := analysis.ReadSaved(mutated); err == nil || !strings.HasPrefix(err.Error(), field+":") {
					t.Fatalf("expected reader rejection at %s, got %v", field, err)
				}
			})
		}
	})

	// Schema shape is independent of semantic fold eligibility. The original
	// OopsSec Store report has the shape but fails the reader's fold proof.
	for _, sample := range []string{"ThreatByte", "juice-shop", "nodejs-goof", "oss-oopssec-store",
		"python-insecure-app", "vuln-nextjs", "vuln-symfony", "vulnerable-flask-app", "vulnerable-typescript-app"} {
		t.Run(sample, func(t *testing.T) {
			value := readSchemaJSON(t, filepath.Join(samples, sample, "findings.json"))
			if err := checkSchemaValue(schema, value, defs, "$"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func firstSavedReadError(data []byte) error {
	_, err := analysis.ReadSaved(data)
	return err
}

func readSchemaJSON(t *testing.T, path string) any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatal(err)
	}
	return value
}

// Fail on any new assertion keyword until the offline checker supports it.
func checkSchemaKeywords(t *testing.T, schema any, defs map[string]any) {
	t.Helper()
	if _, ok := schema.(bool); ok {
		return
	}
	for k, v := range schema.(map[string]any) {
		switch k {
		case "$schema", "title", "description", "type", "required", "enum", "const", "minimum", "minItems", "maxItems", "minLength", "maxLength", "uniqueItems":
		case "pattern":
			if _, err := regexp.Compile(v.(string)); err != nil {
				t.Fatal(err)
			}
		case "$ref":
			if _, ok := schemaLocalRef(v, defs); !ok {
				t.Fatalf("unresolved schema reference %q", v)
			}
		case "properties", "$defs":
			for _, property := range v.(map[string]any) {
				checkSchemaKeywords(t, property, defs)
			}
		case "anyOf", "allOf":
			for _, alternative := range v.([]any) {
				checkSchemaKeywords(t, alternative, defs)
			}
		case "items", "additionalProperties", "if", "then":
			checkSchemaKeywords(t, v, defs)
		default:
			t.Fatalf("unsupported schema keyword %q", k)
		}
	}
}

func schemaLocalRef(v any, defs map[string]any) (any, bool) {
	key, local := strings.CutPrefix(v.(string), "#/$defs/")
	schema, exists := defs[key]
	return schema, local && exists
}

func checkSchemaValue(schema, value any, defs map[string]any, path string) error {
	if allow, ok := schema.(bool); ok {
		if !allow {
			return fmt.Errorf("%s: property is forbidden", path)
		}
		return nil
	}
	rules := schema.(map[string]any)
	if v, ok := rules["$ref"]; ok {
		target, _ := schemaLocalRef(v, defs)
		return checkSchemaValue(target, value, defs, path)
	}
	if alternatives, ok := rules["anyOf"].([]any); ok {
		var first error
		for _, alternative := range alternatives {
			err := checkSchemaValue(alternative, value, defs, path)
			if err == nil {
				return nil
			}
			if first == nil {
				first = err
			}
		}
		return first
	}
	if parts, ok := rules["allOf"].([]any); ok {
		for _, part := range parts {
			if err := checkSchemaValue(part, value, defs, path); err != nil {
				return err
			}
		}
	}
	if kind, exists := rules["type"]; exists && !schemaTypeMatches(kind.(string), value) {
		return fmt.Errorf("%s: expected %s", path, kind)
	}
	if expected, ok := rules["const"]; ok && !reflect.DeepEqual(expected, value) {
		return fmt.Errorf("%s: expected declared constant", path)
	}
	if choices, ok := rules["enum"].([]any); ok {
		match := false
		for _, choice := range choices {
			match = match || reflect.DeepEqual(choice, value)
		}
		if !match {
			return fmt.Errorf("%s: expected declared enum value", path)
		}
	}
	if cond, ok := rules["if"]; ok && checkSchemaValue(cond, value, defs, path) == nil {
		if err := checkSchemaValue(rules["then"], value, defs, path); err != nil {
			return err
		}
	}
	switch v := value.(type) {
	case map[string]any:
		required, _ := rules["required"].([]any)
		for _, name := range required {
			if _, ok := v[name.(string)]; !ok {
				return fmt.Errorf("%s.%s: required property is missing", path, name)
			}
		}
		properties, _ := rules["properties"].(map[string]any)
		for key, entry := range v {
			property, ok := properties[key]
			if !ok {
				property = rules["additionalProperties"]
			}
			if property != nil {
				if err := checkSchemaValue(property, entry, defs, path+"."+key); err != nil {
					return err
				}
			}
		}
	case []any:
		if min, ok := rules["minItems"].(float64); ok && len(v) < int(min) {
			return fmt.Errorf("%s: too few items", path)
		}
		if max, ok := rules["maxItems"].(float64); ok && len(v) > int(max) {
			return fmt.Errorf("%s: too many items", path)
		}
		items, hasItems := rules["items"]
		seen := make(map[string]bool)
		for idx, entry := range v {
			if hasItems {
				if err := checkSchemaValue(items, entry, defs, fmt.Sprintf("%s[%d]", path, idx)); err != nil {
					return err
				}
			}
			if rules["uniqueItems"] == true {
				encoded, _ := json.Marshal(entry)
				key := string(encoded)
				if seen[key] {
					return fmt.Errorf("%s: duplicate item", path)
				}
				seen[key] = true
			}
		}
	case string:
		if min, ok := rules["minLength"].(float64); ok && utf8.RuneCountInString(v) < int(min) {
			return fmt.Errorf("%s: too short", path)
		}
		if max, ok := rules["maxLength"].(float64); ok && utf8.RuneCountInString(v) > int(max) {
			return fmt.Errorf("%s: too long", path)
		}
		if pattern, ok := rules["pattern"].(string); ok {
			matches, _ := regexp.MatchString(pattern, v)
			if !matches {
				return fmt.Errorf("%s: does not match required pattern", path)
			}
		}
	case float64:
		if min, ok := rules["minimum"].(float64); ok && v < min {
			return fmt.Errorf("%s: below minimum", path)
		}
	}
	return nil
}

func schemaTypeMatches(kind string, value any) bool {
	switch kind {
	case "null":
		return value == nil
	case "object":
		_, ok := value.(map[string]any)
		return ok
	case "array":
		_, ok := value.([]any)
		return ok
	case "string":
		_, ok := value.(string)
		return ok
	case "boolean":
		_, ok := value.(bool)
		return ok
	case "integer":
		n, ok := value.(float64)
		return ok && math.Trunc(n) == n
	case "number":
		_, ok := value.(float64)
		return ok
	default:
		return false
	}
}
