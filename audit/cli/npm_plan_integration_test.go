//go:build pmintegration

package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"math/rand"
	"net/http"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/registrystub"
)

// Whole plans of random projects with the installed npm. Run by hand:
//
//	go test -tags pmintegration -run TestNPMPlanIntegration -v ./audit/cli/
//
// Audit makes its plan from a real lockfile and a real npm audit, after newer releases came out. All commands of the plan
// then run in order. npm can leave an affected copy of a forced package. The check behind the forced version must then list
// it, and the test follows the advice for a listed copy.
const (
	npmPlanProjects = 40
	npmPlanSeed     = 1
)

func TestNPMPlanIntegration(t *testing.T) {
	serial(t)
	random := rand.New(rand.NewSource(npmPlanSeed))
	seen := map[string]int{}
	for n := range npmPlanProjects {
		p := randomNPMProject(random) // out here, so that one project can be run alone
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			for _, what := range p.plan(t) {
				seen[what]++
			}
		})
	}
	for _, what := range slices.Sorted(maps.Keys(seen)) {
		t.Logf("%4d %s", seen[what], what)
	}
}

type npmPlanProject struct {
	files        map[string]string
	first, later map[string][]registrystub.Release
	vulnerable   map[string]string // by package
}

func randomNPMProject(random *rand.Rand) npmPlanProject {
	one := func(in int) bool { return random.Intn(in) == 0 }
	of := func(texts ...string) string { return texts[random.Intn(len(texts))] }
	names := []string{"zz-a", "zz-b", "zz-c", "zz-d", "zz-e", "zz-f"}
	p := npmPlanProject{files: map[string]string{}, first: map[string][]registrystub.Release{}, later: map[string][]registrystub.Release{}}
	p.vulnerable = map[string]string{}
	for i, name := range names {
		deps := map[string]string{}
		if !one(3) {
			deps["zz-x"] = of("~1.1.0", "~1.1.0", "^1.0.0", "^1.0.0", "1.1.2", "~1.2.0", "^2.0.0", "~2.0.0", ">=1.0.0", "1.1.2 || ^2.0.0", ">=1.1.0 <1.2.0")
		}
		for _, below := range names[i+1:] {
			if one(5) {
				deps[below] = "^1.0.0"
			}
		}
		p.first[name] = []registrystub.Release{{Version: "1.0.0", Deps: deps}}
		if one(3) {
			newer := maps.Clone(deps)
			if one(2) {
				newer["zz-x"] = of("^3.0.0", "^2.0.0", "~2.0.0", "^1.0.0")
			}
			version := of("1.1.0", "2.0.0")
			p.later[name] = []registrystub.Release{{Version: version, Deps: newer}}
			if one(2) {
				p.vulnerable[name] = "<" + version
			}
		}
	}
	// The forced package has none, a dependency or a peer that can be missing. npm places a copy with one in another way.
	like := registrystub.Release{}
	switch random.Intn(3) {
	case 0:
		like.Deps = map[string]string{"zz-k": "^1.0.0"}
	case 1:
		like.Peers, like.OptionalPeers = map[string]string{"zz-k": "^1.0.0"}, []string{"zz-k"}
	}
	p.first["zz-k"] = []registrystub.Release{{Version: "1.0.0"}}
	releases := func(versions ...string) (out []registrystub.Release) {
		for _, version := range versions {
			like.Version = version
			out = append(out, like)
		}
		return out
	}
	p.first["zz-x"] = releases("1.1.2", "1.2.0", "2.0.1", "3.0.0")
	p.later["zz-x"] = releases("1.1.3", "1.2.5", "1.9.0", "2.0.5", "2.1.0", "3.0.1")
	p.vulnerable["zz-x"] = of("<2.0.0", "<2.0.5", "<1.9.0", "<3.0.0", ">=1.0.0 <1.5.0 || >=2.0.0 <2.0.5", "<1.2.0")
	manifest := func(name string, extra map[string]any, in int) string {
		sections := map[string]map[string]string{}
		put := func(section, name, declared string) {
			if sections[section] == nil {
				sections[section] = map[string]string{}
			}
			sections[section][name] = declared
		}
		for _, name := range names {
			if one(in) {
				put(of("dependencies", "dependencies", "devDependencies", "optionalDependencies"), name, "^1.0.0")
			}
		}
		if !one(3) {
			kinds := []string{"dependencies", "devDependencies", "optionalDependencies", "peerDependencies"}
			random.Shuffle(len(kinds), func(i, j int) { kinds[i], kinds[j] = kinds[j], kinds[i] })
			declared := of("^1.0.0", "~1.1.0", "1.1.2", "^1.2.0", "^2.0.0", "^3.0.0", "^3.0.0", "^3.0.0", ">=1.0.0", "1.x")
			put(kinds[0], "zz-x", declared)
			if one(3) {
				put(kinds[1], "zz-x", of(declared, declared, "^1.0.0", "^3.0.0"))
			}
		}
		extra["name"], extra["version"] = name, "1.0.0"
		for section, deps := range sections {
			extra[section] = deps
		}
		text, _ := json.MarshalIndent(extra, "", "  ")
		return string(text) + "\n"
	}
	root := map[string]any{"private": true}
	if one(2) {
		root["workspaces"] = []string{"packages/*"}
		for _, member := range []string{"a", "b"}[:1+random.Intn(2)] {
			p.files["packages/"+member+"/package.json"] = manifest("zz-member-"+member, map[string]any{}, 3)
		}
	}
	p.files["package.json"] = manifest("zz-app", root, 3)
	return p
}

type npmRow struct {
	Kind   string `json:"kind"`
	Action *struct {
		Class    string   `json:"class"`
		Commands []string `json:"commands"`
		Reason   string   `json:"command_reason"`
	} `json:"action"`
	Package *struct {
		Name string `json:"name"`
	} `json:"package"`
}

func (p npmPlanProject) plan(t *testing.T) (seen []string) {
	registry := registrystub.New(t)
	env := registrystub.Isolated(t, t.TempDir(), registry)
	run := func(dir, line string) (string, bool) {
		cmd := exec.Command("sh", "-c", line)
		cmd.Dir, cmd.Env = dir, env
		out, err := cmd.Output()
		return string(out), err == nil
	}
	project := filepath.Join(t.TempDir(), "zz-app")
	for name, text := range p.files {
		put(t, filepath.Join(project, filepath.FromSlash(name)), []byte(text))
	}
	for name, releases := range p.first {
		registry.Publish(name, releases...)
	}
	if _, ok := run(project, "npm install --package-lock-only --ignore-scripts"); !ok {
		return []string{"not a project"}
	}
	lock := filepath.Join(project, "package-lock.json")
	put(t, lock, bytes.ReplaceAll(get(t, lock), []byte(registry.URL()), []byte("https://registry.npmjs.org")))
	for name, releases := range p.later {
		registry.Publish(name, releases...)
	}
	for name, vulnerable := range p.vulnerable {
		registry.Advise(name, vulnerable)
	}
	type copies map[string]struct{ Version string }
	locked := func(dir string) (whole map[string]any, of copies) {
		var lock struct{ Packages copies }
		text := get(t, filepath.Join(dir, "package-lock.json"))
		if json.Unmarshal(text, &whole) != nil || json.Unmarshal(text, &lock) != nil {
			t.Fatal("the lockfile is not JSON")
		}
		maps.DeleteFunc(lock.Packages, func(location string, _ struct{ Version string }) bool {
			return !strings.HasSuffix(location, "node_modules/zz-x")
		})
		return whole, lock.Packages
	}
	affected := func(of copies) (out []string) {
		for location, c := range of {
			if in, _ := npm.MatchRange(c.Version, p.vulnerable["zz-x"]); in {
				out = append(out, location+" "+c.Version)
			}
		}
		return out
	}
	if _, before := locked(project); len(affected(before)) == 0 {
		return []string{"nothing affected"}
	}
	var commands []string // of the whole plan
	byHand := false       // a step of the plan has no command
	var row *npmRow
	rows := p.audited(t, registry, project, run)
	for i, r := range rows {
		switch {
		case r.Action == nil:
		case r.Kind != "package":
			commands = append(commands, r.Action.Commands...)
			byHand = byHand || r.Action.Reason != "" && r.Action.Reason != "no_command_for_class"
		case r.Package.Name == "zz-x" && r.Action.Class == "override":
			row = &rows[i]
		}
	}
	switch {
	case row == nil:
		return []string{"no forced version"}
	case len(row.Action.Commands) == 0:
		return []string{"no command: " + row.Action.Reason}
	}
	kind := ""
	if slices.ContainsFunc(row.Action.Commands, func(c string) bool { return strings.Contains(c, "ependencies[") }) {
		kind = ", with the declaration"
	}
	story := fmt.Sprintf("%v\nfirst %v\nlater %v\nvulnerable %v\nplan:\n%s", p.files, p.first, p.later, p.vulnerable, strings.Join(commands, "\n"))
	for _, line := range commands {
		if _, ok := run(project, line); ok || strings.HasPrefix(line, "npm query ") {
			continue
		}
		if byHand {
			return []string{"npm refuses a command, and a step before it has none"}
		}
		t.Errorf("npm refuses %s\n%s", line, story)
		return []string{"refused"}
	}
	check := row.Action.Commands[len(row.Action.Commands)-1]
	if !strings.HasPrefix(check, "npm query ") {
		t.Fatalf("no check\n%s", story)
	}
	// judge runs the check again, compares it with the lockfile and gives the copies that it lists.
	judge := func(when string) (listed []struct{ Location string }, left int) {
		out, ok := run(project, check)
		if err := json.Unmarshal([]byte(out), &listed); err != nil || ok != (len(listed) == 0) {
			t.Fatalf("%s: %v, %v\n%s", check, ok, err, out)
		}
		whole, now := locked(project)
		bad := affected(now)
		if ok && len(bad) > 0 {
			t.Errorf("%s the check says that all is well, and there is %s\n%s", when, bad, story)
		}
		if _, ok := run(project, "npm ci --ignore-scripts"); !ok {
			t.Errorf("%s npm ci refuses the lockfile\n%s", when, story)
		}
		packages := whole["packages"].(map[string]any)
		for _, c := range listed {
			delete(packages, c.Location)
		}
		if text, err := json.MarshalIndent(whole, "", "  "); err != nil {
			t.Fatal(err)
		} else {
			put(t, lock, text)
		}
		return listed, len(bad)
	}
	listed, left := judge("after the plan")
	switch {
	case len(listed) == 0:
		return []string{"clean" + kind}
	case left == 0:
		seen = append(seen, "listed, but no copy is affected"+kind)
	default:
		seen = append(seen, "an affected copy stays, and the check lists it"+kind)
		t.Logf("%v\n%s", listed, story)
	}
	if _, ok := run(project, "npm install --package-lock-only"); !ok {
		return append(seen, "  the advice is refused")
	}
	listed, after := judge("after the advice")
	switch {
	case len(listed) == 0:
		return append(seen, "  the advice leaves nothing listed")
	case left > 0 && after == 0:
		return append(seen, "  the advice leaves no affected copy")
	case left == 0 && after > 0:
		return append(seen, "  the advice brings an affected copy, and the check lists it")
	case left > 0:
		return append(seen, "  after the advice an affected copy is still listed")
	}
	return append(seen, "  after the advice a copy that is not affected is still listed")
}

// audited is Audit's plan for a project.
func (p npmPlanProject) audited(t *testing.T, registry *registrystub.Registry, project string, run func(dir, line string) (string, bool)) (rows []npmRow) {
	evidence := t.TempDir()
	for name, flag := range map[string]string{"all": "", "prod": " --omit=dev"} {
		report, _ := run(project, "npm audit --json"+flag)
		put(t, filepath.Join(evidence, name+".json"), []byte(report))
	}
	version, _ := run(project, "npm --version")
	env := testEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		response, err := http.Get(registry.URL() + req.URL.EscapedPath())
		if err != nil {
			return nil, err
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		body = bytes.ReplaceAll(body, []byte(registry.URL()), []byte("https://registry.npmjs.org"))
		return &http.Response{StatusCode: response.StatusCode, Body: io.NopCloser(bytes.NewReader(body))}, err
	})
	out := filepath.Join(t.TempDir(), "out")
	result := invoke(env, "ingest", "--tool-version", "npm="+strings.TrimSpace(version), "--npm-all", filepath.Join(evidence, "all.json"), "--npm-prod", filepath.Join(evidence, "prod.json"),
		"--target", project, "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0")
	if result.code != exitOK && result.code != exitNotClean || strings.Contains(result.stderr, "plan: not written") {
		t.Fatalf("audit: exit %d %s\n%v", result.code, result.stderr, p.files)
	}
	for line := range bytes.Lines(get(t, filepath.Join(out, dependenciesName))) {
		var row npmRow
		if err := json.Unmarshal(line, &row); err != nil {
			t.Fatal(err)
		}
		rows = append(rows, row)
	}
	return rows
}
