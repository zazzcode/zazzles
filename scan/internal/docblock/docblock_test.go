package docblock

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const command = "go test ./x -run TestX -update"

func TestReplace(t *testing.T) {
	page := "# Page\n\nBefore.\n\n" + Begin("list", "old command") + "\n\nold\n\n" + End("list") + "\n\nAfter.\n"
	got, err := Replace(page, "list", command, "| A |\n|---|\n")
	if err != nil {
		t.Fatal(err)
	}
	want := "# Page\n\nBefore.\n\n" + Begin("list", command) + "\n\n| A |\n|---|\n\n" + End("list") + "\n\nAfter.\n"
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	for _, bad := range []string{"# Page\n", End("list") + "\n", Begin("list", command) + "\n", Begin("list", command) + "\n" + Begin("list", command) + "\n" + End("list") + "\n"} {
		if _, err := Replace(bad, "list", command, "x"); err == nil {
			t.Errorf("no error for %q", bad)
		}
	}
}

func TestSyncNamesTheCommand(t *testing.T) {
	page := filepath.Join(t.TempDir(), "page.md")
	if err := os.WriteFile(page, []byte(Begin("list", command)+"\n\nold\n\n"+End("list")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := Sync(page, "list", command, "new", false)
	if err == nil || !strings.Contains(err.Error(), "run "+command) || !strings.Contains(err.Error(), "block list") {
		t.Fatalf("stale block: %v", err)
	}
	if err := Sync(page, "list", command, "new", true); err != nil {
		t.Fatal(err)
	}
	if err := Sync(page, "list", command, "new", false); err != nil {
		t.Fatalf("after update: %v", err)
	}
	if err := Sync(page, "other", command, "new", false); err == nil || !strings.Contains(err.Error(), "run "+command) {
		t.Fatalf("missing block: %v", err)
	}
}

func TestCell(t *testing.T) {
	if got := Cell("a|b\nc"); got != `a\|b c` {
		t.Fatal(got)
	}
}
