package workflow

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestRelationshipPacking(t *testing.T) {
	// Interleaved IDs for the same package in separate workspaces.
	var targets []auditTarget
	for _, id := range []string{"a", "b", "c", "d", "e", "f"} {
		targets = append(targets, auditTarget{".", "npm", "copy", id, "first"})
	}
	targets = append(targets, auditTarget{".", "npm", "copy", "a", "second"})
	graph := relationshipIndex{}
	add := func(id, manifest, parent string) {
		graph.link(unitID{"npm", ".", "copy", id}, declaration{"npm", ".", manifest, parent})
	}
	for _, id := range []string{"a", "c", "e"} {
		add(id, "package.json", "parent")
	}
	for _, id := range []string{"b", "d", "f"} {
		add(id, "app/package.json", "parent")
	}
	add("c", "package.json", "other")
	add("c", "package.json", "other")
	graph.project(declaration{"npm", ".", "package.json", "parent"}, "2.0.0", []string{"c", "a", "b", "a"})
	groups := graph.divide(targets)
	if len(groups[0]) != 4 || len(groups[1]) != 3 {
		t.Fatalf("workspace split %+v", groups)
	}
	for _, v := range groups[0] {
		if !slices.Contains([]string{"a", "c", "e"}, v.ID) {
			t.Fatalf("mixed workspace %v", v)
		}
	}
	report := graph.report()
	if len(report) != 3 {
		t.Fatalf("lost declaration %v", report)
	}
	var found bool
	for _, p := range report {
		if p.Manifest == "package.json" && p.Name == "parent" {
			found = slices.Equal(p.Reachable, []string{"a", "c", "e"}) && slices.Equal(p.Projected, []string{"a", "c"}) && p.Release == "2.0.0"
		}
	}
	if !found {
		t.Fatalf("projection includes foreign or unrelated copies %+v", report)
	}
	sub := graph.divide(groups[0])
	if len(sub[0]) != 3 || sub[1][0].ID != "e" {
		t.Fatalf("split shared candidate %v", sub)
	}
	pair := graph.divide(sub[0])
	if len(pair[0]) != 2 || pair[0][0].ID != "a" || pair[0][1].ID != "a" {
		t.Fatalf("split same copy %v", pair)
	}
	singles := graph.divide(pair[0])
	if len(singles[0]) != 1 || len(singles[1]) != 1 {
		t.Fatal("cannot split one oversized copy")
	}
	slices.Reverse(targets)
	got, _ := json.Marshal(graph.divide(targets))
	want, _ := json.Marshal(groups)
	if string(got) != string(want) {
		t.Fatal("input order changed grouping")
	}
}

func TestRelationshipFallback(t *testing.T) {
	targets := []auditTarget{{".", "npm", "copy", "a", "1"}, {".", "npm", "copy", "b", "1"}, {".", "npm", "copy", "a", "2"}}
	groups := relationshipIndex{}.divide(targets)
	if len(groups[0]) != 2 || groups[0][1].ID != "a" {
		t.Fatalf("unit fallback %v", groups)
	}
}

func TestSavedRelationships(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "raw"), 0700); err != nil {
		t.Fatal(err)
	}
	write := func(name, data string) string {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		return hash([]byte(data))
	}
	copies := write("remediation.json", `{"schema":"zazzles.audit.remediation/v1","projects":[{"ecosystem":"npm","dir":".","status":"computed","copies":[{"id":"a","status":"affected","location":"a","paths":[{"manifest":"package.json","name":"parent","locations":["parent","a"]},{"manifest":"package.json","name":"wrong","locations":["b"]}]}]}],"candidates":[{"dir":".","ecosystem":"npm","recommendations":[{"id":"`+testDigest("rec")+`","status":"candidate-found","eligibility":"eligible","controller":{"manifest":"package.json","name":"parent"},"actions":[{"action":"parent-upgrade","package":"parent","target":"2"}],"covered":[{"copy":"a","location":"a"}]}]}]}`)
	deps := write("dependencies.jsonl", `{"schema":"zazzles.audit.dependency/v1","kind":"dependency","project":{"dir":".","ecosystem":"npm","manifest":"package.json"},"name":"parent","action":{"class":"bump","target":"3","with":["joint"]},"clears":{"refs":["b"],"more":1}}`)
	manifest := write("raw/run.json", `{"schema":"zazzles.audit.run/v1","remediation":{"path":"remediation.json","sha256":"`+copies+`"},"dependencies":{"path":"dependencies.jsonl","sha256":"`+deps+`"}}`)
	r := CompareRequest{Before: dir, Manifest: manifest}
	o := boundedObjective{Targets: []auditTarget{{".", "npm", "copy", "a", "1"}}}
	graph, _, err := savedRelationships(r, o)
	if err != nil || len(graph) != 1 || graph.report()[0].Release != "2" {
		t.Fatalf("missing opportunity %v %v", graph, err)
	}
	r.Manifest = testDigest("wrong")
	if _, _, err := savedRelationships(r, o); err == nil {
		t.Fatal("accepted foreign run")
	}
	r.Manifest = write("raw/run.json", `{"schema":"zazzles.audit.run/v1"}`)
	if g, _, err := savedRelationships(r, o); err != nil || len(g) != 0 {
		t.Fatal("valid absent graph rejected")
	}
	r.Manifest = write("raw/run.json", `{"schema":"zazzles.audit.run/v1","remediation":{"path":"remediation.json","sha256":"`+copies+`"}}`)

	write("remediation.json", "{}")
	if _, _, err := savedRelationships(r, o); err == nil {
		t.Fatal("accepted altered graph")
	}
}

func TestRelationshipCandidateCoverage(t *testing.T) {
	graph := relationshipIndex{}
	d := declaration{"npm", ".", "package.json", "parent"}
	a := auditTarget{".", "npm", "copy", "a", "A"}
	b := auditTarget{".", "npm", "copy", "b", "B"}
	c := auditTarget{".", "npm", "record", "lib@1", "C"}
	graph.link(a.unitID(), d)
	graph.link(b.unitID(), d)
	unpredicted := declaration{"npm", ".", "package.json", "unpredicted"}
	graph.link(b.unitID(), unpredicted)
	graph.project(d, "2", []string{"a"})
	obj := boundedObjective{Targets: []auditTarget{a, b, c}}
	report := graph.describe(CompareRequest{}, obj, "")
	if report.Unmapped != 1 || report.Parents[0].Verified != 0 {
		t.Fatal("predicted a verified result")
	}
	report.evaluate(obj, []string{a.key(), b.key(), c.key()})
	if report.Parents[0].Verified != 2 || report.Parents[0].Outside != 1 || report.Parents[1].Outside != 0 {
		t.Fatalf("candidate coverage %+v", report)
	}
}

func TestComparisonBundleRoot(t *testing.T) {
	dir := t.TempDir()
	raw := filepath.Join(dir, "raw")
	if err := os.Mkdir(raw, 0700); err != nil {
		t.Fatal(err)
	}
	if comparisonBundleRoot(raw) != raw {
		t.Fatal("promoted arbitrary raw directory")
	}
	if err := os.WriteFile(filepath.Join(raw, "run.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if comparisonBundleRoot(raw) != dir || comparisonBundleRoot(dir) != dir {
		t.Fatal("bundle and raw child have different trust boundaries")
	}
}
