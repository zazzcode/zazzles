package workflow

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestVerifyDraftPackage(t *testing.T) {
	gitBinary, err := exec.LookPath("git")
	if err != nil {
		t.Fatalf("locate fixture Git: %v", err)
	}
	gitBinary, err = filepath.Abs(gitBinary)
	if err != nil {
		t.Fatal(err)
	}
	repo, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command(gitBinary, args...)
		cmd.Dir = repo
		cmd.Env = []string{
			"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull,
			"GIT_AUTHOR_NAME=Fixture", "GIT_AUTHOR_EMAIL=fixture@example.invalid", "GIT_AUTHOR_DATE=2000-01-01T00:00:00Z",
			"GIT_COMMITTER_NAME=Fixture", "GIT_COMMITTER_EMAIL=fixture@example.invalid", "GIT_COMMITTER_DATE=2000-01-01T00:00:00Z",
		}
		output, err := cmd.Output()
		if err != nil {
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				t.Fatalf("fixture Git %v: %v: %s", args, err, exit.Stderr)
			}
			t.Fatalf("fixture Git %v: %v", args, err)
		}
		return strings.TrimSpace(string(output))
	}
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(repo, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	commit := func(message string) string {
		t.Helper()
		git("add", "-A")
		git("commit", "-qm", message)
		return git("rev-parse", "HEAD")
	}
	git("init", "-q")
	write("old.go", "package fixture\n")
	older := commit("initial")
	write("foundation.go", "package fixture\n")
	base := commit("base")
	baseTree := git("rev-parse", base+"^{tree}")
	git("mv", "old.go", "new name.go")
	write("extra.go", "package fixture\n")
	head := commit("candidate")
	headTree := git("rev-parse", head+"^{tree}")
	unrelated := git("commit-tree", headTree, "-p", older, "-m", "divergent")
	git("tag", "-am", "annotated", "annotated", head)
	tag := git("rev-parse", "refs/tags/annotated")
	write("unverified.go", "package fixture\n")
	differentHead := commit("out-of-scope change")
	write("unsafe\npath.go", "package fixture\n")
	unsafeHead := commit("unsafe path")
	git("config", "diff.renames", "true")
	git("config", "diff.orderFile", "missing-diff-order-file")
	git("replace", unrelated, head)
	git("checkout", "--detach", "-q", older)
	if err := os.Mkdir(filepath.Join(repo, "subdir"), 0o700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(repo, alias); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_DIR", filepath.Join(repo, "unrelated.git"))
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "diff.ignoreSubmodules")
	t.Setenv("GIT_CONFIG_VALUE_0", "all")

	payload := DraftPayload{
		Repository: "fixture/project", BaseRef: "stage", Base: base, Branch: "repair/parser",
		Head: head, Body: strings.Repeat("a", 64), Title: "Repair parser", Files: []string{"old.go", "extra.go", "new name.go"},
	}
	proof, err := VerifyDraftPackage(t.Context(), gitBinary, repo, payload)
	if err != nil {
		t.Fatal(err)
	}
	if proof.Base != base || proof.Head != head || proof.BaseTree != baseTree || proof.HeadTree != headTree {
		t.Fatalf("unexpected Git identities: %+v", proof)
	}
	if want := []string{"extra.go", "new name.go", "old.go"}; !slices.Equal(proof.Paths, want) {
		t.Fatalf("paths = %q, want %q", proof.Paths, want)
	}
	if !isDigest(proof.PayloadSHA256) || !isDigest(proof.PathsSHA256) || !proof.matches(payload) {
		t.Fatalf("proof does not bind the payload: %+v", proof)
	}
	reordered := payload
	reordered.Files = slices.Clone(proof.Paths)
	again, err := VerifyDraftPackage(t.Context(), gitBinary, repo, reordered)
	if err != nil || proof.PayloadSHA256 != again.PayloadSHA256 || proof.PathsSHA256 != again.PathsSHA256 {
		t.Fatalf("reordering paths changed proof: %+v, %v", again, err)
	}
	reordered.Title = "Different title"
	if proof.matches(reordered) {
		t.Fatal("proof matched a changed payload")
	}
	tampered := proof
	tampered.HeadTree = baseTree
	if tampered.matches(payload) {
		t.Fatal("proof matched a changed head tree")
	}

	for _, tc := range []struct {
		name   string
		change func(*DraftPayload)
	}{
		{"different base", func(d *DraftPayload) { d.Base = older }},
		{"different head", func(d *DraftPayload) { d.Head = differentHead }},
		{"missing head", func(d *DraftPayload) { d.Head = strings.Repeat("0", len(head)) }},
		{"abbreviated head", func(d *DraftPayload) { d.Head = head[:12] }},
		{"tag in place of a commit", func(d *DraftPayload) { d.Head = tag }},
		{"different paths", func(d *DraftPayload) { d.Files = []string{"old.go", "extra.go", "unexpected.go"} }},
		{"omitted rename source", func(d *DraftPayload) { d.Files = []string{"extra.go", "new name.go"} }},
		{"duplicate paths", func(d *DraftPayload) { d.Files = []string{"old.go", "extra.go", "old.go"} }},
		{"unsafe expected path", func(d *DraftPayload) { d.Files = []string{"../old.go", "extra.go", "new name.go"} }},
		{"invalid payload text", func(d *DraftPayload) { d.Title = "invalid \xff" }},
		{"unsafe changed path", func(d *DraftPayload) { d.Head = unsafeHead }},
		{"missing ancestry", func(d *DraftPayload) { d.Head = unrelated }},
		{"same base and head", func(d *DraftPayload) { d.Head = base }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changed := payload
			tc.change(&changed)
			if _, err := VerifyDraftPackage(t.Context(), gitBinary, repo, changed); err == nil {
				t.Fatal("package verification succeeded")
			}
		})
	}
	for _, location := range []struct{ name, binary, root string }{
		{"relative binary", "git", repo},
		{"relative root", gitBinary, "."},
		{"repository subdirectory", gitBinary, filepath.Join(repo, "subdir")},
		{"repository symlink", gitBinary, alias},
	} {
		t.Run(location.name, func(t *testing.T) {
			if _, err := VerifyDraftPackage(t.Context(), location.binary, location.root, payload); err == nil {
				t.Fatal("package verification succeeded")
			}
		})
	}
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := VerifyDraftPackage(cancelled, gitBinary, repo, payload); !errors.Is(err, context.Canceled) {
		t.Fatalf("package verification cancellation returned %v", err)
	}
}
