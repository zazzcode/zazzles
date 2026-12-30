package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// Where the plan has no upgrade of the runtime, every page says why, by the support of today's line. Only a supported
// line can stay, so only there "no change is planned" is right. Two files that pin one package differently have no order.
func TestWhyThereIsNoUpgrade(t *testing.T) {
	parallel(t)
	fakeTools(t)
	needed, soon, unknown := "The upgrade is needed, but Audit found no order for it. So the plan has no step for it.",
		"The support of today's line ends soon, and the plan has no upgrade.", "Whether an upgrade is needed is not known, so none is planned."
	for _, tc := range []struct{ python, why, row string }{
		{"3.9\n", needed, "upgrade needed, no order found"},
		{"3.11\n", soon, "no upgrade planned"},
		{"", unknown, "no upgrade planned"},
		{"3.13\n", "", "no change planned"},
	} {
		t.Run(tc.python, func(t *testing.T) {
			out, _ := setRun(t, made(), map[string]string{".python-version": tc.python, "requirements.txt": "a==1\nb==1\nb==2\n"})
			if p := onlyProject(t, out); p.NoPlan == nil {
				t.Fatal("the project has a plan")
			}
			for _, name := range []string{"digest.md", "summary.md", "report.html", planPageName} {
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
				if name == "report.html" && !strings.Contains(text, tc.row) {
					t.Errorf("%s: the lifecycle does not say %q", name, tc.row)
				}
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
