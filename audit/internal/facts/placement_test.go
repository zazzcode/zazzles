package facts

import (
	"fmt"
	"testing"
)

func TestDependencyPaths(t *testing.T) {
	graph := Graph{Nodes: map[string]Node{
		"a": {Name: "holder", Version: "1.0.0"}, "b": {Name: "example", Version: "1.0.0"}, "c": {Name: "example", Version: "2.0.0"},
	}, Edges: []Edge{
		{To: "a", Name: "holder", Kind: "prod", Manifest: "apps/a/package.json"},
		{From: "a", To: "b", Name: "alias", Kind: "prod"},
		{To: "b", Name: "example", Kind: "dev", Manifest: "package.json"},
		{To: "c", Name: "example", Kind: "prod", Manifest: "package.json"},
	}}
	key := RecordKey{"example", "1.0.0"}
	for _, production := range []bool{false, true} {
		got := DependencyPaths(graph, map[RecordKey]bool{key: true}, production)
		want := "[{apps/a [holder alias]} {. [example]}]"
		if production {
			want = "[{apps/a [holder alias]}]"
		}
		if len(got) != 1 || fmt.Sprint(got[key]) != want {
			t.Errorf("production %t: %v", production, got)
		}
	}
}
