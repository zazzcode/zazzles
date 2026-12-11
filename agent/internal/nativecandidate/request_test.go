package nativecandidate

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func fixtureRequest() Request {
	sum := strings.Repeat("a", 64)
	return Request{Schema: "zazzles.native.request/v1", InputRoot: "input", Baseline: "before", Objective: "objective.json",
		ObjectiveSHA256: sum, BeforeID: "s-" + sum, Parent: strings.Repeat("1", 40), Lineage: "fixture",
		AssessmentTime: "2026-12-11T00:00:00Z", Project: ".", Ecosystem: "npm", Members: []string{"."},
		Inputs:       []Input{{"package.json", "manifest", sum}, {"package-lock.json", "lock", sum}},
		AllowedPaths: []string{"package-lock.json"}, Targets: []Target{{"r-" + sum, "lib", "high"}},
		Recipes: []string{"npm.target"}, Tool: Pin{Name: "npm", Version: "12.2.0", SHA256: sum},
		Runtime: "node@24.21.0", Platform: "linux/arm64", Groups: []string{"all", "prod"}, PolicyID: sum,
		Profile: "oci-offline/v1", Image: "sha256:" + sum, Budget: DefaultBudget()}
}

func TestCandidateRequest(t *testing.T) {
	r := fixtureRequest()
	marshal := func(r Request) []byte {
		b, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	if _, err := DecodeRequest(bytes.NewReader(marshal(r))); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		mutate func(*Request)
	}{
		{"secret relabeled as manifest", func(r *Request) { r.Inputs = append(r.Inputs, Input{".env", "manifest", r.PolicyID}) }},
		{"duplicate row", func(r *Request) { r.Targets = append(r.Targets, r.Targets[0]) }},
		{"missing lineage", func(r *Request) { r.Lineage = "" }},
		{"parent traversal", func(r *Request) { r.InputRoot = "../secret" }},
		{"absolute handle", func(r *Request) { r.Objective = "/tmp/obj" }},
		{"flag as target", func(r *Request) { r.Targets[0].Name = "--force" }},
		{"unapproved path", func(r *Request) { r.AllowedPaths = []string{"package.json"} }},
		{"unbounded log", func(r *Request) { r.Budget.LogBytes = 99999999 }},
		{"missing preimage", func(r *Request) { r.Inputs = r.Inputs[:1] }},
		{"arbitrary recipe", func(r *Request) { r.Recipes = []string{"npm exec"} }},
		{"empty pin", func(r *Request) { r.Tool.SHA256 = "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := fixtureRequest()
			tc.mutate(&bad)
			if _, err := DecodeRequest(bytes.NewReader(marshal(bad))); err == nil {
				t.Fatal("accepted bad request")
			}
		})
	}
	data := string(marshal(r))
	for _, s := range []string{data + "{}", strings.Replace(data, "{", `{"Schema":"duplicate",`, 1), strings.Replace(data, "{", `{"command":"custom",`, 1), strings.Replace(data, "{", `{"schema":"duplicate",`, 1)} {
		if _, err := DecodeRequest(strings.NewReader(s)); err == nil {
			t.Fatal("accepted ambiguous JSON")
		}
	}
}

func TestPythonPassScope(t *testing.T) {
	r := fixtureRequest()
	r.Ecosystem, r.Tool.Name, r.Recipes = "python", "pip-audit", []string{"python.pins"}
	r.Inputs = []Input{{"requirements.txt", "pins", r.PolicyID}}
	r.AllowedPaths = []string{"requirements.txt"}
	r.Groups = []string{"prod:requirements.txt"}
	if err := r.validate(); err != nil {
		t.Fatalf("real Python scope: %v", err)
	}
	for _, g := range []string{"prod:../../requirements.txt", "prod:/root", "prod:"} {
		r.Groups = []string{g}
		if r.validate() == nil {
			t.Fatalf("accepted invalid group %q", g)
		}
	}
}
