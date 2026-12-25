//go:build pmintegration

package cli

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/registrystub"
)

// trialShapes reads more shapes from the JSON file ZAZZLES_PNPM_CHECK_SHAPES names, so that a
// reviewer can try a project shape without a change to this file:
//
//	[{"name": "...", "files": {"package.json": "..."}, "run": false, "pin": false, "age": false, "edit": {}, "mid": {}, "steps": [],
//	  "first": {"zz-a": [{"Version": "1.0.0", "Deps": {}, "Peers": {}, "Optional": {}, "OptionalPeers": [], "Scripts": {}, "Hours": 0}]},
//	  "later": {"zz-a": [{"Version": "1.0.1"}]}, "advise": {"zz-a": "<1.0.1"}}]
func trialShapes(t *testing.T) []pnpmShape {
	file := os.Getenv("ZAZZLES_PNPM_CHECK_SHAPES")
	if file == "" {
		return nil
	}
	var read []struct {
		Name          string
		Files         map[string]string
		First, Later  map[string][]registrystub.Release
		Advise        map[string]string
		Mid           map[string][]registrystub.Release
		Steps         []string
		Run, Pin, Age bool
		Edit          map[string]string
	}
	if err := json.Unmarshal(get(t, file), &read); err != nil {
		t.Fatal(err)
	}
	var out []pnpmShape
	for _, s := range read {
		out = append(out, pnpmShape{name: s.Name, files: s.Files, first: s.First, later: s.Later, advise: s.Advise, run: s.Run, pin: s.Pin, age: s.Age, edit: s.Edit, mid: s.Mid, steps: s.Steps, trial: true})
	}
	return out
}

// randomShapes makes project shapes from a seed, when ZAZZLES_PNPM_CHECK_RANDOM is "seed:count":
// seven packages in layers that depend, optionally depend and peer on one another with exact,
// caret and tilde ranges, newer releases with other requirements, one to three manifests that
// declare some of them in any section, three advisories, in some projects an override, and for
// some a lockfile with a history: an add or update between two waves of releases. Some optional
// peers are named only in peerDependenciesMeta, and some later releases require a package that
// did not exist at the first install. Their rows are checked and logged like a trial
// shape's. A review of this check found most of its cases this way.
func randomShapes(t *testing.T) []pnpmShape {
	var seed uint64
	var count int
	if n, _ := fmt.Sscanf(os.Getenv("ZAZZLES_PNPM_CHECK_RANDOM"), "%d:%d", &seed, &count); n != 2 {
		return nil
	}
	random := rand.New(rand.NewPCG(seed, seed))
	pick := func(list []string) string { return list[random.IntN(len(list))] }
	ranged := func(version string) string {
		return pick([]string{version, "^" + version, "~" + version, "^" + version[:1] + ".0.0"})
	}
	var out []pnpmShape
	for i := range count {
		const packages = 7
		names := make([]string, packages)
		for k := range names {
			names[k] = fmt.Sprintf("zz-p%d", k)
		}
		versions := map[string][]string{}
		// A release requires only packages of a later layer, so nothing is circular.
		build := func(k int, version string, pool map[string][]string, last int) registrystub.Release {
			r := registrystub.Release{Version: version}
			for j := k + 1; j < packages; j++ {
				if random.Float64() >= 0.28 {
					continue
				}
				known := pool[names[j]]
				if len(known) > last {
					known = known[len(known)-last:]
				}
				into := &r.Deps
				switch at := random.Float64(); {
				case at < 0.22:
					into = &r.Peers
				case at < 0.3:
					into = &r.Optional
				}
				if *into == nil {
					*into = map[string]string{}
				}
				(*into)[names[j]] = ranged(pick(known))
				if into == &r.Peers && random.Float64() < 0.4 {
					r.OptionalPeers = append(r.OptionalPeers, names[j])
					// Some optional peers are named only in peerDependenciesMeta.
					if random.Float64() < 0.3 {
						delete(r.Peers, names[j])
					}
				}
			}
			return r
		}
		first, later := releases{}, releases{}
		for k := packages - 1; k >= 0; k-- {
			list := []string{"1.0.0"}
			if random.Float64() < 0.4 {
				list = append(list, "1.1.0")
			}
			versions[names[k]] = list
			for _, version := range list {
				first[names[k]] = append(first[names[k]], build(k, version, versions, packages))
			}
		}
		all := map[string][]string{}
		for name, list := range versions {
			all[name] = slices.Clone(list)
		}
		for k := packages - 1; k >= 0; k-- {
			for _, version := range []string{"1.0.1", "1.1.1", "2.0.0"} {
				if random.Float64() < 0.6 {
					all[names[k]] = append(all[names[k]], version)
					r := build(k, version, all, 3)
					// Some later releases require a package that did not exist at the first install.
					if random.Float64() < 0.12 {
						if r.Deps == nil {
							r.Deps = map[string]string{}
						}
						r.Deps["zz-late"] = "^1.0.0"
					}
					later[names[k]] = append(later[names[k]], r)
				}
			}
		}
		later["zz-late"] = []registrystub.Release{{Version: "1.0.0"}, {Version: "1.0.1"}}
		manifest := func(name, link string) string {
			sections := map[string]map[string]string{}
			for _, at := range random.Perm(packages)[:1+random.IntN(3)] {
				section := pick([]string{"dependencies", "dependencies", "devDependencies", "optionalDependencies"})
				if sections[section] == nil {
					sections[section] = map[string]string{}
				}
				sections[section][names[at]] = ranged(pick(versions[names[at]]))
			}
			if link != "" {
				if sections["dependencies"] == nil {
					sections["dependencies"] = map[string]string{}
				}
				sections["dependencies"][link] = "workspace:*"
			}
			fields := map[string]any{"name": name, "version": "1.0.0", "private": true}
			for section, entries := range sections {
				fields[section] = entries
			}
			data, _ := json.Marshal(fields)
			return string(data)
		}
		shape := pnpmShape{name: fmt.Sprintf("random %d %d", seed, i), files: files{"package.json": manifest("zz-app", "")}, first: first, later: later,
			advise: rows{}, trial: true}
		if random.Float64() < 0.6 {
			shape.files["pnpm-workspace.yaml"] = workspaceFile
			shape.files["packages/one/package.json"] = manifest("zz-one", "")
			if random.Float64() < 0.7 {
				link := ""
				if random.Float64() < 0.4 {
					link = "zz-one"
				}
				shape.files["packages/two/package.json"] = manifest("zz-two", link)
			}
		}
		for _, at := range random.Perm(packages)[:3] {
			shape.advise[names[at]] = pick([]string{"<1.0.1", "<1.1.1", "<2.0.0", "<1.1.0"})
		}
		// Some lockfiles have a history: part of the newer releases appear first, and the project
		// adds or updates a package before the rest appear.
		if random.Float64() < 0.4 {
			shape.mid = releases{}
			for _, name := range names {
				if list := later[name]; len(list) > 0 && random.Float64() < 0.5 {
					shape.mid[name], later[name] = list[:1], list[1:]
				}
			}
			workspace := shape.files["pnpm-workspace.yaml"] != ""
			for range 1 + random.IntN(2) {
				name := pick(names)
				known := slices.Clone(versions[name])
				for _, r := range shape.mid[name] {
					known = append(known, r.Version)
				}
				switch {
				case random.Float64() < 0.3 && workspace:
					shape.steps = append(shape.steps, "pnpm update --ignore-scripts -r "+name)
				case random.Float64() < 0.3:
					shape.steps = append(shape.steps, "pnpm update --ignore-scripts "+name)
				case workspace:
					shape.steps = append(shape.steps, "pnpm add --ignore-scripts -w '"+name+"@"+pick([]string{"", "^"})+pick(known)+"'")
				default:
					shape.steps = append(shape.steps, "pnpm add --ignore-scripts '"+name+"@"+pick([]string{"", "^"})+pick(known)+"'")
				}
			}
		}
		// Some projects override one package to a version that exists from the start.
		if random.Float64() < 0.15 {
			name := pick(names)
			shape.files["pnpm-workspace.yaml"] += "overrides:\n  " + name + ": " + pick(versions[name]) + "\n"
		}
		out = append(out, shape)
	}
	return out
}
