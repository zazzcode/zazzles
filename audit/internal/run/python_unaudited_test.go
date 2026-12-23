package run

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestUnauditedLine(t *testing.T) {
	for line, want := range map[string]string{
		"git+https://github.com/dolevf/flask-sockets@master":               "vcs flask-sockets github.com",
		"git+https://github.com/o/repo.git@feature/x#egg=Real.Name&a=b":    "vcs Real.Name github.com",
		"-e git+ssh://git@gitlab.com/o/repo.git#egg=pkg[extra]":            "vcs pkg gitlab.com",
		"--editable=git+https://user:s3cret@git.corp.example/o/tool.git":   "vcs  ",
		"git+ssh://user:12/s3cret@git.corp.example/o/tool.git":             "vcs  ",
		"git+git@github.com:o/repo.git":                                    "vcs  ",
		"requests[socks] @ git+https://github.com/psf/requests@main":       "vcs requests github.com",
		"foo @ https://github.com/o/foo/archive/v1.zip ; os_name=='posix'": "url foo github.com",
		"https://user:s3cret@files.corp.example/foo-1.0.whl":               "url  ",
		"git+https://github.com/o/tool\t; os_name=='posix'":                "vcs tool github.com",
		"s3cret@github.com/o/repo":                                         "path  ",
		"-e s3cret@github.com/o/repo":                                      "path  ",
		"s3cret@example.org":                                               "unsupported  ",
		"foo @ file:///home/me/foo":                                        "path foo ",
		"-e .":                                                             "path  ",
		"-e ./pkg":                                                         "path  ",
		"./dist/foo-1.0-py3-none-any.whl":                                  "path  ",
		"foo-1.0.tar.gz":                                                   "path  ",
		"flask":                                                            "unpinned flask ",
		"flask[async]>=2,<3 ; python_version>'3'":                          "unpinned flask ",
		"Flask==2.*":                     "unpinned Flask ",
		"requests==1,==2":                "unpinned requests ",
		"foo==1.0 --config-settings=a=b": "unsupported foo ",
		"foo===1.0":                      "unsupported foo ",
		"--no-binary :all:":              "unsupported  ",
		"${SECRET}":                      "unsupported  ",
	} {
		got := unauditedLine("requirements.txt", 3, line, false)
		if s := got.Kind + " " + got.Package + " " + got.Host; s != want || !got.Valid() {
			t.Errorf("unauditedLine(%q) = %q, want %q", line, s, want)
		}
		if strings.Contains(got.String(), "s3cret") || strings.Contains(got.String(), "corp") {
			t.Errorf("%q leaks its URL: %s", line, got)
		}
	}
	if got := unauditedLine("c.txt", 1, "flask>=2", true); got.Kind != "constraint" || got.Package != "flask" {
		t.Errorf("constraint: %+v", got)
	}
}

// One line without an exact pin leaves the other lines checked, in every way a line can be written.
func TestPrepareRequirementsKeepsPins(t *testing.T) {
	dir := t.TempDir()
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("base.txt", "--require-hashes\nJinja2==2.10 --hash=sha256:ab\nfoo @ https://example.org/foo.whl \\\n  --hash=sha256:cd\n")
	write("constraints.txt", "urllib3<2\n")
	write("requirements.txt", "Flask==2.2.5\n# comment\n-r base.txt\n-c constraints.txt\ngit+https://github.com/o/tool \\\n  ; python_version > '3'\n"+
		"-r https://example.org/more.txt\n-r missing.txt\n-e .\nsix==1.16.0; python_version > '3' -e git+https://example.org/o/six\nrequests==2.19.1 ; python_version > '3'\n")
	got := PreparePython(dir, "requirements.txt")
	if got.Status != "" || !got.validated ||
		string(got.Snapshot) != "Flask==2.2.5\nJinja2==2.10\nrequests==2.19.1 ; python_version > '3'\n" {
		t.Fatalf("status %q %q, snapshot %q", got.Status, got.Reason, got.Snapshot)
	}
	want := []model.UnauditedLine{
		{File: "base.txt", Line: 3, Kind: "url", Package: "foo"},
		{File: "constraints.txt", Line: 1, Kind: "constraint", Package: "urllib3"},
		{File: "requirements.txt", Line: 5, Kind: "vcs", Package: "tool", Host: "github.com"},
		{File: "requirements.txt", Line: 7, Kind: "include"},
		{File: "requirements.txt", Line: 8, Kind: "include"},
		{File: "requirements.txt", Line: 9, Kind: "path"},
		// pip-audit rejects the whole file for an option after a marker.
		{File: "requirements.txt", Line: 10, Kind: "unsupported", Package: "six"},
	}
	if !slices.Equal(got.NotAudited, want) {
		t.Fatalf("not audited %v, want %v", got.NotAudited, want)
	}
	// A file that is a constraint and a requirement installs its packages: the line is a requirement.
	write("requirements.txt", "Flask==2.2.5\n-c constraints.txt\n-r constraints.txt\n")
	want = []model.UnauditedLine{{File: "constraints.txt", Line: 1, Kind: "unpinned", Package: "urllib3"}}
	if got := PreparePython(dir, "requirements.txt"); !slices.Equal(got.NotAudited, want) {
		t.Fatalf("constraint and requirement: %v, want %v", got.NotAudited, want)
	}
	// pip installs what -r names inside a constraints file.
	write("constraints.txt", "urllib3<2\n-r base.txt\n")
	write("requirements.txt", "Flask==2.2.5\n-c constraints.txt\n")
	want = []model.UnauditedLine{
		{File: "constraints.txt", Line: 1, Kind: "constraint", Package: "urllib3"},
		{File: "base.txt", Line: 3, Kind: "url", Package: "foo"},
	}
	if got := PreparePython(dir, "requirements.txt"); string(got.Snapshot) != "Flask==2.2.5\nJinja2==2.10\n" || !slices.Equal(got.NotAudited, want) {
		t.Fatalf("requirements in a constraints file: snapshot %q, not audited %v", got.Snapshot, got.NotAudited)
	}
	// Without any pin there is nothing to check: the input keeps its status and lists its lines.
	write("requirements.txt", "flask\n-e .\n")
	if got := PreparePython(dir, "requirements.txt"); got.Status != "unpinned" || !strings.Contains(got.Reason, "line 1") ||
		got.validated || got.Snapshot != nil || len(got.NotAudited) != 2 {
		t.Fatalf("no pins: %+v", got)
	}
}
