package langjava

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

var objectMethodNames = []string{
	"clone", "equals", "finalize", "getClass", "hashCode", "notify", "notifyAll", "toString", "wait",
}

// TestJavaObjectMethodNames includes near misses because a method that differs only
// in case can belong to the project.
func TestJavaObjectMethodNames(t *testing.T) {
	for _, name := range objectMethodNames {
		t.Run(name, func(t *testing.T) {
			if !inheritedObjectMethod(name) {
				t.Error("missing inherited name")
			}
		})
	}
	for _, name := range []string{"", "observe", "Equals", "equalsX", "getclass", "notifyall", "awaiting", "waiting", "waitFor", "Object.equals", "toString "} {
		t.Run("miss/"+name, func(t *testing.T) {
			if inheritedObjectMethod(name) {
				t.Error("unexpected inherited name")
			}
		})
	}
}

const objectMethodPair = `class Hooks {
 private boolean equals() { return true; }
 private boolean Equals() { return true; }
 void wire() {
  final Bus bus = new Bus();
  bus.add(this::equals);
  bus.add(this::Equals);
 }
}
class Bus { void add(java.util.function.BooleanSupplier f) {} void Equals(boolean b) {} }`

// TestJavaObjectMethodRegistrations checks the chosen reference because two
// different selections can have the same count.
func TestJavaObjectMethodRegistrations(t *testing.T) {
	const method = "private boolean Equals() { return true; }"
	const call = "bus.add(this::Equals);"
	const local = "final Bus bus = new Bus();"
	const add = "void add(java.util.function.BooleanSupplier f) {}"
	const sibling = "private boolean observe() { return true; }"
	const overload = "private boolean Equals(int n) { return false; }"
	replace := func(old, new string) string { return strings.Replace(objectMethodPair, old, new, 1) }
	mixed := strings.ReplaceAll(objectMethodPair, "equals", "equaLs")
	single := func(name string) string {
		text := replace("private boolean "+name+"() { return true; }", "")
		return strings.Replace(text, "bus.add(this::"+name+");", "", 1)
	}

	for _, tc := range []struct {
		name, source, uses string
		unresolved, called bool
	}{
		{"mixed", objectMethodPair, "Equals", false, false},
		{"ordinary", single("equals"), "Equals", false, false},
		{"inherited", single("Equals"), "", false, false},
		{"renamed", mixed, "equaLs Equals", false, false},
		{"mutable", replace("final Bus bus", "Bus bus"), "Equals", true, false},
		{"shadow", replace(local, "class Bus { "+add+" } "+local), "Equals", true, false},
		{"called", replace(call, call+" this.Equals();"), "Equals", false, true},
		{"otherArity", replace(call, call+" bus.Equals(true);"), "Equals", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkObjectReferences(t, tc.source, strings.Fields(tc.uses), tc.unresolved, tc.called)
		})
	}

	// Grammar fixtures keep one eligible sibling so a missing class walk
	// cannot explain an omitted reference. Some declarations and references
	// parse but would be rejected by a Java compiler.
	withSibling := strings.Replace(replace(method, method+" "+sibling), call, call+" bus.add(this::observe);", 1)
	for _, tc := range []struct{ name, change string }{
		{"before", overload + " " + method},
		{"after", method + " " + overload},
		{"public", "public boolean Equals() { return true; }"},
		{"static", "private static boolean Equals() { return true; }"},
		{"generic", "private <T> boolean Equals() { return true; }"},
		{"parameter", overload},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkObjectReferences(t, strings.Replace(withSibling, method, tc.change, 1), []string{"observe"}, false, false)
		})
	}
	for _, base := range []string{"extends Object", "implements java.io.Serializable"} {
		t.Run(base, func(t *testing.T) {
			checkObjectReferences(t, strings.Replace(withSibling, "class Hooks", "class Hooks "+base, 1), nil, false, false)
		})
	}
	for _, name := range objectMethodNames {
		t.Run("syntax/"+name, func(t *testing.T) {
			checkObjectReferences(t, strings.ReplaceAll(objectMethodPair, "equals", name), []string{"Equals"}, false, false)
		})
	}
}

// Compare both stages. A use can disappear before candidate collection,
// or reach a candidate with an unresolved receiver and no registration.
func checkObjectReferences(t *testing.T, src string, names []string, unresolved, called bool) {
	t.Helper()
	var collector registrationCollector
	out, err := run(inventory(t, src), "", nil, &collector)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Gaps) != 0 || len(collector.uses.FilesUnread) != 0 {
		t.Fatalf("unread %+v, gaps %+v", collector.uses.FilesUnread, out.Gaps)
	}
	if len(collector.uses.Uses) != len(names) {
		t.Fatalf("got uses %+v, want %q", collector.uses.Uses, names)
	}
	start := strings.Index(src, "void wire()")
	end := strings.Index(src, "\n }\n}")
	if start < 0 || end < start {
		t.Fatal("missing wire method in test source")
	}
	wire := registrationSpan(t, src, src[start:end+3])
	defs := map[int]analysis.Span{}
	for _, c := range out.Callables {
		sp := c.Definition.Span
		defs[sp.StartByte] = sp
	}
	if defs[wire.StartByte] != wire {
		t.Fatal("missing wire definition")
	}
	for i, name := range names {
		u := collector.uses.Uses[i]
		def := registrationSpan(t, src, "private boolean "+name+"() { return true; }")
		if defs[def.StartByte] != def || u.Definition != def ||
			u.DefinitionKind != parse.ValueMethod || collector.names[def] != name || u.Within != wire {
			t.Fatalf("use %d has wrong definition or caller %+v, want %s at %+v", i, u, name, def)
		}
		reference := "this::" + name
		if u.Line != registrationSpan(t, src, "bus.add("+reference+")") ||
			u.Value != registrationSpan(t, src, reference) ||
			u.Site != parse.SiteValue || u.HandedTo != parse.HandedCall ||
			u.Receiver != "bus" || u.Conditional || (u.ReceiverAt == nil) != unresolved {
			t.Fatalf("unexpected reference %+v", u)
		}
		if u.ReceiverAt != nil && *u.ReceiverAt != registrationSpan(t, src, "final Bus bus = new Bus();") {
			t.Error("incorrect receiver binding")
		}
		extent, found := collector.calls[def]
		if found != called {
			t.Fatalf("call extent present %t, want %t", found, called)
		}
		if called {
			span := registrationSpan(t, src, "this.Equals()")
			if extent.first != span.StartByte || extent.last != span.EndByte {
				t.Errorf("wrong call extent %+v", extent)
			}
		}
	}
	checkObjectRegistrations(t, src, names, &collector, out, unresolved, called)
}

func checkObjectRegistrations(t *testing.T, src string, names []string, collector *registrationCollector, out *analysis.AnalysisReport, unresolved, called bool) {
	t.Helper()
	g := collector.save(out)
	candidates := len(names)
	if called {
		candidates = 0
	}
	saved, without, objects := candidates, 0, 0
	if unresolved {
		saved, without = 0, candidates
	}
	if saved > 0 {
		objects = 1
	}
	if len(g.CollectedCandidates) != candidates || len(g.Rows) != saved ||
		g.UntiedWithoutObject != without || g.UntiedLeftOut != 0 || len(g.Objects) != objects {
		t.Fatalf("want %d candidates, %d registrations, %d unresolved, got %+v", candidates, saved, without, g)
	}
	if out.Registered == nil {
		if candidates != 0 {
			t.Fatal("missing candidates")
		}
		return
	}
	report := out.Registered
	if len(report.Candidates) != candidates || len(report.Registrations) != saved || len(report.Objects) != objects {
		t.Fatalf("incorrect saved counts %+v", report)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(src)))
	for i, c := range g.CollectedCandidates {
		u := collector.uses.Uses[i]
		row := c.Row
		candidate := report.Candidates[i]
		if row.Definition == nil || *row.Definition != u.Definition || row.Line != u.Line ||
			row.Value != u.Value || row.Object != "bus" {
			t.Fatalf("candidate %d differs from use %+v: %+v", i, u, row)
		}
		if candidate.Object != "bus" || candidate.Name == nil || *candidate.Name != names[i] ||
			candidate.Definition.Span != u.Definition || candidate.Site.Span != u.Line ||
			candidate.Site.SHA256 != digest || candidate.Definition.SHA256 != digest {
			t.Fatalf("candidate %d differs from use %+v: %+v, %+v", i, u, row, candidate)
		}
		if unresolved {
			if row.ObjectAt != nil || candidate.ObjectID != nil ||
				!slices.Equal(row.Limits, []string{parse.LimitObjectUnresolved}) ||
				!slices.Equal(row.Limits, candidate.Limits) {
				t.Errorf("unexpected unresolved candidate %+v", candidate)
			}
			continue
		}
		bind := *u.ReceiverAt
		id := analysis.ObjectID(bind, digest)
		object := report.Objects[0]
		if object.ID != id || object.Binding.Span != bind ||
			row.ObjectAt == nil || *row.ObjectAt != bind ||
			candidate.ObjectID == nil || *candidate.ObjectID != id ||
			len(row.Limits)+len(candidate.Limits) != 0 {
			t.Fatalf("wrong binding or limits %+v", candidate)
		}
		r, reg := g.Rows[i], report.Registrations[i]
		if r.Definition == nil || *r.Definition != u.Definition || r.Value != u.Value || r.Line != u.Line ||
			r.Tie != parse.TieNone || !r.Untied || r.ObjectAt == nil || *r.ObjectAt != bind || len(r.Limits) != 0 {
			t.Fatalf("incorrect collected registration %d: %+v", i, r)
		}
		if reg.Name == nil || *reg.Name != names[i] ||
			reg.Definition.Span != u.Definition || reg.Site.Span != u.Line ||
			reg.ObjectID == nil || *reg.ObjectID != id ||
			reg.ObjectTie != analysis.ObjectTieNone || len(reg.Limits) != 0 {
			t.Fatalf("incorrect registration %d: %+v, %+v", i, r, reg)
		}
	}
}
