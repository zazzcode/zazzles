package cli

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/testgraph"
)

// largeGraph holds the one bundle built from the synthetic large graph. Building it costs
// about a minute under the race detector, so the size-budget tests share it and only read it.
var largeGraph struct {
	once sync.Once
	dir  string
	out  string
}

// largeGraphBundle ingests testgraph.Build(30, 190, 700) once per test binary and returns the
// bundle directory. Callers must not write to it. runIsolated removes it.
func largeGraphBundle(t *testing.T) string {
	t.Helper()
	largeGraph.once.Do(func() {
		dir, err := os.MkdirTemp("", "zazzles-audit-large-graph-")
		if err != nil {
			t.Fatal(err)
		}
		largeGraph.dir = dir
		graph := testgraph.Build(30, 190, 700)
		target := filepath.Join(dir, "target")
		put(t, filepath.Join(target, "package.json"), graph.Manifest)
		put(t, filepath.Join(target, "package-lock.json"), graph.Lockfile)
		audit := filepath.Join(dir, "audit.json")
		put(t, audit, graph.Audit)
		env := testEnv()
		env.advisoryTransport = adviceTransport(noAdvisoryLookup)
		env.packageTransport = graph.Registry()
		out := filepath.Join(dir, "out")
		expect(t, 0, env, "ingest", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0",
			"--no-cache", "--npm-all", audit, "--npm-prod", audit)
		largeGraph.out = out
	})
	if largeGraph.out == "" {
		t.Fatal("the shared large-graph bundle was not built; see the first test that needed it")
	}
	return largeGraph.out
}
