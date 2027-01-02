package cli

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// pageSays checks the page of the plan: it has each of wanted and none of unwanted.
func pageSays(t *testing.T, out string, wanted, unwanted []string) {
	t.Helper()
	page := setPage(t, out)
	for _, text := range wanted {
		if !strings.Contains(page, text) {
			t.Errorf("the page lacks %q", text)
		}
	}
	for _, text := range unwanted {
		if strings.Contains(page, text) {
			t.Errorf("the page has %q", text)
		}
	}
	if t.Failed() {
		if at := strings.Index(page, "Runtime"); at >= 0 {
			t.Log(page[at:min(at+1500, len(page))])
		}
	}
}

func pythonPageRun(t *testing.T, files map[string]string) string {
	return pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil), withPythonFiles(t, files))
}

// phpPageRun audits the PHP project without the other version of its lockfile, and with replaced texts in composer.json.
func phpPageRun(t *testing.T, replaced ...string) string {
	return phpFixtureRun(t, "php-conflict", func(target string) {
		for name, r := range map[string]*strings.Replacer{"composer.json": strings.NewReplacer(replaced...), "composer.lock": strings.NewReplacer("platform-overrides", "zz-none")} {
			file := filepath.Join(target, name)
			put(t, file, []byte(r.Replace(string(get(t, file)))))
		}
	})
}

// The page lists beside the version of today only what does not allow it. For each runtime, a range that allows the
// version is not in the list, and one that does not is.
func TestThePageListsOnlyWhatDiffers(t *testing.T) {
	parallel(t)
	const differs = "Not used, and different: "
	engines := func(text string) string {
		return `{"name":"zz-node-ordering","version":"1.0.0","dependencies":{"zz-server":"1.0.0"},"engines":{"node":"` + text + `"}}`
	}
	node := func(files map[string]string) func(*testing.T) string {
		return func(t *testing.T) string { _, out := eolRun(t, lifecycleTime, ">=20", files); return out }
	}
	workflow := func(action, key, version string) string {
		return "on: push\njobs:\n  test:\n    runs-on: ubuntu-latest\n    steps:\n      - uses: actions/" + action + "@v4\n        with:\n          " + key + ": '" + version + "'\n"
	}
	const ci = ".github/workflows/ci.yml"
	for _, tc := range []struct {
		name     string
		run      func(*testing.T) string
		from     string
		differs  string
		unwanted string
	}{
		{"Node, a range that allows it", node(map[string]string{".nvmrc": "22.12.0\n"}), "Node 22.12.0, from .nvmrc.", "", ""},
		{"Node, a range that does not", node(map[string]string{".nvmrc": "18.19.0\n", "package.json": engines(">=20")}), "Node 18.19.0, from .nvmrc.", ">=20 in package.json.", ""},
		{"Node, a workflow", node(map[string]string{".nvmrc": "22.12.0\n", ci: workflow("setup-node", "node-version", "20")}), "Node 22.12.0, from .nvmrc.", "20 in " + ci + ".", ">=18 in"},
		{"PHP, a range that allows it", func(t *testing.T) string { return phpPageRun(t) }, "PHP 8.1.27, from composer.json.", "", ""},
		{"PHP, a range that does not", func(t *testing.T) string { return phpPageRun(t, ">=8.1 <8.3", ">=8.2 <8.4") }, "PHP 8.1.27, from composer.json.", ">=8.2 <8.4 in composer.json.", ""},
		{"Python, ranges that allow it", func(t *testing.T) string { return pythonPageRun(t, nil) }, "Python 3.9.18, from .python-version.", "", ""},
		{"Python, a workflow", func(t *testing.T) string {
			return pythonPageRun(t, map[string]string{ci: workflow("setup-python", "python-version", "3.11")})
		}, "Python 3.9.18, from .python-version.", "3.11 in " + ci + ".", ">=3.9 in"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wanted, unwanted := []string{tc.from}, []string{differs}
			if tc.differs != "" {
				wanted, unwanted = append(wanted, differs+tc.differs), nil
			}
			if tc.unwanted != "" {
				unwanted = append(unwanted, tc.unwanted)
			}
			pageSays(t, tc.run(t), wanted, unwanted)
		})
	}
}

// When only a range says something, the plan is made for the lowest version that it allows. The page says that this is
// no running version, and what to do first. The upgrade stays in the plan.
func TestThePageOfALowerBound(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name, runtime, lowest, file, end string
		run                              func(*testing.T) string
	}{
		{"an empty .nvmrc", "Node", "18", "package.json", "2025-04-30", func(t *testing.T) string {
			_, out := eolRun(t, lifecycleTime, ">=20", map[string]string{".nvmrc": "\n"})
			return out
		}},
		{"composer.json", "PHP", "8.1", "composer.json", "2025-12-31", func(t *testing.T) string { return phpPageRun(t, `"config"`, `"extra"`) }},
		{"pyproject.toml", "Python", "3.9", "", "2025-10-31", func(t *testing.T) string { return pythonPageRun(t, map[string]string{".python-version": ""}) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := tc.run(t)
			if base := baselineOf(t, out); base.CurrentBasis != "floor" || len(plannedRuntimes(t, out)) != 1 {
				t.Fatalf("baseline %+v, planned %+v", base, plannedRuntimes(t, out))
			}
			pageSays(t, out, []string{
				tc.runtime + " " + tc.lowest, " is the lowest version that " + tc.file, " allows. Which one runs is not known.",
				", because the project allows " + tc.runtime + " " + tc.lowest, ", and support of " + tc.runtime + " " + tc.lowest, " ended on " + tc.end + ".",
				"First find out which " + tc.runtime + " version runs. Name it in a version file, or measure it and pass it with --runtime-evidence. Then run Audit again.",
				"you stay on the " + tc.runtime + " version of today.",
			}, []string{"recommended", tc.runtime + " " + tc.lowest + ".0, from", "Stays on " + tc.runtime, "names , which", ", the version of today"})
			if judged := onlyProject(t, out).Beside.JudgedOn; judged == nil || judged.IsToday == remediationplan.IsTodayYes {
				t.Errorf("worked out for %+v", judged)
			}
		})
	}
}

// Two version files that name different lines: Audit takes none of them, and the page says which files these are.
func TestThePageNamesTheVersionFilesThatDiffer(t *testing.T) {
	parallel(t)
	out := pythonPageRun(t, map[string]string{".python-version": "3.11\n", "Pipfile.lock": pipfileLockOn("3.12")})
	if base := baselineOf(t, out); base.Current != "" {
		t.Fatalf("baseline %+v", base)
	}
	pageSays(t, out, []string{"Which Python version the project uses today is not known.", "These files name different versions, and Audit takes none of them: 3.11 in .python-version and 3.12 in Pipfile.lock."}, nil)
}

// The digest and the page say the same about an upgrade that the plan does not have yet. Beside a set of versions for the
// pins it makes no difference that Audit has no other order, and the months are those of the setting.
func TestThePageAndTheDigestSayWhenTheUpgradeComes(t *testing.T) {
	parallel(t)
	fakeTools(t)
	says := func(t *testing.T, out, sentence string) {
		t.Helper()
		pageSays(t, out, []string{sentence}, nil)
		if digest := string(get(t, filepath.Join(out, "digest.md"))); !strings.Contains(digest, " The plan has no upgrade yet."+strings.SplitAfterN(sentence, "yet.", 2)[1]) {
			t.Errorf("digest.md does not say the same: %s", digest)
		}
	}
	for _, version := range []string{"3.11", "3.11.4"} {
		t.Run("a set on Python "+version, func(t *testing.T) {
			out, _ := setRun(t, made(), map[string]string{".python-version": version + "\n", "requirements.txt": "a==1\nb==1\n"})
			says(t, out, "gets security fixes until 2027-10. The plan has no upgrade yet. Audit adds it 6 months before that month.")
		})
	}
	t.Run("another number of months", func(t *testing.T) {
		_, out := eolRun(t, time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), ">=20", map[string]string{".nvmrc": "22.12.0\n",
			".zazzles/settings.yaml": "version: 1\nruntime:\n  upgrade_months_before_eol: 3\n"})
		says(t, out, "Node 22.x gets security fixes until 2027-04-30. The plan has no upgrade yet. Audit adds it 3 months before that day.")
	})
}
