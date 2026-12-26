package maveninv

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

func packageOf(name, scope string, direct bool) inventory.Package {
	return inventory.Package{Name: "g:" + name, Version: "1", Scope: scope, Dev: scope == "test", Direct: direct}
}

// edges reads "a>b" as an edge between two packages; an empty side is the module itself.
func edges(texts ...string) (out []inventory.Edge) {
	id := func(name string) string {
		if name == "" {
			return ""
		}
		return "g:" + name + "@1"
	}
	for _, text := range texts {
		from, to, _ := strings.Cut(text, ">")
		out = append(out, inventory.Edge{From: id(from), To: id(to)})
	}
	return out
}

// scan lists packages; a name with "!" has an advisory.
func scan(names ...string) []byte {
	var rows []string
	for _, name := range names {
		name, vulnerable := strings.CutSuffix(name, "!")
		records := ""
		if vulnerable {
			records = fmt.Sprintf(`{"id":"GHSA-2222-2222-2222","affected":[{"package":{"ecosystem":"Maven","name":"g:%s"},"ranges":[{"type":"ECOSYSTEM","events":[{"introduced":"0"},{"fixed":"2"}]}]}]}`, name)
		}
		rows = append(rows, fmt.Sprintf(`{"package":{"name":"g:%s","version":"1","ecosystem":"Maven"},"vulnerabilities":[%s]}`, name, records))
	}
	return []byte(`{"results":[{"source":{"type":"sbom"},"packages":[` + strings.Join(rows, ",") + `]}]}`)
}

func describe(l model.Library) string {
	var paths []string
	for _, p := range l.Paths {
		paths = append(paths, p.Workspace+" "+strings.ReplaceAll(strings.Join(p.Chain, ">"), "g:", ""))
	}
	return fmt.Sprintf("%s %s direct=%v %d %s", l.Name, l.Scope, l.Direct, l.PathCount, strings.Join(paths, ", "))
}

// Two modules hold d: app through the test-scoped t, lib by its own declaration.
func two() inventory.Inventory {
	return inventory.Inventory{Modules: []inventory.Module{
		{Path: "app", Packages: []inventory.Package{packageOf("t", "test", true), packageOf("d", "test", false)}, Edges: edges(">t", "t>d", "d>t")},
		{Path: "lib", Packages: []inventory.Package{packageOf("d", "compile", true)}, Edges: edges(">d", "d>")},
	}}
}

func TestLibraries(t *testing.T) {
	for _, c := range []struct {
		scope string
		want  []string
	}{
		// app has a cycle, and lib an edge back to the module: both are walked once.
		{"all", []string{"g:d prod direct=true 2 lib d, app t>d", "g:t dev direct=true 1 app t"}},
		{"prod", []string{"g:d prod direct=true 1 lib d"}},
		{"dev", []string{"g:t dev direct=true 1 app t"}},
	} {
		libraries, err := Libraries(scan("t!", "d!"), two(), c.scope)
		var got []string
		for _, l := range libraries {
			got = append(got, describe(l))
		}
		slices.Sort(got)
		if err != nil || !slices.Equal(got, c.want) {
			t.Errorf("%s: %q %v", c.scope, got, err)
		}
	}
}

func TestLibrariesCoverage(t *testing.T) {
	libraries, err := Libraries(scan("d!"), two(), "all")
	var missing NotExamined
	if !errors.As(err, &missing) || missing != 1 || len(libraries) != 1 {
		t.Errorf("%d libraries, %v", len(libraries), err)
	}
	if libraries, err := Libraries(scan("t", "d", "other!"), two(), "all"); err == nil || libraries != nil || errors.As(err, &missing) {
		t.Errorf("a vulnerable package that the inventory does not hold: %v %v", libraries, err)
	}
}

// Twenty layers of two packages have 2^20 routes. Five are kept and all are counted.
func TestPathsOfManyRoutes(t *testing.T) {
	m := inventory.Module{Path: "."}
	above := []string{""}
	for layer := range 20 {
		names := []string{fmt.Sprint("a", layer), fmt.Sprint("b", layer)}
		for _, name := range names {
			m.Packages = append(m.Packages, packageOf(name, "compile", layer == 0))
			for _, from := range above {
				m.Edges = append(m.Edges, edges(from+">"+name)...)
			}
		}
		above = names
	}
	var names []string
	for _, p := range m.Packages {
		names = append(names, strings.TrimPrefix(p.Name, "g:"))
	}
	libraries, err := Libraries(scan(append(names[:len(names)-1:len(names)-1], "b19!")...), inventory.Inventory{Modules: []inventory.Module{m}}, "all")
	if err != nil || len(libraries) != 1 || len(libraries[0].Paths) != maxPaths || libraries[0].PathCount != 1<<19 {
		t.Fatalf("%v %v", libraries, err)
	}
}
