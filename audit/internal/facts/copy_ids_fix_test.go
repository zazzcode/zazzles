package facts_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
)

// fixtureCopies assesses a lockfile fixture with every copy of the flagged packages affected.
func fixtureCopies(t *testing.T, ecosystem, stage string) map[string]facts.Copy {
	t.Helper()
	name, read := "package-lock.json", npm.CopyGraph
	if ecosystem == "pnpm" {
		name, read = "pnpm-lock.yaml", pnpm.CopyGraph
	}
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "ids", stage, ecosystem, name))
	if err != nil {
		t.Fatal(err)
	}
	graph, err := read(data, []string{"."})
	if err != nil {
		t.Fatal(err)
	}
	project := model.Project{Dir: ".", Ecosystem: ecosystem, Status: "audited", Workspaces: []string{"."}}
	seen := map[string]bool{}
	for _, node := range graph.Nodes {
		key := node.Name + "@" + node.Version
		if slices.Contains([]string{"qs", "debug", "orphan"}, node.Name) && !seen[key] {
			seen[key] = true
			project.Libraries = append(project.Libraries, model.Library{Name: node.Name, Version: node.Version, Scope: "prod",
				Advisories: []model.Advisory{{IDs: []string{"GHSA-" + node.Name}, Severity: "high", Affected: "<99.0.0", Source: "npm"}}})
		}
	}
	model.SortLibraries(project.Libraries)
	assessment := facts.Assess(graph, project, "all", nil, npm.MatchRange)
	copies := map[string]facts.Copy{}
	for _, c := range assessment.Copies {
		if c.ID == "" || copies[c.ID].ID != "" {
			t.Fatalf("%s %s: copy %s has a missing or repeated ID", ecosystem, stage, c.Location)
		}
		copies[c.ID] = c
	}
	return copies
}

func TestCopyIDsPersistAcrossFix(t *testing.T) {
	for _, ecosystem := range []string{"npm", "pnpm"} {
		t.Run(ecosystem, func(t *testing.T) {
			before, after := fixtureCopies(t, ecosystem, "before"), fixtureCopies(t, ecosystem, "after")
			find := func(copies map[string]facts.Copy, name, anchor string) facts.Copy {
				for _, c := range copies {
					if c.Name == name && c.Anchor == anchor {
						return c
					}
				}
				t.Fatalf("no %s copy with anchor %s in %v", name, anchor, copies)
				return facts.Copy{}
			}
			upgraded := find(before, "qs", "package.json>express>qs")
			if upgraded.Version != "6.5.1" || find(after, "qs", "package.json>express>qs").Version != "6.5.3" {
				t.Fatal("fixture does not upgrade qs in place")
			}
			if _, kept := after[upgraded.ID]; !kept {
				t.Fatal("the upgraded copy lost its ID")
			}
			removed := find(before, "debug", "package.json>express>send>debug")
			if _, kept := after[removed.ID]; kept {
				t.Fatal("the removed copy's ID is still present")
			}
			for id, c := range before {
				if id == removed.ID {
					continue
				}
				if later, kept := after[id]; !kept || later.Anchor != c.Anchor {
					t.Errorf("untouched copy %s (%s) lost its ID", c.Location, c.Anchor)
				}
			}
			for _, copies := range []map[string]facts.Copy{before, after} {
				for id, c := range copies {
					if c.Version != "" && strings.Contains(id, c.Version) || !c.AnchorFallback && strings.Contains(c.Anchor, c.Version) {
						t.Errorf("ID or anchor of %s carries its version", c.Location)
					}
				}
			}
			orphans := 0
			for _, c := range before {
				if c.Name == "orphan" {
					orphans++
					if !c.AnchorFallback || c.Anchor != "unattributed>"+c.Location {
						t.Fatalf("a copy without a path lacks its fallback anchor: %+v", c)
					}
				}
			}
			if orphans != 1 {
				t.Fatalf("fixture has %d unattributed copies", orphans)
			}
		})
	}
}
