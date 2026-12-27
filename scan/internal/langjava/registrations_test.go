package langjava

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"github.com/zazzcode/zazzles/scan/internal/walk"
)

const registrationFixture = `class Hooks {
 private void observe() {}
 void assign() {
  final Bus bus = new Bus();
  bus.install(this::observe);
 }
}
class Bus { void install(Runnable task) {} }`

func registrationSpan(t *testing.T, src, text string) analysis.Span {
	t.Helper()
	return registrationSpanIn(t, src, src, text)
}

func registrationSpanIn(t *testing.T, src, owner, text string) analysis.Span {
	t.Helper()
	start := strings.Index(owner, text)
	if start < 0 {
		t.Fatal(text)
	}
	start += strings.Index(src, owner)
	line := 1 + strings.Count(src[:start], "\n")
	return analysis.Span{File: "C.java", StartLine: line, EndLine: line + strings.Count(text, "\n"), StartByte: start, EndByte: start + len(text)}
}

func TestJavaRegistrationFacts(t *testing.T) {
	src := registrationFixture
	out, g, err := RunWithRegistrations(inventory(t, src), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Rows) != 1 || len(out.Registered.Registrations) != 1 || len(out.Registered.Objects) != 1 {
		t.Fatalf("expected one handoff and one object, got %+v", g)
	}
	def := registrationSpan(t, src, "private void observe() {}")
	binding := registrationSpan(t, src, "final Bus bus = new Bus();")
	line := registrationSpan(t, src, "bus.install(this::observe)")
	row := g.Rows[0]
	if row.Definition == nil || *row.Definition != def || row.DefinitionKind != parse.ValueMethod ||
		row.Line != line || row.Value != registrationSpan(t, src, "this::observe") ||
		row.Object != "bus" || row.ObjectAt == nil || *row.ObjectAt != binding || row.Tie != parse.TieNone || !row.Untied {
		t.Fatalf("incorrect handoff: %+v", row)
	}
	saved, object := out.Registered.Registrations[0], out.Registered.Objects[0]
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(src)))
	if saved.Definition.SHA256 != digest || saved.Site.SHA256 != digest || object.Binding.SHA256 != digest ||
		object.ID != analysis.ObjectID(binding, digest) || saved.Name == nil || *saved.Name != "observe" || saved.Definition.Span != def || saved.Site.Span != line ||
		saved.ObjectTie != analysis.ObjectTieNone || len(saved.EntryIDs) != 0 || saved.ObjectID == nil ||
		*saved.ObjectID != object.ID || object.Binding.Span != binding || len(object.EntryIDs) != 0 {
		t.Fatalf("incorrect saved registration: %+v, object: %+v", saved, object)
	}
}

func TestJavaRegistrationIdentity(t *testing.T) {
	const first = `class Alpha {
 private void record() {}
 void connect() {
  final Relay stream = new Relay();
  if (ready) { stream.add(this::record); }
 }
}`
	const second = `class Beta {
 void connect() {
  final Relay /* café */ queue = new Relay();
  queue.listen(
    this /* 文 */ :: record, this::record);
 }
 private void record() {}
}`
	const relay = `class Relay {
 void add(Runnable job) {}
 void listen(Runnable a, Runnable b) {}
}`
	for _, src := range []string{first + second + relay, second + first + relay} {
		out, g, err := RunWithRegistrations(inventory(t, src), "")
		if err != nil || len(g.Rows) != 2 || len(out.Registered.Registrations) != 2 || len(out.Registered.Objects) != 2 {
			t.Fatalf("two independent handoffs: %v %+v", err, g)
		}
		for _, row := range g.Rows {
			var owner, binding, value, call string
			var limits []string
			switch row.Object {
			case "stream":
				owner, binding, value, call = first, "final Relay stream = new Relay();", "this::record", "stream.add(this::record)"
				limits = []string{parse.LimitConditional}
			case "queue":
				owner, binding, value, call = second, "final Relay /* café */ queue = new Relay();", "this /* 文 */ :: record", "queue.listen(\n    this /* 文 */ :: record, this::record)"
			default:
				t.Fatal(row.Object)
			}
			if *row.Definition != registrationSpanIn(t, src, owner, "private void record() {}") ||
				*row.ObjectAt != registrationSpan(t, src, binding) || row.Value != registrationSpanIn(t, src, owner, value) ||
				row.Line != registrationSpan(t, src, call) || !slices.Equal(row.Limits, limits) || len(row.Tied) != 0 {
				t.Fatalf("incorrect owner or ranges: %+v", row)
			}
		}
	}
}

func TestJavaRegistrationUnread(t *testing.T) {
	for _, other := range []string{"class Broken {", "class Deep { void f() { " + strings.Repeat("{", maxDepth) + strings.Repeat("}", maxDepth) + " } }"} {
		inv := inventory(t, registrationFixture)
		if err := os.WriteFile(filepath.Join(inv.Root, "D.java"), []byte(other), 0600); err != nil {
			t.Fatal(err)
		}
		inv.Files = append(inv.Files, walk.File{Path: "D.java", Language: lang.Java})
		out, g, err := RunWithRegistrations(inv, "")
		if err != nil || len(out.Gaps) != 1 || len(g.Rows) != 1 || len(out.Registered.Registrations) != 1 ||
			!slices.Equal(g.Rows[0].Limits, []string{parse.LimitFilesUnread}) || !slices.Equal(out.Registered.Registrations[0].Limits, g.Rows[0].Limits) {
			t.Fatalf("missing unread limit: %v %+v %+v", err, out, g)
		}
	}
}

// A file without a method registers nothing, so an escape in it hides no handoff.
func TestJavaRegistrationWithoutMethods(t *testing.T) {
	inv := inventory(t, registrationFixture)
	if err := os.WriteFile(filepath.Join(inv.Root, "D.java"), []byte(`class D { Runnable held = Other::run; char c = '\u0041'; }`), 0600); err != nil {
		t.Fatal(err)
	}
	inv.Files = append(inv.Files, walk.File{Path: "D.java", Language: lang.Java})
	_, g, err := RunWithRegistrations(inv, "")
	if err != nil || len(g.Rows) != 1 || len(g.Rows[0].Limits) != 0 {
		t.Fatalf("unexpected limit: %v %+v", err, g.Rows)
	}
}

func TestJavaRegistrationBudget(t *testing.T) {
	src := strings.Replace(registrationFixture, "bus.install(this::observe);", strings.Repeat("bus.install(this::observe);\n", 80), 1)
	out, g, err := RunWithRegistrations(inventory(t, src), "")
	if err != nil || len(g.Rows) != 64 || len(out.Registered.Registrations) != 64 || len(out.Registered.Objects) != 1 ||
		len(g.CollectedCandidates) != 80 || g.Rows[63].LinesLeftOut != 16 || !slices.Contains(g.Rows[63].Limits, parse.LimitLinesLeftOut) {
		t.Fatalf("bad handoff counts: %v rows=%d candidates=%d", err, len(g.Rows), len(g.CollectedCandidates))
	}
}

// The HTTP entry belongs in the folder set regardless of where the outside
// callback is registered. Folder membership is not evidence of dispatch.
func TestJavaRegistrationFolder(t *testing.T) {
	const controller = httpImports + `@RestController class C {
 @GetMapping("/x") public void run(@RequestParam("color") String tint) {}
 `
	const sibling = `private void record() {}
 void assign() { final Bus bus = new Bus(); bus.install(this::record); }`
	for _, tc := range []struct{ name, first, second string }{
		{"separate owners", controller + "}" + registrationFixture, ""},
		{"excluded sibling", controller + sibling + "}" + registrationFixture, ""},
		{"controller first", controller + "}", registrationFixture},
		{"controller last", registrationFixture, controller + "}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inv := inventory(t, tc.first)
			if tc.second != "" {
				if err := os.WriteFile(filepath.Join(inv.Root, "D.java"), []byte(tc.second), 0600); err != nil {
					t.Fatal(err)
				}
				inv.Files = append(inv.Files, walk.File{Path: "D.java", Language: lang.Java})
			}
			out, g, err := RunWithRegistrations(inv, "")
			if err != nil {
				t.Fatal(err)
			}
			if len(out.Entries) != 1 || len(g.CollectedCandidates) != 1 || out.Registered == nil || len(out.Registered.Registrations) != 1 || len(out.Registered.Registrations[0].EntryIDs) != 0 {
				t.Fatalf("expected one HTTP entry and one untied registration, got %+v", g)
			}
			sets := g.CollectedCandidates[0].Sets
			if len(sets) != 1 || sets[0].By != analysis.EntrySetFolder || sets[0].Path != "." || sets[0].Kind != out.Entries[0].Kind || !slices.Equal(sets[0].Entries, []int{0}) {
				t.Fatalf("missing HTTP entry in root folder set: %+v", sets)
			}
		})
	}
}
