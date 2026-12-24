package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/installed"
)

func TestInstalledCommand(t *testing.T) {
	repo := t.TempDir()
	write := func(name, data string) string {
		t.Helper()
		file := filepath.Join(repo, name)
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		return file
	}
	git := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("/usr/bin/git", append([]string{"-C", repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	write("package.json", `{"name":"app","dependencies":{"leaf":"1.0.0"}}`)
	write("package-lock.json", `{"name":"app","lockfileVersion":3,"packages":{"":{"name":"app","dependencies":{"leaf":"1.0.0"}},"node_modules/leaf":{"version":"1.0.0"}}}`)
	git("init", "-q")
	git("add", ".")
	git("commit", "-qm", "fixture")
	revision := git("rev-parse", "HEAD")
	write("node_modules/leaf/package.json", `{"name":"leaf","version":"1.0.0"}`)
	statement := write("install.json", `{"project":"npm:.","platform":"linux/arm64","runtime":"node 26","command":"npm ci","scripts":"off"}`)
	unknown := write("unknown.json", `{"project":"npm:.","platform":"linux/arm64","runtime":"node 26","command":"npm ci","scripts":"off","complete":true}`)

	var out, diag bytes.Buffer
	if exit := Run([]string{"installed", repo, revision, repo, statement}, nil, &out, &diag); exit != 0 {
		t.Fatalf("exit %d: %s", exit, diag.String())
	}
	var list installed.List
	if err := json.Unmarshal(out.Bytes(), &list); err != nil || !list.Complete || len(list.Packages) != 1 || list.Packages[0].Name != "leaf" {
		t.Fatalf("list %+v, error %v", list, err)
	}
	out.Reset()
	if exit := Run([]string{"installed", repo, revision, repo, unknown}, nil, &out, &diag); exit != 1 || out.Len() != 0 {
		t.Fatalf("an unknown field: exit %d, output %s", exit, out.String())
	}
}
