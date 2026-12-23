package comparison

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/intake"
)

const unpairedRow = `{"kind":"advisory","id":"r-1","project":{"dir":".","ecosystem":"npm"},"outcome":"inconclusive","match_basis":"ambiguous",
	"subject":"leaf","reasons":["ambiguous_lineage"],"objective_keys":["copy|npm:.|c-1|GHSA-a","copy|npm:.|c-2|GHSA-a"],
	"advisory":{"key":"GHSA-a@npm/leaf","before":{"ids":["GHSA-a"]},"after":null},
	"before":{"present":true,"units":[{"id":"c-1"},{"id":"c-2"}]},
	"after":{"present":true,"affected":[],"units":[{"id":"c-3","name":"leaf","version":"2.0.0"},{"id":"c-4","name":"leaf","version":"2.1.0"},{"id":"c-5","name":"leaf","version":"2.1.0"}]}}`

// copiesCase is a comparison whose one row is settled; each test case takes one thing away.
type copiesCase struct {
	row       detailRow
	others    []detailRow
	binding   binding
	manifest  string
	findings  string
	installed intake.Locked
}

func newCopiesCase(t *testing.T) *copiesCase {
	t.Helper()
	c := &copiesCase{
		binding:  binding{Status: "bound", BeforeProvenance: "manifest", AfterProvenance: "manifest"},
		manifest: `{"projects":[{"project":{"dir":".","ecosystem":"npm"},"passes":[{"scope":"all","exit":0},{"scope":"prod","exit":0}]}]}`,
		findings: `{"projects":[{"dir":".","ecosystem":"npm","libraries":[{"name":"leaf","advisories":[{"ids":["GHSA-a"],"affected":"<2.0.0"}]}]}]}`,
		installed: intake.Locked{Versions: intake.Versions{"npm:.": {"leaf": {"2.0.0", "2.1.0"}}},
			Unread: map[string]map[string]bool{"npm:.": {}}},
	}
	if err := json.Unmarshal([]byte(unpairedRow), &c.row); err != nil {
		t.Fatal(err)
	}
	return c
}

func (c *copiesCase) run(t *testing.T) ([]CopiesClear, int) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "findings.json"), []byte(c.findings), 0600); err != nil {
		t.Fatal(err)
	}
	var manifest runManifest
	if err := json.Unmarshal([]byte(c.manifest), &manifest); err != nil {
		t.Fatal(err)
	}
	check := rowCheck{rows: map[string]detailRow{c.row.ID: c.row}}
	for _, row := range c.others {
		check.rows[row.ID] = row
	}
	r := Result{undecided: check.undecidedRows()}
	r.undecided.bind([2]snapshot{{dir: dir, findings: "findings.json"}, {manifest: manifest}}, c.binding)
	return r.SeveralCopiesCleared(c.installed)
}

func TestSeveralCopiesCleared(t *testing.T) {
	clears, rows := newCopiesCase(t).run(t)
	if rows != 1 || len(clears) != 2 || clears[0].Key != "copy|npm:.|c-1|GHSA-a" || clears[1].Key != "copy|npm:.|c-2|GHSA-a" {
		t.Fatalf("rows %d, clears %+v", rows, clears)
	}
	if got := clears[0]; got.Reason != "several copies, none affected" || !slices.Equal(got.RowIDs, []string{"r-1"}) ||
		!slices.Equal(got.Affected, []string{"<2.0.0"}) || !slices.Equal(got.After, []string{"2.0.0", "2.1.0"}) {
		t.Fatalf("clear = %+v", got)
	}
}

func TestSeveralCopiesStayUndecided(t *testing.T) {
	npm := project{Dir: ".", Ecosystem: "npm"}
	tests := map[string]func(*copiesCase){
		"a copy in the range, not reported": func(c *copiesCase) { c.installed.Versions["npm:."]["leaf"] = []string{"1.9.0", "2.0.0", "2.1.0"} },
		"advisory reported for a new copy":  func(c *copiesCase) { c.row.After.Affected = []string{"GHSA-a@npm/leaf"} },
		"advisory still in the changed feed for the package": func(c *copiesCase) {
			c.row.Advisory.After = &advisoryIDs{IDs: []string{"GHSA-a"}}
		},
		"unreadable range": func(c *copiesCase) {
			c.findings = `{"projects":[{"dir":".","ecosystem":"npm","libraries":[{"name":"leaf","advisories":[{"ids":["GHSA-a"],"affected":"before two"}]}]}]}`
		},
		"no range": func(c *copiesCase) {
			c.findings = `{"projects":[{"dir":".","ecosystem":"npm","libraries":[{"name":"leaf","advisories":[{"ids":["GHSA-a"]}]}]}]}`
		},
		"fix versions and no range": func(c *copiesCase) {
			c.findings = `{"projects":[{"dir":".","ecosystem":"npm","libraries":[{"name":"leaf","advisories":[{"ids":["GHSA-a"],"fix_versions":["1.5.0"]}]}]}]}`
		},
		"a second range of the advisory under a linked ID": func(c *copiesCase) {
			c.findings = `{"projects":[{"dir":".","ecosystem":"npm","libraries":[{"name":"leaf","advisories":[{"ids":["CVE-1"],"affected":">=2.0.0 <2.0.5"},{"ids":["GHSA-a","CVE-1"],"affected":"<2.0.0"}]}]}]}`
		},
		"findings that cannot be read":  func(c *copiesCase) { c.findings = `{` },
		"version that cannot be read":   func(c *copiesCase) { c.installed.Versions["npm:."]["leaf"] = []string{"2.0.0", "2.1.0", "latest"} },
		"prerelease copy":               func(c *copiesCase) { c.installed.Versions["npm:."]["leaf"] = []string{"2.0.0", "2.1.0", "3.0.0-rc.1"} },
		"copy without a version":        func(c *copiesCase) { c.installed.Unread["npm:."]["leaf"] = true },
		"copies the lock does not name": func(c *copiesCase) { c.installed.Unread["npm:."]["*"] = true },
		"package missing in the lock":   func(c *copiesCase) { delete(c.installed.Versions["npm:."], "leaf") },
		"audited copy missing in the lock": func(c *copiesCase) {
			c.installed.Versions["npm:."]["leaf"] = []string{"2.0.0"}
		},
		"production scope missing": func(c *copiesCase) {
			c.manifest = `{"projects":[{"project":{"dir":".","ecosystem":"npm"},"passes":[{"scope":"all","exit":0}]}]}`
		},
		"all scope failed": func(c *copiesCase) {
			c.manifest = `{"projects":[{"project":{"dir":".","ecosystem":"npm"},"passes":[{"scope":"all","exit":0,"reason":"timeout"},{"scope":"prod","exit":0}]}]}`
		},
		"detection not complete": func(c *copiesCase) {
			c.others = []detailRow{{ID: "r-2", Kind: "coverage", Subject: "detection", Project: npm, Reasons: []string{"after_pass_all_timeout"}}}
		},
		"gap in the changed graph": func(c *copiesCase) {
			c.others = []detailRow{{ID: "r-2", Kind: "coverage", Subject: "graph", Project: npm, Reasons: []string{"after_gap:unresolved_dependency", "before_gap:unresolved_dependency"}}}
		},
		"project discovery not complete": func(c *copiesCase) {
			c.others = []detailRow{{ID: "r-2", Kind: "coverage", Subject: "discovery", Reasons: []string{"discovery_incomplete"}}}
		},
		"advisory identity in doubt": func(c *copiesCase) {
			source := detailRow{ID: "r-2", Kind: "source", Project: npm, Reasons: []string{"identity_ambiguous"}}
			source.Advisory = c.row.Advisory
			c.others = []detailRow{source}
		},
		"captures not bound":     func(c *copiesCase) { c.binding.Status = "bound_with_reasons" },
		"legacy changed capture": func(c *copiesCase) { c.binding.AfterDowngrades = []string{"legacy_layout"} },
		"another reason is open": func(c *copiesCase) { c.row.Reasons = append(c.row.Reasons, "detection_not_comparable") },
		"copies were paired":     func(c *copiesCase) { c.row.MatchBasis = "anchor" },
		"one old and one new copy": func(c *copiesCase) {
			c.row.Before.Units, c.row.After.Units = c.row.Before.Units[:1], c.row.After.Units[:1]
		},
		"another open row for the same association": func(c *copiesCase) {
			other := c.row
			other.ID, other.Reasons = "r-2", []string{"predicate_unsupported"}
			c.others = []detailRow{other}
		},
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			c := newCopiesCase(t)
			change(c)
			if clears, _ := c.run(t); len(clears) != 0 {
				t.Fatalf("cleared %+v", clears)
			}
		})
	}
}

// A gap that only the baseline's graph has hides no copy of the changed state.
func TestSeveralCopiesIgnoreBaselineGraphGap(t *testing.T) {
	c := newCopiesCase(t)
	c.others = []detailRow{{ID: "r-2", Kind: "coverage", Subject: "graph", Project: project{Dir: ".", Ecosystem: "npm"}, Reasons: []string{"before_gap:unresolved_dependency"}}}
	if clears, _ := c.run(t); len(clears) != 2 {
		t.Fatalf("clears = %+v", clears)
	}
}

// The conclusion is no part of the receipt, so a signed or replayed comparison cannot carry it.
func TestSeveralCopiesStayOutOfTheReceipt(t *testing.T) {
	var row detailRow
	if err := json.Unmarshal([]byte(unpairedRow), &row); err != nil {
		t.Fatal(err)
	}
	with, err := canonicalJSON(Result{undecided: undecided{bound: true, rows: map[string]detailRow{row.ID: row}}})
	if err != nil {
		t.Fatal(err)
	}
	without, err := canonicalJSON(Result{})
	if err != nil || string(with) != string(without) {
		t.Fatalf("receipt changed: %s", with)
	}
}

// A comparison that was split joins the keys each part names for the same row.
func TestUndecidedRowsJoinTheKeysOfAllParts(t *testing.T) {
	var row detailRow
	if err := json.Unmarshal([]byte(unpairedRow), &row); err != nil {
		t.Fatal(err)
	}
	left, right := row, row
	left.Keys, right.Keys = row.Keys[:1], row.Keys[1:]
	first := rowCheck{rows: map[string]detailRow{row.ID: left}}
	second := rowCheck{rows: map[string]detailRow{row.ID: right}}
	joined := first.undecidedRows()
	joined.join(second.undecidedRows())
	if got := joined.rows[row.ID].Keys; len(joined.rows) != 1 || !slices.Equal(got, row.Keys) {
		t.Fatalf("keys = %v", got)
	}
}
