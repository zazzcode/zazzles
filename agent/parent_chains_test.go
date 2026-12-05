package agent

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const chainsDir = "testdata/fixtures/npm-parent-chains"

func chainsLoad(t *testing.T, name string, v any) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(chainsDir, name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return b
}

// chainsCmp compares plain x.y.z versions.
func chainsCmp(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := range pa {
		x, _ := strconv.Atoi(pa[i])
		y, _ := strconv.Atoi(pb[i])
		if x != y {
			return x - y
		}
	}
	return 0
}

func chainsSplit(spec string) (string, string) {
	i := strings.LastIndex(spec, "@")
	return spec[:i], spec[i+1:]
}

type chainsAdvisory struct {
	Patched    string
	Enrichment struct{ Aliases []string }
}

type chainsEntry struct {
	Version                                             string
	InBundle                                            bool
	Dependencies, DevDependencies, OptionalDependencies map[string]string
}

type chainsRegistry struct {
	Versions map[string]struct {
		Dependencies map[string]string
		Bundled      map[string]string
	}
}

func TestFixtureNpmParentChains(t *testing.T) {
	var findings struct {
		Schema, Scope string
		Projects      []struct {
			Dir, Status, Ecosystem string
			Lockfile               struct{ SHA256 string }
			Libraries              []struct {
				Name, Version, Scope string
				Paths                []struct{ Chain []string }
				Advisories           []chainsAdvisory
				Fix                  struct{ Target string }
			}
		}
	}
	chainsLoad(t, "findings.json", &findings)
	var lock struct{ Packages map[string]chainsEntry }
	lockBytes := chainsLoad(t, "package-lock.json", &lock)
	var expected struct {
		Rows []struct {
			Record, Scope string
			Paths         []struct{ Path, State string }
			Controlling   struct{ Name, Version, Range string } `json:"controlling_parent"`
			BundleOwner   *string                               `json:"bundle_owner"`
			Mechanism     string
			Candidates    []struct{ Version, Result, Reason string }
			Target        string
			ParentGroup   string `json:"parent_group"`
		}
		ParentGroups []struct {
			ID   string
			Rows []string
		} `json:"parent_groups"`
		Verdict string `json:"run_verdict_if_only_tier1_executed"`
	}
	chainsLoad(t, "expected.json", &expected)

	if findings.Schema != "zazzles.audit/v1" || findings.Scope != "all" || len(findings.Projects) != 1 {
		t.Fatal("fixture should cover one project at full scope in Audit v1")
	}
	project := findings.Projects[0]
	digest := sha256.Sum256(lockBytes)
	if project.Dir != "." || project.Status != "audited" || project.Ecosystem != "npm" || project.Lockfile.SHA256 != hex.EncodeToString(digest[:]) {
		t.Fatal("findings must cover the current root npm lockfile")
	}
	if expected.Verdict != "partial" {
		t.Errorf("run verdict = %q", expected.Verdict)
	}

	fixed := map[string]string{}
	names := map[string]bool{}
	nullAliases, noTarget := 0, 0
	for _, lib := range project.Libraries {
		spec := lib.Name + "@" + lib.Version
		names[lib.Name] = true
		found := false
		for key, entry := range lock.Packages {
			if strings.HasSuffix(key, "node_modules/"+lib.Name) && entry.Version == lib.Version {
				found = true
			}
		}
		if !found {
			t.Errorf("%s is not installed in the lockfile", spec)
		}
		fixed[spec] = strings.TrimPrefix(lib.Advisories[0].Patched, ">=")
		for _, a := range lib.Advisories {
			if len(a.Enrichment.Aliases) == 0 { // nil and empty are the same
				nullAliases++
			}
		}
		if lib.Fix.Target == "" {
			noTarget++
		}
	}
	if nullAliases == 0 || noTarget == 0 {
		t.Errorf("fixture needs a null-alias advisory (%d) and a record without fix target (%d)", nullAliases, noTarget)
	}

	listed := map[string]bool{}
	for _, row := range expected.Rows {
		name, version := chainsSplit(row.Record)
		for _, p := range row.Paths {
			listed[p.Path] = true
			entry, ok := lock.Packages[p.Path]
			switch {
			case !ok:
				t.Errorf("%s: path %s missing from lockfile", row.Record, p.Path)
			case p.State == "affected" && entry.Version != version, p.State == "clear" && entry.Version == version:
				t.Errorf("%s: %s is %s but lock has %s", row.Record, p.Path, p.State, entry.Version)
			case p.State != "affected" && p.State != "clear":
				t.Errorf("%s: unknown state %q", row.Record, p.State)
			}
		}
		if row.BundleOwner != nil {
			if _, ok := lock.Packages[*row.BundleOwner]; !ok {
				t.Errorf("%s: bundle owner %s missing", row.Record, *row.BundleOwner)
			}
			for _, p := range row.Paths {
				if !lock.Packages[p.Path].InBundle {
					t.Errorf("%s: %s should be inBundle", row.Record, p.Path)
				}
			}
		}
		cp, root := row.Controlling, lock.Packages[""]
		declared := root.Dependencies[cp.Name] + root.DevDependencies[cp.Name] + root.OptionalDependencies[cp.Name]
		if declared != cp.Range || lock.Packages["node_modules/"+cp.Name].Version != cp.Version {
			t.Errorf("%s: controlling parent %s@%s %q does not match the lockfile", row.Record, cp.Name, cp.Version, cp.Range)
		}

		target, targetVersion := chainsSplit(row.Target)
		var reg chainsRegistry
		chainsLoad(t, "registry/"+target+".json", &reg)
		var clearing []string
		for _, c := range row.Candidates {
			if _, ok := reg.Versions[c.Version]; !ok {
				t.Errorf("%s: candidate %s@%s not in registry", row.Record, target, c.Version)
			}
			if c.Result == "clears" {
				clearing = append(clearing, c.Version)
			}
		}
		if !slices.Contains(clearing, targetVersion) {
			t.Errorf("%s: target %s is not a clearing candidate", row.Record, row.Target)
		}
		if row.Mechanism != "parent-bump" && row.Mechanism != "bundled-parent-refresh" {
			continue
		}
		lowest := ""
		for v, meta := range reg.Versions {
			child := meta.Dependencies[name]
			if row.Mechanism == "bundled-parent-refresh" {
				child = meta.Bundled[name]
			}
			if child != "" && chainsCmp(child, fixed[row.Record]) >= 0 && (lowest == "" || chainsCmp(v, lowest) < 0) {
				lowest = v
			}
		}
		if lowest != targetVersion {
			t.Errorf("%s: lowest clearing %s version is %q, expected target %q", row.Record, target, lowest, targetVersion)
		}
	}

	for key, entry := range lock.Packages {
		for name := range names {
			if strings.HasSuffix(key, "node_modules/"+name) && !listed[key] {
				t.Errorf("lock copy %s (%s) is not listed in expected.json", key, entry.Version)
			}
		}
	}

	grouped := map[string]int{}
	for _, g := range expected.ParentGroups {
		for _, r := range g.Rows {
			grouped[r]++
		}
	}
	for _, row := range expected.Rows {
		if grouped[row.Record] != 1 {
			t.Errorf("%s appears in %d parent groups", row.Record, grouped[row.Record])
		}
	}
	if len(grouped) != len(project.Libraries) {
		t.Errorf("parent groups cover %d rows, findings have %d", len(grouped), len(project.Libraries))
	}
}
