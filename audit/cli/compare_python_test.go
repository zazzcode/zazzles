package cli

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/compare"
)

func pythonCapture(t *testing.T, target, tool, version string, roots []string, flags ...string) compare.Observed {
	t.Helper()
	dir := t.TempDir()
	declaration := writeJSON(t, filepath.Join(dir, "context.json"), compare.Context{
		Schema: compare.ContextSchema, Kind: "declaration", Lineage: "python", BaselineRevision: "fixture",
		ProjectRoots: roots, Resolver: compare.ContextResolver{Executable: tool, Version: version},
		Runtime:        []compare.ContextTarget{{Runtime: "python 3.12", Platform: "synthetic"}},
		EvidenceOrigin: compare.ContextOrigin{Class: "saved_outputs"},
	})
	out := auditTarget(t, target, filepath.Join(dir, "out"), declaration, append(flags, "--offline")...)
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
			got := pythonCapture(t, target, tool, version, roots)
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
