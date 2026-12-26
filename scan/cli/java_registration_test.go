package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

func TestJavaRegistrationListing(t *testing.T) {
	// The pipeline writes to process stderr, independently of the CLI's
	// streams. Isolate that descriptor in this test binary's child process.
	if len(os.Args) > 3 && os.Args[2] == "--" && os.Getenv("ZAZZLES_TEST_JAVA_LISTING") == "1" {
		os.Exit(run(append([]string{"--analyze", "--json"}, os.Args[3:]...), os.Stdout, os.Stderr))
	}

	const source = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
@RestController class C {
    @GetMapping("/x") public void run(@RequestParam("color") String tint) {}
}
class Hooks {
    private void observe() {}
    void assign() {
        final Bus bus = new Bus();
        bus.install(this::observe);
    }
}
class Bus { void install(Runnable task) {} }`
	const ui = `window.addEventListener("load", () => { document.title = "Ready"; });`
	for _, tc := range []struct {
		name, java, entry, kind      string
		runners                      []string
		rows, candidates, unresolved int
	}{
		{"mixed", source, "", "", []string{"java", "javascript"}, 1, 1, 0},
		{"java only", source, "C.java", "", []string{"java"}, 1, 1, 0},
		{"browser only", source, "page.js", "", []string{"javascript"}, 0, 0, 0},
		{"browser filter after listing", source, "", "browser", []string{"java", "javascript"}, 1, 1, 0},
		{"direct call", strings.Replace(source, "bus.install(this::observe);", "bus.install(this::observe);\n        this.observe();", 1), "C.java", "", []string{"java"}, 0, 0, 0},
		{"unresolved", strings.Replace(source, "final Bus bus = new Bus();", "", 1), "C.java", "", []string{"java"}, 0, 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for file, text := range map[string]string{"C.java": tc.java, "page.js": ui} {
				if err := os.WriteFile(filepath.Join(root, file), []byte(text), 0644); err != nil {
					t.Fatal(err)
				}
			}
			args := []string{root}
			if tc.entry != "" {
				args = append([]string{"--entry", tc.entry}, args...)
			}
			if tc.kind != "" {
				args = append([]string{"--entry-kind", tc.kind}, args...)
			}
			off, quiet := javaRegistrationCLI(t, "", args)
			on, listed := javaRegistrationCLI(t, "1", args)
			if quiet != "" || !bytes.Equal(off, on) {
				t.Fatalf("debug switch changed output or wrote while off: %q", quiet)
			}
			saved, err := analysis.ReadSaved(on)
			if err != nil {
				t.Fatal(err)
			}
			if saved.SharedCode == nil || len(saved.SharedCode.Registrations) != tc.rows || len(saved.SharedCode.Objects) != tc.rows {
				t.Fatalf("unexpected saved rows: %+v", saved.SharedCode)
			}
			if tc.kind == "browser" && (len(saved.Entries) != 1 || saved.Entries[0].Kind != "browser") {
				t.Fatal("browser filter kept another entry")
			}
			checkJavaRegistrationListing(t, listed, tc.runners, saved.SharedCode, tc.candidates, tc.unresolved)
			checkJavaRegistrationWorkers(t, root, tc.entry, tc.runners)
		})
	}
}

func javaRegistrationCLI(t *testing.T, debug string, args []string) ([]byte, string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestJavaRegistrationListing$", "--"}, args...)...)
	cmd.Env = []string{"ZAZZLES_TEST_JAVA_LISTING=1", "ZAZZLES_DEBUG_REGISTRATIONS=" + debug}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("scan: %v: %s", err, stderr.String())
	}
	return out, stderr.String()
}

func checkJavaRegistrationListing(t *testing.T, listed string, runners []string, saved *analysis.SharedCodeReport, candidates, unresolved int) {
	t.Helper()
	var languages []string
	var gotRows, gotObjects, gotCandidates int
	for _, line := range strings.Split(strings.TrimSpace(listed), "\n") {
		text, ok := strings.CutPrefix(line, "registration ")
		var l parse.RegistrationListing
		if !ok || json.Unmarshal([]byte(text), &l) != nil || len(l.Entries) != 0 {
			t.Fatalf("unexpected listing: %s", line)
		}
		if l.Scan != nil {
			languages = append(languages, l.Language)
			if l.Scan.UntiedWithoutObject != saved.UntiedWithoutObject || l.Scan.UntiedWithoutObject != unresolved || l.Scan.UntiedLeftOut != 0 {
				t.Fatalf("wrong counts: %s", line)
			}
			continue
		}
		if l.Language != "java" {
			t.Fatalf("unexpected language: %s", line)
		}
		switch {
		case l.Row != nil:
			if gotRows >= len(saved.Registrations) {
				t.Fatalf("extra listing row: %s", line)
			}
			row := saved.Registrations[gotRows]
			gotRows++
			if l.Row.Line != row.Site.Span || l.Row.Definition == nil || *l.Row.Definition != row.Definition.Span ||
				l.Row.Object != "bus" || l.Row.ObjectAt == nil || *l.Row.ObjectAt != saved.Objects[0].Binding.Span ||
				l.Row.Tie != parse.TieNone || !l.Row.Untied || len(l.Row.Tied) != 0 {
				t.Fatalf("wrong row: %s", line)
			}
		case l.Object != nil:
			if gotObjects >= len(saved.Objects) || l.Object.At != saved.Objects[gotObjects].Binding.Span {
				t.Fatalf("unexpected object binding: %s", line)
			}
			gotObjects++
			if l.Object.Name != "bus" || len(l.Object.Entries) != 0 {
				t.Fatalf("wrong object: %s", line)
			}
		case l.Candidate != nil:
			gotCandidates++
			c := l.Candidate
			if c.Name == nil || *c.Name != "observe" || len(c.SameObject) != 0 ||
				(c.ObjectID == nil) != (unresolved == 1) {
				t.Fatalf("wrong candidate: %s", line)
			}
			if c.ObjectID != nil && (len(saved.Objects) != 1 || *c.ObjectID != saved.Objects[0].ID) {
				t.Fatalf("wrong candidate object: %s", line)
			}
		default:
			t.Fatalf("empty listing: %s", line)
		}
	}
	slices.Sort(languages)
	if !slices.Equal(languages, runners) || gotRows != len(saved.Registrations) || gotObjects != len(saved.Objects) || gotCandidates != candidates {
		t.Fatalf("unexpected listing: %s", listed)
	}
}

func checkJavaRegistrationWorkers(t *testing.T, root, entry string, runners []string) {
	t.Helper()
	t.Setenv("ZAZZLES_DEBUG_REGISTRATIONS", "")
	var first []byte
	for _, workers := range []int{1, 2, 0} {
		inputs := analysis.NewInputRecorder(root)
		r, err := pipeline.AnalyzeWithOptions(root, entry, nil, pipeline.Options{Inputs: inputs, Workers: workers})
		if err != nil {
			t.Fatal(err)
		}
		snapshot := inputs.Snapshot()
		if !slices.Equal(snapshot.Runners, runners) {
			t.Fatal(snapshot.Runners)
		}
		for file, role := range map[string]string{"C.java": "java_syntax", "page.js": "source"} {
			if !slices.ContainsFunc(snapshot.Inputs, func(o analysis.InputObservation) bool {
				if o.Path != file {
					return false
				}
				if entry == "" || file == entry {
					return o.State == "read" && slices.Contains(o.Roles, role)
				}
				return o.State == "excluded" && o.Reason != nil && *o.Reason == "runner_not_selected"
			}) {
				t.Fatalf("entry %q: missing role for %s in %+v", entry, file, snapshot.Inputs)
			}
		}
		raw, err := json.Marshal([]any{r, r.Registered, snapshot})
		if err != nil {
			t.Fatal(err)
		}
		if first != nil && !bytes.Equal(first, raw) {
			t.Fatalf("workers %d changed report, registration or inputs", workers)
		}
		first = raw
	}
}
