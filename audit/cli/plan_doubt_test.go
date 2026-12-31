package cli

import (
	"encoding/json"
	"fmt"
	"html"
	"maps"
	"net/http"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/publisher"
)

type madeRelease struct {
	Needs, Refuses map[string]string
}

// madeProject is a project whose packages are installed at 1.0.0. A package of releases that is not declared and that no
// release of today needs is new. One that has no releases cannot be read.
type madeProject struct {
	declared []string
	below    map[string]string // the release that fixes an affected package
	releases map[string]map[string]madeRelease
}

func (p madeProject) installed() []string {
	out := slices.Clone(p.declared)
	for i := 0; i < len(out); i++ {
		for _, name := range slices.Sorted(maps.Keys(p.releases[out[i]]["1.0.0"].Needs)) {
			if p.releases[name] != nil && !slices.Contains(out, name) {
				out = append(out, name)
			}
		}
	}
	return out
}

// audit runs Audit on the project, as a Composer or a Python one, and gives the text of the page and of the report.
func (p madeProject) audit(t *testing.T, python bool) (page, report string) {
	t.Helper()
	fakeTools(t)
	type object = map[string]any
	text := func(v any) []byte {
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	dir := t.TempDir()
	target, out := filepath.Join(dir, "target"), filepath.Join(dir, "out")
	env, args := lifecycleEnv(), []string{"ingest", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts"}
	env.publicPyPIDefaults, env.advisoryTransport = func(string) bool { return true }, adviceTransport(noAdvisoryLookup)
	if python {
		file := object{"digests": object{"sha256": strings.Repeat("c", 64)}, "filename": "made-py3-none-any.whl", "requires_python": "", "yanked": false}
		var declared, results []string
		lock := "version = 1\nrequires-python = \">=3.9\"\n"
		entry := func(name string, needs []string, source string) string {
			var all []string
			for _, need := range needs {
				all = append(all, `{ name = "`+need+`" }`)
			}
			return "\n[[package]]\nname = \"" + name + "\"\nversion = \"1.0.0\"\nsource = { " + source + " }\ndependencies = [" + strings.Join(all, ", ") + "]\n"
		}
		for _, name := range p.declared {
			declared = append(declared, `{ name = "`+name+`", specifier = ">=1.0" }`)
		}
		lock += entry("app", p.declared, `virtual = "."`) + "\n[package.metadata]\nrequires-dist = [" + strings.Join(declared, ", ") + "]\n"
		for _, name := range p.installed() {
			lock += entry(name, slices.Sorted(maps.Keys(p.releases[name]["1.0.0"].Needs)), `registry = "https://pypi.org/simple"`)
			if fixed := p.below[name]; fixed != "" {
				results = append(results, fmt.Sprintf(`{"package":{"name":%q,"version":"1.0.0","ecosystem":"PyPI"},"vulnerabilities":[{"id":"ZZ-%s","affected":[{"package":{"name":%[1]q,"ecosystem":"PyPI"},
					"ranges":[{"type":"ECOSYSTEM","events":[{"introduced":"0"},{"fixed":%[3]q}]}]}]}]}`, name, name, fixed))
			}
		}
		put(t, filepath.Join(target, "uv.lock"), []byte(lock))
		put(t, filepath.Join(target, "pyproject.toml"), []byte("[project]\nname = \"app\"\nversion = \"1.0.0\"\nrequires-python = \">=3.9\"\ndependencies = [\""+strings.Join(p.declared, ">=1.0\", \"")+">=1.0\"]\n"))
		put(t, filepath.Join(dir, "osv.json"), []byte(`{"results":[{"source":{"type":"lockfile"},"packages":[`+strings.Join(results, ",")+`]}]}`))
		args = append(args, "--osv-python", ".::uv.lock="+filepath.Join(dir, "osv.json"))
		env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
			name, version, one := strings.Cut(strings.TrimSuffix(strings.TrimPrefix(req.URL.Path, "/pypi/"), "/json"), "/")
			release, known := p.releases[name][version]
			switch {
			case p.releases[name] == nil || one && !known:
				return &http.Response{StatusCode: 404, Body: http.NoBody}, nil
			case one:
				needs := []string{}
				for _, need := range slices.Sorted(maps.Keys(release.Needs)) {
					needs = append(needs, need+release.Needs[need])
				}
				return releaseReply(text(object{"info": object{"name": name, "version": version, "requires_dist": needs}, "urls": []any{file}}))
			}
			all := object{}
			for version := range p.releases[name] {
				all[version] = []any{file}
			}
			return releaseReply(text(object{"info": object{"name": name}, "releases": all}))
		})
	} else {
		entry := func(name, version string) object {
			ref, r := strings.Repeat("a", 40), p.releases[name][version]
			return object{"name": "made/" + name, "version": version, "require": vendored(r.Needs), "conflict": vendored(r.Refuses), "notification-url": "https://packagist.org/downloads/",
				"dist": object{"type": "zip", "url": "https://api.github.com/repos/made/" + name + "/zipball/" + ref, "reference": ref}}
		}
		require, packages, advisories := object{}, []object{}, object{}
		for _, name := range p.declared {
			require["made/"+name] = "^1.0"
		}
		for _, name := range p.installed() {
			packages = append(packages, entry(name, "1.0.0"))
			if fixed := p.below[name]; fixed != "" {
				advisories["made/"+name] = []object{{"advisoryId": "PKSA-" + name, "packageName": "made/" + name, "affectedVersions": "<" + fixed, "severity": "high"}}
			}
		}
		put(t, filepath.Join(target, "composer.json"), text(object{"require": require}))
		put(t, filepath.Join(target, "composer.lock"), text(object{"packages": packages, "packages-dev": []any{}}))
		put(t, filepath.Join(dir, "native.json"), text(object{"advisories": advisories, "abandoned": []any{}, "filter": []any{}, "cooldown": []any{}}))
		args = append(args, "--composer-all", filepath.Join(dir, "native.json"), "--composer-prod", filepath.Join(dir, "native.json"))
		env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
			name := strings.TrimSuffix(strings.TrimPrefix(req.URL.Path, "/p2/made/"), ".json")
			all := []object{}
			for _, version := range slices.Backward(slices.Sorted(maps.Keys(p.releases[name]))) {
				all = append(all, entry(name, version))
			}
			if len(all) == 0 {
				return &http.Response{StatusCode: 404, Body: http.NoBody}, nil
			}
			return releaseReply(text(object{"packages": object{"made/" + name: all}}))
		})
	}
	expect(t, 0, env, args...)
	plain := func(doc string) string {
		_, doc, _ = strings.Cut(doc, "<main")
		return strings.ReplaceAll(plainName(html.UnescapeString(regexp.MustCompile(`<[^>]*>`).ReplaceAllString(doc, ""))), "made/", "")
	}
	return plain(string(get(t, filepath.Join(out, planPageName)))), plain(writtenReport(t, out))
}

func vendored(claims map[string]string) map[string]string {
	out := map[string]string{}
	for name, claim := range claims {
		out["made/"+name] = claim
	}
	return out
}

// What the run does not know about a fix goes the whole way from the evidence to the page and the report: it stands at
// the step, beside the count at the top, and where the report says what the plan leaves open.
func TestDoubtOfAPlanReachesThePage(t *testing.T) {
	parallel(t)
	type claims = map[string]string
	type releases = map[string]madeRelease
	none, nothing := releases{"1.0.0": {}, "1.4.0": {}}, "Nothing that Audit found."
	// refuses says that a release does not go with another package from a version on, or below it.
	refuses := func(python bool, name, from string) madeRelease {
		if python {
			return madeRelease{Needs: claims{name: "<" + from}}
		}
		return madeRelease{Refuses: claims{name: ">=" + from}}
	}
	needs := func(name, claim string) madeRelease { return madeRelease{Needs: claims{name: claim}} }
	three := []string{"a", "b", "c"}
	const can, found = "but the package manager can refuse the plan", ", and Audit found no version of %s to go with the plan"
	// Each case that is refused names its pairs, and says so at the top, at the step and in the report.
	refused := func(top string, pairs ...string) (page, report, lacks []string) {
		said := "The package manager can refuse the plan: " + strings.Join(pairs, "; ") + "."
		page = append(slices.Clone(pairs), "Fixes "+top+"B"+can[1:], "End of the plan: "+top+" fixed, "+can, said, "The package manager can refuse this step, because two packages do not go together.")
		return page, []string{said}, []string{"Fixes all", nothing, "not confirmed"}
	}
	for _, ecosystem := range []string{"composer", "python"} {
		python := ecosystem == "python"
		type expected struct {
			madeProject
			page, report, lacks []string
		}
		refusal := func(p madeProject, top string, pairs ...string) expected {
			page, report, lacks := refused(top, pairs...)
			return expected{p, page, report, lacks}
		}
		with := func(e expected, page, lack string) expected {
			e.page, e.lacks = append(e.page, page), append(e.lacks, lack)
			return e
		}
		alone := refuses(python, "b", "1.2.0")
		if alone.Needs == nil {
			alone.Needs = claims{}
		}
		alone.Needs["d"] = "<2.0"
		for name, tc := range map[string]expected{
			"two planned releases refuse each other": refusal(
				madeProject{[]string{"a", "b"}, claims{"a": "1.4.0", "b": "1.4.0"}, map[string]releases{"a": {"1.0.0": {}, "1.4.0": refuses(python, "b", "1.4.0")}, "b": none}},
				"2 of 2", "a 1.4.0 refuses b 1.4.0"),
			"two of three go together": refusal(
				madeProject{three, claims{"a": "1.4.0", "b": "1.4.0", "c": "1.4.0"}, map[string]releases{"a": {"1.0.0": {}, "1.4.0": refuses(python, "b", "1.4.0")}, "b": none, "c": none}},
				"3 of 3", "a 1.4.0 refuses b 1.4.0"),
			"what follows has no release that fits": refusal(
				madeProject{[]string{"a", "c"}, claims{"a": "1.4.0"}, map[string]releases{"a": {"1.0.0": needs("f", ">=1.0"), "1.4.0": needs("f", ">=1.4")},
					"c": {"1.0.0": {}, "1.3.0": {}}, "f": {"1.0.0": {}, "1.4.0": needs("c", ">=2.0")}}},
				"1 of 1", "a 1.4.0 refuses f 1.0.0"+fmt.Sprintf(found, "f")),
			"what follows is declared below the release that is needed": refusal(
				madeProject{[]string{"a", "f"}, claims{"a": "1.4.0"}, map[string]releases{"a": {"1.0.0": needs("f", ">=1.0"), "1.4.0": needs("f", ">=2.0")}, "f": {"1.0.0": {}}}},
				"1 of 1", "a 1.4.0 refuses f 1.0.0"+fmt.Sprintf(found, "f")),
			"another package keeps back what follows": refusal(
				madeProject{[]string{"a", "c"}, claims{"a": "1.4.0"}, map[string]releases{"a": {"1.0.0": needs("f", ">=1.0"), "1.4.0": needs("f", ">=1.4")},
					"c": {"1.0.0": needs("f", "<1.4"), "1.3.0": needs("f", "<1.4")}, "f": none}},
				"1 of 1", "a 1.4.0 refuses f 1.0.0"+fmt.Sprintf(found, "f")),
			"a pair that nothing solves does not hide what another package needs": with(refusal(
				madeProject{three, claims{"a": "1.4.0", "b": "1.4.0", "c": "1.4.0"}, map[string]releases{"a": {"1.0.0": {}, "1.4.0": refuses(python, "b", "1.4.0")}, "b": none,
					"c": {"1.0.0": needs("f", ">=1.0"), "1.4.0": needs("f", ">=2.0")}, "f": {"1.0.0": {}, "2.0.0": {}}}},
				"3 of 3", "a 1.4.0 refuses b 1.4.0"), "f 1.0.0 to 2.0.0", "refuses f"),
			"two pairs that nothing solves are both named": refusal(
				madeProject{three, claims{"a": "1.4.0", "b": "1.4.0", "c": "1.4.0"}, map[string]releases{"a": {"1.0.0": {}, "1.4.0": refuses(python, "b", "1.4.0")}, "b": none,
					"c": {"1.0.0": needs("f", ">=1.0"), "1.4.0": needs("f", ">=2.0")}, "f": {"1.0.0": {}}}},
				"3 of 3", "a 1.4.0 refuses b 1.4.0", "c 1.4.0 refuses f 1.0.0"+fmt.Sprintf(found, "f")),
			// Audit reads the releases of a new package only where an affected package is gone.
			"no release of a new package goes with the plan": refusal(
				madeProject{[]string{"a", "b"}, claims{"a": "1.4.0", "z": "1.4.0"}, map[string]releases{"a": {"1.0.0": needs("z", ">=1.0"), "1.4.0": needs("new", ">=1.0")},
					"b": {"1.0.0": {}}, "new": {"1.0.0": needs("b", "<1.0")}, "z": {"1.0.0": {}}}},
				"1 of 2", "a 1.4.0 needs new"+fmt.Sprintf(found, "new")),
			"two planned releases need different versions of a new package": refusal(
				madeProject{[]string{"a", "b"}, claims{"a": "1.4.0", "b": "1.4.0", "z": "1.4.0"}, map[string]releases{"a": {"1.0.0": needs("z", ">=1.0"), "1.4.0": needs("new", "<2.0")},
					"b": {"1.0.0": {}, "1.4.0": needs("new", ">=2.0")}, "new": {"1.0.0": {}, "2.0.0": {}}, "z": {"1.0.0": {}}}},
				"3 of 3", "a 1.4.0 needs new"+fmt.Sprintf(found, "new"), "b 1.4.0 needs new"+fmt.Sprintf(found, "new")),
			"what follows fits with a lower release than the highest": {
				madeProject{[]string{"a", "c"}, claims{"a": "1.4.0"}, map[string]releases{"a": {"1.0.0": needs("f", ">=1.0"), "1.4.0": needs("f", ">=1.2")},
					"c": {"1.0.0": {}}, "f": {"1.0.0": {}, "1.2.0": {}, "1.4.0": needs("c", ">=2.0")}}},
				[]string{"Fixes the one", nothing}, []string{"nothing open of what Audit found"}, []string{"can refuse", "ot confirmed"}},
			// No recommendation leaves open what moves alone here. Its action still has a list, so the plan is written.
			"what follows moves alone, and no recommendation is about it": {
				madeProject{[]string{"b"}, claims{"a": "1.2.0", "b": "1.2.0"}, map[string]releases{"a": {"1.0.0": {}, "1.2.0": {}, "1.4.0": alone},
					"b": {"1.0.0": needs("a", "<1.4"), "1.2.0": {}, "1.4.0": needs("a", ">=1.4.0")}}},
				[]string{"Fixes all 2", nothing}, []string{"nothing open of what Audit found"}, []string{"can refuse", "ot confirmed"}},
			"a declared package moves alone, and no recommendation is about it": {
				madeProject{[]string{"a", "f"}, claims{"a": "1.2.0", "e": "1.1.0"}, map[string]releases{"a": {"1.0.0": {}, "1.4.0": {}, "2.0.0": needs("e", ">=2.0")},
					"b": {"1.0.0": {}}, "e": {"1.0.0": {}, "1.2.0": {}}, "f": {"1.0.0": {Needs: claims{"a": ">=1.0", "e": ">=1.0"}}, "1.2.0": needs("b", ">=1.0")}}},
				[]string{"Fixes all 2", nothing}, []string{"nothing open of what Audit found"}, []string{"can refuse", "ot confirmed"}},
			"a new package that was not read and nothing that it could bring back": {
				madeProject{[]string{"a"}, claims{"a": "1.4.0"}, map[string]releases{"a": {"1.0.0": {}, "1.4.0": {Needs: claims{"new": ">=1.0"}}}}},
				[]string{"Fixes the one", nothing}, []string{"nothing open of what Audit found"}, []string{"can refuse", "ot confirmed"}},
		} {
			if python && strings.HasPrefix(name, "another package keeps back") {
				continue // uv.lock has no ranges, and the plan did not read the release of c.
			}
			t.Run(ecosystem+": "+name, func(t *testing.T) {
				page, report := tc.audit(t, python)
				for _, want := range tc.page {
					if !strings.Contains(page, want) {
						t.Errorf("the page lacks %q", want)
					}
				}
				for _, want := range tc.report {
					if strings.Count(report, want) != 2 {
						t.Errorf("the report has %d times %q", strings.Count(report, want), want)
					}
				}
				for _, not := range tc.lacks {
					if strings.Contains(page, not) {
						t.Errorf("the page has %q", not)
					}
				}
				if t.Failed() {
					t.Log(page[:min(len(page), 3000)])
				}
			})
		}
	}
}

// The plan of a Python project is put together from the plans of its lockfiles. No part of them is lost.
func TestMergedPlanKeepsEveryPart(t *testing.T) {
	src, dst := facts.ConsolidatedPlan{}, facts.ConsolidatedPlan{}
	parts := reflect.ValueOf(&src).Elem()
	for i := range parts.NumField() {
		parts.Field(i).Set(reflect.MakeSlice(parts.Field(i).Type(), 1, 1))
	}
	if mergePlan(&dst, &src); !reflect.DeepEqual(dst, src) {
		t.Errorf("got %+v, want %+v", dst, src)
	}
}

// A release that fixes the copy and has an advisory of its own does not "clear it".
func TestStepTextFixedReleaseWithAnAdvisory(t *testing.T) {
	for reason, want := range map[string]string{
		"affected_release:GHSA-1, GHSA-2": "zz-a → 2.0.0 fixes it but has an advisory of its own: GHSA-1, GHSA-2",
		"advisory_range_unknown:GHSA-1":   "zz-a → 2.0.0 may clear it: the text does not settle whether it is affected by GHSA-1",
		"release_not_listed:2026-01-02":   "zz-a → 2.0.0 clears it, as its advisory says, but Audit's list of releases does not have it (list read 2026-01-02); run Audit again",
		"set_ends_worse:zz-b 1.0.0":       "zz-a → 2.0.0 clears it, but the versions that fit it would bring back a conflict with or an affected version of zz-b 1.0.0",
		"runtime_unbound:ext-xml":         "zz-a → 2.0.0 clears it but is blocked: runtime unbound:ext-xml",
	} {
		if got := stepText(facts.RecommendationStep{Action: "upgrade-blocked", Package: "zz-a", Target: "2.0.0", Reason: reason}, nil); got != want {
			t.Errorf("%s: %q, want %q", reason, got, want)
		}
	}
}

// An old advisory whose text leaves the installed version and every later one undecided does not take
// away the fix that the other advisories name.
func TestFixBesideADoubtWithoutAnEnd(t *testing.T) {
	stated := func(id, affected, patched string) publisher.Stated {
		line, named := publisher.Match("python", "p", []model.PublisherEntry{{Ecosystem: "pip", Package: "p", Range: affected, Patched: patched}})
		if !named {
			t.Fatal(id)
		}
		return publisher.Stated{Advisory: publisher.Advisory{ID: id}, Line: line}
	}
	recent, old := stated("G-new", ">=2.0, <2.14.2", "2.14.2"), stated("G-old", "all", "v1.8.2, v1.7.4")
	for version, want := range map[string]string{
		"2.10.4": "2.14.2, left ",
		"1.5.0":  ", left G-new G-old", // here 1.8.2 ends the doubt, so it counts
	} {
		l := model.Library{Name: "p", Version: version, Advisories: []model.Advisory{{IDs: []string{"G-new"}, Source: model.SourcePublisher}},
			Fix: model.Fix{Unresolved: []string{}}}
		got, _ := foldFix(l, []publisher.Stated{recent, old}, nil, versionPolicy("python"))
		if text := got.Target + ", left " + strings.Join(got.Unresolved, " "); text != want {
			t.Errorf("%s: %q, want %q", version, text, want)
		}
	}
}
