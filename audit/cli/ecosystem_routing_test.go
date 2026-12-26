package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/run"
)

// A tool that audits Python projects does not make a project a Python project: the ecosystem chooses
// the path before the tool.
func TestOSVScannerProjectIsNotPython(t *testing.T) {
	for _, tool := range []string{run.OSVScanner, run.PipAudit} {
		project := model.Project{Dir: ".", Name: "app", Language: "java", Ecosystem: "jvm", Tool: model.Tool{Name: tool},
			Workspaces: []string{"."}, Inputs: []model.Input{}, Libraries: []model.Library{}}
		entry := projectRun{Project: project, Passes: []passRun{}}
		b := bundle{Manifest: manifest{Mode: "external", Scope: "all", Projects: []projectRun{entry}}, Raw: map[string][]byte{}}

		t.Run("ingest with "+tool, func(t *testing.T) {
			got := bundle{Manifest: manifest{Mode: "external", Scope: "all", Projects: []projectRun{entry}}, Raw: map[string][]byte{}}
			if err := got.ingestProject(0, t.TempDir(), map[string]string{"all": filepath.Join(t.TempDir(), "osv.json")}, map[string]string{}); err != nil {
				t.Fatal(err)
			}
			p := got.Manifest.Projects[0]
			if p.Project.Status != "failed" || p.Project.Reason != "unsupported tool evidence" || len(p.Python) != 0 || len(p.Passes) != 0 || len(got.Raw) != 0 {
				t.Errorf("the project was read: %+v", p)
			}
		})
		t.Run("normalization with "+tool, func(t *testing.T) {
			got := b.normalize().Projects[0]
			if got.Status != "failed" || got.Reason != "unsupported tool evidence" || len(got.PythonInputs) != 0 {
				t.Errorf("the project was read: %+v", got)
			}
		})
		t.Run("saved run with "+tool, func(t *testing.T) {
			saved := entry
			saved.Outcome, saved.OutcomeReason = "failed", "stopped"
			if validDeclaration(0, saved, b.Manifest) {
				t.Error("a saved run of the project was accepted")
			}
		})
	}
	// Python and Yarn projects keep their paths.
	for ecosystem, want := range map[string]string{"python": "Python", "yarn": "Yarn"} {
		b := bundle{Manifest: manifest{Projects: []projectRun{{Project: model.Project{Dir: ".", Ecosystem: ecosystem, Tool: model.Tool{Name: run.OSVScanner}}}}}}
		if got := b.normalize().Projects[0]; got.Reason == "unsupported tool evidence" {
			t.Errorf("%s: the %s path was not taken: %+v", ecosystem, want, got)
		}
	}
	if _, err := matchInputs(bundle{Manifest: manifest{Scope: "all", Projects: []projectRun{{Project: model.Project{Dir: ".", Ecosystem: "jvm", Tool: model.Tool{Name: run.PipAudit}}}}}},
		[]suppliedPass{{run.PipAudit, "all", "audit.json", "python"}}, t.TempDir()); err == nil || !strings.Contains(err.Error(), "mismatched project") {
		t.Errorf("pip-audit evidence was given to another ecosystem: %v", err)
	}
}
