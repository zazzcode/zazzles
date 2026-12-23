package installed

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/comparison"
)

// judged is a complete list with leaf 2.0.0, and an advisory on leaf below 1.6.0.
func judged() Judge {
	return Judge{
		ecosystem: "npm", asked: map[string]bool{"leaf@2.0.0": true, "leaf@1.0.0": true},
		list: List{Project: "npm:.", Complete: true, Packages: []Package{{"leaf", "2.0.0", "node_modules/leaf", Own}, {"free", "", "node_modules/free", Own}}},
		advisories: []comparison.SavedAdvisory{
			{Project: "npm:.", Name: "leaf", Range: "<1.6.0", Capture: "before", IDs: []string{"GHSA-a", "npm:1"}},
			{Project: "npm:.", Name: "other", Range: "*", Capture: "before", IDs: []string{"GHSA-a"}},
		},
	}
}

func (j *Judge) put(version string) {
	j.list.Packages = append(j.list.Packages, Package{"leaf", version, "node_modules/x/node_modules/leaf", Inside})
}

func TestSettle(t *testing.T) {
	saved := func(affected string, ids ...string) comparison.SavedAdvisory {
		return comparison.SavedAdvisory{Project: "npm:.", Name: "leaf", Range: affected, Capture: "after", IDs: ids}
	}
	for name, tc := range map[string]struct {
		change func(*Judge)
		reason string // "" when settled
	}{
		"no affected copy": {func(*Judge) {}, ""},
		"build metadata":   {func(j *Judge) { j.put("2.0.0+build.5") }, ""},
		"incomplete list":  {func(j *Judge) { j.list.Complete, j.list.Reasons = false, []string{"a link leaves"} }, "The list is not complete: a link leaves."},
		"unreadable range": {func(j *Judge) { j.advisories = append(j.advisories, saved("newest", "npm:1")) }, `The saved range "newest"`},
		"range under a linked ID": {func(j *Judge) {
			j.advisories = append(j.advisories, saved(">=2.0.0", "npm:2"), saved("<1.0.0", "npm:1", "npm:2"))
		}, "node_modules/leaf holds version 2.0.0, which is in the affected range >=2.0.0"},
		"no saved range":          {func(j *Judge) { j.advisories = nil }, "No range"},
		"version not in the lock": {func(j *Judge) { j.put("2.5.0") }, "node_modules/x/node_modules/leaf: The changed lockfile does not have version 2.5.0"},
		"copy without a version":  {func(j *Judge) { j.put("") }, "This copy has no readable version."},
		"copy without a name": {func(j *Judge) {
			j.list.Packages = append(j.list.Packages, Package{Path: "node_modules/odd", Position: Own})
		}, "node_modules/odd: This copy has no readable name"},
		"affected copy":             {func(j *Judge) { j.put("1.0.0") }, "node_modules/x/node_modules/leaf holds version 1.0.0"},
		"prerelease in the lock":    {func(j *Judge) { j.asked["leaf@2.0.0-rc.1"] = true; j.put("2.0.0-rc.1") }, "cannot be compared"},
		"uninstalled affected":      {func(j *Judge) { j.list.NotInstalled = []Missing{{Name: "leaf", Version: "1.0.0", Optional: true}} }, "leaf@1.0.0 is not installed, and it is in"},
		"uninstalled, not affected": {func(j *Judge) { j.list.NotInstalled = []Missing{{Name: "leaf", Version: "2.0.0", Optional: true}} }, ""},
		"uninstalled bundles it": {func(j *Judge) {
			j.list.NotInstalled = []Missing{{Name: "wasm", Version: "1.0.0", Optional: true, Bundles: []string{"leaf"}}}
		}, "wasm@1.0.0 is not installed and can bring"},
		"uninstalled bundles all": {func(j *Judge) {
			j.list.NotInstalled = []Missing{{Name: "wasm", Version: "1.0.0", Optional: true, Bundles: []string{"*"}}}
		}, "wasm@1.0.0 is not installed and can bring"},
		"uninstalled bundles others": {func(j *Judge) {
			j.list.NotInstalled = []Missing{{Name: "wasm", Version: "1.0.0", Optional: true, Bundles: []string{"mid"}}}
		}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			j := judged()
			tc.change(&j)
			ranges, _, reason := j.Settle("leaf", []string{"GHSA-a"})
			if (reason == "") != (tc.reason == "") || !strings.Contains(reason, tc.reason) || (reason == "") != (len(ranges) != 0) {
				t.Fatalf("reason %q, ranges %v", reason, ranges)
			}
		})
	}
}

func TestHidden(t *testing.T) {
	j := judged()
	j.list.Complete = false // the copies are real all the same
	j.advisories = append(j.advisories, comparison.SavedAdvisory{Project: "npm:.", Name: "leaf", Range: "<1.6.0", Capture: "after", IDs: []string{"GHSA-a", "npm:1"}})
	for _, version := range []string{"1.5.0", "1.6.0-rc.1", "2.5.0", ""} {
		j.put(version)
	}
	j.list.Packages = append(j.list.Packages, Package{Path: "node_modules/odd", Position: Own})
	affected, unknown := j.Hidden()
	if len(affected) != 1 || affected[0].Version != "1.5.0" || affected[0].Path != "node_modules/x/node_modules/leaf" || affected[0].Range != "<1.6.0" ||
		!slices.Equal(affected[0].Captures, []string{"after", "before"}) {
		t.Errorf("affected %+v", affected)
	}
	var versions []string
	for _, u := range unknown {
		versions = append(versions, u.Name+"@"+u.Version)
		if u.Reason == "" || u.Path == "" {
			t.Errorf("no reason or path: %+v", u)
		}
	}
	if !slices.Equal(versions, []string{"leaf@1.6.0-rc.1", "leaf@2.5.0", "leaf@", "@"}) {
		t.Errorf("unknown %v", versions)
	}
}

// The version of a folder, a Git source or an archive at an address is no version of the registry.
func TestJudgeKnowsWhatAuditAsked(t *testing.T) {
	c := commit(t, "npm:.", map[string]string{"package.json": `{"name":"app","dependencies":{"d":"https://example.invalid/d.tgz"}}`, "package-lock.json": `{"lockfileVersion":3,"packages":{"":{"name":"app","dependencies":{"d":"https://example.invalid/d.tgz"}},
		"node_modules/a":{"version":"1.0.0+b1","resolved":"https://registry.npmjs.org/a/-/a-1.0.0.tgz","dependencies":{"e":""},"bundleDependencies":["e"]},
		"node_modules/a/node_modules/e":{"version":"1.0.0","inBundle":true},
		"node_modules/b":{"version":"1.0.0","resolved":"git+ssh://git@example.invalid/b.git#1"},
		"node_modules/c":{"resolved":"c","link":true},"c":{"version":"1.0.0"},
		"node_modules/d":{"version":"1.0.0","resolved":"https://example.invalid/d.tgz"}}}`, "c/package.json": pkg("c", "1.0.0")})
	c.write(t, map[string]string{"node_modules/a/package.json": pkg("a", "1.0.0"), "node_modules/a/node_modules/e/package.json": pkg("e", "1.0.0"), "node_modules/b/package.json": pkg("b", "1.0.0"), "node_modules/c": "->../c", "node_modules/d/package.json": pkg("d", "1.0.0")})
	list := c.list(t)
	j, err := NewJudge(c.dir, list, nil)
	if err != nil || len(j.asked) != 2 || !j.asked["a@1.0.0"] || !j.asked["e@1.0.0"] {
		t.Fatalf("asked %v, %v", j.asked, err)
	}
	if why := j.unasked(Package{Name: "b", Version: "1.0.0"}); !strings.Contains(why, "does not have version 1.0.0 from a registry") {
		t.Errorf("Git source: %q", why)
	}
	for name, change := range map[string]func(*List){
		"schema":         func(l *List) { l.Schema = "" },
		"lockfile":       func(l *List) { l.LockSHA256 = strings.Repeat("0", 64) },
		"false complete": func(l *List) { l.Reasons = []string{"a package is missing"} },
	} {
		wrong := list
		change(&wrong)
		if _, err := NewJudge(c.dir, wrong, nil); err == nil {
			t.Errorf("accepted a list with another %s", name)
		}
	}
}
