package codescan

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

const assessmentFixtures = "../../../scan/testdata/remediation/shared-helper/reference/"

func readAssessmentFixture(t *testing.T, rel string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(assessmentFixtures + rel)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func runAssessmentFixture(t *testing.T, f, m map[string]any, want int) {
	t.Helper()
	bundle := t.TempDir()
	write := func(name string, data []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(bundle, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	encode := func(x any) []byte {
		t.Helper()
		raw, err := canonical(x)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	raw := encode(f)
	write("findings.json", raw)
	if m != nil {
		a := m["artifact"].(map[string]any)
		a["bytes"], a["sha256"] = len(raw), digest(raw)
		write("scan-run.json", encode(m))
	}
	write("request.json", encode(Request{Schema: Schema, Mode: "inspect", BundleDir: bundle}))
	var out bytes.Buffer
	code, err := Run(filepath.Join(bundle, "request.json"), &out)
	if code != want || (want == 1) != (err != nil) || (want == 1) != (out.Len() == 0) {
		t.Fatalf("expected exit %d, got %d with %d bytes: %v", want, code, out.Len(), err)
	}
}

func TestIntakeNativeAssessmentProof(t *testing.T) {
	resolution := func(verified, discharged bool, dependency int) map[string]any {
		return map[string]any{"question": "q", "question_version": "p", "answer": "a",
			"verified": verified, "discharged": discharged, "dependency": dependency, "citation": []string{"g0"}}
	}
	groups := func(dependencies, omitted []int) map[string]any {
		return map[string]any{"group": 0, "key": "path", "status": "completed", "finding_status": "needs_evidence",
			"dependencies": dependencies, "omitted": omitted}
	}
	for _, tc := range []struct {
		name, key string
		edit      func(map[string]any) map[string]any
		want      int
	}{
		{"unverified discharge", "resolutions", func(map[string]any) map[string]any { return resolution(false, true, 0) }, 1},
		{"verified standalone discharge", "resolutions", func(map[string]any) map[string]any { return resolution(true, true, 0) }, 0},
		{"dependency bounds", "resolutions", func(map[string]any) map[string]any { return resolution(false, false, 1000) }, 1},
		{"missing question", "resolutions", func(map[string]any) map[string]any { v := resolution(false, false, 0); delete(v, "question"); return v }, 1},
		{"unknown group state", "path_groups", func(map[string]any) map[string]any { v := groups([]int{0}, []int{}); v["status"] = "skipped"; return v }, 1},
		{"unknown group result", "path_groups", func(map[string]any) map[string]any {
			v := groups([]int{0}, []int{})
			v["finding_status"] = "invented"
			return v
		}, 1},
		{"duplicate path", "path_groups", func(map[string]any) map[string]any { return groups([]int{0}, []int{0}) }, 1},
		{"omitted out of bounds", "path_groups", func(map[string]any) map[string]any { return groups([]int{0}, []int{1000}) }, 1},
		{"negative group request bytes", "path_groups", func(map[string]any) map[string]any { v := groups([]int{0}, []int{}); v["request_bytes"] = -1; return v }, 1},
		{"missing omission bytes", "evidence_omissions", func(u map[string]any) map[string]any {
			return map[string]any{"kind": "omitted", "span": u["sink"].(map[string]any)["span"]}
		}, 1},
		{"negative omission bytes", "evidence_omissions", func(u map[string]any) map[string]any {
			return map[string]any{"kind": "omitted", "span": u["sink"].(map[string]any)["span"], "bytes": -1}
		}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := readAssessmentFixture(t, "after/findings.json")
			u := f["uses"].([]any)[0].(map[string]any)
			u["assessment"].(map[string]any)[tc.key] = []any{tc.edit(u)}
			runAssessmentFixture(t, f, nil, tc.want)
		})
	}
}

func TestJudgmentReuseOutcomeMatchesAssessment(t *testing.T) {
	for _, retained := range []bool{false, true} {
		name := "completed transport after supposed reuse"
		if retained {
			name = "retained equivalent reuse"
		}
		t.Run(name, func(t *testing.T) {
			f, m := readAssessmentFixture(t, "before/findings.json"), readAssessmentFixture(t, "before/scan-run.json")
			native := f["uses"].([]any)
			origin, member := native[0].(map[string]any), native[1].(map[string]any)
			a, b := origin["assessment"].(map[string]any), member["assessment"].(map[string]any)
			b["deduplicated_from"], b["request_digest"] = origin["id"], a["request_digest"]
			j := m["judgment"].(map[string]any)
			for _, raw := range j["uses"].([]any) {
				row := raw.(map[string]any)
				if row["use_id"] == member["id"] {
					row["request_sha256"], row["primary_request_sha256"] = a["request_digest"], a["request_digest"]
					if retained {
						row["outcome"], row["reused_from"], row["inherited_outcome"], row["origin_request_sha256"] = "reused", origin["id"], "completed", a["request_digest"]
					}
				}
			}
			attempts := []any{}
			for _, raw := range j["attempts"].([]any) {
				attempt := raw.(map[string]any)
				if attempt["use_id"] == member["id"] {
					if retained {
						continue
					}
					attempt["request_sha256"] = a["request_digest"]
				}
				attempts = append(attempts, attempt)
			}
			j["attempts"] = attempts
			want := 1
			if retained {
				want = 0
				j["follow_up_base_requests"] = 1
				c := j["counts"].(map[string]any)
				for _, key := range []string{"completed", "attempted_uses", "transport_attempts", "assessment_attempts", "assessment_requests"} {
					c[key] = c[key].(float64) - 1
				}
				c["reused"] = 1
			}
			runAssessmentFixture(t, f, m, want)
		})
	}
}
