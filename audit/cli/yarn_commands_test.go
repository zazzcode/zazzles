package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

// yarnCommandsDir is the Yarn harness's recorded data: the journey fixture and the confirmed
// command text.
const yarnCommandsDir = "../testdata/yarn-commands"

// journeyReleases is what the test registry publishes for the journey fixture: the harness's
// releases of its packages.
var journeyReleases = map[string]map[string]map[string]string{
	"zz-child":  {"1.0.0": {}, "1.0.1": {}, "2.0.0": {}},
	"zz-parent": {"1.0.0": {"zz-child": "^1.0.0"}, "1.1.0": {"zz-child": "^1.0.0"}},
	"zz-tool":   {"1.0.0": {}, "1.1.0": {}},
}

// journeyRegistry answers from journeyReleases, every release published a year before the run.
func journeyRegistry(req *http.Request) (*http.Response, error) {
	name := strings.TrimPrefix(req.URL.Path, "/")
	versions, ok := journeyReleases[name]
	if !ok {
		return noAdvisoryLookup(req)
	}
	releases, times := map[string]any{}, map[string]string{}
	for version, deps := range versions {
		releases[version] = map[string]any{"name": name, "version": version, "dependencies": deps,
			"dist": map[string]string{"tarball": "https://registry.npmjs.org/" + name + "/-/" + name + "-" + version + ".tgz"}}
		times[version] = fixedTime.AddDate(-1, 0, 0).Format(time.RFC3339)
	}
	data, _ := json.Marshal(map[string]any{"name": name, "versions": releases, "time": times})
	return releaseReply(data)
}

// journeyOSV is a fake OSV-Scanner answer for the journey lockfile: zz-child 1.0.0 (fixed in
// 1.0.1) and zz-tool 1.0.0 (fixed in 1.1.0) are affected, zz-parent 1.0.0 is not.
func journeyOSV() []byte {
	pkg := func(name, fixed string, n int) string {
		head := fmt.Sprintf(`{"package":{"name":%q,"version":"1.0.0","ecosystem":"npm","purl":"pkg:npm/%s@1.0.0"}`, name, name)
		if fixed == "" {
			return head + "}"
		}
		id := fmt.Sprintf("GHSA-zzzz-zzzz-%04d", n)
		return head + fmt.Sprintf(`,"groups":[{"ids":[%q],"aliases":[%q],"max_severity":"7.5"}],"vulnerabilities":[{"id":%q,"summary":"invented",`+
			`"affected":[{"package":{"ecosystem":"npm","name":%q,"purl":"pkg:npm/%s"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":%q}]}]}]}]}`,
			id, id, id, name, name, fixed)
	}
	return []byte(`{"results":[{"source":{"path":"yarn.lock","type":"lockfile"},"packages":[` +
		strings.Join([]string{pkg("zz-child", "1.0.1", 1), pkg("zz-parent", "", 0), pkg("zz-tool", "1.1.0", 2)}, ",") + `]}]}`)
}

// journeyCommands is the confirmed command text of a recorded journey case on a line.
func journeyCommands(t *testing.T, line int, name string) []string {
	t.Helper()
	var c struct {
		Records []struct {
			Line     int      `json:"line"`
			Case     string   `json:"case"`
			Result   string   `json:"result"`
			Commands []string `json:"commands"`
		} `json:"records"`
	}
	if err := json.Unmarshal(get(t, filepath.Join(yarnCommandsDir, "confirmations.json")), &c); err != nil {
		t.Fatal(err)
	}
	for _, r := range c.Records {
		if r.Line == line && r.Case == name && r.Result == "confirmed" {
			return r.Commands
		}
	}
	t.Fatalf("no confirmed record of %s on Yarn %d", name, line)
	return nil
}

// AC10 of Audit 22: on the journey fixture of each Yarn line, `audit run --remediation-facts`
// with no network writes the Commands run condition, an install row for zz-tool (declared
// ~1.0.0, fixed in 1.1.0) and a refresh row for zz-child, each with the recorded command (the
// Yarn 1 refresh has template_not_implemented); the bundle validates, and its raw replay gives the
// same dependencies.jsonl and digest.md. A Berry lockfile below metadata 8 writes no command.
func TestYarnDigestCommands(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name, lock, condition string
		line                  int
	}{
		{"Yarn 1", "1/yarn.lock", "Commands: Yarn 1.", 1},
		{"Yarn 4", "4/yarn.lock", "Commands: Yarn 4.", 4},
		{"metadata 6", "4/yarn.lock", "Commands: none; the Yarn version is not known.", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := t.TempDir()
			put(t, filepath.Join(target, "package.json"), get(t, filepath.Join(yarnCommandsDir, "journey", "package.json")))
			lock := get(t, filepath.Join(yarnCommandsDir, "journey", filepath.FromSlash(tc.lock)))
			if tc.line == 0 {
				lock = bytes.Replace(lock, []byte("  version: 10\n"), []byte("  version: 6\n"), 1)
			}
			put(t, filepath.Join(target, "yarn.lock"), lock)
			// A referenced package is updated; Yarn 4 would remove an unreferenced one without a command.
			put(t, filepath.Join(target, "index.js"), []byte("require('zz-tool')\n"))
			yarnScanner(t, journeyOSV(), 1, "")
			env := testEnv()
			env.advisoryTransport = adviceTransport(noAdvisoryLookup)
			env.packageTransport = adviceTransport(journeyRegistry)
			out := filepath.Join(t.TempDir(), "out")
			expect(t, 0, env, "run", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0")
			if mode, err := schema.ValidateBundle(out, recommendationEvaluator); err != nil || mode != schema.Current {
				t.Fatalf("bundle does not validate: %s %v", mode, err)
			}
			if digest := string(get(t, filepath.Join(out, "digest.md"))); !strings.Contains(digest, " "+tc.condition) {
				t.Errorf("digest.md lacks %q", tc.condition)
			}
			records := map[string]depdigest.Record{}
			for _, r := range digestRecords(t, out) {
				records[r.ID] = r
			}
			refresh, ok := records["pkg:.:refresh:zz-child"]
			if !ok || refresh.Action == nil {
				t.Fatalf("no refresh row for zz-child: %v", slices.Sorted(maps.Keys(records)))
			}
			install, ok := records["dep:package.json:zz-tool"]
			if !ok || install.Action == nil || install.Action.Class != "bump" || install.Action.Target != "1.1.0" {
				t.Fatalf("zz-tool is not an install to 1.1.0: %+v", install.Action)
			}
			switch tc.line {
			case 4:
				if want := journeyCommands(t, 4, "journey-refresh"); !slices.Equal(refresh.Action.Commands, want) {
					t.Errorf("refresh commands %q, the record ran %q", refresh.Action.Commands, want)
				}
			case 1:
				if len(refresh.Action.Commands) != 0 || refresh.Action.CommandReason != "template_not_implemented" {
					t.Errorf("Yarn 1 refresh %+v", refresh.Action)
				}
			}
			switch tc.line {
			case 1, 4:
				if want := journeyCommands(t, tc.line, "journey-install"); !slices.Equal(install.Action.Commands, want) {
					t.Errorf("install commands %q, the record ran %q", install.Action.Commands, want)
				}
			default:
				if install.Action.CommandReason != "template_unverified" {
					t.Errorf("install reason %q", install.Action.CommandReason)
				}
				for id, r := range records {
					if r.Action != nil && len(r.Action.Commands) != 0 {
						t.Errorf("%s has commands %q on an unknown Yarn line", id, r.Action.Commands)
					}
				}
				if refresh.Action.CommandReason != "template_unverified" {
					t.Errorf("refresh reason %q", refresh.Action.CommandReason)
				}
			}
			env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
			replay := filepath.Join(t.TempDir(), "replay")
			expect(t, 0, env, "ingest", "--raw", out, "--out", replay)
			if !bytes.Equal(get(t, filepath.Join(out, "dependencies.jsonl")), get(t, filepath.Join(replay, "dependencies.jsonl"))) {
				t.Error("raw replay does not reproduce dependencies.jsonl")
			}
			live := digestGenerated.ReplaceAll(get(t, filepath.Join(out, "digest.md")), []byte("generated `-`"))
			again := digestGenerated.ReplaceAll(get(t, filepath.Join(replay, "digest.md")), []byte("generated `-`"))
			if !bytes.Equal(live, again) {
				t.Error("raw replay does not reproduce digest.md")
			}
		})
	}
}

// TestYarnRemovalNamesInstallScript: a Yarn 4 package without a reference or a command becomes
// remove-unused, and the row itself says that its install script is unknown.
func TestYarnRemovalNamesInstallScript(t *testing.T) {
	parallel(t)
	target := t.TempDir()
	put(t, filepath.Join(target, "package.json"), get(t, filepath.Join(yarnCommandsDir, "journey", "package.json")))
	put(t, filepath.Join(target, "yarn.lock"), get(t, filepath.Join(yarnCommandsDir, "journey", "4", "yarn.lock")))
	yarnScanner(t, journeyOSV(), 1, "")
	env := testEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = adviceTransport(journeyRegistry)
	out := filepath.Join(t.TempDir(), "out")
	expect(t, 0, env, "run", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0")
	if mode, err := schema.ValidateBundle(out, recommendationEvaluator); err != nil || mode != schema.Current {
		t.Fatalf("bundle does not validate: %s %v", mode, err)
	}
	for _, r := range digestRecords(t, out) {
		if r.ID == "dep:package.json:zz-tool" && (r.Action.Class != "remove-unused" || !slices.Contains(r.Notes, "install_script_unknown")) {
			t.Errorf("zz-tool: %+v, notes %q", r.Action, r.Notes)
		}
	}
	const text = "Read `scripts` in its published `package.json` before you remove it."
	// The digest has the entry of the row when the steps stand on no page.
	if !strings.Contains(string(get(t, filepath.Join(withoutItsPage(t, out), "digest.md"))), text) {
		t.Errorf("digest.md lacks %q", text)
	}
}
