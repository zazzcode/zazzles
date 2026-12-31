//go:build pmintegration

package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"github.com/zazzcode/zazzles/audit/internal/registrystub"
	"github.com/zazzcode/zazzles/audit/internal/sysenv"
)

// The pnpm command check. Run by hand, once per pnpm version, with that pnpm first in PATH:
//
//	go test -tags pmintegration -run TestPNPMCommandsIntegration -v ./audit/cli/
//
// For each project shape of pnpm_commands_shapes_test.go it lets the real pnpm install the
// project from the local registry stub, publishes newer releases, saves the real `pnpm audit`
// reports, and makes the plan with the real `audit ingest`: captured declarations, lock graph,
// candidates and digest. It then runs each printed command with the real pnpm and compares the
// manifests, pnpm-workspace.yaml and the lockfile before and after with what the row says:
//
//   - every manifest the row names reaches the target (or loses the declaration), and no other
//     file or entry changes;
//   - every copy the row counts as cleared is gone from the lockfile;
//   - no package outside the row's own subtree moves;
//   - a frozen install accepts the result.
//
// A row without a command passes when it gives a reason. Each shape also states its rows, so
// the check fails when Audit prints a command the record does not expect. It needs no
// credentials, contacts no public registry, and prints no configuration or environment values.
//
// Today no pnpm command is confirmed (digest.confirmed), so every row of every shape has a
// reason and nothing is run. The check is what a rule that prints pnpm commands has to pass.

// pnpmRecord is what the check reads of a digest record.
type pnpmRecord struct {
	Kind    string `json:"kind"`
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
	// Location is a copy's place in the lockfile.
	Location string `json:"-"`
	Project  struct {
		Manifest string `json:"manifest"`
	} `json:"project"`
	DeclaredIn string      `json:"declared_in"`
	Installed  string      `json:"installed"`
	Action     *pnpmAction `json:"action"`
	// Fallback is what a removal's row offers in place of the removal.
	Fallback *pnpmAction `json:"fallback"`
	Clears   *struct {
		Copies int      `json:"copies"`
		Refs   []string `json:"refs"`
	} `json:"clears"`
	Order   int `json:"order"`
	Package *struct {
		Name  string `json:"name"`
		Moves []struct {
			From string `json:"from"`
			To   string `json:"to"`
		} `json:"moves"`
	} `json:"package"`
}

type pnpmAction struct {
	Class         string   `json:"class"`
	Target        string   `json:"target"`
	Commands      []string `json:"commands"`
	CommandReason string   `json:"command_reason"`
	Cwd           string   `json:"cwd"`
	Edits         []string `json:"edits"`
	EditsMore     int      `json:"edits_more"`
}

// pnpmTree is a project's manifests, workspace file and lockfile at one moment.
type pnpmTree struct {
	files map[string][]byte
	graph facts.Graph
}

var pnpmProjectFile = regexp.MustCompile(`(^|/)(package\.(json|json5|yaml)|pnpm-workspace\.yaml|pnpm-lock\.yaml|\.npmrc|\.pnpmfile\.[cm]js)$`)

func readPNPMTree(t *testing.T, dir string) pnpmTree {
	t.Helper()
	tree := pnpmTree{files: map[string][]byte{}}
	err := filepath.WalkDir(dir, func(name string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == "node_modules" {
			return filepath.SkipDir
		}
		rel, _ := filepath.Rel(dir, name)
		if rel = filepath.ToSlash(rel); !entry.IsDir() && pnpmProjectFile.MatchString(rel) {
			tree.files[rel] = get(t, name)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	lock := tree.files["pnpm-lock.yaml"]
	first, err := pnpm.CopyGraph(lock, []string{"."})
	if err != nil {
		t.Fatalf("lockfile: %v", err)
	}
	if tree.graph, err = pnpm.CopyGraph(lock, first.WorkspaceMembers); err != nil {
		t.Fatalf("lockfile: %v", err)
	}
	return tree
}

func (tree pnpmTree) write(t *testing.T, dir string) {
	t.Helper()
	for name, data := range tree.files {
		put(t, filepath.Join(dir, filepath.FromSlash(name)), data)
	}
}

// copies counts the lockfile locations of each name@version: one per set of peers.
func (tree pnpmTree) copies() map[string]int {
	out := map[string]int{}
	for _, n := range tree.graph.Nodes {
		if n.Name != "" {
			out[n.Name+"@"+n.Version]++
		}
	}
	return out
}

// versions lists the locked versions of each package name.
func (tree pnpmTree) versions() map[string][]string {
	out := map[string][]string{}
	for _, n := range tree.graph.Nodes {
		if n.Name != "" && !slices.Contains(out[n.Name], n.Version) {
			out[n.Name] = append(out[n.Name], n.Version)
			slices.Sort(out[n.Name])
		}
	}
	return out
}

// apart lists the name@version pairs a tree locks without passing through a package: what an
// action on that package has no reason to move.
func (tree pnpmTree) apart(name string) []string {
	next := map[string][]string{}
	for _, e := range tree.graph.Edges {
		if e.To != "" {
			next[e.From] = append(next[e.From], e.To)
		}
	}
	seen, pending := map[string]bool{}, []string{""}
	var out []string
	for len(pending) > 0 {
		at := pending[0]
		pending = pending[1:]
		for _, to := range next[at] {
			n := tree.graph.Nodes[to]
			if seen[to] || n.Name == name {
				continue
			}
			seen[to] = true
			pending = append(pending, to)
			if n.Name != "" {
				out = append(out, n.Name+"@"+n.Version)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// resolved maps each requirement of a manifest or of a package apart from the named one to the
// versions it resolves to, as "from > name". Requirements of the named package itself are left
// out: an action on it moves them.
func (tree pnpmTree) resolved(name string) map[string][]string {
	apart := map[string]bool{}
	for _, pair := range tree.apart(name) {
		apart[pair] = true
	}
	out := map[string][]string{}
	for _, e := range tree.graph.Edges {
		to := tree.graph.Nodes[e.To]
		if to.Name == "" || to.Name == name {
			continue
		}
		from := e.Manifest
		if e.From != "" {
			n := tree.graph.Nodes[e.From]
			if from = n.Name + "@" + n.Version; n.Name == "" || !apart[from] {
				continue
			}
		}
		key := from + " > " + e.Name
		if pair := to.Name + "@" + to.Version; !slices.Contains(out[key], pair) {
			out[key] = append(out[key], pair)
			slices.Sort(out[key])
		}
	}
	return out
}

// below lists the name@version pairs the lock graph reaches from a release.
func (tree pnpmTree) below(name, version string) map[string]bool {
	next := map[string][]string{}
	for _, e := range tree.graph.Edges {
		if e.From != "" && e.To != "" {
			next[e.From] = append(next[e.From], e.To)
		}
	}
	var pending []string
	for location, n := range tree.graph.Nodes {
		if n.Name == name && n.Version == version {
			pending = append(pending, next[location]...)
		}
	}
	out, seen := map[string]bool{}, map[string]bool{}
	for len(pending) > 0 {
		at := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if !seen[at] {
			seen[at] = true
			out[tree.graph.Nodes[at].Name+"@"+tree.graph.Nodes[at].Version] = true
			pending = append(pending, next[at]...)
		}
	}
	return out
}

// declared is the range a manifest declares for a name, in every section that has it.
func (tree pnpmTree) declared(t *testing.T, manifest, name string) map[string]string {
	t.Helper()
	var sections map[string]json.RawMessage
	if err := json.Unmarshal(tree.files[manifest], &sections); err != nil {
		t.Fatalf("%s: %v", manifest, err)
	}
	out := map[string]string{}
	for _, section := range []string{"dependencies", "devDependencies", "optionalDependencies", "peerDependencies"} {
		var entries map[string]string
		if json.Unmarshal(sections[section], &entries) == nil {
			if value, ok := entries[name]; ok {
				out[section] = value
			}
		}
	}
	return out
}

// withoutLine is a manifest with one name taken out of the sections a command may edit, in
// canonical JSON, so two manifests that differ only there compare equal.
func withoutLine(t *testing.T, manifest []byte, name string, sections ...string) string {
	t.Helper()
	var all map[string]any
	if err := json.Unmarshal(manifest, &all); err != nil {
		t.Fatal(err)
	}
	for _, section := range sections {
		if entries, ok := all[section].(map[string]any); ok {
			delete(entries, name)
		}
	}
	// pnpm 11 deletes an empty dependency section of a manifest it edits.
	for _, section := range []string{"dependencies", "devDependencies", "optionalDependencies", "peerDependencies"} {
		if entries, ok := all[section].(map[string]any); ok && len(entries) == 0 {
			delete(all, section)
		}
	}
	out, _ := json.Marshal(all)
	return string(out)
}

// locked is the package and version an importer locks for a declared name, as package@version.
func (tree pnpmTree) locked(manifest, name string) string {
	for _, e := range tree.graph.Edges {
		if n := tree.graph.Nodes[e.To]; e.From == "" && e.Manifest == manifest && e.Name == name && n.Name != "" {
			return n.Name + "@" + n.Version
		}
	}
	return ""
}

// declaring lists the manifests that declare the lockfile location a manifest's declaration
// resolves to.
func (tree pnpmTree) declaring(manifest, name string) []string {
	location := ""
	for _, e := range tree.graph.Edges {
		if e.From == "" && e.Manifest == manifest && e.Name == name {
			location = e.To
		}
	}
	var out []string
	for _, e := range tree.graph.Edges {
		if e.From == "" && e.To == location && location != "" && !slices.Contains(out, e.Manifest) {
			out = append(out, e.Manifest)
		}
	}
	return out
}

// lockedPackage is the package an importer locks for a declared name: another one for an alias.
func (tree pnpmTree) lockedPackage(manifest, name string) string {
	locked := tree.locked(manifest, name)
	if i := strings.LastIndex(locked, "@"); i > 0 {
		return locked[:i]
	}
	return name
}

type pnpmRun struct {
	t        *testing.T
	env      []string
	registry *registrystub.Registry
	major    int
	version  string
}

func (r pnpmRun) command(dir, line string) (string, bool) {
	cmd := exec.Command("sh", "-c", line)
	cmd.Dir, cmd.Env = dir, r.env
	output, err := cmd.CombinedOutput()
	return string(output), err == nil
}

func (r pnpmRun) must(dir, line string) string {
	r.t.Helper()
	output, ok := r.command(dir, line)
	if !ok {
		r.t.Fatalf("%q failed: %s", line, pnpmErrors(output))
	}
	return output
}

var pnpmErrorCode = regexp.MustCompile(`ERR_PNPM_[A-Z_]+`)

// pnpmErrors keeps only the error codes of a tool's output.
func pnpmErrors(output string) string {
	codes := pnpmErrorCode.FindAllString(output, -1)
	slices.Sort(codes)
	return strings.Join(slices.Compact(codes), " ")
}

// TestPNPMCommandsIntegration runs every shape with the pnpm that is first in PATH.
func TestPNPMCommandsIntegration(t *testing.T) {
	serial(t)
	probe := registrystub.New(t)
	cmd := exec.Command("pnpm", "--version")
	cmd.Env = registrystub.Isolated(t, t.TempDir(), probe)
	output, err := cmd.Output()
	if err != nil {
		t.Skip("pnpm is not installed")
	}
	version := strings.TrimSpace(string(output))
	major := 0
	fmt.Sscanf(version, "%d.", &major)
	if major != 11 && major != 12 {
		t.Skipf("pnpm %s is not a version the commands are for", version)
	}
	t.Logf("pnpm %s", version)
	for _, shape := range slices.Concat(pnpmShapes(), trialShapes(t), randomShapes(t)) {
		t.Run(shape.name, func(t *testing.T) {
			registry := registrystub.New(t)
			run := pnpmRun{t: t, env: registrystub.Isolated(t, t.TempDir(), registry), registry: registry, major: major, version: version}
			if shape.age {
				// pnpm's own minimum release age stays on.
				run.env = slices.DeleteFunc(run.env, func(v string) bool { return strings.Contains(v, "minimum_release_age") })
			}
			if shape.pin {
				// pnpm resolves its own pinned version from the registry before anything else.
				run.env = slices.DeleteFunc(run.env, func(v string) bool { return strings.Contains(v, "manage_package_manager_versions") })
				registry.Publish("pnpm", registrystub.Release{Version: version})
				registry.Publish("@pnpm/exe", registrystub.Release{Version: version})
			}
			run.shape(shape)
		})
	}
}

func (r pnpmRun) shape(shape pnpmShape) {
	t := r.t
	publish := func(releases map[string][]registrystub.Release) {
		for name, list := range releases {
			r.registry.Publish(name, list...)
		}
	}
	// Phase one: the first releases only, installed by the real pnpm.
	publish(shape.first)
	project := filepath.Join(t.TempDir(), "zz-app")
	for name, data := range shape.files {
		data = strings.NewReplacer("{pnpm}", r.version, "{registry}", r.registry.URL()+"/").Replace(data)
		put(t, filepath.Join(project, filepath.FromSlash(name)), []byte(data))
	}
	// Some lockfiles have a history: more releases appear, and commands change the project. A
	// random shape that pnpm cannot install proves nothing and is skipped.
	for i, line := range append([]string{"pnpm install --ignore-scripts --no-frozen-lockfile"}, shape.steps...) {
		if i == 1 {
			publish(shape.mid)
		}
		if output, ok := r.command(project, line); !ok && shape.trial {
			t.Skipf("%q failed: %s", line, pnpmErrors(output))
		} else if !ok {
			t.Fatalf("%q failed: %s", line, pnpmErrors(output))
		}
	}
	if len(shape.steps) == 0 {
		publish(shape.mid)
	}
	// Phase two: newer releases appear, and some locked versions get an advisory.
	publish(shape.later)
	for name, vulnerable := range shape.advise {
		r.registry.Advise(name, vulnerable)
	}
	evidence := t.TempDir()
	for pass, flag := range map[string]string{"all": "", "prod": " --prod"} {
		report, _ := r.command(project, "pnpm audit --json"+flag)
		put(t, filepath.Join(evidence, pass+".json"), []byte(report))
	}
	// Files changed or added after the install and the audit: a manifest that drifts from the
	// lockfile, or a workspace file in the folder above the project.
	for name, data := range shape.edit {
		put(t, filepath.Join(project, filepath.FromSlash(name)), []byte(data))
	}
	before := readPNPMTree(t, project)
	settled := r.settled(before)
	records := r.plan(project, evidence, shape)
	byID := map[string]pnpmRecord{}
	for _, rec := range records {
		byID[rec.ID] = rec
	}
	got := map[string]string{}
	var commanded []pnpmRecord
	for _, rec := range records {
		if rec.Action == nil || rec.Kind != "dependency" && rec.Kind != "package" && rec.Kind != "set" {
			continue
		}
		key := rec.Kind + " " + rec.Name
		if rec.Kind == "dependency" && rec.Project.Manifest != "package.json" {
			key += " in " + path.Dir(rec.Project.Manifest)
		}
		if rec.Kind == "set" {
			key = "set " + rec.Action.Class
		}
		if rec.Kind == "package" && rec.Package != nil {
			key += rec.Package.Name
		}
		// A row that installs a target names every manifest that declares its copy: pnpm keeps
		// the copy of one that is not edited.
		if rec.Kind == "dependency" && rec.Action.Target != "" {
			named := []string{rec.Project.Manifest}
			for _, id := range rec.Action.Edits {
				named = append(named, byID[id].Project.Manifest)
			}
			for _, manifest := range before.declaring(rec.Project.Manifest, rec.Name) {
				if !slices.Contains(named, manifest) && rec.Action.EditsMore == 0 {
					t.Errorf("%s: %s declares the copy and the row does not name it", key, manifest)
				}
			}
		}
		switch {
		case len(rec.Action.Commands) > 0:
			if !settled {
				t.Errorf("%s: a command for a project whose lockfile a plain install changes", key)
			}
			got[key] = strings.Join(rec.Action.Commands, " && ")
			commanded = append(commanded, rec)
			for _, installed := range []bool{false, true} {
				r.apply(before, rec, byID, installed)
			}
		case rec.Action.CommandReason == "":
			t.Errorf("%s: no command and no reason", key)
		default:
			got[key] = rec.Action.CommandReason
		}
		// A removal's row also prints the upgrade it replaces. That one claims no copy.
		if rec.Fallback != nil && len(rec.Fallback.Commands) > 0 {
			fallback := rec
			fallback.Action, fallback.Clears = rec.Fallback, nil
			got["fallback of "+key] = strings.Join(rec.Fallback.Commands, " && ")
			for _, installed := range []bool{false, true} {
				r.apply(before, fallback, byID, installed)
			}
		}
	}
	if len(commanded) > 1 {
		r.sequence(before, commanded, byID, false)
		r.sequence(before, commanded, byID, true)
	}
	want := shape.want
	for _, key := range slices.Sorted(maps.Keys(got)) {
		t.Logf("pnpm %d %s: %s: %s", r.major, shape.name, key, got[key])
	}
	if !shape.trial && len(got) == 0 {
		t.Errorf("the plan has no action row")
	}
	if !shape.trial && !maps.Equal(got, want) {
		t.Errorf("pnpm %d rows:\n got %v\nwant %v", r.major, got, want)
	}
	if n := r.registry.Foreign(); n > 0 {
		t.Fatalf("%d requests reached an address other than the stub", n)
	}
}

// plan runs audit ingest on the project with the saved pnpm reports. Candidate evaluation reads
// the stub's package documents through the registry transport.
func (r pnpmRun) plan(project, evidence string, shape pnpmShape) []pnpmRecord {
	t := r.t
	run := shape.run
	env := testEnv()
	if shape.age {
		// The stub's recent releases are recent by the real clock.
		env.Now = time.Now
	}
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		response, err := http.Get(r.registry.URL() + req.URL.EscapedPath())
		if err != nil {
			return nil, err
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err != nil {
			return nil, err
		}
		body = bytes.ReplaceAll(body, []byte(r.registry.URL()), []byte("https://registry.npmjs.org"))
		return &http.Response{StatusCode: response.StatusCode, Body: io.NopCloser(bytes.NewReader(body))}, nil
	})
	out := filepath.Join(t.TempDir(), "out")
	args := []string{"ingest", "--tool-version", "pnpm=" + r.version, "--pnpm-all", filepath.Join(evidence, "all.json"), "--pnpm-prod", filepath.Join(evidence, "prod.json")}
	if run {
		// audit run starts the real pnpm itself, in the isolated environment, and scans usage.
		env.vars = sysenv.Of(r.env)
		args = []string{"run"}
	}
	args = append(args, "--target", project, "--out", out, "--sources", "osv", "--remediation-facts")
	if !shape.age {
		args = append(args, "--min-release-age=0")
	}
	// Exit 3 is a run that could not assess every project: a folder dependency is one without a lockfile.
	if result := invoke(env, args...); result.code != exitOK && result.code != exitNotClean {
		t.Fatalf("audit %s: exit %d", args[0], result.code)
	}
	var records []pnpmRecord
	// The affected copies, which a row's clears names by ID, are in the companion file.
	for _, project := range readRecommendationCompanion(t, out).Projects {
		for _, c := range project.Copies {
			records = append(records, pnpmRecord{Kind: "copy", ID: c.ID, Name: c.Name, Version: c.Version, Location: c.Location})
		}
	}
	for _, line := range bytes.Split(get(t, filepath.Join(out, dependenciesName)), []byte("\n")) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var rec pnpmRecord
		if err := json.Unmarshal(line, &rec); err != nil {
			t.Fatal(err)
		}
		records = append(records, rec)
		if os.Getenv("ZAZZLES_PNPM_CHECK_RECORDS") != "" && rec.Kind != "header" {
			t.Logf("%s", line)
		}
	}
	return records
}

// settled reports whether a plain install leaves the project as it is. One that does not is not
// in step with its own files, and no command for it can change only what its row names.
func (r pnpmRun) settled(before pnpmTree) bool {
	dir := filepath.Join(r.t.TempDir(), "zz-app")
	before.write(r.t, dir)
	if _, ok := r.command(dir, "pnpm install --ignore-scripts --no-frozen-lockfile"); !ok {
		return false
	}
	after := readPNPMTree(r.t, dir)
	return maps.EqualFunc(before.files, after.files, bytes.Equal)
}

// apply runs a row's commands on a copy of the project, with or without an installed
// node_modules, and compares the result with what the row says.
func (r pnpmRun) apply(before pnpmTree, rec pnpmRecord, byID map[string]pnpmRecord, installed bool) {
	t := r.t
	dir := filepath.Join(t.TempDir(), "zz-app")
	before.write(t, dir)
	if installed {
		r.must(dir, "pnpm install --frozen-lockfile --ignore-scripts")
	}
	r.step(fmt.Sprintf("%s %s (node_modules %v)", rec.Kind, rec.Name, installed), dir, before, rec, byID)
}

// sequence runs the commands of every row that has one on one copy of the project, in the plan's
// order or in the opposite one, and compares each step with what its row says. The opposite order
// stands for a plan whose rows sort the other way: a command must not depend on which row ran
// first.
func (r pnpmRun) sequence(before pnpmTree, rows []pnpmRecord, byID map[string]pnpmRecord, reverse bool) {
	t := r.t
	dir := filepath.Join(t.TempDir(), "zz-app")
	before.write(t, dir)
	r.must(dir, "pnpm install --frozen-lockfile --ignore-scripts")
	slices.SortFunc(rows, func(x, y pnpmRecord) int { return x.Order - y.Order })
	order := "in the plan's order"
	if reverse {
		order = "in the opposite order"
		slices.Reverse(rows)
	}
	for _, rec := range rows {
		before = r.step(fmt.Sprintf("%s, %s %s", order, rec.Kind, rec.Name), dir, before, rec, byID)
	}
}

// step runs one row's commands in a project directory and compares the tree before and after
// with what the row says. It returns the tree after.
func (r pnpmRun) step(label, dir string, before pnpmTree, rec pnpmRecord, byID map[string]pnpmRecord) pnpmTree {
	t := r.t
	for _, line := range rec.Action.Commands {
		if output, ok := r.command(filepath.Join(dir, filepath.FromSlash(rec.Action.Cwd)), line); !ok {
			t.Errorf("%s: %q failed: %s", label, line, pnpmErrors(output))
			return before
		}
	}
	after := readPNPMTree(t, dir)
	if _, err := os.Stat(filepath.Join(dir, "zz-script-ran")); err == nil {
		t.Errorf("%s: a package script ran", label)
	}
	// The manifests the row names: its own and those of the declarations it also edits.
	named := map[string]string{rec.Project.Manifest: rec.DeclaredIn}
	for _, id := range rec.Action.Edits {
		named[byID[id].Project.Manifest] = byID[id].DeclaredIn
	}
	if rec.Kind != "dependency" {
		named = map[string]string{}
	}
	for name := range before.files {
		if name == "pnpm-lock.yaml" {
			continue
		}
		section, edited := named[name]
		switch {
		case !edited && !bytes.Equal(before.files[name], after.files[name]):
			t.Errorf("%s: %s changed and the row does not name it", label, name)
		case edited && withoutLine(t, before.files[name], rec.Name, section) != withoutLine(t, after.files[name], rec.Name, section):
			t.Errorf("%s: %s changed outside %s of %s", label, name, rec.Name, section)
		}
	}
	for name := range after.files {
		if _, ok := before.files[name]; !ok {
			t.Errorf("%s: %s was created", label, name)
		}
	}
	for manifest, section := range named {
		declared, locked := after.declared(t, manifest, rec.Name), after.locked(manifest, rec.Name)
		if rec.Action.Class == "remove-unused" {
			if len(declared) > 0 || locked != "" {
				t.Errorf("%s: %s still declares %v or locks %q", label, manifest, declared, locked)
			}
			continue
		}
		if _, ok := declared[section]; !ok || len(declared) != len(before.declared(t, manifest, rec.Name)) {
			t.Errorf("%s: %s declares %v, want one entry in %s", label, manifest, declared, section)
		}
		delete(declared, "peerDependencies")
		if len(declared) != 1 {
			t.Errorf("%s: %s declares %s in %d sections and the row names one", label, manifest, rec.Name, len(declared))
		}
		if want := before.lockedPackage(manifest, rec.Name) + "@" + rec.Action.Target; locked != want {
			t.Errorf("%s: %s locks %q, the row says %s", label, manifest, locked, want)
		}
	}
	// Every copy the row counts as cleared is gone. A copy is one lockfile location, and its
	// name changes with its peers, so the locations of its name and version are counted: after
	// the command there are at least as many fewer as the row counts.
	versions := after.versions()
	cleared, count := map[string]bool{}, map[string]int{}
	if rec.Clears != nil {
		for _, id := range rec.Clears.Refs {
			c := byID[id]
			cleared[c.Name+"@"+c.Version] = true
			count[c.Name+"@"+c.Version]++
			if _, still := after.graph.Nodes[c.Location]; c.Name == "" || still {
				t.Errorf("%s: the row counts %s as cleared and the lockfile still has it", label, c.Location)
			}
		}
		was, is := before.copies(), after.copies()
		for pair, n := range count {
			if is[pair] > was[pair]-n {
				t.Errorf("%s: the row counts %d of %d copies of %s as cleared and the lockfile has %d", label, n, was[pair], pair, is[pair])
			}
		}
		if rec.Clears.Copies != len(rec.Clears.Refs) {
			t.Errorf("%s: %d cleared copies, %d listed", label, rec.Clears.Copies, len(rec.Clears.Refs))
		}
	}
	// No other version of the row's package moved: only the installed one may go, and only the
	// target may come.
	// A version the target release itself requires of its own package is the target's business.
	below := after.below(rec.Name, rec.Action.Target)
	own := func(list []string) []string {
		return slices.DeleteFunc(slices.Clone(list), func(v string) bool {
			return v == rec.Installed || v == rec.Action.Target || cleared[rec.Name+"@"+v] || below[rec.Name+"@"+v]
		})
	}
	if was, is := own(before.versions()[rec.Name]), own(versions[rec.Name]); rec.Kind == "dependency" && !slices.Equal(was, is) {
		t.Errorf("%s: other versions of %s moved: %v before, %v after", label, rec.Name, was, is)
	}
	// Nothing outside the row's own package and its subtree moved.
	was, is := before.apart(rec.Name), after.apart(rec.Name)
	was = slices.DeleteFunc(was, func(pair string) bool { return cleared[pair] && !slices.Contains(is, pair) })
	if !slices.Equal(was, is) {
		t.Errorf("%s: packages apart from %s moved:\n before %v\n after  %v", label, rec.Name, was, is)
		if os.Getenv("ZAZZLES_PNPM_CHECK_RECORDS") != "" {
			t.Logf("before:\n%s\nafter:\n%s", before.files["pnpm-lock.yaml"], after.files["pnpm-lock.yaml"])
		}
	}
	// No requirement of a package apart from the row's resolves to another version than before.
	wasTo, isTo := before.resolved(rec.Name), after.resolved(rec.Name)
	for requirement, to := range wasTo {
		now, still := isTo[requirement]
		to = slices.DeleteFunc(to, func(pair string) bool { return cleared[pair] })
		if still && len(to) > 0 && !slices.Equal(to, now) {
			t.Errorf("%s: %s resolved to %v and now to %v", label, requirement, to, now)
		}
	}
	fresh := filepath.Join(t.TempDir(), "zz-app")
	after.write(t, fresh)
	if output, ok := r.command(fresh, "pnpm install --frozen-lockfile --ignore-scripts"); !ok {
		t.Errorf("%s: a frozen install refuses the result: %s", label, pnpmErrors(output))
	}
	return after
}
