package cli

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/compare"
)

func pythonCapture(t *testing.T, exit int, target, tool, version string, roots []string, flags ...string) compare.Observed {
	t.Helper()
	dir := t.TempDir()
	declaration := writeJSON(t, filepath.Join(dir, "context.json"), compare.Context{
		Schema: compare.ContextSchema, Kind: "declaration", Lineage: "python", BaselineRevision: "fixture",
		ProjectRoots: roots, Resolver: compare.ContextResolver{Executable: tool, Version: version},
		Runtime:        []compare.ContextTarget{{Runtime: "python 3.12", Platform: "synthetic"}},
		EvidenceOrigin: compare.ContextOrigin{Class: "saved_outputs"},
	})
	out := filepath.Join(dir, "out")
	args := []string{"run", "--target", target, "--out", out, "--comparison-context", declaration, "--offline", "--no-input"}
	expect(t, exit, testEnv(), append(args, flags...)...)
	c, err := readCapture(get(t, filepath.Join(out, contextPath)))
	if err != nil {
		t.Fatal(err)
	}
	return c.Observed
}

func pinInput(name string, data []byte) compare.ObservedInput {
	return compare.ObservedInput{Path: name, Role: "pins", State: "present", Size: int64(len(data)), SHA256: fmt.Sprintf("%x", sha256.Sum256(data))}
}

func checkPythonPins(t *testing.T, p compare.ObservedProject, want ...compare.ObservedInput) {
	t.Helper()
	var got []compare.ObservedInput
	for _, in := range p.Inputs {
		if in.Role == "pins" {
			got = append(got, in)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("%s pins = %+v, want %+v", p.Dir, got, want)
	}
}

func TestComparisonPythonPins(t *testing.T) {
	parallel(t)
	const nested = "services/api"
	for _, tc := range []struct {
		name, source string
		root, mutate bool
	}{
		{"nested", "requirements.txt", false, false},
		{"root collision", "requirements.txt", true, false},
		{"requirements directory", "requirements/base.txt", false, false},
		{"changed during audit", "requirements.txt", false, true},
		{"lockfile", "uv.lock", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fakeTools(t)
			target := t.TempDir()
			roots := []string{nested}
			data := []byte("flask-restx==1.3.0\n")
			rootData := []byte("# root\nflask-restx==1.3.0\n")
			if tc.root {
				roots = append(roots, ".")
				put(t, filepath.Join(target, tc.source), rootData)
			}
			tool, version, scope := "pip-audit", "2.10.1", "prod"
			response, exit := fixture(t, "pip-audit", "outputs/clean.json"), 0
			if tc.source == "uv.lock" {
				tool, version, scope = "osv-scanner", "2.7.1", "all"
				data = fixture(t, "osv-scanner/uv", "uv.lock")
				response, exit = fixture(t, "osv-scanner/uv", "audit.json"), 1
				put(t, filepath.Join(target, nested, "osv-scanner.toml"), []byte("# config\n"))
			}
			file := filepath.Join(target, nested, tc.source)
			put(t, file, data)
			var onScan string
			if tc.mutate {
				onScan = "printf 'flask-restx==1.3.1\\n' > " + shellWord(file)
			}
			pythonToolOnScan(t, tool, version, "", response, exit, onScan)
			got := pythonCapture(t, 0, target, tool, version, roots)
			if got.InputsStable == tc.mutate {
				t.Errorf("inputs_stable = %t, want %t", got.InputsStable, !tc.mutate)
			}
			for _, p := range got.Projects {
				i := slices.Index(roots, p.Dir)
				if i < 0 || p.Ecosystem != "python" {
					t.Fatalf("unexpected project %s (%s)", p.Dir, p.Ecosystem)
				}
				roots = slices.Delete(roots, i, i+1)
				if len(p.Passes) != 1 || p.Passes[0].Scope != scope+":"+tc.source {
					t.Errorf("%s passes = %+v", p.Dir, p.Passes)
				}
				if p.Dir == "." {
					checkPythonPins(t, p, pinInput(tc.source, rootData))
				} else {
					checkPythonPins(t, p, pinInput(nested+"/"+tc.source, data))
				}
			}
			if len(roots) != 0 {
				t.Errorf("missing projects %v", roots)
			}
		})
	}
}

func TestComparisonPythonSources(t *testing.T) {
	parallel(t)
	const project = "services/api"
	const pins = "flask-restx==1.3.0\n"
	for _, tc := range []struct {
		name, requirements, included, changed string
	}{
		{"constraint", "-c constraints.txt\n" + pins, "", "constraints.txt"},
		{"dev include", "-r requirements-dev.txt\n", pins, "requirements-dev.txt"},
		{"transitive constraint", "-r requirements-dev.txt\n", "--constraint constraints.txt\n" + pins, "constraints.txt"},
		{"shared constraint", "-c constraints.txt\n-r requirements-dev.txt\n", "-c constraints.txt\n" + pins, "requirements-test.txt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fakeTools(t)
			target := t.TempDir()
			dir := filepath.Join(target, project)
			put(t, filepath.Join(dir, "requirements.txt"), []byte(tc.requirements))
			put(t, filepath.Join(dir, "requirements-test.txt"), []byte("test-only==1.0\n"))
			var want []compare.ObservedInput
			if strings.Contains(tc.requirements+tc.included, "constraints.txt") {
				put(t, filepath.Join(dir, "constraints.txt"), []byte(pins))
				want = append(want, pinInput(project+"/constraints.txt", []byte(pins)))
			}
			if tc.included != "" {
				put(t, filepath.Join(dir, "requirements-dev.txt"), []byte(tc.included))
				want = append(want, pinInput(project+"/requirements-dev.txt", []byte(tc.included)))
			}
			want = append(want, pinInput(project+"/requirements.txt", []byte(tc.requirements)))
			change := "printf 'flask-restx>=1.3.0\\n' > " + shellWord(filepath.Join(dir, tc.changed))
			log := pythonToolOnScan(t, "pip-audit", "2.10.1", "", fixture(t, "pip-audit", "outputs/clean.json"), 0, change)
			got := pythonCapture(t, 0, target, "pip-audit", "2.10.1", []string{project}, "--scope", "prod")
			if len(got.Projects) != 1 || got.Projects[0].Dir != project {
				t.Fatalf("unexpected projects: %+v", got.Projects)
			}
			p := got.Projects[0]
			checkPythonPins(t, p, want...)
			if stable := tc.changed == "requirements-test.txt"; got.InputsStable != stable {
				t.Errorf("inputs_stable = %t, want %t", got.InputsStable, stable)
			}
			if len(p.Passes) != 1 || p.Passes[0].Scope != "prod:requirements.txt" ||
				string(get(t, filepath.Join(filepath.Dir(log), "snapshot"))) != pins {
				t.Errorf("unexpected detector pass or snapshot: %+v", p.Passes)
			}
			if len(p.Pins) != 1 || p.Pins[0] != (compare.ObservedPin{Name: "flask-restx", Version: "1.3.0", Scope: "prod"}) {
				t.Errorf("unexpected captured pins: %+v", p.Pins)
			}
		})
	}
}

func TestComparisonPythonSourceStates(t *testing.T) {
	parallel(t)
	fakeTools(t)
	target := t.TempDir()
	dir := filepath.Join(target, "api")
	put(t, filepath.Join(target, "outside.txt"), []byte("external==1\n"))
	put(t, filepath.Join(dir, "regular", "blocked.txt"), []byte("blocked==1\n"))
	put(t, filepath.Join(dir, "regular", "constraint.txt"), []byte("other==1\n"))
	if err := os.Symlink("regular", filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	files := []struct{ name, data string }{
		{"requirements-dir.txt", "-c regular\n"},
		{"requirements-escape.txt", "-c ../outside.txt\n"},
		{"requirements-link.txt", "-c link/constraint.txt\n"},
		{"requirements-missing.txt", "-c missing.txt\n"},
		{"requirements-promoted.txt", "-r link/blocked.txt\n"},
		{"requirements.txt", "flask-restx==1.3.0\n"},
	}
	want := []compare.ObservedInput{
		// An -r child is also a planned root. A symlinked directory cannot supply its digest.
		{Path: "api/link/blocked.txt", Role: "pins", State: "unsupported"},
		{Path: "api/missing.txt", Role: "pins", State: "absent"},
		{Path: "api/regular", Role: "pins", State: "unsupported"},
	}
	for _, file := range files {
		put(t, filepath.Join(dir, file.name), []byte(file.data))
		want = append(want, pinInput("api/"+file.name, []byte(file.data)))
	}
	change := "printf 'flask-restx==1.3.0\\n' > " + shellWord(filepath.Join(dir, "missing.txt"))
	pythonToolOnScan(t, "pip-audit", "2.10.1", "", fixture(t, "pip-audit", "outputs/clean.json"), 0, change)
	got := pythonCapture(t, 3, target, "pip-audit", "2.10.1", []string{"api"})
	if len(got.Projects) != 1 || len(got.Projects[0].Passes) != 1 {
		t.Fatal("expected one Python project and one successful detector pass")
	}
	if got.InputsStable {
		t.Error("missing constraint appeared during the audit, but inputs_stable is true")
	}
	checkPythonPins(t, got.Projects[0], want...)
}
