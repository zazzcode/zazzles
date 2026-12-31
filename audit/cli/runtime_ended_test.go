package cli

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// expectNoRuntimeAdvice fails when the report names a runtime line to move to, or says what the plan does about a runtime.
func expectNoRuntimeAdvice(t *testing.T, out string) {
	t.Helper()
	page := strings.ReplaceAll(htmlText(reportDoc(t, out)), "`", "")
	for _, advice := range []string{"The plan has", "enough support", "Recommended runtime", "Suggested", "is planned", "found no order", "Phase 0"} {
		if strings.Contains(page, advice) {
			t.Errorf("report.html says %q about a runtime", advice)
		}
	}
	if line := baselineOf(t, out).Recommended; line != "" && strings.Contains(page, line) {
		t.Errorf("report.html names the line %s", line)
	}
}

// Where the plan has no upgrade of the runtime, every page about the plan says why, by the support of today's line. Only a
// supported line can stay, so only there "no change is planned" is right. Two files that pin one package differently have no
// order. The report has the state of today's line and nothing of an upgrade.
func TestWhyThereIsNoUpgrade(t *testing.T) {
	parallel(t)
	fakeTools(t)
	needed, soon, unknown := "The upgrade is needed, but Audit found no order for it. So the plan has no step for it.",
		"The support of today's line ends soon, and the plan has no upgrade.", "Whether an upgrade is needed is not known, so none is planned."
	for _, tc := range []struct{ python, why, status string }{
		{"3.9\n", needed, "eol"},
		{"3.11\n", soon, "ending"},
		{"", unknown, "unknown"},
		{"3.13\n", "", "supported"},
	} {
		t.Run(tc.python, func(t *testing.T) {
			out, _ := setRun(t, made(), map[string]string{".python-version": tc.python, "requirements.txt": "a==1\nb==1\nb==2\n"})
			if p := onlyProject(t, out); p.NoPlan == nil {
				t.Fatal("the project has a plan")
			}
			for _, name := range []string{"digest.md", "summary.md", planPageName} {
				text := string(get(t, filepath.Join(out, name)))
				if strings.HasSuffix(name, ".html") {
					text = htmlText(text)
				}
				for _, why := range []string{needed, soon, unknown} {
					if strings.Contains(text, why) != (why == tc.why) {
						t.Errorf("%s: %q is there or missing, want only %q", name, why, tc.why)
					}
				}
				if stays := strings.Contains(text, "No change is planned.") || strings.Contains(text, "No change of Python is planned."); stays != (tc.why == "") {
					t.Errorf("%s says that no change is planned: %t", name, stays)
				}
			}
			expectNoRuntimeAdvice(t, out)
			if rows := reportRuntimeRows(t, reportDoc(t, out)); len(rows) == 0 || !slices.ContainsFunc(rows, func(row reportRuntimeRow) bool { return row.Status == tc.status }) {
				t.Errorf("the lifecycle does not say %q: %v", tc.status, rows)
			}
		})
	}
	// Without a fix for its pin the project has no plan for another reason, and the page gives none that it does not know.
	t.Run("no fix", func(t *testing.T) {
		pypi := made()
		pypi.Fixes = map[string]string{}
		target, out, raw := filepath.Join(t.TempDir(), "target"), filepath.Join(t.TempDir(), "out"), filepath.Join(t.TempDir(), "pip.json")
		put(t, filepath.Join(target, "requirements.txt"), []byte("a==1\n"))
		put(t, filepath.Join(target, ".python-version"), []byte("3.9\n"))
		put(t, raw, []byte(`{"dependencies":[{"name":"a","version":"1","vulns":[{"id":"GHSA-2222-3333-4444","fix_versions":[]}]}],"fixes":[]}`))
		env := testEnv()
		env.Now = setNow
		env.publicPyPIDefaults = func(string) bool { return true }
		env.advisoryTransport, env.packageTransport = pypi, pypi
		expect(t, 0, ownEnv(t, env), "ingest", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--pip-all", ".::requirements.txt="+raw)
		p := onlyProject(t, out)
		page := htmlText(string(get(t, filepath.Join(out, planPageName))))
		if noPlanReason(p) == remediationplan.NoPlanPinsWithoutOrder || !strings.Contains(page, "The upgrade is needed, but this plan has no step for it.") || strings.Contains(page, needed) {
			t.Errorf("no plan %+v, and the page gives another reason than the saved one", p.NoPlan)
		}
	})
}
