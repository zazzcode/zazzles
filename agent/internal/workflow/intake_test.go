package workflow

import (
	"encoding/json"
	"os"
	"testing"
)

func TestAuditIntakeScopeEvidence(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	write := func(name string, value any) string {
		t.Helper()
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		if err := root.WriteFile(name, data, 0600); err != nil {
			t.Fatal(err)
		}
		return hash(data)
	}
	detector := auditFile{Path: "detector.json", Scope: "prod"}
	detector.Digest = write(detector.Path, map[string]any{"auditReportVersion": 2, "vulnerabilities": map[string]any{}, "metadata": map[string]any{"vulnerabilities": map[string]int{"total": 0}}})
	lock := auditFile{Path: "package-lock.json", Scope: "lockfile"}
	lock.Digest = write(lock.Path, map[string]int{"lockfileVersion": 3})
	p := AuditProject{ID: "root", Dir: ".", Ecosystem: "npm", Members: []string{"."}, LockSHA256: lock.Digest}
	project := auditProject{Dir: p.Dir, Ecosystem: p.Ecosystem, Members: p.Members, Status: "audited", Lock: lock}
	project.Tool.Name, project.Tool.Version = "npm", "12.0.0"
	zero := 0
	entry := auditProjectRun{Project: project, Status: "audited", Lock: lock, Passes: []auditPass{{Scope: "prod", Exit: &zero, Input: detector}}}
	scope := auditScope(root, p, project, entry, AuditBundle{Scope: "production", Manifest: testDigest("manifest")}, "prod")
	if scope.Status != "audited" || scope.Lock != lock.Digest {
		t.Fatalf("%+v", scope)
	}
	_ = write(detector.Path, map[string]string{"error": "detector_error"})
	if got := auditScope(root, p, project, entry, AuditBundle{Scope: "production", Manifest: testDigest("manifest")}, "prod"); got.Status == "audited" {
		t.Fatal("a swapped raw detector response breaks its manifest pin")
	}
	entry.Passes = append(entry.Passes, entry.Passes[0])
	if got := auditScope(root, p, project, entry, AuditBundle{Scope: "production", Manifest: testDigest("manifest")}, "prod"); got.Status == "audited" {
		t.Fatal("a duplicate pass cannot fill a required scope")
	}
}

func TestNativeProductionPassCanComeFromAllScopeCapture(t *testing.T) {
	if !observesScope("all", "production") || observesScope("prod", "all") {
		t.Fatal("all-scope capture should serve both pass receipts while production alone cannot")
	}
}

func TestProductionAssociationCountRequiresProductionReport(t *testing.T) {
	lib := auditLibrary{Name: "package", Version: "1.0", Advisories: []auditAdvisory{{ID: "prod-advisory"}, {ID: "dev-advisory"}}}
	project := auditProject{Libraries: []auditLibrary{lib}}
	if all, ok := scopeAssociations(project, "all", "all"); !ok || len(all) != 2 {
		t.Fatalf("all inventory %v %v", all, ok)
	}
	if prod, ok := scopeAssociations(project, "production", "all"); !ok || prod != nil {
		t.Fatalf("projected production associations %v %v", prod, ok)
	}
	project.Libraries[0].Advisories = lib.Advisories[:1]
	if prod, ok := scopeAssociations(project, "production", "prod"); !ok || len(prod) != 1 {
		t.Fatalf("direct production associations %v %v", prod, ok)
	}
}
