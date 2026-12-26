package analysispacks

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestJavaPathSelection(t *testing.T) {
	const id = "java-nio-read-string-v1"
	u := pathUse("Reader.java", id)
	s, err := Select(u)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, c := range s.Components {
		if strings.HasPrefix(c.ID, "source.") || strings.HasPrefix(c.ID, "language.") && c.ID != "language.path.java" ||
			strings.HasPrefix(c.ID, "api.") && c.ID != "api."+id {
			t.Fatalf("unexpected component %q", c.ID)
		}
		seen[c.ID] = true
	}
	for _, name := range []string{"entry.http", "language.path.java", "pack.path", "flow.path", "claim.path", "evidence.path", "api." + id} {
		if !seen[name] {
			t.Errorf("missing %s", name)
		}
	}
	if !contains(s.Required, "path_operands") || !strings.Contains(u.APIModel.Semantics, "POSIX") || !strings.Contains(u.APIModel.Semantics, "Path.of") {
		t.Fatal("missing operand or operating assumptions")
	}
	for _, file := range []string{"entry.ts", "entry.js", "entry.py", "entry.php"} {
		if _, err := Select(pathUse(file, id)); err == nil {
			t.Errorf("Java binding on %s", file)
		}
	}
	for _, other := range pathContractIDs {
		if other != id {
			if _, err := Select(pathUse("Reader.java", other)); err == nil {
				t.Errorf("accepted %s on Java", other)
			}
		}
	}
	for _, entry := range []string{"", analysis.FunctionEntryKind, "graphql", "grpc", "browser"} {
		wrong := u
		wrong.EntryKind = entry
		if _, err := Select(wrong); err == nil {
			t.Errorf("accepted entry %q", entry)
		}
	}
	u.InputFacts = &analysis.InputFacts{Version: 1, Acquisition: "http"}
	if _, err := Select(u); err == nil {
		t.Fatal("accepted unrelated input facts")
	}
}
