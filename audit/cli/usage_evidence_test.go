package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"github.com/zazzcode/zazzles/audit/internal/run"
	"github.com/zazzcode/zazzles/audit/internal/schema"
	usagescan "github.com/zazzcode/zazzles/audit/internal/usage"
)

// usageFixture is the recommendation fixture with its saved tool output moved out of the
// target (it names the packages) and one source file that imports the direct dependency, so
// the parent dependency is referenced nowhere.
func usageFixture(t *testing.T, dir string) (string, Env) {
	t.Helper()
	target, env := recommendationFixture(t, dir)
	reports := filepath.Join(dir, "reports")
	for _, name := range []string{"all.json", "prod.json"} {
		put(t, filepath.Join(reports, name), get(t, filepath.Join(target, name)))
		if err := os.Remove(filepath.Join(target, name)); err != nil {
			t.Fatal(err)
		}
	}
	setenv(t, "FAKE_REPORT_DIR", reports)
	put(t, filepath.Join(target, "src", "index.js"), []byte("const direct = require('"+recommendationDirect+"');\nmodule.exports = direct;\n"))
	return target, env
}

func readRecords(t *testing.T, out string) []depdigest.Record {
	t.Helper()
	records, err := depdigest.Decode(get(t, filepath.Join(out, dependenciesName)))
	if err != nil {
		t.Fatal(err)
	}
	return records
}

func TestUsageEvidenceReplay(t *testing.T) {
	dir := t.TempDir()
	target, env := usageFixture(t, dir)
	out := filepath.Join(dir, "out")
	recommendationRun(t, env, target, out)
	m := runManifest(t, out)
	ref := m.Projects[0].UsageEvidence
	if ref == nil || ref.Path != "raw/projects/1/usage.json" || ref.Scope != "usage" {
		t.Fatalf("usage reference %+v", ref)
	}
	data := get(t, filepath.Join(out, filepath.FromSlash(ref.Path)))
	if err := schema.Validate(schema.Usage, data, schema.Current); err != nil {
		t.Fatal(err)
	}
	if len(data) > 20*1024 || bytes.Contains(data, []byte("require(")) || bytes.Contains(data, []byte("module.exports")) {
		t.Fatalf("usage.json is %d bytes or holds file content: %s", len(data), data)
	}
	var result usagescan.Result
	if err := json.Unmarshal(data, &result); err != nil || !result.Complete || result.Files != 2 {
		t.Fatalf("usage.json %s", data)
	}
	if result.Dependencies[recommendationParent].Status != usagescan.StatusNotFound ||
		result.Dependencies[recommendationDirect].Status != usagescan.StatusReferenced {
		t.Fatalf("usage %+v", result.Dependencies)
	}
	digestText := string(get(t, filepath.Join(out, digestName)))
	if !strings.Contains(digestText, "- Usage scan: complete, 2 files, 7 categories.\n") {
		t.Fatalf("digest.md:\n%s", digestText)
	}
	removes := func(out string) bool {
		return slices.ContainsFunc(readRecords(t, out), func(r depdigest.Record) bool { return r.Action != nil && r.Action.Class == depdigest.ClassRemove })
	}
	if !removes(out) {
		t.Fatal("no row removes the package that nothing uses")
	}
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	if err := os.RemoveAll(target); err != nil {
		t.Fatal(err)
	}
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", out, "--out", replay)
	for _, name := range []string{digestName, dependenciesName, "raw/projects/1/usage.json"} {
		if !bytes.Equal(get(t, filepath.Join(out, name)), get(t, filepath.Join(replay, name))) {
			t.Errorf("raw replay without the target did not reproduce %s byte for byte", name)
		}
	}
	if mode, err := schema.ValidateBundle(replay, recommendationEvaluator); err != nil || mode != schema.Current {
		t.Fatalf("replayed bundle: %s %v", mode, err)
	}

	t.Run("incomplete scan", func(t *testing.T) {
		serial(t)
		saved := usageLimits
		usageLimits.Files = 1
		t.Cleanup(func() { usageLimits = saved })
		dir := t.TempDir()
		target, env := usageFixture(t, dir)
		out := filepath.Join(dir, "out")
		recommendationRun(t, env, target, out)
		text := string(get(t, filepath.Join(out, digestName)))
		if !strings.Contains(text, "- Usage scan: incomplete: file_limit.\n") || removes(out) {
			t.Fatalf("digest.md:\n%s", text)
		}
	})
	t.Run("hand-edited not-found is not trusted on replay", func(t *testing.T) {
		for _, tc := range []struct{ name, from, to, guard string }{
			{"incomplete", `"complete":true`, `"complete":false,"limit":"file_limit"`, "scan_incomplete"},
			{"six categories", `,"mention"]`, `]`, "category_unscanned"},
			{"guard present", `"` + recommendationParent + `":{"status":"not-found"}`, `"` + recommendationParent + `":{"status":"not-found","guards":["peer_provider"]}`, "category_unscanned"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				edited := filepath.Join(t.TempDir(), "edited")
				copyTree(t, out, edited)
				usagePath := filepath.Join(edited, "raw", "projects", "1", "usage.json")
				changed := bytes.Replace(data, []byte(tc.from), []byte(tc.to), 1)
				if bytes.Equal(changed, data) {
					t.Fatalf("edit %q not applied to %s", tc.from, data)
				}
				put(t, usagePath, changed)
				m, err := readManifest(get(t, filepath.Join(edited, "raw", "run.json")))
				if err != nil {
					t.Fatal(err)
				}
				m.Projects[0].UsageEvidence.SHA256 = digest(changed)
				var buf bytes.Buffer
				e := json.NewEncoder(&buf)
				e.SetIndent("", "  ")
				if err := e.Encode(m); err != nil {
					t.Fatal(err)
				}
				put(t, filepath.Join(edited, "raw", "run.json"), buf.Bytes())
				replayed := filepath.Join(t.TempDir(), "replay")
				expect(t, 0, env, "ingest", "--raw", edited, "--out", replayed)
				for _, r := range readRecords(t, replayed) {
					if r.Name == recommendationParent && (r.Action.Class == depdigest.ClassRemove || r.Usage.Status != "inconclusive" ||
						!slices.Contains(r.Usage.Guards, tc.guard)) {
						t.Fatalf("parent: class %s usage %+v", r.Action.Class, r.Usage)
					}
				}
			})
		}
	})
	t.Run("tampered usage evidence", func(t *testing.T) {
		bad := filepath.Join(t.TempDir(), "bad")
		copyTree(t, out, bad)
		put(t, filepath.Join(bad, "raw", "projects", "1", "usage.json"), bytes.Replace(data, []byte(`"complete":true`), []byte(`"complete":false`), 1))
		expect(t, 3, env, "ingest", "--raw", bad, "--out", filepath.Join(t.TempDir(), "replay"))
	})
}

func TestUsageScanOff(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	target, env := usageFixture(t, dir)
	out := filepath.Join(dir, "out")
	recommendationRun(t, env, target, out, "--usage-scan=off")
	checkNotAssessed := func(out string) {
		t.Helper()
		if runManifest(t, out).Projects[0].UsageEvidence != nil {
			t.Fatal("usage evidence written")
		}
		dependencies := 0
		for _, r := range readRecords(t, out) {
			if r.Kind != depdigest.KindDependency {
				continue
			}
			dependencies++
			if r.Usage == nil || r.Usage.Status != "not-assessed" || r.Action.Class == depdigest.ClassRemove {
				t.Fatalf("%s: usage %+v class %s", r.ID, r.Usage, r.Action.Class)
			}
		}
		text := string(get(t, filepath.Join(out, digestName)))
		if dependencies == 0 || !strings.Contains(text, "- Usage scan: not assessed.\n") {
			t.Fatalf("digest.md:\n%s", text)
		}
	}
	checkNotAssessed(out)

	reports := filepath.Join(dir, "reports")
	external := filepath.Join(dir, "external")
	expect(t, 0, env, "ingest", "--target", target, "--out", external, "--sources", "osv", "--remediation-facts", "--min-release-age=0",
		"--npm-all", filepath.Join(reports, "all.json"), "--npm-prod", filepath.Join(reports, "prod.json"))
	checkNotAssessed(external)

	result := invoke(ownEnv(t, env), "run", "--target", target, "--out", filepath.Join(dir, "bogus"), "--usage-scan=sometimes")
	if result.code != exitUsage {
		t.Fatalf("--usage-scan=sometimes exited %d", result.code)
	}
}

func treeDigests(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, name)
		value := info.Mode().String()
		if entry.Type().IsRegular() {
			sum := sha256.Sum256(get(t, name))
			value += " " + hex.EncodeToString(sum[:])
		}
		out[rel] = value
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestUsageScanReadOnly(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	target, env := usageFixture(t, dir)
	put(t, filepath.Join(target, ".github", "workflows", "ci.yml"), []byte("steps:\n  - run: npx "+recommendationParent+"\n"))
	put(t, filepath.Join(target, "views", "index.html"), []byte("<script src=\"node_modules/"+recommendationParent+"/x.js\"></script>\n"))
	before := treeDigests(t, target)
	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	out := filepath.Join(dir, "out")
	expect(t, 0, env, "run", "--target", target, "--out", out, "--offline", "--no-cache")
	if runManifest(t, out).Projects[0].UsageEvidence == nil {
		t.Fatal("the scan did not run")
	}
	after := treeDigests(t, target)
	if len(before) != len(after) {
		t.Fatalf("the target changed: %d entries before, %d after", len(before), len(after))
	}
	for name, value := range before {
		if after[name] != value {
			t.Errorf("the target changed at %s", name)
		}
	}
	// The scanner imports only these standard packages: none of them opens a file for
	// writing, a connection or a process (it has no os, net or os/exec), so every read goes
	// through the read-only os.Root file system the caller passes.
	allowed := []string{"bytes", "cmp", "encoding/binary", "encoding/json", "io", "io/fs", "maps", "path", "regexp", "slices",
		"sort", "strconv", "strings", "unicode/utf16"}
	files, err := filepath.Glob(filepath.Join("..", "internal", "usage", "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatal(err)
	}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range parsed.Imports {
			path, _ := strconv.Unquote(spec.Path.Value)
			if !slices.Contains(allowed, path) {
				t.Errorf("%s imports %s", file, path)
			}
		}
	}
}

// TestUsageTrialYield is AC13: the usage scan over local checkouts of the trial applications,
// offline and without an install. ZAZZLES_AUDIT_TRIAL_CHECKOUTS lists the checkout
// directories, separated by the path-list separator. Each npm or pnpm project with a lockfile
// is scanned for every dependency its manifests declare; the log lists, per application and
// project, the not-found rows, each inconclusive row with its guards, and the referenced
// count. Nothing is asserted beyond a complete scan.
func TestUsageTrialYield(t *testing.T) {
	list := os.Getenv("ZAZZLES_AUDIT_TRIAL_CHECKOUTS")
	if list == "" {
		t.Skip("ZAZZLES_AUDIT_TRIAL_CHECKOUTS names no checkouts")
	}
	for _, checkout := range filepath.SplitList(list) {
		target, err := absDir(checkout)
		if err != nil {
			t.Fatalf("%s: %v", checkout, err)
		}
		root, err := os.OpenRoot(target)
		if err != nil {
			t.Fatal(err)
		}
		fsys := root.FS()
		for _, p := range run.Detect(target, "").Projects {
			if !nodeCopies(p.Ecosystem) {
				continue
			}
			lockData, err := run.ReadRegular(filepath.Join(target, p.Dir, run.LockName(p.Tool.Name)))
			if err != nil {
				t.Logf("%s %s: no lockfile, not scanned", filepath.Base(target), p.Dir)
				continue
			}
			var lock usagescan.LockFacts
			if p.Ecosystem == "pnpm" {
				lock, err = pnpm.UsageFacts(lockData, p.Workspaces, func(member, name string) ([]string, bool) {
					if bins, ok := usagescan.InstalledBins(fsys, filepath.ToSlash(filepath.Join(p.Dir, member)), name); ok {
						return bins, true
					}
					return usagescan.InstalledBins(fsys, p.Dir, name)
				})
			} else {
				lock, err = npm.UsageFacts(lockData, p.Workspaces)
			}
			if err != nil {
				t.Errorf("%s %s: lockfile facts: %v", filepath.Base(target), p.Dir, err)
				continue
			}
			var deps []usagescan.Dependency
			for _, name := range lock.Declared() {
				deps = append(deps, lock.Dependencies[name])
			}
			res := usagescan.Scan(fsys, usagescan.Request{Root: p.Dir, Dependencies: deps,
				Declared: lock.Declared(), Limits: usageLimits})
			if !res.Complete {
				t.Errorf("%s %s: scan incomplete (%s)", filepath.Base(target), p.Dir, res.Limit)
			}
			var notFound, inconclusive []string
			referenced := 0
			for _, name := range slices.Sorted(func(yield func(string) bool) {
				for name := range res.Dependencies {
					if !yield(name) {
						return
					}
				}
			}) {
				r := res.Dependencies[name]
				switch r.Status {
				case usagescan.StatusNotFound:
					notFound = append(notFound, name)
				case usagescan.StatusInconclusive:
					line := name + " [" + strings.Join(r.Guards, ", ") + "]"
					if len(r.Mentions) > 0 {
						line += " mentions " + strings.Join(r.Mentions, ", ")
					}
					inconclusive = append(inconclusive, line)
				default:
					referenced++
				}
			}
			t.Logf("%s %s (%s): %d files, %d declared, %d referenced, %d not-found, %d inconclusive",
				filepath.Base(target), p.Dir, p.Ecosystem, res.Files, len(deps), referenced, len(notFound), len(inconclusive))
			t.Logf("  not-found: %s", strings.Join(notFound, ", "))
			for _, line := range inconclusive {
				t.Logf("  inconclusive: %s", line)
			}
		}
		root.Close()
	}
}
