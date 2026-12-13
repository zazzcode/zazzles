package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// agentIntakePath holds bundles produced by this module's own runs for the Agent's intake tests,
// kept current by TestAgentIntakeBundlesCurrent. Each raw/run.json omits the run's timings and
// cache use.
var agentIntakePath = filepath.Join("..", "testdata", "agent-intake")

// TestAgentIntakeBundlesCurrent regenerates the Agent intake bundles with -update and asserts
// that the saved ones equal current output.
func TestAgentIntakeBundlesCurrent(t *testing.T) {
	for name, run := range map[string]func(t *testing.T) string{
		"python-eol-plan": func(t *testing.T) string {
			return pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil), nil)
		},
	} {
		t.Run(name, func(t *testing.T) {
			out := run(t)
			files := map[string][]byte{}
			for _, file := range []string{"findings.json", companionName, digestName, dependenciesName} {
				files[file] = get(t, filepath.Join(out, file))
			}
			for file := range manifestFiles(t, out) {
				if strings.HasPrefix(file, "raw/") {
					files[file] = get(t, filepath.Join(out, filepath.FromSlash(file)))
				}
			}
			files["raw/run.json"] = withoutRunRecord(t, get(t, filepath.Join(out, "raw", "run.json")))
			for file, data := range files {
				golden := filepath.Join(agentIntakePath, name, filepath.FromSlash(file))
				if *update {
					put(t, golden, data)
				}
				if !bytes.Equal(data, get(t, golden)) {
					t.Errorf("%s/%s differs from the saved bundle; regenerate with -update", name, file)
				}
			}
		})
	}
}
