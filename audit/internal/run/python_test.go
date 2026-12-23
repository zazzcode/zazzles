package run

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestPinned(t *testing.T) {
	for line, want := range map[string]bool{
		"flask": false, "Flask==2.2.5": true, "Flask==2.*": false,
		"foo[extra,another]==1!2.3rc1.post2.dev3+local":                  true,
		`requests == 2.19.1 ; python_version < "3.13" --hash=sha256:abc`: true,
		"requests>=1.0": false, "requests==1,==2": false,
		"requests @ https://example.org/file.whl": false, "-e ./pkg": false,
		"# a comment": true, "--index-url https://example.org/simple": true,
		"-r base.txt": true, "-c constraints.txt": true, "-r https://example.org/r.txt": false,
		"-r ../../secret.txt": false,
	} {
		if got := pinned(line); got != want {
			t.Errorf("pinned(%q) = %t, want %t", line, got, want)
		}
	}
	dir := t.TempDir()
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("requirements.txt", "-r base.txt\n-c constraints.txt\n")
	write("base.txt", "requests==2.19.1 \\\n  --hash=sha256:abcd\n")
	write("constraints.txt", "Flask==2.2.5\n")
	input := PreparePython(dir, "requirements.txt")
	if input.Status != "" || string(input.Snapshot) != "requests==2.19.1\n" || len(input.Files) != 3 {
		t.Fatalf("unexpected snapshot: %+v", input)
	}
	write("constraints.txt", "-r requirements.txt\n")
	if got := PreparePython(dir, "requirements.txt"); got.Status != "failed" {
		t.Fatalf("cycle accepted: %+v", got)
	}
	if err := os.Symlink(filepath.Join(t.TempDir(), "outside.txt"), filepath.Join(dir, "escape.txt")); err != nil {
		t.Fatal(err)
	}
	write("requirements.txt", "-r escape.txt\n")
	if got := PreparePython(dir, "requirements.txt"); got.Status != "failed" {
		t.Fatalf("symlink escape accepted: %+v", got)
	}
	if err := os.Mkdir(filepath.Join(dir, "regular"), 0700); err != nil {
		t.Fatal(err)
	}
	write("regular/nested.txt", "-r ../base.txt\n")
	if err := os.Symlink(t.TempDir(), filepath.Join(dir, "linked")); err != nil {
		t.Fatal(err)
	}
	for _, include := range []string{"linked/../base.txt", "missing/../base.txt"} {
		write("requirements.txt", "-r "+include+"\n")
		if got := PreparePython(dir, "requirements.txt"); got.Status != "failed" {
			t.Fatalf("accepted invalid traversal %s: %+v", include, got)
		}
	}
	write("requirements.txt", "-r regular/../base.txt\n-r regular/nested.txt\n")
	if got := PreparePython(dir, "requirements.txt"); got.Status != "" || string(got.Snapshot) != "requests==2.19.1\n" {
		t.Fatalf("rejected valid traversal: %+v", got)
	}
	write("requirements.txt", "Flask==2.\\\n2.5 \\\n# end the logical line\nrequests==2.19.1\n")
	if got := PreparePython(dir, "requirements.txt"); got.Status != "" || string(got.Snapshot) != "Flask==2.2.5\nrequests==2.19.1\n" {
		t.Fatalf("incorrect continuation or comment handling: %+v", got)
	}
	write("requirements.txt", "Flask==2.*\n")
	if got := PreparePython(dir, "requirements.txt"); got.Status != "unpinned" {
		t.Fatalf("wildcard accepted: %+v", got)
	}
}

func TestDetectPython(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"requirements.txt":             "requests==2.32.3\n",
		"nested/requirements/base.txt": "requests==2.32.3\n",
		"nested/requirements/dev.txt":  "-r base.txt\nJinja2==2.10\n",
		"uv/uv.lock":                   "version = 1\n",
		"uv/requirements.txt":          "should-never-run\n",
		"poetry/poetry.lock":           "",
		"poetry/uv.lock":               "",
		"pdm/pdm.lock":                 "",
		"pipenv/Pipfile.lock":          "{}",
		"pylock/pylock.toml":           "",
		"missing/pyproject.toml":       "[tool.poetry]\n",
		"pdm-missing/pyproject.toml":   "[tool.pdm]\n",
		"pipenv-missing/Pipfile":       "",
		"setup-cfg/setup.cfg":          "",
		"unsupported/requirements.txt": "flask\n",
		".git/requirements.txt":        "",
		"venv/pyproject.toml":          "",
		".venv/Pipfile":                "",
		"site-packages/poetry.lock":    "",
	}
	for name, data := range files {
		filename := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filename, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	d := Detect(dir, "")
	if d.Partial || len(d.Projects) != 12 {
		t.Fatalf("unexpected inventory: %+v", d)
	}
	for _, p := range d.Projects {
		if p.Ecosystem != "python" {
			t.Fatalf("unexpected ecosystem: %+v", p)
		}
		switch p.Dir {
		case "missing", "pdm-missing", "pipenv-missing", "setup-cfg":
			command := map[string]string{"missing": "poetry lock", "pdm-missing": "pdm lock", "pipenv-missing": "pipenv lock", "setup-cfg": "uv lock"}[p.Dir]
			if p.Status != "no_lockfile" || !strings.Contains(p.Reason, command) || p.Tool.Name != "" {
				t.Errorf("unexpected no-lockfile project: %+v", p)
			}
		case ".", "nested", "unsupported":
			if p.Tool.Name != PipAudit || len(d.Python[p.Dir].Files) == 0 {
				t.Errorf("requirements project: %+v", p)
			}
		default:
			if p.Tool.Name != OSVScanner || len(d.Python[p.Dir].Files) == 0 || slices.Contains(d.Python[p.Dir].Files, "requirements.txt") {
				t.Errorf("lockfile project: %+v", p)
			}
		}
	}
	if !strings.Contains(strings.Join(d.Limits, " "), "requirements skipped because a lockfile is present") {
		t.Fatal(d.Limits)
	}
}

// TestPrepareRequirementsLineEnds checks the requirements reader splits lines as pip does, so
// no line end hides a requirement from the pin check, and line numbers hold.
func TestPrepareRequirementsLineEnds(t *testing.T) {
	dir := t.TempDir()
	write := func(data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "requirements.txt"), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, end := range []string{"\v", "\f", "\x1c", "\x1d", "\x1e", "\u0085", "\u2028", "\u2029"} {
		write("# note" + end + "Flask==2.2.5; python_version > '3'" + end + "git+https://example.org/o/tool\n")
		want := []model.UnauditedLine{{File: "requirements.txt", Line: 3, Kind: "vcs"}}
		if got := PreparePython(dir, "requirements.txt"); string(got.Snapshot) != "Flask==2.2.5; python_version > '3'\n" || !slices.Equal(got.NotAudited, want) {
			t.Errorf("line end %q: snapshot %q, not audited %v", end, got.Snapshot, got.NotAudited)
		}
	}
	write("Flask==2.2.5\rrequests>=1.0\r")
	unpinnedSecond := func(got PythonInput) bool {
		return got.Status == "" && string(got.Snapshot) == "Flask==2.2.5\n" &&
			slices.Equal(got.NotAudited, []model.UnauditedLine{{File: "requirements.txt", Line: 2, Kind: "unpinned", Package: "requests"}})
	}
	if got := PreparePython(dir, "requirements.txt"); !unpinnedSecond(got) {
		t.Fatalf("bare CR hid an unpinned requirement: %+v", got)
	}
	write("Flask==2.2.5\r\nrequests>=1.0\r\n")
	if got := PreparePython(dir, "requirements.txt"); !unpinnedSecond(got) {
		t.Fatalf("CRLF: %+v", got)
	}
	write("Flask==2.2.5\rrequests==2.19.1\r")
	if got := PreparePython(dir, "requirements.txt"); got.Status != "" || string(got.Snapshot) != "Flask==2.2.5\nrequests==2.19.1\n" {
		t.Fatalf("bare CR lines rejected: %+v", got)
	}
}
