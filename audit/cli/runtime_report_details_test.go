package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestRuntimeReportNamesWhatRefusesTheRelease: the locked packages that do not accept today's release are a fact, and
// stand beside it. Those that would refuse a proposed line do not.
func TestRuntimeReportNamesWhatRefusesTheRelease(t *testing.T) {
	parallel(t)
	if page := htmlText(reportDoc(t, nodeFixtureRun(t, "node-floor", nil))); strings.Contains(page, "Not accepted by") {
		t.Error("the report names what refuses a proposed line")
	}
	out := nodeFixtureRun(t, "node-floor", func(target string) {
		put(t, filepath.Join(target, ".nvmrc"), []byte("24.11.1\n"))
	})
	html := htmlText(reportSection(t, reportDoc(t, out), "runtime"))
	query := strings.Join(queryRuntimeLines(t, out), "\n")
	for _, pkg := range []string{"zz-legacy", "zz-modern"} {
		if _, refused, _ := strings.Cut(html, "24.11.1, exact Not accepted by "); !strings.Contains(refused, pkg) || !strings.Contains(query, `"package":"`+pkg+`"`) {
			t.Errorf("evaluated runtime blocker %s is missing", pkg)
		}
	}
	lines := strings.Join(summaryAttentionLines(t, out), "\n")
	if !strings.Contains(lines, "zz-legacy") || strings.Contains(lines, "no blockers") {
		t.Errorf("summary does not name the first evaluated runtime blocker: %s", lines)
	}
}

// The blockers of a projected Python stay in summary.md. The report has the current release only.
func TestSummaryLabelsProjectionBlockers(t *testing.T) {
	parallel(t)
	out := pythonFixtureRun(t, "python-markers", pythonFixtureRegistry(t, "python-markers", nil), nil)
	html := htmlText(reportSection(t, reportDoc(t, out), "runtime"))
	if strings.Contains(html, "projected Python") || !strings.Contains(html, "3.9.18, exact") {
		t.Error("the report needs the current release, and nothing of a projected Python")
	}
	lines := strings.Join(summaryAttentionLines(t, out), "\n")
	if !strings.Contains(lines, "projected Python 3.11, zz-patch") || !strings.Contains(lines, "and 1 more") || !strings.Contains(lines, "evaluated `python 3.9.18") {
		t.Errorf("summary loses evaluated or projected runtime context: %s", lines)
	}
}

func TestPythonMaintenanceMissingMinimumLabel(t *testing.T) {
	parallel(t)
	fakeTools(t)
	pythonTool(t, "pip-audit", "2.10.1", "", get(t, "../testdata/pip-audit/outputs/clean.json"), 0)
	target := cloneFixture(t, t.TempDir(), "runtime/eol-python")
	put(t, filepath.Join(target, "pyproject.toml"), []byte("[project]\nname='zz-eol-python'\nversion='1.0.0'\nrequires-python='<4'\n"))
	out := filepath.Join(t.TempDir(), "out")
	env := lifecycleEnv()
	env.packageTransport, env.advisoryTransport = refusingTransport(t), refusingTransport(t)
	expect(t, 0, env, "run", "--target", target, "--out", out, "--no-input", "--package-freshness", "--offline")
	section := htmlText(reportSection(t, reportDoc(t, out), "maintenance"))
	if !strings.Contains(section, "Minimum version missing") || strings.Contains(section, "Node.js minimum missing") {
		t.Errorf("Python maintenance label: %s", section)
	}
}

func TestLifecycleOnlyMaintenanceDisclosure(t *testing.T) {
	parallel(t)
	for _, name := range []string{"eol-node", "eol-python", "eol-php"} {
		t.Run(name, func(t *testing.T) {
			var out string
			if name == "eol-php" {
				fakeTools(t)
				dir := t.TempDir()
				target := cloneFixture(t, dir, "runtime/eol-php")
				out = filepath.Join(dir, "out")
				clean := composerFakePass{stdout: composerClean}
				installFakeComposer(t, target, "", target, clean, clean)
				expect(t, 0, lifecycleEnv(), "run", "--target", target, "--out", out, "--no-input")
			} else {
				out = lifecycleOut(t, name)
			}
			section := reportSection(t, reportDoc(t, out), "maintenance")
			if !strings.Contains(section, "No optional package maintenance or runtime baseline was collected.") ||
				!strings.Contains(section, `href="#runtime"`) || strings.Contains(section, "No maintenance or runtime evidence was collected") {
				t.Errorf("maintenance disclosure: %s", section)
			}
		})
	}
}

func TestRuntimeFirstScreenFitsBudget(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name  string
		exit  int
		flags []string
	}{
		{"eol-node", 0, []string{"--remediation-facts", "--offline"}},
		{"hostile", 3, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, out := lifecycleRun(t, tc.name, tc.exit, tc.flags...)
			doc := reportDoc(t, out)
			s := screenOffsets(t, doc)
			if s.projects != 1 || s.end > s.budgetFor() {
				t.Errorf("first screen: %d bytes, budget %d, %d projects", s.end, s.budgetFor(), s.projects)
			}
			block, _ := runtimeBlockText(t, out)
			if !strings.Contains(block, "2026-12-12") || !strings.Contains(block, "sha256:") ||
				len(tc.flags) > 0 && !strings.Contains(block, "recommendations assessed") {
				t.Errorf("runtime assessment context: %s", block)
			}
		})
	}
}
