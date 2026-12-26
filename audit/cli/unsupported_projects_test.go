package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// An ecosystem that Audit recognizes and does not audit keeps its run record, findings and exit code.
// The expected text is what the build before the ecosystem table wrote.
func TestUnsupportedProjectsUnchanged(t *testing.T) {
	const project = `"dir":".","name":".","language":"LANG","ecosystem":"ECO","workspaces":["."],"tool":{"name":"","version":""},` +
		`"status":"unsupported","reason":"unsupported ecosystem: ECO","inputs":[],` +
		`"counts":{"critical":0,"high":0,"moderate":0,"low":0,"info":0,"unknown":0,"libraries":0},"libraries":[]`
	const record = `[{"project":{` + project + `},"outcome":"unsupported","outcome_reason":"unsupported ecosystem: ECO","passes":[]}]`
	const finding = `[{` + project + `,"support":SUPPORT}]`
	const remediation = `{"projects":[{"dir":".","ecosystem":"ECO","copies":"unsupported","reasons":["ecosystem"]}]}`
	for _, tc := range []struct{ file, data, ecosystem, language string }{
		{"pom.xml", "<project><modelVersion>4.0.0</modelVersion><groupId>g</groupId><artifactId>a</artifactId><version>1</version></project>\n", "jvm", "JVM"},
		{"go.mod", "module example.com/a\n\ngo 1.25\n", "go", "Go"},
	} {
		t.Run(tc.ecosystem, func(t *testing.T) {
			target, out := t.TempDir(), filepath.Join(t.TempDir(), "out")
			put(t, filepath.Join(target, tc.file), []byte(tc.data))
			expect(t, 3, testEnv(), "run", "--target", target, "--out", out)
			var run, findings map[string]json.RawMessage
			for name, into := range map[string]*map[string]json.RawMessage{"raw/run.json": &run, "findings.json": &findings} {
				data, err := os.ReadFile(filepath.Join(out, name))
				if err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(data, into); err != nil {
					t.Fatal(err)
				}
			}
			var saved []struct{ Support json.RawMessage }
			if err := json.Unmarshal(findings["projects"], &saved); err != nil || len(saved) != 1 || !strings.Contains(string(saved[0].Support), `"lockfile_not_readable"`) {
				t.Fatalf("support dates: %v %s", err, findings["projects"])
			}
			words := strings.NewReplacer("ECO", tc.ecosystem, "LANG", tc.language, "SUPPORT", string(saved[0].Support))
			for _, check := range []struct {
				name string
				got  json.RawMessage
				want string
			}{{"run record", run["projects"], record}, {"findings", findings["projects"], finding}, {"remediation", findings["remediation"], remediation}} {
				var got, want bytes.Buffer
				if json.Compact(&got, check.got) != nil || json.Compact(&want, []byte(words.Replace(check.want))) != nil || got.String() != want.String() {
					t.Errorf("%s:\n got %s\nwant %s", check.name, got.String(), want.String())
				}
			}
		})
	}
}
