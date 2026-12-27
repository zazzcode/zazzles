package analysispacks

import (
	"maps"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestJavaCommandSelection(t *testing.T) {
	u := commandUse("Launch.java", JavaRuntimeContract)
	s, err := Select(u)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, c := range s.Components {
		if strings.HasPrefix(c.ID, "source.") || strings.HasPrefix(c.ID, "language.") && c.ID != "language.command.java" ||
			strings.HasPrefix(c.ID, "api.") && c.ID != "api."+JavaRuntimeContract {
			t.Errorf("unexpected component %q", c.ID)
		}
		seen[c.ID] = true
	}
	for _, id := range []string{"pack.command", "claim.command", "flow.command", "evidence.command", "entry.http", "language.command.java", "api." + JavaRuntimeContract} {
		if !seen[id] {
			t.Errorf("missing %s", id)
		}
	}
	for _, role := range []string{"input_source", "command_operands", "execution_configuration", "control_flow"} {
		if !contains(s.Required, role) {
			t.Errorf("missing %s", role)
		}
	}
	if commandOwners[JavaRuntimeContract] != "internal/langjava/command.go" || !strings.Contains(u.APIModel.Semantics, "POSIX") {
		t.Fatal("wrong Java owner or missing platform assumption")
	}
	for _, entry := range []string{"", analysis.FunctionEntryKind, "browser", "graphql", "grpc"} {
		wrong := u
		wrong.EntryKind = entry
		if _, err := Select(wrong); err == nil {
			t.Errorf("accepted Java entry %q", entry)
		}
	}
	for _, file := range []string{"app.js", "app.ts", "app.py", "app.php"} {
		if _, err := Select(commandUse(file, JavaRuntimeContract)); err == nil {
			t.Errorf("accepted Java contract on %s", file)
		}
	}
	// Remove just the Java descriptors to compare the existing selections.
	prior := *embedded
	prior.components = maps.Clone(embedded.components)
	prior.refs = maps.Clone(embedded.refs)
	for _, id := range []string{"language.command.java", "api." + JavaRuntimeContract} {
		delete(prior.components, id)
		delete(prior.refs, id)
	}
	for _, id := range commandContractIDs {
		if id == JavaRuntimeContract {
			continue
		}
		if _, err := Select(commandUse("Launch.java", id)); err == nil {
			t.Errorf("accepted %s on Java", id)
		}
		file := "app.js"
		switch {
		case strings.HasPrefix(id, "python-"):
			file = "app.py"
		case id == PHPProgramContract || id == SymfonyProcessContract:
			file = "app.php"
		}
		use := commandUse(file, id)
		before, err := prior.selectUse(use)
		if err != nil {
			t.Fatal(err)
		}
		after, err := Select(use)
		if err != nil {
			t.Fatal(err)
		}
		if before.Digest != after.Digest {
			t.Errorf("%s digest changed from %s to %s", id, before.Digest, after.Digest)
		}
	}
}
