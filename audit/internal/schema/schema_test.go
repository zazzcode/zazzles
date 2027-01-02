package schema

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const testdata = "../../testdata"

// currentEvaluator mirrors the audit's candidate evaluator version for mode selection.
const currentEvaluator = 16

// TestGoldensValidate checks every golden and sample JSON under audit/testdata that carries one
// of the four schema identifiers, and the legacy and evaluator-4 bundles in legacy mode.
func TestGoldensValidate(t *testing.T) {
	checked := 0
	err := filepath.WalkDir(testdata, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(name, ".json") {
			return err
		}
		data, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		var head struct {
			Schema string `json:"schema"`
		}
		if json.Unmarshal(data, &head) != nil {
			return nil
		}
		file, ok := ForIdentifier(head.Schema)
		if !ok {
			return nil
		}
		// Invalid runtime schedule snapshots are rejection fixtures of the snapshot validator.
		if strings.Contains(filepath.ToSlash(name), "/runtime/schedules/invalid-") {
			return nil
		}
		mode := Current
		// The runs of an older evaluator keep the form that they had.
		if strings.Contains(filepath.ToSlash(name), "/recommendations/legacy08/") || strings.Contains(filepath.ToSlash(name), "/runtime/pre-target/") ||
			strings.Contains(filepath.ToSlash(name), "/views/") {
			mode = Legacy
		}
		if err := Validate(file, data, mode); err != nil {
			t.Errorf("%s (%s): %v", name, mode, err)
		}
		checked++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked < 8 {
		t.Fatalf("validated only %d documents", checked)
	}
	legacy := filepath.Join(testdata, "recommendations", "legacy08")
	if mode, err := ValidateBundle(legacy, currentEvaluator); err != nil || mode != Legacy {
		t.Fatalf("legacy08 bundle: mode %s, %v", mode, err)
	}
	inputs, err := os.ReadFile(filepath.Join(legacy, "raw", "remediation-inputs.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(inputs, []byte(`"omitted_fields"`)) || !bytes.Contains(inputs, []byte(`:null`)) {
		t.Fatal("legacy08 inputs lost their explicit null and omitted_fields")
	}
	// The embedded runtime schedule snapshots follow the published schema too.
	for _, name := range []string{"runtime-schedules.json", "legacy-2026-12-07.json"} {
		data, err := os.ReadFile(filepath.Join("..", "freshness", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := Validate(RuntimeSchedules, data, Current); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	data, err := os.ReadFile(filepath.Join("..", "support", "support-dates.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(SupportDates, data, Current); err != nil {
		t.Errorf("support-dates.json: %v", err)
	}
	// legacy10 is the frozen evaluator-10 fixture bundle, validated in legacy mode.
	if mode, err := ValidateBundle(filepath.Join(testdata, "recommendations", "legacy10"), currentEvaluator); err != nil || mode != Legacy {
		t.Fatalf("legacy10 bundle: mode %s, %v", mode, err)
	}
	checkEvaluatorFour(t)
}

func mustCompile(t *testing.T, data string) *Schema {
	t.Helper()
	s, err := Compile([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestValidatorRejects(t *testing.T) {
	findings, err := os.ReadFile(filepath.Join(testdata, "golden", "mixed.findings.json"))
	if err != nil {
		t.Fatal(err)
	}
	edit := func(change func(map[string]any)) []byte {
		var doc map[string]any
		if err := json.Unmarshal(findings, &doc); err != nil {
			t.Fatal(err)
		}
		change(doc)
		data, _ := json.Marshal(doc)
		return data
	}
	project := func(doc map[string]any) map[string]any { return doc["projects"].([]any)[0].(map[string]any) }
	for _, tc := range []struct {
		name            string
		document        []byte
		currentPointer  string
		legacyPointer   string // "" when legacy mode accepts the document
		legacyAccepted  bool
		topLevelMissing bool
	}{
		{name: "unchanged", document: findings, legacyAccepted: true},
		{name: "unknown property", document: edit(func(d map[string]any) { project(d)["surprise"] = true }),
			currentPointer: "/projects/0/surprise", legacyAccepted: true},
		{name: "wrong type", document: edit(func(d map[string]any) { project(d)["dir"] = 7 }),
			currentPointer: "/projects/0/dir", legacyPointer: "/projects/0/dir"},
		{name: "wrong enum", document: edit(func(d map[string]any) { d["scope"] = "everything" }),
			currentPointer: "/scope", legacyPointer: "/scope"},
		{name: "missing nested required", document: edit(func(d map[string]any) { delete(project(d), "name") }),
			currentPointer: "/projects/0", legacyAccepted: true},
		{name: "missing top-level schema", document: edit(func(d map[string]any) { delete(d, "schema") }),
			currentPointer: "", legacyPointer: "", topLevelMissing: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := Validate(Findings, tc.document, Current)
			if tc.name == "unchanged" {
				if err != nil {
					t.Fatal(err)
				}
			} else if e, ok := err.(*Error); !ok || e.Pointer != tc.currentPointer {
				t.Fatalf("current mode: %v, want pointer %q", err, tc.currentPointer)
			}
			err = Validate(Findings, tc.document, Legacy)
			switch {
			case tc.legacyAccepted:
				if err != nil {
					t.Fatalf("legacy mode rejected: %v", err)
				}
			default:
				if e, ok := err.(*Error); !ok || e.Pointer != tc.legacyPointer {
					t.Fatalf("legacy mode: %v, want pointer %q", err, tc.legacyPointer)
				}
			}
		})
	}
	// A candidate status outside the evaluator's closed list fails in both modes.
	companion, err := os.ReadFile(filepath.Join(testdata, "recommendations", "bundle", "remediation.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(companion, &doc); err != nil {
		t.Fatal(err)
	}
	doc["candidates"].([]any)[0].(map[string]any)["assessments"].([]any)[0].(map[string]any)["status"] = "bogus"
	bogus, _ := json.Marshal(doc)
	for _, mode := range []Mode{Current, Legacy} {
		if e, ok := Validate(Remediation, bogus, mode).(*Error); !ok || e.Pointer != "/candidates/0/assessments/0/status" {
			t.Errorf("bogus status in %s mode: %v", mode, e)
		}
	}
	if err := Validate(Remediation, companion, Current); err != nil {
		t.Fatal(err)
	}
	// Each keyword of the subset is enforced.
	s := mustCompile(t, `{"$defs":{"item":{"type":"object","properties":{"kind":{"const":"a"},"n":{"type":"integer","minimum":1}},"required":["kind"]},
		"other":{"type":"object","properties":{"kind":{"const":"b"}}}},
		"type":"object","additionalProperties":false,"properties":{
		"list":{"type":"array","maxItems":1,"items":{"$ref":"#/$defs/item"}},
		"code":{"type":"string","pattern":"^[a-z]+$"},
		"pick":{"oneOf":[{"$ref":"#/$defs/item"},{"$ref":"#/$defs/other"}]},
		"map":{"type":"object","additionalProperties":{"type":"boolean"}}}}`)
	if _, err := Compile([]byte(`{"type":"object","properties":{"kind":{"const":"a"}},"oneOf":[{"type":"object"},{"type":"object"}]}`)); err == nil {
		t.Fatal("undiscriminated oneOf compiled")
	}
	for _, tc := range []struct{ document, pointer string }{
		{`{"list":[{"kind":"a","n":0}]}`, "/list/0/n"},
		{`{"list":[{"kind":"a"},{"kind":"a"}]}`, "/list"},
		{`{"list":[{"kind":"a","n":1.5}]}`, "/list/0/n"},
		{`{"code":"ABC"}`, "/code"},
		{`{"pick":{"kind":"c"}}`, "/pick"},
		{`{"map":{"x":1}}`, "/map/x"},
		{`{"list":[{"n":2}]}`, "/list/0"},
	} {
		if e, ok := s.Validate([]byte(tc.document), Current).(*Error); !ok || e.Pointer != tc.pointer {
			t.Errorf("%s: %v, want pointer %q", tc.document, e, tc.pointer)
		}
	}
	if err := s.Validate([]byte(`{"list":[{"kind":"a","n":3}],"code":"abc","pick":{"kind":"b"},"map":{"x":true}}`), Current); err != nil {
		t.Fatal(err)
	}
}

func TestSchemaKeywordSubset(t *testing.T) {
	names := Names()
	want := []string{CandidateInputs, Dependency, Remediation, Run, Usage, Findings, Comparison, ComparisonObjective, ComparisonContext, Evidence, ComparisonEvidence, RuntimeSchedules, RuntimeLifecycle, RuntimeObservation, SupportDates, Inventory, RemediationPlan, RemediationWork}
	slices.Sort(want)
	if !slices.Equal(names, want) {
		t.Fatalf("embedded schemas %v, want %v", names, want)
	}
	for _, name := range names {
		data, err := Raw(name)
		if err != nil {
			t.Fatal(err)
		}
		used, err := Keywords(data)
		if err != nil {
			t.Fatal(err)
		}
		for _, keyword := range used {
			if !slices.Contains(keywords, keyword) {
				t.Errorf("%s uses %s", name, keyword)
			}
		}
		if _, err := Load(name); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		checkDescriptions(t, name, data)
	}
	if _, err := Compile([]byte(`{"type":"object","patternProperties":{}}`)); err == nil {
		t.Fatal("a keyword outside the subset compiled")
	}
	if _, err := Compile([]byte(`{"$ref":"https://example.org/x.json"}`)); err == nil {
		t.Fatal("a remote reference compiled")
	}
}

// checkDescriptions requires a description on every property and the Deprecated: prefix on
// the fields the specification names.
func checkDescriptions(t *testing.T, name string, data []byte) {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	var walk func(v any, at string)
	walk = func(v any, at string) {
		object, ok := v.(map[string]any)
		if !ok {
			return
		}
		if properties, ok := object["properties"].(map[string]any); ok {
			for key, property := range properties {
				text, _ := property.(map[string]any)["description"].(string)
				if text == "" {
					t.Errorf("%s %s/%s has no description", name, at, key)
				}
				walk(property, at+"/"+key)
			}
		}
		for _, key := range []string{"items", "additionalProperties"} {
			walk(object[key], at+"/"+key)
		}
		if defs, ok := object["$defs"].(map[string]any); ok {
			for key, def := range defs {
				walk(def, "#/$defs/"+key)
			}
		}
	}
	walk(doc, "")
}

func TestPublishedSchemasMatchEmbedded(t *testing.T) {
	published := filepath.Join("..", "..", "..", "docs", "audit", "schema")
	entries, err := os.ReadDir(published)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if !slices.Equal(names, Names()) {
		t.Fatalf("published %v, embedded %v", names, Names())
	}
	for _, name := range names {
		embedded, err := Raw(name)
		if err != nil {
			t.Fatal(err)
		}
		copied, err := os.ReadFile(filepath.Join(published, name))
		if err != nil || !bytes.Equal(embedded, copied) {
			t.Errorf("docs/audit/schema/%s differs from audit/schema/%s", name, name)
		}
	}
}

// checkEvaluatorFour validates the new-layout fixture bundle in current mode, the same bundle
// rewritten as evaluator 4 wrote it in legacy mode, the bundle without an evaluator version in
// current mode, and a companion that still carries the deprecated ledger.
func checkEvaluatorFour(t *testing.T) {
	t.Helper()
	fixture := filepath.Join(testdata, "recommendations", "bundle")
	if mode, err := ValidateBundle(fixture, currentEvaluator); err != nil || mode != Current {
		t.Fatalf("fixture bundle: %s %v", mode, err)
	}
	dir := filepath.Join(t.TempDir(), "evaluator-4")
	files := map[string][]byte{}
	err := filepath.WalkDir(fixture, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(fixture, name)
		data, err := os.ReadFile(name)
		files[filepath.ToSlash(rel)] = data
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	sum := func(data []byte) string {
		h := sha256.Sum256(data)
		return hex.EncodeToString(h[:])
	}
	oldCompanion, oldFindings := sum(files["remediation.json"]), sum(files["findings.json"])
	files["remediation.json"] = bytes.Replace(files["remediation.json"], []byte(`"candidate_evaluation_version":`+strconv.Itoa(currentEvaluator)), []byte(`"candidate_evaluation_version":4`), 1)
	files["findings.json"] = bytes.ReplaceAll(files["findings.json"], []byte(oldCompanion), []byte(sum(files["remediation.json"])))
	run := bytes.Replace(files["raw/run.json"], []byte(`"candidate_evaluation_version": `+strconv.Itoa(currentEvaluator)), []byte(`"candidate_evaluation_version": 4`), 1)
	run = bytes.ReplaceAll(run, []byte(oldCompanion), []byte(sum(files["remediation.json"])))
	files["raw/run.json"] = bytes.ReplaceAll(run, []byte(oldFindings), []byte(sum(files["findings.json"])))
	for name, data := range files {
		target := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if ModeFor(files["raw/run.json"], currentEvaluator) != Legacy {
		t.Fatal("evaluator-4 run.json did not select legacy mode")
	}
	if mode, err := ValidateBundle(dir, currentEvaluator); err != nil || mode != Legacy {
		t.Fatalf("evaluator-4 bundle: %s %v", mode, err)
	}
	unversioned := bytes.Replace(files["raw/run.json"], []byte(`  "candidate_evaluation_version": 4,`+"\n"), nil, 1)
	if bytes.Equal(unversioned, files["raw/run.json"]) || ModeFor(unversioned, currentEvaluator) != Current {
		t.Fatal("a new-layout run.json without an evaluator version did not select current mode")
	}
	if err := Validate(Run, unversioned, Current); err != nil {
		t.Fatal(err)
	}
	var companion map[string]any
	if err := json.Unmarshal(files["remediation.json"], &companion); err != nil {
		t.Fatal(err)
	}
	result := companion["candidates"].([]any)[0].(map[string]any)["assessments"].([]any)[0].(map[string]any)["results"].([]any)[0].(map[string]any)
	result["ledger"] = []any{map[string]any{"version": "1.0.1", "result": "clears", "edges": []any{map[string]any{
		"edge": map[string]any{"from": "node_modules/a", "to": "node_modules/b", "name": "b", "kind": "prod"}, "result": "clears"}}}}
	withLedger, _ := json.Marshal(companion)
	for _, mode := range []Mode{Current, Legacy} {
		if err := Validate(Remediation, withLedger, mode); err != nil {
			t.Fatalf("deprecated ledger in %s mode: %v", mode, err)
		}
	}
}

// TestSchemaOpenObjects pins every object that accepts unknown properties, so a new open
// object cannot appear unnoticed. An object schema with properties and no
// additionalProperties is open too.
func TestSchemaOpenObjects(t *testing.T) {
	inputs := []string{"/$defs/Input", "/$defs/PythonInput", "/$defs/PythonMarkers"}
	want := map[string][]string{Findings: inputs, Run: inputs, Remediation: nil, CandidateInputs: nil, Dependency: nil, Usage: nil}
	for _, name := range Names() {
		data, err := Raw(name)
		if err != nil {
			t.Fatal(err)
		}
		var doc any
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatal(err)
		}
		var open []string
		var walk func(v any, at string)
		walk = func(v any, at string) {
			switch value := v.(type) {
			case map[string]any:
				additional, set := value["additionalProperties"]
				_, closedShape := value["properties"]
				if additional == true || closedShape && !set {
					open = append(open, at)
				}
				for key, child := range value {
					walk(child, at+"/"+key)
				}
			case []any:
				for i, child := range value {
					walk(child, at+"/"+strconv.Itoa(i))
				}
			}
		}
		walk(doc, "")
		slices.Sort(open)
		if !slices.Equal(open, want[name]) {
			t.Errorf("%s open objects %v, want %v", name, open, want[name])
		}
	}
}

// TestDeprecatedDescriptions requires the Deprecated: prefix on the fields the specification
// names and on the fields earlier builds wrote that this build no longer writes.
func TestDeprecatedDescriptions(t *testing.T) {
	for _, tc := range []struct{ file, def, property string }{
		{Remediation, "RecommendationRelease", "support"},
		{Remediation, "ProjectCandidates", "groups"},
		{Remediation, "CandidateResult", "ledger"},
		{CandidateInputs, "CandidateRelease", "omitted_fields"},
	} {
		data, err := Raw(tc.file)
		if err != nil {
			t.Fatal(err)
		}
		var doc struct {
			Defs map[string]struct {
				Properties map[string]struct {
					Description string `json:"description"`
				} `json:"properties"`
			} `json:"$defs"`
		}
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatal(err)
		}
		property, ok := doc.Defs[tc.def].Properties[tc.property]
		if !ok || !strings.HasPrefix(property.Description, "Deprecated:") {
			t.Errorf("%s #/$defs/%s/%s: description %q lacks the Deprecated: prefix", tc.file, tc.def, tc.property, property.Description)
		}
	}
}
