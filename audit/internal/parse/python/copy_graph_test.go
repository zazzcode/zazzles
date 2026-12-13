package python

import (
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

const pipenvOn39 = `{
 "_meta":{"pipfile-spec":6,"requires":{"python_full_version":"3.9.18"},
   "sources":[{"name":"pypi","url":"https://pypi.org/simple","verify_ssl":true}]},
 "default":{
   "zz-old":{"version":"==1.0.0","index":"pypi","markers":"python_version < '3.11'"},
   "zz-new":{"version":"==1.0.0","index":"pypi","markers":"python_full_version >= '3.12.0'"}
 },
 "develop":{}
}`

const uvOn = `version = 1
revision = 3
requires-python = "==3.9.18"
[[package]]
name = "zz-app"
version = "0.1.0"
source = { virtual = "." }
dependencies = [{ name = "zz-old", marker = "python_version < '3.11'" }]
[package.metadata]
requires-dist = [{ name = "zz-old", specifier = "==1.0.0", marker = "python_version < '3.11'" }]
[[package]]
name = "zz-old"
version = "1.0.0"
source = { registry = "https://pypi.org/simple" }
`

const uvManifest = `[project]
name = "zz-app"
version = "0.1.0"
requires-python = "==3.9.18"
dependencies = ["zz-old==1.0.0; python_version < '3.11'"]
`

func names(graph facts.Graph) map[string]string {
	out := map[string]string{}
	for _, node := range graph.Nodes {
		out[node.Name] = node.ExcludedBy
	}
	return out
}

// TestCopyGraphIn: a prebuilt environment overrides the lock's own Python binding, so a
// projected graph is evaluated on the projected line; CopyGraph keeps the lock binding.
func TestCopyGraphIn(t *testing.T) {
	markers := &model.PythonMarkers{Version: "3.9.18", Platform: "linux", Machine: "x86_64"}
	current := CopyGraph("Pipfile.lock", []byte(pipenvOn39), nil, nil, true, markers, "all")
	if got := names(current); got["zz-old"] != "" || len(got) != 1 {
		t.Fatalf("current graph on 3.9.18: %v", got)
	}
	env := map[string]string{"python_version": "3.12", "python_full_version": "line:3.12", "sys_platform": "linux"}
	projected := CopyGraphIn("Pipfile.lock", []byte(pipenvOn39), nil, nil, true, env, "all")
	got := names(projected.Graph)
	if _, old := got["zz-old"]; old || len(got) != 1 {
		t.Fatalf("projected graph keeps the lock binding: %v", got)
	}
	for _, node := range projected.Nodes {
		if node.Environment["python_full_version"] != "line:3.12" || node.Environment["sys_platform"] != "linux" {
			t.Fatalf("projected environment %v", node.Environment)
		}
	}
	if env["python_full_version"] != "line:3.12" || len(env) != 3 {
		t.Fatalf("caller's environment changed: %v", env)
	}
	// A rooted uv graph: the lock's exact requires-python binds 3.9.18 today; on the projected
	// line the marker edge is excluded and reported.
	rooted := CopyGraphIn("uv.lock", []byte(uvOn), []byte(uvManifest), nil, true, env, "all")
	excluded := false
	for _, edge := range rooted.Edges {
		if edge.Name == "zz-old" && edge.Reason == "marker_excluded" && edge.From != "" {
			excluded = true
		}
	}
	if !excluded {
		t.Fatalf("projected uv edge not excluded: %+v", rooted.Edges)
	}
}
