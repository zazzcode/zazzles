package cli_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/cli"
)

const packetSchemaID = "zazzles.agent.scan-packet/v1"

func intakeRequest(dir string) map[string]any {
	return map[string]any{"schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": dir}
}

func packetRequest(capture map[string]any, key string, ids ...string) map[string]any {
	return map[string]any{"schema": packetSchemaID, "capture": capture, key: ids}
}

// runScanPacketBytes returns stdout and stderr and checks the exit code. A
// failing request must leave stdout empty.
func runScanPacketBytes(t *testing.T, request any, want int) ([]byte, string) {
	t.Helper()
	content, ok := request.([]byte)
	if !ok {
		content = scanJSON(t, request)
	}
	path := filepath.Join(t.TempDir(), "request.json")
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"scan-packet", path}, strings.NewReader(""), &stdout, &stderr)
	if code != want {
		t.Fatalf("packet exit = %d, want %d: %s", code, want, &stderr)
	}
	if want == 1 && stdout.Len() != 0 {
		t.Fatalf("failed packet request emitted %d bytes", stdout.Len())
	}
	return stdout.Bytes(), strings.TrimSpace(stderr.String())
}

func runScanPacket(t *testing.T, request any, want int) map[string]any {
	t.Helper()
	raw, _ := runScanPacketBytes(t, request, want)
	var result map[string]any
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func intakeWorkIDs(t *testing.T, dir string) map[string]string {
	t.Helper()
	ids := map[string]string{}
	for _, v := range runScanInspect(t, intakeRequest(dir), 0)["items"].([]any) {
		item := v.(map[string]any)
		ids[item["finding_id"].(string)] = item["work_id"].(string)
	}
	return ids
}

func sortedValues(m map[string]string) []string {
	var out []string
	for _, v := range m {
		out = append(out, v)
	}
	slices.Sort(out)
	return out
}

func packetsByFinding(result map[string]any) map[string]map[string]any {
	out := map[string]map[string]any{}
	for _, v := range result["packets"].([]any) {
		p := v.(map[string]any)
		out[p["finding_id"].(string)] = p
	}
	return out
}

// An independent reading of the saved pair with encoding/json only.
type savedPair struct {
	report, manifest map[string]any
}

func (s savedPair) record(section, id string) map[string]any {
	for _, v := range s.report[section].([]any) {
		if r := v.(map[string]any); r["id"] == id {
			return r
		}
	}
	return nil
}

func expectedFileID(file string) string {
	h := sha256.New()
	for _, field := range []string{"scan-coordinate/v1", file} {
		var size [8]byte
		binary.BigEndian.PutUint64(size[:], uint64(len(field)))
		h.Write(size[:])
		h.Write([]byte(field))
	}
	return fmt.Sprintf("sf-%x", h.Sum(nil))
}

func expectedLocation(e map[string]any) map[string]any {
	s := e["span"].(map[string]any)
	return map[string]any{"path": s["file"], "file_id": expectedFileID(s["file"].(string)),
		"start_line": s["start_line"], "end_line": s["end_line"], "sha256": e["sha256"]}
}

func requireField(t *testing.T, label string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %v, want %v", label, got, want)
	}
}

func TestScanPacketFields(t *testing.T) {
	dir := scanReference(t, "before")
	_, report := savedScanObject(t, dir, "findings.json")
	_, manifest := savedScanObject(t, dir, "scan-run.json")
	saved := savedPair{report, manifest}
	ids := intakeWorkIDs(t, dir)
	if len(ids) != 2 {
		t.Fatalf("fixture has %d items, want 2", len(ids))
	}
	result := runScanPacket(t, packetRequest(intakeRequest(dir), "work_ids", sortedValues(ids)...), 0)
	packets := packetsByFinding(result)
	intake := map[string]map[string]any{}
	for _, v := range runScanInspect(t, intakeRequest(dir), 0)["items"].([]any) {
		intake[v.(map[string]any)["finding_id"].(string)] = v.(map[string]any)
	}
	claims := map[string]map[string]any{}
	for _, v := range manifest["claims"].([]any) {
		claims[v.(map[string]any)["finding_id"].(string)] = v.(map[string]any)
	}
	catalog := embeddedAnswerMeanings(t)
	wantQuestions := map[string]any{}
	var representative string
	for findingID, p := range packets {
		f := saved.record("findings", findingID)
		u := saved.record("uses", f["use_id"].(string))
		e := saved.record("entries", f["entry_id"].(string))
		inv := saved.record("invocation_contexts", u["invocation_context_id"].(string))
		d := saved.record("dispatch_bindings", inv["dispatch_binding_id"].(string))
		reg := saved.record("registrations", d["registration_id"].(string))
		call := saved.record("callables", d["callable_id"].(string))
		item := intake[findingID]
		for _, k := range []string{"work_id", "use_id", "status", "action", "assessment_state", "kind"} {
			requireField(t, k, p[k], item[k])
		}
		requireField(t, "type_ids", p["type_ids"], f["type_ids"])
		finding := p["finding"].(map[string]any)
		for _, k := range []string{"title", "summary", "input_validation", "use_protection", "uncertainty"} {
			requireField(t, "finding."+k, finding[k], f[k])
		}
		rec, saved := finding["recommendation"].(map[string]any), f["recommendations"].(map[string]any)
		for _, k := range []string{"title", "actions", "example_status", "illustrative_example"} {
			requireField(t, "recommendation."+k, rec[k], saved[k])
		}
		entry := p["entry"].(map[string]any)
		http := e["http"].(map[string]any)
		requireField(t, "entry.id", entry["id"], e["id"])
		requireField(t, "entry.kind", entry["kind"], e["kind"])
		requireField(t, "entry.method", entry["method"], strings.ToUpper(http["method"].(string)))
		requireField(t, "entry.path", entry["path"], http["path"])
		requireField(t, "entry.framework", entry["framework"], http["framework"])
		requireField(t, "entry.registration", entry["registration"], expectedLocation(reg["origin"].(map[string]any)))
		caller := p["caller"].(map[string]any)
		requireField(t, "caller.invocation_context_id", caller["invocation_context_id"], inv["id"])
		requireField(t, "caller.dispatch_binding_id", caller["dispatch_binding_id"], d["id"])
		requireField(t, "caller.callable_id", caller["callable_id"], call["id"])
		requireField(t, "caller.language", caller["language"], call["language"])
		requireField(t, "caller.mechanism", caller["mechanism"], d["mechanism"])
		requireField(t, "caller.resolution", caller["resolution"], d["resolution"])
		requireField(t, "caller.definition", caller["definition"], expectedLocation(call["definition"].(map[string]any)))
		op, sink := p["operation"].(map[string]any), u["sink"].(map[string]any)
		requireField(t, "operation.kind", op["kind"], sink["kind"])
		requireField(t, "operation.sha256", op["sha256"], sink["sha256"])
		requireField(t, "operation.api_model_id", op["api_model_id"], u["api_model"].(map[string]any)["id"])
		requireField(t, "operation.location", op["location"], expectedLocation(sink))
		first := p["evidence"].([]any)[0].(map[string]any)
		requireField(t, "evidence[0]", first, map[string]any{"role": "sink", "kind": sink["kind"], "dependency_index": nil, "location": expectedLocation(sink)})
		claim, descriptor := p["claim"].(map[string]any), claims[findingID]["descriptor"].(map[string]any)
		operands := claim["operands"]
		delete(claim, "operands")
		requireField(t, "claim", claim, item["claim"])
		requireField(t, "claim.operands", operands, descriptor["operands"])
		requireField(t, "claim.check_id", claim["check_id"], descriptor["check_id"])
		requireField(t, "claim.operation_sha256", claim["operation_sha256"], descriptor["operation"].(map[string]any)["sha256"])
		// The scanner's saved answers reach the packet as saved, in question
		// order, each with the meaning the built-in catalog gives it.
		a := u["assessment"].(map[string]any)
		answers, details := a["answers"].(map[string]any), a["answer_details"].(map[string]any)
		version := a["question_version"].(string)
		requireField(t, "question_version", p["question_version"], version)
		requireField(t, "model_answers_note", p["model_answers_note"], "The answers and their meanings are the model's claims, not proof; they never close an item.")
		var want []any
		for _, q := range slices.Sorted(maps.Keys(answers)) {
			detail := details[q].(map[string]any)
			var own any
			for _, v := range detail["probabilities"].([]any) {
				if v.(map[string]any)["value"] == answers[q] {
					own = v.(map[string]any)["probability"]
				}
			}
			question := catalog.Versions[version][q]
			meaning, ok := question.Answers[answers[q].(string)]
			if !ok {
				t.Fatalf("catalog has no meaning for %s %s %v", version, q, answers[q])
			}
			want = append(want, map[string]any{"question": q, "answer": answers[q], "meaning": meaning, "probability": own, "confidence": detail["confidence"], "runner_up": nil})
			if wantQuestions[version] == nil {
				wantQuestions[version] = map[string]any{}
			}
			wantQuestions[version].(map[string]any)[q] = map[string]any{"asks": question.Asks, "general_form": question.GeneralForm}
		}
		if a["status"] != "completed" || len(want) == 0 {
			t.Fatal("fixture use lacks completed saved answers")
		}
		requireField(t, "model_answers", p["model_answers"], want)
		requireField(t, "model_answers_from", p["model_answers_from"], map[string]any{"source": "record", "group_key": nil})
		requireField(t, "status_from_assessment", p["status_from_assessment"], a["finding_status"] == f["status"])
		if f["grouped_into"] == nil {
			representative = findingID
		}
	}
	requireField(t, "answer_meanings", result["answer_meanings"], map[string]any{"note": catalog.Note, "questions": wantQuestions})
	if representative == "" {
		t.Fatal("fixture has no group representative")
	}
	for findingID, p := range packets {
		other := ""
		for id := range packets {
			if id != findingID {
				other = id
			}
		}
		group := p["group"].(map[string]any)
		otherCaller := packets[other]["caller"].(map[string]any)["definition"]
		if findingID == representative {
			members := group["members"].([]any)
			if group["represented_by"] != nil || len(members) != 1 || members[0].(map[string]any)["work_id"] != ids[other] ||
				!reflect.DeepEqual(members[0].(map[string]any)["caller_definition"], otherCaller) {
				t.Errorf("representative group = %v", group)
			}
		} else if group["represented_by"] != ids[representative] || len(group["members"].([]any)) != 0 {
			t.Errorf("member group = %v", group)
		}
		same := p["same_operation"].([]any)
		if len(same) != 1 || p["same_operation_omitted"] != float64(0) {
			t.Fatalf("same_operation = %v", same)
		}
		sibling := same[0].(map[string]any)
		if sibling["work_id"] != ids[other] || sibling["finding_id"] != other || sibling["same_group"] != true ||
			sibling["linked"] != false || !reflect.DeepEqual(sibling["caller_definition"], otherCaller) {
			t.Errorf("same_operation names %v", sibling)
		}
	}
}

func TestScanPacketSelection(t *testing.T) {
	dir := scanReference(t, "before")
	ids := intakeWorkIDs(t, dir)
	work := sortedValues(ids)
	_, report := savedScanObject(t, dir, "findings.json")
	var memberEntry string
	for _, v := range report["findings"].([]any) {
		if f := v.(map[string]any); f["grouped_into"] != nil {
			memberEntry = f["entry_id"].(string)
		}
	}
	capture := intakeRequest(dir)
	for _, tc := range []struct {
		name string
		key  string
		ids  []string
		want []string
	}{
		{"one work ID", "work_ids", work[1:], work[1:]},
		{"two work IDs", "work_ids", work, work},
		{"folded member entry", "entry_ids", []string{memberEntry}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := runScanPacket(t, packetRequest(capture, tc.key, tc.ids...), 0)
			var got []string
			for _, p := range result["packets"].([]any) {
				got = append(got, p.(map[string]any)["work_id"].(string))
				if tc.want == nil && p.(map[string]any)["group"].(map[string]any)["represented_by"] == nil {
					t.Error("entry selection lost the folded member")
				}
			}
			if tc.want != nil && !slices.Equal(got, tc.want) || tc.want == nil && len(got) != 1 {
				t.Errorf("selected %v", got)
			}
			if len(result["entries_without_items"].([]any)) != 0 {
				t.Error("selected entries listed as empty")
			}
		})
	}
	t.Run("entry without items", func(t *testing.T) {
		_, findings := savedScanObject(t, dir, "findings.json")
		entries := findings["entries"].([]any)
		extra := map[string]any{}
		for k, v := range entries[0].(map[string]any) {
			extra[k] = v
		}
		empty := "entry:v1:" + strings.Repeat("0", 64)
		extra["id"], extra["instance_id"] = empty, "app.py:synthetic:flask"
		findings["entries"] = append(entries, extra)
		bundle := writeScanPair(t, scanJSON(t, findings), nil)
		result := runScanPacket(t, packetRequest(intakeRequest(bundle), "entry_ids", empty, memberEntry), 0)
		if !reflect.DeepEqual(result["entries_without_items"], []any{empty}) || len(result["packets"].([]any)) != 1 {
			t.Errorf("entries_without_items = %v", result["entries_without_items"])
		}
	})
	many := make([]string, 257)
	for n := range many {
		many[n] = fmt.Sprintf("sc-%064x", n)
	}
	both := packetRequest(capture, "work_ids", work...)
	both["entry_ids"] = []string{memberEntry}
	carry := intakeRequest(dir)
	carry["carry_forward"] = []any{}
	badCapture := intakeRequest(dir)
	badCapture["mode"] = "other"
	for _, tc := range []struct {
		name    string
		request any
		message string
	}{
		{"unknown work ID", packetRequest(capture, "work_ids", "sc-"+strings.Repeat("0", 64)), "invalid_schema: unknown work ID"},
		{"unknown entry ID", packetRequest(capture, "entry_ids", "entry:v1:missing"), "invalid_schema: unknown entry ID"},
		{"unsorted", packetRequest(capture, "work_ids", work[1], work[0]), "invalid_schema: invalid packet request"},
		{"duplicate", packetRequest(capture, "work_ids", work[0], work[0]), "invalid_schema: invalid packet request"},
		{"both keys", both, "invalid_schema: invalid packet request"},
		{"neither key", map[string]any{"schema": packetSchemaID, "capture": capture}, "invalid_schema: invalid packet request"},
		{"empty selection", map[string]any{"schema": packetSchemaID, "capture": capture, "work_ids": []string{}}, "invalid_schema: invalid packet request"},
		{"257 values", packetRequest(capture, "work_ids", many...), "invalid_schema: invalid packet request"},
		{"wrong version", map[string]any{"schema": "zazzles.agent.scan-packet/v99", "capture": capture, "work_ids": work}, "invalid_schema: invalid packet request"},
		{"empty carry_forward", packetRequest(carry, "work_ids", work...), "invalid_schema: invalid packet request"},
		{"nested capture", packetRequest(badCapture, "work_ids", work...), "invalid_schema: invalid intake request"},
		{"duplicate key", []byte(`{"schema":"` + packetSchemaID + `","schema":"` + packetSchemaID + `"}`), "invalid_json: duplicate or aliased key"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, msg := runScanPacketBytes(t, tc.request, 1); msg != tc.message {
				t.Errorf("stderr = %q, want %q", msg, tc.message)
			}
		})
	}
}

// coverageCase writes a pair edited by editIntakeClaimCoverage and returns it
// with the edited claim.
func coverageCase(t *testing.T, name string) (string, map[string]any) {
	t.Helper()
	base := scanReference(t, "before")
	_, report := savedScanObject(t, base, "findings.json")
	_, manifest := savedScanObject(t, base, "scan-run.json")
	claim := manifest["claims"].([]any)[0].(map[string]any)
	for _, row := range report["findings"].([]any) {
		if finding := row.(map[string]any); finding["id"] == claim["finding_id"] {
			editIntakeClaimCoverage(name, finding, claim, report, manifest)
		}
	}
	return writeScanPair(t, scanJSON(t, report), manifest), claim
}

func TestScanPacketHoldTriggers(t *testing.T) {
	for _, tc := range []struct {
		name     string
		triggers []string
		failed   []string
	}{
		{"blocker", []string{"active_blocker"}, nil},
		{"unclassified", []string{"unclassified_gap"}, nil},
		{"unresolved limit", []string{"row_unmeasured", "judged_limit_unresolved"}, []string{"not_complete"}},
		{"resolved limit", []string{"row_unmeasured"}, []string{"not_complete"}},
		{"unmeasured row only", []string{"row_unmeasured"}, []string{"not_complete"}},
		{"measured control", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, claim := coverageCase(t, tc.name)
			intake := runScanInspect(t, intakeRequest(dir), 0)
			workID := intakeWorkIDs(t, dir)[claim["finding_id"].(string)]
			subjects := []any{workID}
			subjects = append(subjects, claim["coverage_row_ids"].([]any)...)
			var want []any
			for _, h := range intake["holds"].([]any) {
				if slices.Contains(subjects, h.(map[string]any)["subject"]) {
					want = append(want, h)
				}
			}
			p := runScanPacket(t, packetRequest(intakeRequest(dir), "work_ids", workID), 0)["packets"].([]any)[0].(map[string]any)
			var got []any
			var triggers []string
			var failed []string
			for _, v := range p["holds"].([]any) {
				h := v.(map[string]any)
				got = append(got, map[string]any{"subject": h["subject"], "reason": h["reason"]})
				rows := h["triggers"].([]any)
				if h["subject"] != workID {
					if len(rows) != 1 || rows[0].(map[string]any)["trigger"] != "row_unmeasured" {
						t.Errorf("row hold %v has triggers %v", h["subject"], rows)
					}
					continue
				}
				for _, r := range rows {
					trigger := r.(map[string]any)
					triggers = append(triggers, trigger["trigger"].(string))
					if trigger["trigger"] == "row_unmeasured" {
						for _, f := range trigger["failed"].([]any) {
							failed = append(failed, f.(string))
						}
						if !reflect.DeepEqual(trigger["to_verify"], []any{"Obtain affirmative completion for the same check and context."}) {
							t.Errorf("row to_verify = %v", trigger["to_verify"])
						}
					}
				}
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("packet holds %v, intake holds %v", got, want)
			}
			if !slices.Equal(triggers, tc.triggers) || !slices.Equal(failed, tc.failed) {
				t.Errorf("triggers %v failed %v, want %v %v", triggers, failed, tc.triggers, tc.failed)
			}
			if tc.name == "blocker" {
				_, report := savedScanObject(t, dir, "findings.json")
				for _, v := range report["findings"].([]any) {
					finding := v.(map[string]any)
					if finding["id"] != claim["finding_id"] {
						continue
					}
					span := finding["blocking_evidence"].([]any)[0].(map[string]any)["at"].(map[string]any)
					blocker := p["blockers"].([]any)[0].(map[string]any)
					at, ok := blocker["at"].(map[string]any)
					if !ok || at["path"] != span["file"] || at["start_line"] != span["start_line"] || at["end_line"] != span["end_line"] ||
						blocker["detail"] != "Synthetic missing claim evidence" {
						t.Errorf("blocker = %v, want the saved gap at %v", blocker, span)
					}
				}
			}
		})
	}
}

func TestScanPacketWithoutManifest(t *testing.T) {
	raw, _ := savedScanObject(t, scanReference(t, "before"), "findings.json")
	dir := writeScanPair(t, raw, nil)
	ids := intakeWorkIDs(t, dir)
	result := runScanPacket(t, packetRequest(intakeRequest(dir), "work_ids", sortedValues(ids)...), 0)
	wantHolds := []any{map[string]any{"subject": "coverage", "reason": "manifest_missing",
		"to_verify": "The bundle has no run manifest; coverage and judgment records are unavailable."}}
	if result["binding"] != "inspection" || result["judgment_ledger"] != "absent" || result["unassessed"] != nil ||
		!reflect.DeepEqual(result["holds"], wantHolds) {
		t.Fatalf("capture shape = %v %v %v %v", result["binding"], result["judgment_ledger"], result["unassessed"], result["holds"])
	}
	for _, v := range result["packets"].([]any) {
		p := v.(map[string]any)
		if p["judgment"] != nil || len(p["holds"].([]any)) != 0 || p["entry"].(map[string]any)["id"] == nil ||
			p["operation"].(map[string]any)["kind"] == nil || len(p["claim"].(map[string]any)["operands"].([]any)) == 0 {
			t.Errorf("packet without manifest = %v", p)
		}
	}
}

func jsonKeys(v any, keys map[string]bool) {
	switch x := v.(type) {
	case map[string]any:
		for k, child := range x {
			keys[k] = true
			jsonKeys(child, keys)
		}
	case []any:
		for _, child := range x {
			jsonKeys(child, keys)
		}
	}
}

func TestScanPacketIsolation(t *testing.T) {
	base := scanReference(t, "before")
	dir := t.TempDir()
	for _, name := range []string{"findings.json", "scan-run.json"} {
		raw, _ := savedScanObject(t, base, name)
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	request := packetRequest(intakeRequest(dir), "work_ids", sortedValues(intakeWorkIDs(t, dir))...)
	plain, _ := runScanPacketBytes(t, request, 0)
	var result map[string]any
	if err := json.Unmarshal(plain, &result); err != nil {
		t.Fatal(err)
	}
	paths := map[string]bool{}
	var collect func(v any)
	collect = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			if p, ok := x["path"].(string); ok && x["file_id"] != nil {
				paths[p] = true
			}
			for _, child := range x {
				collect(child)
			}
		case []any:
			for _, child := range x {
				collect(child)
			}
		}
	}
	collect(result)
	if len(paths) == 0 {
		t.Fatal("packet cites no source path")
	}
	const marker = "packet-isolation-marker"
	for p := range paths {
		file := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(marker), 0600); err != nil {
			t.Fatal(err)
		}
	}
	extra, _ := runScanPacketBytes(t, request, 0)
	if !bytes.Equal(plain, extra) || bytes.Contains(extra, []byte(marker)) {
		t.Fatal("files beside the pair changed the packet")
	}
	keys := map[string]bool{}
	jsonKeys(result, keys)
	for _, private := range []string{"root", "text", "model_text"} {
		if keys[private] {
			t.Errorf("packet carries %q", private)
		}
	}
	if bytes.Contains(plain, []byte(dir)) {
		t.Error("packet carries the bundle path")
	}
	for _, unsafe := range []string{"/abs/app.py", "../app.py"} {
		t.Run(unsafe, func(t *testing.T) {
			_, report := savedScanObject(t, base, "findings.json")
			use := report["uses"].([]any)[0].(map[string]any)
			use["sink"].(map[string]any)["span"].(map[string]any)["file"] = unsafe
			bundle := writeScanPair(t, scanJSON(t, report), nil)
			_, msg := runScanPacketBytes(t, packetRequest(intakeRequest(bundle), "work_ids", sortedValues(intakeWorkIDs(t, base))...), 1)
			if msg != "invalid_reference: saved source evidence disagrees with file inventory" {
				t.Errorf("unsafe span path diagnostic = %q", msg)
			}
		})
	}
}

// schemaSet is an offline checker for the JSON Schema keywords the Agent
// schemas use. It resolves sibling files in the schema directory. It lives
// beside the packet acceptance tests it serves, which puts this file over the
// usual size guide.
type schemaSet struct {
	t     *testing.T
	dir   string
	files map[string]any
}

func (s *schemaSet) file(name string) any {
	if doc, ok := s.files[name]; ok {
		return doc
	}
	raw, err := os.ReadFile(filepath.Join(s.dir, name))
	if err != nil {
		s.t.Fatal(err)
	}
	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		s.t.Fatal(err)
	}
	s.files[name] = doc
	return doc
}

func (s *schemaSet) resolve(base, ref string) (string, any) {
	name, pointer, _ := strings.Cut(ref, "#")
	if name == "" {
		name = base
	}
	node := s.file(name)
	for _, part := range strings.Split(strings.TrimPrefix(pointer, "/"), "/") {
		if part == "" {
			continue
		}
		next, ok := node.(map[string]any)[part]
		if !ok {
			s.t.Fatalf("unresolved schema reference %s", ref)
		}
		node = next
	}
	return name, node
}

// safeSegmentsPattern rejects "." and ".." segments with a lookahead per segment.
const safeSegmentsPattern = `^(?!\.{1,2}(?:/|$))[^/\\:\x00-\x1f\x7f]+(?:/(?!\.{1,2}(?:/|$))[^/\\:\x00-\x1f\x7f]+)*$`

// schemaPattern evaluates the negative lookaheads the Agent schemas use, which
// Go's regexp lacks: one after a literal prefix, and one per path segment.
func schemaPattern(t *testing.T, pattern, value string) bool {
	t.Helper()
	if pattern == safeSegmentsPattern {
		return !slices.ContainsFunc(strings.Split(value, "/"), func(part string) bool {
			return part == "." || part == ".." || !schemaPattern(t, `^[^/\\:\x00-\x1f\x7f]+$`, part)
		})
	}
	if head, rest, ok := strings.Cut(pattern, "(?!"); ok && regexp.QuoteMeta(strings.TrimPrefix(head, "^")) == strings.TrimPrefix(head, "^") {
		depth, end := 1, -1
		for n, c := range rest {
			if c == '(' {
				depth++
			} else if c == ')' {
				if depth--; depth == 0 {
					end = n
					break
				}
			}
		}
		return !schemaPattern(t, head+rest[:end], value) && schemaPattern(t, head+rest[end+1:], value)
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		t.Fatalf("schema pattern %q: %v", pattern, err)
	}
	return re.MatchString(value)
}

func schemaType(name string, v any) bool {
	switch x := v.(type) {
	case nil:
		return name == "null"
	case bool:
		return name == "boolean"
	case string:
		return name == "string"
	case float64:
		return name == "number" || name == "integer" && x == math.Trunc(x)
	case []any:
		return name == "array"
	case map[string]any:
		return name == "object"
	}
	return false
}

func (s *schemaSet) valid(base string, schema, v any) bool {
	rules, ok := schema.(map[string]any)
	if !ok {
		return schema != false
	}
	for key, rule := range rules {
		if !s.rule(base, rules, key, rule, v) {
			return false
		}
	}
	return true
}

func (s *schemaSet) rule(base string, rules map[string]any, key string, rule, v any) bool {
	count := func(n any) int { return int(n.(float64)) }
	switch key {
	case "$schema", "title", "description", "$defs", "then", "else":
		return true
	case "$ref":
		name, target := s.resolve(base, rule.(string))
		return s.valid(name, target, v)
	case "type":
		if name, ok := rule.(string); ok {
			return schemaType(name, v)
		}
		return slices.ContainsFunc(rule.([]any), func(n any) bool { return schemaType(n.(string), v) })
	case "const":
		return reflect.DeepEqual(rule, v)
	case "enum":
		return slices.ContainsFunc(rule.([]any), func(c any) bool { return reflect.DeepEqual(c, v) })
	case "allOf", "anyOf", "oneOf":
		matches := 0
		for _, alt := range rule.([]any) {
			if s.valid(base, alt, v) {
				matches++
			}
		}
		n := len(rule.([]any))
		return key == "allOf" && matches == n || key == "anyOf" && matches > 0 || key == "oneOf" && matches == 1
	case "not":
		return !s.valid(base, rule, v)
	case "if":
		if s.valid(base, rule, v) {
			return rules["then"] == nil || s.valid(base, rules["then"], v)
		}
		return rules["else"] == nil || s.valid(base, rules["else"], v)
	case "pattern":
		str, ok := v.(string)
		return !ok || schemaPattern(s.t, rule.(string), str)
	case "minLength", "maxLength":
		str, ok := v.(string)
		n := len([]rune(str))
		return !ok || key == "minLength" && n >= count(rule) || key == "maxLength" && n <= count(rule)
	case "minimum", "maximum":
		num, ok := v.(float64)
		return !ok || key == "minimum" && num >= rule.(float64) || key == "maximum" && num <= rule.(float64)
	case "minItems", "maxItems", "uniqueItems", "items":
		items, ok := v.([]any)
		if !ok {
			return true
		}
		switch key {
		case "minItems":
			return len(items) >= count(rule)
		case "maxItems":
			return len(items) <= count(rule)
		case "uniqueItems":
			seen := map[string]bool{}
			for _, item := range items {
				k := string(scanJSON(s.t, item))
				if seen[k] && rule == true {
					return false
				}
				seen[k] = true
			}
			return true
		}
		return !slices.ContainsFunc(items, func(item any) bool { return !s.valid(base, rule, item) })
	case "required", "properties", "additionalProperties":
		object, ok := v.(map[string]any)
		if !ok {
			return true
		}
		switch key {
		case "required":
			return !slices.ContainsFunc(rule.([]any), func(name any) bool { _, ok := object[name.(string)]; return !ok })
		case "properties":
			for name, value := range object {
				if sub, ok := rule.(map[string]any)[name]; ok && !s.valid(base, sub, value) {
					return false
				}
			}
			return true
		}
		properties, _ := rules["properties"].(map[string]any)
		for name, value := range object {
			if _, ok := properties[name]; !ok && !s.valid(base, rule, value) {
				return false
			}
		}
		return true
	}
	s.t.Fatalf("unsupported schema keyword %q", key)
	return false
}

func TestScanPacketSchema(t *testing.T) {
	t.Parallel()
	schemas := &schemaSet{t: t, dir: filepath.Join("..", "..", "docs", "agent", "schema"), files: map[string]any{}}
	const name = "zazzles.agent.scan-packet.v1.schema.json"
	root := schemas.file(name)
	check := func(label string, v any, want bool) {
		t.Helper()
		var doc any
		if err := json.Unmarshal(scanJSON(t, v), &doc); err != nil {
			t.Fatal(err)
		}
		if got := schemas.valid(name, root, doc); got != want {
			t.Errorf("%s: schema accepts = %v, want %v", label, got, want)
		}
	}
	before := scanReference(t, "before")
	ids := intakeWorkIDs(t, before)
	work := sortedValues(ids)
	_, report := savedScanObject(t, before, "findings.json")
	entry := report["entries"].([]any)[0].(map[string]any)["id"].(string)
	bind := scanFixtureBinding(t, "before")
	var scope any
	if err := json.Unmarshal(bind["expected_scope"].(json.RawMessage), &scope); err != nil {
		t.Fatal(err)
	}
	bind["expected_scope"] = scope
	carry := intakeRequest(before)
	carry["carry_forward"] = []any{}
	both := packetRequest(intakeRequest(before), "work_ids", work...)
	both["entry_ids"] = []string{entry}
	// Shared vectors: the schema and the command agree on each request.
	for _, tc := range []struct {
		name    string
		request map[string]any
		valid   bool
	}{
		{"work IDs", packetRequest(intakeRequest(before), "work_ids", work...), true},
		{"entry IDs", packetRequest(intakeRequest(before), "entry_ids", entry), true},
		{"bound capture", packetRequest(bind, "work_ids", work[0]), true},
		{"both keys", both, false},
		{"neither key", map[string]any{"schema": packetSchemaID, "capture": intakeRequest(before)}, false},
		{"empty list", map[string]any{"schema": packetSchemaID, "capture": intakeRequest(before), "work_ids": []string{}}, false},
		{"duplicate work ID", packetRequest(intakeRequest(before), "work_ids", work[0], work[0]), false},
		{"carry_forward", packetRequest(carry, "work_ids", work...), false},
		{"unknown key", map[string]any{"schema": packetSchemaID, "capture": intakeRequest(before), "work_ids": work, "labels": []string{}}, false},
		{"wrong version", map[string]any{"schema": "zazzles.agent.scan-packet/v0", "capture": intakeRequest(before), "work_ids": work}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check("request", tc.request, tc.valid)
			want := 1
			if tc.valid {
				want = 0
			}
			raw, _ := runScanPacketBytes(t, tc.request, want)
			if tc.valid {
				var response any
				if err := json.Unmarshal(raw, &response); err != nil {
					t.Fatal(err)
				}
				check("response", response, true)
				if tc.name == "bound capture" && response.(map[string]any)["path_base"] != "repository" {
					t.Error("bound packet does not use repository paths")
				}
			}
		})
	}
	after := scanReference(t, "after")
	afterIDs := sortedValues(intakeWorkIDs(t, after))
	held := scanFixtureBinding(t, "before")
	held["repository_id"] = "other-repository"
	raw, _ := savedScanObject(t, before, "findings.json")
	for label, tc := range map[string]struct {
		request map[string]any
		exit    int
	}{
		"after with row holds": {packetRequest(intakeRequest(after), "work_ids", afterIDs...), 0},
		"held binding":         {packetRequest(held, "work_ids", work...), 2},
		"without manifest":     {packetRequest(intakeRequest(writeScanPair(t, raw, nil)), "work_ids", work...), 0},
	} {
		t.Run(label, func(t *testing.T) {
			response := runScanPacket(t, tc.request, tc.exit)
			check("response", response, true)
			packet := response["packets"].([]any)[0].(map[string]any)
			row := packet["model_answers"].([]any)[0].(map[string]any)
			row["probability"], row["confidence"], row["runner_up"] = 0.44, 0.23, map[string]any{"answer": "other", "meaning": nil, "probability": 0.37}
			packet["model_answers_from"] = map[string]any{"source": "path_group", "group_key": "group-a"}
			check("response with scores and a path group", response, true)
			for label, edit := range map[string]func(){
				"missing model_answers":      func() { delete(packet, "model_answers") },
				"string confidence":          func() { row["confidence"] = "0.45" },
				"missing probability":        func() { delete(row, "probability") },
				"string probability":         func() { row["probability"] = "0.44" },
				"runner_up without score":    func() { row["runner_up"] = map[string]any{"answer": "other", "meaning": nil} },
				"unknown answer source":      func() { packet["model_answers_from"] = map[string]any{"source": "guess", "group_key": nil} },
				"missing status_from_assess": func() { delete(packet, "status_from_assessment") },
				"missing meaning":            func() { delete(row, "meaning") },
				"empty meaning":              func() { row["meaning"] = "" },
				"runner_up without meaning":  func() { row["runner_up"] = map[string]any{"answer": "other", "probability": 0.37} },
				"missing question_version":   func() { delete(packet, "question_version") },
				"changed model_answers_note": func() { packet["model_answers_note"] = "Low confidence means it can wait." },
				"missing answer_meanings":    func() { delete(response, "answer_meanings") },
				"question without asks": func() {
					response["answer_meanings"] = map[string]any{"note": "n", "questions": map[string]any{"v": map[string]any{"q": map[string]any{"general_form": false}}}}
				},
			} {
				saved := scanJSON(t, response)
				edit()
				check(label, response, false)
				if err := json.Unmarshal(saved, &response); err != nil {
					t.Fatal(err)
				}
				packet = response["packets"].([]any)[0].(map[string]any)
				row = packet["model_answers"].([]any)[0].(map[string]any)
			}
			response["kind"] = "intake"
			check("altered response", response, false)
		})
	}
}

// The worked example of a model_answers row in the installed source guide is
// a valid row of the packet schema, so the guide cannot drift from the packet.
func TestPacketGuideExampleMatchesSchema(t *testing.T) {
	schemas := &schemaSet{t: t, dir: filepath.Join("..", "..", "docs", "agent", "schema"), files: map[string]any{}}
	const name = "zazzles.agent.scan-packet.v1.schema.json"
	_, rowSchema := schemas.resolve(name, "#/$defs/modelAnswer")
	raw, err := os.ReadFile(filepath.Join("..", "assets", "remediate", "references", "sources.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(string(raw), "\n### Read the model's answers\n")
	_, block, found := strings.Cut(section, "```json\n")
	block, _, closed := strings.Cut(block, "\n```")
	if !ok || !found || !closed {
		t.Fatal("source guide lacks the model_answers example")
	}
	var row any
	if err := json.Unmarshal([]byte(block), &row); err != nil {
		t.Fatal(err)
	}
	if !schemas.valid(name, rowSchema, row) {
		t.Errorf("guide example is not a packet row: %s", block)
	}
	// Its meanings are the built-in catalog's text for the document
	// operation protocol, so the guide cannot state a meaning the tool lacks.
	example := row.(map[string]any)
	answers := embeddedAnswerMeanings(t).Versions["document-operation-v3"][example["question"].(string)].Answers
	if example["meaning"] != answers[example["answer"].(string)] {
		t.Errorf("guide example meaning %q differs from the catalog's %q", example["meaning"], answers[example["answer"].(string)])
	}
	next := example["runner_up"].(map[string]any)
	if next["meaning"] != answers[next["answer"].(string)] {
		t.Errorf("guide example runner-up meaning %q differs from the catalog's %q", next["meaning"], answers[next["answer"].(string)])
	}
	for key, value := range map[string]any{"confidence": "0.23", "runner_up": map[string]any{"answer": "data_only", "probability": 0.41}, "meaning": ""} {
		changed := maps.Clone(row.(map[string]any))
		changed[key] = value
		if schemas.valid(name, rowSchema, changed) {
			t.Errorf("schema row check accepts a broken %s", key)
		}
	}
}

// answerMeaningCatalog is the Agent's embedded answer-meaning catalog, read
// from its source file so a packet can be checked against it.
type answerMeaningCatalog struct {
	Note     string `json:"note"`
	Versions map[string]map[string]struct {
		Asks        string            `json:"asks"`
		GeneralForm bool              `json:"general_form"`
		Answers     map[string]string `json:"answers"`
	} `json:"versions"`
}

func embeddedAnswerMeanings(t *testing.T) answerMeaningCatalog {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "internal", "codescan", "answer_meanings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var c answerMeaningCatalog
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	return c
}
