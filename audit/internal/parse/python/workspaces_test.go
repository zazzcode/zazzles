package python

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

func TestUVWorkspaceDeclarations(t *testing.T) {
	lock := []byte(`
version = 1
revision = 3
requires-python = "==3.12.2"
[manifest]
members = ["fixture-worker"]
[[package]]
name = "fixture-worker"
version = "1.0.0"
source = { editable = "members/worker" }
[[package]]
name = "fixture-controller"
version = "1.0.0"
source = { registry = "https://pypi.org/simple" }
`)
	root, ok := SanitizeDeclarations([]byte(`
[tool.uv.workspace]
members = ["members/*"]
exclude = ["members/ignored"]
`))
	if !ok {
		t.Fatal("workspace root declarations unavailable")
	}
	file := "members/worker/pyproject.toml"
	if inputs := WorkspaceDeclarations(lock, root); !slices.Equal(inputs, []string{file}) {
		t.Fatalf("unexpected captured workspace declarations: %v", inputs)
	}
	member := []byte(`
[project]
name = "fixture-worker"
dependencies = ["fixture-controller>=1.0.0"]
`)
	graph := CopyGraph("uv.lock", lock, root, map[string][]byte{file: member}, false, nil, "all")
	if !slices.ContainsFunc(graph.Edges, func(e facts.Edge) bool {
		return e.Manifest == file && e.Workspace == "members/worker" && e.Group == "default" &&
			e.Range == ">=1.0.0" && graph.Nodes[e.To].Public
	}) {
		t.Fatalf("workspace evidence lost the member declaration: %+v", graph.Edges)
	}
}
