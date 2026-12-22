package cli

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/testgraph"
)

// skipUnderRace skips a test that only builds and measures the synthetic large graph
// when the race detector is on. Such a test starts no goroutines of its own, and the
// worker pools its ingest runs are raced by smaller tests in this package
// (TestConcurrentFetchEqualsSequential, the shared-cache tests), so the detector only
// multiplies its cost. CI runs every test that calls this again without -race; see
// tools/testselect. A test that calls it must be a top-level TestXxx function.
func skipUnderRace(t *testing.T) {
	t.Helper()
	if raceDetector {
		t.Skip("builds and measures large data with no goroutines of its own; CI runs it without -race")
	}
}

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
	// The first caller builds the bundle in its own environment, which every later caller
	// then reads.
	serial(t)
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
