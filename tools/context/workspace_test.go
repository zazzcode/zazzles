package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testHead = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

type fixture struct {
	root    string
	replies map[string]string
}

func (f fixture) command(_ string, name string, args ...string) ([]byte, error) {
	key := name + " " + strings.Join(args, " ")
	value, ok := f.replies[key]
	if !ok {
		return nil, fmt.Errorf("unexpected command %s", key)
	}
	return []byte(value), nil
}

func makeCheckout(t *testing.T, parent, name string) fixture {
	t.Helper()
	root := filepath.Join(parent, name)
	common := filepath.Join(parent, ".bare")
	private := filepath.Join(common, "worktrees", name)
	for _, p := range []string{root, private} {
		if err := os.MkdirAll(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for path, data := range map[string]string{
		filepath.Join(root, ".git"):      "gitdir: " + private,
		filepath.Join(private, "gitdir"): filepath.Join(root, ".git"),
		filepath.Join(root, "go.mod"):    "module " + modulePath + "\n",
	} {
		if err := os.WriteFile(path, []byte(data+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return fixture{root, map[string]string{
		pathsCommand:  strings.Join([]string{root, private, common, "false", testHead}, "\n") + "\n",
		listCommand:   "worktree " + common + "\x00bare\x00\x00worktree " + root + "\x00HEAD " + testHead + "\x00branch refs/heads/first\x00\x00",
		envCommand:    fmt.Sprintf(`{"GOMOD":%q,"GOWORK":""}`, filepath.Join(root, "go.mod")),
		moduleCommand: fmt.Sprintf(`{"Module":{"Path":%q}}`, modulePath),
	}}
}

func TestIdentity(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a, b := makeCheckout(t, parent, "alpha branch"), makeCheckout(t, parent, "beta")
	one, err := inspect(a.root, a.command)
	if err != nil {
		t.Fatal(err)
	}
	two, err := inspect(b.root, b.command)
	if err != nil {
		t.Fatal(err)
	}
	if one.Key == "" || one.Key == two.Key || one.Head != two.Head || one.Branch != "first" || one.Root != a.root || one.Module != modulePath || one.Version != 1 {
		t.Fatalf("invalid identities %+v %+v", one, two)
	}
	next := strings.Repeat("b", 40)
	for _, cmd := range []string{pathsCommand, listCommand} {
		a.replies[cmd] = strings.NewReplacer(testHead, next, "refs/heads/first", "refs/heads/next").Replace(a.replies[cmd])
	}
	switched, err := inspect(a.root, a.command)
	if err != nil || one.Key != switched.Key || switched.Head != next || switched.Branch != "next" {
		t.Fatalf("switched %+v: %v", switched, err)
	}
}

func TestInvalidWorkspaces(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, cmd, from, to string }{
		{"bare", pathsCommand, "false", "true"},
		{"wrong module", moduleCommand, modulePath, "example.invalid/other"},
		{"wrong root", pathsCommand, "/checkout\n", "/other\n"},
		{"foreign git dir", pathsCommand, "/.bare/worktrees/checkout", "/.bare/worktrees/sibling"},
		{"unregistered", listCommand, "/checkout", "/sibling"},
		{"wrong revision", listCommand, testHead, strings.Repeat("c", 40)},
		{"detached", listCommand, "branch refs/heads/first", "detached"},
		{"different go.mod", envCommand, "/go.mod", "/nested/go.mod"},
		{"external workspace", envCommand, `"GOWORK":""`, `"GOWORK":"/other/go.work"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := makeCheckout(t, parent, "checkout")
			if !strings.Contains(f.replies[tc.cmd], tc.from) || tc.from == tc.to {
				t.Fatal("fixture mutation would not change the reply")
			}
			f.replies[tc.cmd] = strings.Replace(f.replies[tc.cmd], tc.from, tc.to, 1)
			if _, err := inspect(f.root, f.command); err == nil {
				t.Fatal("accepted invalid checkout")
			}
		})
	}
}

func TestDoctorRejectsSymlinkAndParent(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f := makeCheckout(t, parent, "checkout")
	alias := filepath.Join(parent, "alias")
	if err := os.Symlink(f.root, alias); err != nil {
		t.Fatal(err)
	}
	if _, err := inspect(alias, f.command); err == nil {
		t.Fatal("accepted symlink")
	}
	t.Chdir(parent)
	var out, diag bytes.Buffer
	if code := run([]string{"doctor", "--json"}, nil, &out, &diag); code != 2 || out.Len() != 0 || strings.Contains(diag.String(), parent) {
		t.Fatalf("code %d output %q error %q", code, out.String(), diag.String())
	}
}

func TestGoWorkspaceScope(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f := makeCheckout(t, parent, "checkout")
	work := filepath.Join(f.root, "go.work")
	if err := os.WriteFile(work, []byte("use .\n"), 0600); err != nil {
		t.Fatal(err)
	}
	f.replies[envCommand] = fmt.Sprintf(`{"GOMOD":%q,"GOWORK":%q}`, filepath.Join(f.root, "go.mod"), work)
	for _, tc := range []struct {
		name, uses string
		ok         bool
	}{
		{"local", `[{"DiskPath":"."}]`, true},
		{"spanning", `[{"DiskPath":"."},{"DiskPath":"../sibling"}]`, false},
		{"sibling", `[{"DiskPath":"../sibling"}]`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f.replies[workCommand] = `{"Use":` + tc.uses + `}`
			if _, err := inspect(f.root, f.command); (err == nil) != tc.ok {
				t.Fatalf("unexpected workspace result: %v", err)
			}
		})
	}
}

func TestAssignedRoot(t *testing.T) {
	var out, diag bytes.Buffer
	if code := run([]string{"doctor", "--json", "--root", "/different/SECRET"}, nil, &out, &diag); code != 2 || out.Len() != 0 || strings.Contains(diag.String(), "SECRET") {
		t.Fatalf("code %d output %q error %q", code, out.String(), diag.String())
	}
}

func TestReplacementScope(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f := makeCheckout(t, parent, "checkout")
	sibling := makeCheckout(t, parent, "other")
	work := filepath.Join(f.root, "go.work")
	if err := os.WriteFile(work, []byte("use .\n"), 0600); err != nil {
		t.Fatal(err)
	}
	f.replies[envCommand] = fmt.Sprintf(`{"GOMOD":%q,"GOWORK":%q}`, filepath.Join(f.root, "go.mod"), work)
	f.replies[workCommand] = `{"Use":[{"DiskPath":"."}]}`
	if err := os.Mkdir(filepath.Join(f.root, "local"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(sibling.root, filepath.Join(f.root, "escape")); err != nil {
		t.Fatal(err)
	}
	// Following link first reaches checkout/other. Go cleans the relative
	// path first and reaches the sibling checkout instead.
	deep := filepath.Join(f.root, "a", "b")
	if err := os.MkdirAll(deep, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(f.root, "other"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(deep, filepath.Join(f.root, "link")); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range []string{moduleCommand, workCommand} {
		original := f.replies[cmd]
		for _, tc := range []struct {
			name, path, version string
			ok                  bool
		}{
			{"sibling", "../other", "", false},
			{"symlink", "./escape", "", false},
			{"joined-sibling", "./link/../../other", "", false},
			{"joined-local", "./a/../local", "", true},
			{"absolute", sibling.root, "", false},
			{"missing", "./unknown", "", false},
			{"local", "./local", "", true},
			{"versioned", "example.org/dep", "v1.2.3", true},
		} {
			t.Run(cmd+"/"+tc.name, func(t *testing.T) {
				f.replies[cmd] = strings.TrimSuffix(original, "}") + fmt.Sprintf(`,"Replace":[{"New":{"Path":%q,"Version":%q}}]}`, tc.path, tc.version)
				if _, err := inspect(f.root, f.command); (err == nil) != tc.ok {
					t.Fatalf("unexpected scope result: %v", err)
				}
			})
		}
		f.replies[cmd] = original
	}
}
