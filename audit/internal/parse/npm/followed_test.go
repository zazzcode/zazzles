package npm

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// Where a manifest declares a name twice, npm follows dev, then optional, then peer, then prod. The edges keep the other line.
func TestCopyGraphNamesTheDeclarationThatNpmFollows(t *testing.T) {
	graph, err := CopyGraph([]byte(`{"lockfileVersion":3,"packages":{
		"":{"dependencies":{"zz-p":"^1.0.0","zz-o":"^1.0.0","zz-r":"^2.0.0"},"optionalDependencies":{"zz-o":"^1.1.0"},"peerDependencies":{"zz-q":">=1.0.0","zz-r":"^3.0.0"},
			"devDependencies":{"zz-p":"^1.2.0","zz-q":"^1.5.0","zz-d":"^1.0.0"}},
		"node_modules/zz-p":{"version":"1.2.0"},"node_modules/zz-o":{"version":"1.2.0"},"node_modules/zz-q":{"version":"1.5.0"},"node_modules/zz-d":{"version":"1.0.0"},"node_modules/zz-r":{"version":"2.0.1"}}}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []facts.Edge{
		{Manifest: "package.json", Name: "zz-p", Range: "^1.2.0", Kind: "dev", To: "node_modules/zz-p"},
		{Manifest: "package.json", Name: "zz-q", Range: "^1.5.0", Kind: "dev", To: "node_modules/zz-q"},
		{Manifest: "package.json", Name: "zz-r", Range: "^3.0.0", Kind: "peer", To: "node_modules/zz-r"},
	}
	if !slices.Equal(graph.Followed, want) {
		t.Errorf("%+v", graph.Followed)
	}
	for _, e := range graph.Edges {
		if e.Name == "zz-q" && e.Kind != "peer" || (e.Name == "zz-p" || e.Name == "zz-r") && e.Kind != "prod" {
			t.Errorf("an edge changed: %+v", e)
		}
	}
}
