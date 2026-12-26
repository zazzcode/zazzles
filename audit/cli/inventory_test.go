package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/yarn"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

const (
	inventoryBundle = "../testdata/maven/inventory-bundle"
	inventoryFile   = "raw/projects/1/inventory.json"
)

// inventoryCopy is a copy of the saved Maven run in which a test changes one thing.
type inventoryCopy struct {
	t   *testing.T
	dir string
}

func copyInventoryBundle(t *testing.T) inventoryCopy {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "saved")
	copyTree(t, inventoryBundle, dir)
	return inventoryCopy{t, dir}
}

func (c inventoryCopy) file(name string) string {
	return filepath.Join(c.dir, filepath.FromSlash(name))
}

// entry changes the project of raw/run.json.
func (c inventoryCopy) entry(change func(e *projectRun)) {
	c.t.Helper()
	m, err := readManifest(get(c.t, c.file("raw/run.json")))
	if err != nil {
		c.t.Fatal(err)
	}
	change(&m.Projects[0])
	data, err := json.Marshal(m)
	if err != nil {
		c.t.Fatal(err)
	}
	put(c.t, c.file("raw/run.json"), data)
}

// text replaces a text of the inventory and records the new digest, so that only the content is wrong.
func (c inventoryCopy) text(old, replacement string) {
	c.t.Helper()
	before := string(get(c.t, c.file(inventoryFile)))
	if strings.Count(before, old) == 0 {
		c.t.Fatalf("the inventory does not hold %q", old)
	}
	data := []byte(strings.Replace(before, old, replacement, 1))
	put(c.t, c.file(inventoryFile), data)
	c.entry(func(e *projectRun) { e.Inventory.SHA256 = digest(data) })
}

// read opens the copy with the reader of a replay and with the reader of a query.
func (c inventoryCopy) read() (replay, query bundle, replayErr, queryErr error) {
	replay, replayErr = readBundle(c.file("raw"))
	q, queryErr := openQuery(c.dir)
	if queryErr != nil {
		return replay, query, replayErr, queryErr
	}
	defer q.close()
	query, queryErr = q.rawBundle(false)
	return replay, query, replayErr, queryErr
}

func notRead(e *projectRun) {
	notScanned(e)
	e.Inventory = nil
}

func notScanned(e *projectRun) {
	e.Passes, e.Project.Inputs = []passRun{}, []model.Input{}
	e.Project.Status, e.Project.Reason = "failed", "stopped"
	e.Outcome, e.OutcomeReason = "failed", "stopped"
}

// withSources declares saved files that the pass used, each with the same path.
func withSources(file string, names ...string) func(*projectRun) {
	return func(e *projectRun) {
		for _, name := range names {
			e.Sources = append(e.Sources, pythonSource{name, model.Input{Path: file, SHA256: strings.Repeat("0", 64), Scope: "source"}})
		}
	}
}

// Both readers hold the saved configuration of the scanner, and refuse one that was changed.
func TestInventoryScannerConfig(t *testing.T) {
	parallel(t)
	const file = "raw/projects/1/source-1"
	c := copyInventoryBundle(t)
	put(t, c.file(file), []byte("# none\n"))
	c.entry(func(e *projectRun) {
		withSources(file, scannerConfig)(e)
		e.Sources[0].Raw.SHA256 = digest([]byte("# none\n"))
	})
	replay, query, replayErr, queryErr := c.read()
	if replayErr != nil || queryErr != nil || string(replay.Raw[file]) != "# none\n" || string(query.Raw[file]) != "# none\n" {
		t.Fatalf("replay reader: %v, query reader: %v", replayErr, queryErr)
	}
	put(t, c.file(file), []byte("# other\n"))
	_, _, replayErr, queryErr = c.read()
	if replayErr == nil || !strings.Contains(replayErr.Error(), "digest mismatch") || queryErr == nil || !strings.Contains(queryErr.Error(), file) {
		t.Errorf("a changed file: replay reader: %v, query reader: %v", replayErr, queryErr)
	}
}

func TestInventoryReferenceValidation(t *testing.T) {
	parallel(t)
	t.Run("the fixture", func(t *testing.T) {
		c := copyInventoryBundle(t)
		if mode, err := schema.ValidateBundle(c.dir, recommendationEvaluator); err != nil || mode != schema.Current {
			t.Fatalf("CheckBundle: %s %v", mode, err)
		}
		replay, query, replayErr, queryErr := c.read()
		if replayErr != nil || queryErr != nil {
			t.Fatalf("replay reader: %v, query reader: %v", replayErr, queryErr)
		}
		want := string(get(t, c.file(inventoryFile)))
		if string(replay.Raw[inventoryFile]) != want || string(query.Raw[inventoryFile]) != want {
			t.Error("a reader does not hold the bytes of the inventory")
		}
	})
	for name, state := range map[string]func(*projectRun){
		"scanned":                func(*projectRun) {},
		"read, not scanned":      notScanned,
		"not read":               notRead,
		"not read, without tool": func(e *projectRun) { notRead(e); e.Project.Tool = model.Tool{} },
	} {
		t.Run("state: "+name, func(t *testing.T) {
			c := copyInventoryBundle(t)
			c.entry(state)
			if _, _, replayErr, queryErr := c.read(); replayErr != nil || queryErr != nil {
				t.Errorf("replay reader: %v, query reader: %v", replayErr, queryErr)
			}
		})
	}

	entry := func(change func(*projectRun)) func(inventoryCopy) {
		return func(c inventoryCopy) { c.entry(change) }
	}
	for _, tc := range []struct {
		name   string
		change func(inventoryCopy)
		// manifest is set when raw/run.json alone shows the problem. A query names that file.
		manifest bool
		reason   string
	}{
		{"no file", func(c inventoryCopy) {
			if err := os.Remove(c.file(inventoryFile)); err != nil {
				c.t.Fatal(err)
			}
		}, false, "unreadable or symlinked evidence"},
		{"another digest", func(c inventoryCopy) {
			put(c.t, c.file(inventoryFile), append(get(c.t, c.file(inventoryFile)), ' '))
		}, false, "digest mismatch"},
		{"over the limit", func(c inventoryCopy) {
			if err := os.Truncate(c.file(inventoryFile), schema.InventoryLimit+1); err != nil {
				c.t.Fatal(err)
			}
		}, false, "within its size limit"},
		{"unknown field", func(c inventoryCopy) { c.text(`"level":`, `"source": "x", "level":`) }, false, "unknown object member name"},
		{"edge to a package that is not listed", func(c inventoryCopy) {
			c.text(`"to": "org.example:zz-core@1.4.0"`, `"to": "org.example:zz-core@1.4.1"`)
		}, false, "names a package that is not listed"},
		{"modules out of order", func(c inventoryCopy) {
			c.text(`"path": "app"`, `"path": "zz-app"`)
			c.entry(func(e *projectRun) { e.Project.Workspaces = []string{".", "zz-app", "lib"} })
		}, false, "is out of order or repeated"},
		{"path that leaves the target", func(c inventoryCopy) { c.text(`"manifest": "app/pom.xml"`, `"manifest": "../pom.xml"`) }, false, "is not a clean path of a file inside the target"},
		{"modules differ from the workspaces", entry(func(e *projectRun) { e.Project.Workspaces = []string{".", "app"} }), false, "the modules differ"},
		{"modules in another order than the workspaces", entry(func(e *projectRun) { e.Project.Workspaces = []string{".", "lib", "app"} }), false, "the modules differ"},
		{"lock evidence too", entry(func(e *projectRun) {
			e.Lock = &model.Input{Path: "raw/projects/1/pom.xml", SHA256: strings.Repeat("0", 64), Scope: "lockfile"}
		}), true, "has no lockfile"},
		{"a lockfile name on the project", entry(func(e *projectRun) { e.Project.Lockfile = &model.File{Path: "pom.xml"} }), true, "has no lockfile"},
		{"a pass with a lockfile name", entry(func(e *projectRun) {
			e.Passes[0].Input.Path = "raw/projects/1/gradle.lockfile"
			e.Project.Inputs[0] = e.Passes[0].Input
		}), true, "not the one pass of all scopes"},
		{"a pass without an inventory", entry(func(e *projectRun) { e.Inventory = nil }), true, "a pass has no inventory"},
		{"two passes", entry(func(e *projectRun) {
			e.Passes = append(e.Passes, e.Passes[0])
			e.Project.Inputs = append(e.Project.Inputs, e.Project.Inputs[0])
		}), true, "more than one pass"},
		{"a pass of another scope", entry(func(e *projectRun) {
			e.Passes[0].Scope, e.Passes[0].Input.Scope = "prod", "prod"
			e.Project.Inputs[0] = e.Passes[0].Input
		}), true, "not the one pass of all scopes"},
		{"inputs that differ from the passes", entry(func(e *projectRun) { e.Project.Inputs = []model.Input{} }), true, "the inputs differ from the passes"},
		{"another path of the inventory", entry(func(e *projectRun) { e.Inventory.Path = "raw/projects/2/inventory.json" }), true, "another path, role or digest form"},
		{"another role of the inventory", entry(func(e *projectRun) { e.Inventory.Scope = "lockfile" }), true, "another path, role or digest form"},
		{"another tool", entry(func(e *projectRun) { e.Project.Tool.Name = "npm" }), true, "names no tool that reads an inventory"},
		{"a workspace outside the project", entry(func(e *projectRun) { notRead(e); e.Project.Workspaces = []string{".", "../out"} }), true, "a workspace is not a path inside the project"},
		{"read, not scanned, without a status", entry(func(e *projectRun) { notScanned(e); e.Project.Status, e.Project.Reason = "", "" }), true, "no status that says why"},
		{"not read, without a status", entry(func(e *projectRun) { notRead(e); e.Project.Status, e.Project.Reason = "", "" }), true, "no status that says why"},
		{"evidence of another ecosystem", entry(func(e *projectRun) {
			e.YarnDeclarations = &model.Input{Path: "raw/projects/1/yarn-declarations.json", SHA256: strings.Repeat("0", 64), Scope: "declarations"}
		}), true, "evidence of another ecosystem"},
		{"a saved error output", entry(func(e *projectRun) {
			e.Passes[0].Stderr = &model.Input{Path: "raw/projects/1/osv-scanner-all.stderr", SHA256: strings.Repeat("0", 64), Scope: "stderr"}
		}), true, "saved error output"},
		{"a supplied pass in a run", entry(func(e *projectRun) { e.Passes[0].Exit = externalExit }), true, "the pass was supplied"},
		{"a source with another name", entry(withSources("raw/projects/1/source-1", "settings.xml")), true, "not the one osv-scanner.toml"},
		{"a source with another path", entry(withSources("raw/projects/1/config", scannerConfig)), true, "not the one osv-scanner.toml"},
		{"two sources", entry(withSources("raw/projects/1/source-1", scannerConfig, scannerConfig)), true, "not the one osv-scanner.toml"},
		{"a source without a pass", entry(func(e *projectRun) {
			notScanned(e)
			withSources("raw/projects/1/source-1", scannerConfig)(e)
		}), true, "not the one osv-scanner.toml"},
		{"a path in the reason of the pass", entry(func(e *projectRun) { e.Passes[0].Reason = "cannot open /home/me/repo" }), true, "holds a path of the machine"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := copyInventoryBundle(t)
			tc.change(c)
			_, _, replayErr, queryErr := c.read()
			if replayErr == nil || !strings.Contains(replayErr.Error(), inventoryFile) || !strings.Contains(replayErr.Error(), tc.reason) {
				t.Errorf("replay reader: %v, want %q", replayErr, tc.reason)
			}
			named := inventoryFile
			if tc.manifest {
				named = "raw/run.json"
			}
			if queryErr == nil || !strings.Contains(queryErr.Error(), named) {
				t.Errorf("query reader: %v", queryErr)
			}
		})
	}
}

// A project of any other ecosystem is accepted without an inventory and refused with one.
func TestInventoryOnlyForInventoryEcosystems(t *testing.T) {
	m, err := readManifest(get(t, filepath.Join(inventoryBundle, "raw", "run.json")))
	if err != nil {
		t.Fatal(err)
	}
	reference := m.Projects[0].Inventory
	for _, row := range model.Ecosystems() {
		if row.Inventory {
			continue
		}
		t.Run(row.Name, func(t *testing.T) {
			e := m.Projects[0]
			notRead(&e)
			e.Project.Ecosystem, e.Project.Tool = row.Name, model.Tool{}
			if len(row.Tools) > 0 {
				e.Project.Tool.Name = row.Tools[0]
			}
			switch row.Name {
			case model.EcosystemYarn:
				e.Project.ScopeRule = yarn.ScopeRule
			case "python":
				e.Project.ScopeRule = "requirements"
			}
			saved := m
			saved.Projects = []projectRun{e}
			if err := (bundle{Manifest: saved}).validateManifest(); err != nil {
				t.Fatalf("without an inventory: %v", err)
			}
			withSources("raw/projects/1/source-1", scannerConfig)(&saved.Projects[0])
			if err := (bundle{Manifest: saved}).validateManifest(); err == nil {
				t.Error("a source of the pass over an inventory is accepted")
			}
			saved.Projects[0].Sources, saved.Projects[0].Inventory = nil, reference
			if err := (bundle{Manifest: saved}).validateManifest(); err == nil || !strings.Contains(err.Error(), inventoryFile) {
				t.Errorf("with an inventory: %v", err)
			}
		})
	}
	// A complete saved npm run is refused too.
	dir := filepath.Join(t.TempDir(), "saved")
	copyTree(t, "../testdata/recommendations/bundle", dir)
	copyTree(t, filepath.Join(inventoryBundle, "raw", "projects"), filepath.Join(dir, "raw", "projects"))
	c := inventoryCopy{t, dir}
	if _, err := readBundle(c.file("raw")); err != nil {
		t.Fatal(err)
	}
	c.entry(func(e *projectRun) { e.Inventory = reference })
	if _, _, replayErr, queryErr := c.read(); replayErr == nil || queryErr == nil {
		t.Errorf("replay reader: %v, query reader: %v", replayErr, queryErr)
	}
}

func TestInventoryFixtureMatchesSchema(t *testing.T) {
	for name, file := range map[string]string{schema.Run: "raw/run.json", schema.Inventory: inventoryFile} {
		if err := schema.Validate(name, get(t, filepath.Join(inventoryBundle, file)), schema.Current); err != nil {
			t.Errorf("%s: %v", file, err)
		}
	}
	// The schema is closed as the Go reader is.
	c := copyInventoryBundle(t)
	c.text(`"dev":`, `"optional": true, "dev":`)
	if _, err := schema.ValidateBundle(c.dir, recommendationEvaluator); err == nil || !strings.Contains(err.Error(), inventoryFile) {
		t.Errorf("CheckBundle accepted an unknown field: %v", err)
	}
}

// audit query validate refuses an inventory that fits its schema and was changed after the run, or that
// breaks a rule which the schema cannot hold. The Agent runs this command before it reads a saved run.
func TestQueryValidateChecksInventory(t *testing.T) {
	parallel(t)
	expect(t, 0, testEnv(), "query", "validate", "--bundle", inventoryBundle)
	base, other := `{"path": "parent/base.xml", "sha256": "`+strings.Repeat("a", 64)+`"}`, `{"path": "bom.xml", "sha256": "`+strings.Repeat("b", 64)+`"}`
	with := copyInventoryBundle(t)
	passed := `"passed": [{"path": "base/pom.xml", "sha256": "` + strings.Repeat("c", 64) + `", "reason": "it is another project"}, {"path": "up/pom.xml", "reason": "no file is there"}], `
	with.text(`"limits": [`, `"files": [`+other+", "+base+`], `+passed+`"limits": [`)
	expect(t, 0, testEnv(), "query", "validate", "--bundle", with.dir)
	if _, _, replayErr, queryErr := with.read(); replayErr != nil || queryErr != nil {
		t.Errorf("with files of the target and passed places: replay reader: %v, query reader: %v", replayErr, queryErr)
	}
	for _, tc := range []struct {
		name, reason string
		change       func(inventoryCopy)
	}{
		{"changed after the run", "does not match the digest", func(c inventoryCopy) {
			data := strings.Replace(string(get(c.t, c.file(inventoryFile))), `"version": "3.1.0"`, `"version": "3.1.1"`, 1)
			put(c.t, c.file(inventoryFile), []byte(strings.ReplaceAll(data, "zz-web@3.1.0", "zz-web@3.1.1")))
		}},
		{"an edge to a package that is not listed", "names a package that is not listed", func(c inventoryCopy) {
			c.text(`"to": "org.example:zz-core@1.4.0"`, `"to": "org.example:zz-core@1.4.1"`)
		}},
		{"files out of order", "is out of order or repeated", func(c inventoryCopy) {
			c.text(`"limits": [`, `"files": [`+base+", "+other+`], "limits": [`)
		}},
		{"a passed place that was used", "is also a file that was used", func(c inventoryCopy) {
			c.text(`"limits": [`, `"files": [`+base+`], "passed": [{"path": "parent/base.xml", "reason": "no file is there"}], "limits": [`)
		}},
		{"other modules than the workspaces", "the modules differ", func(c inventoryCopy) {
			c.entry(func(e *projectRun) { e.Project.Workspaces = []string{".", "app"} })
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := copyInventoryBundle(t)
			tc.change(c)
			got := expect(t, exitNotClean, testEnv(), "query", "validate", "--bundle", c.dir)
			lines := strings.Split(got.stdout+got.stderr, "\n")
			if !slices.ContainsFunc(lines, func(l string) bool {
				return strings.Contains(l, inventoryFile) && strings.Contains(l, `"result":"invalid"`) && strings.Contains(l, tc.reason)
			}) {
				t.Errorf("%q", lines)
			}
		})
	}
}

// A project that failed after its inventory was written is not read again. The rebuilt run holds the
// same inventory.
func TestInventoryIsWrittenBack(t *testing.T) {
	parallel(t)
	c := copyInventoryBundle(t)
	c.entry(notScanned)
	out := filepath.Join(t.TempDir(), "out")
	expect(t, 3, testEnv(), "ingest", "--raw", c.dir, "--out", out)
	if string(get(t, filepath.Join(out, inventoryFile))) != string(get(t, c.file(inventoryFile))) {
		t.Error("the inventory changed")
	}
	if got := runManifest(t, out).Projects[0].Inventory; got == nil || got.Path != inventoryFile {
		t.Errorf("the rebuilt run declares %+v", got)
	}
	if mode, err := schema.ValidateBundle(out, recommendationEvaluator); err != nil || mode != schema.Current {
		t.Errorf("the rebuilt run: %s %v", mode, err)
	}
}

// audit tools prints one row for each tool of the table, and exits clean.
func TestToolsListInventoryEcosystems(t *testing.T) {
	parallel(t)
	fakeTools(t, "npm", "pnpm")
	pythonTool(t, "pip-audit", "2.10.1", "", nil, 0)
	pythonTool(t, "osv-scanner", "2.7.1", osvYarnHelp, nil, 0)
	installFakeComposer(t, "", "", "", composerFakePass{}, composerFakePass{})
	got := expect(t, 0, testEnv(), "tools")
	var rows []string
	lines := strings.Split(strings.TrimSpace(got.stdout), "\n")
	for _, line := range lines[:len(lines)-1] {
		columns := strings.Split(line, "\t")
		if len(columns) != 6 {
			t.Fatalf("row %q", line)
		}
		// The path and the version belong to the fake tools.
		rows = append(rows, strings.Join([]string{columns[0], columns[1], columns[4], columns[5]}, " "))
	}
	want := []string{
		"npm found tested audit flags: supported",
		"pnpm found tested audit flags: supported",
		"pip-audit found tested audit flags: supported",
		"osv-scanner found tested audit flags: supported",
		"osv-scanner (yarn) found tested audit flags: supported",
		"composer found tested audit flags: supported",
		"osv-scanner (maven) found tested audit flags: supported",
		"osv-scanner (gradle) found tested audit flags: supported",
	}
	if !slices.Equal(rows, want) || lines[len(lines)-1] != "Versions shown are defaults. A project may pin a different version." || got.stderr != "" {
		t.Errorf("stdout %s\nstderr %s", got.stdout, got.stderr)
	}
}
