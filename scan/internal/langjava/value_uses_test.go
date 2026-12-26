package langjava

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func TestJavaRegistrationRejectsAmbiguity(t *testing.T) {
	const local = "final Bus bus = new Bus();"
	const method = "private void observe() {}"
	const handoff = "bus.install(this::observe);"
	for _, tc := range []struct {
		name, from, to string
	}{
		{"missing method", method, ""},
		{"overload", method, method + " private void observe(int n) {}"},
		{"abstract overload", method, method + " native void observe(int n);"},
		{"parameter", method, "private void observe(int n) {}"},
		{"static target", method, "private static void observe() {}"},
		{"overridable target", method, "public void observe() {}"},
		{"static caller", "void assign()", "static void assign()"},
		{"foreign reference", handoff, "bus.install(other::observe);"},
		{"class reference", handoff, "bus.install(Hooks::observe);"},
		{"constructor", handoff, "bus.install(Bus::new);"},
		{"assignment", handoff, "Runnable task = this::observe; bus.install(task);"},
		{"wrapped", handoff, "bus.install(wrap(this::observe));"},
		{"lambda", handoff, "bus.install(() -> this.observe());"},
		{"missing local", local, ""},
		{"unbound parameter", "void assign() {\n  " + local, "void assign(Bus bus) {"},
		{"ambiguous parameter", "void assign()", "void assign(Bus bus)"},
		{"mutable", local, "Bus bus = new Bus();"},
		{"conditional binding", local, "final Bus bus = flag ? new Bus() : other;"},
		{"conditional scope", local + "\n  " + handoff, "if (flag) { " + local + handoff + " }"},
		{"nested shadow", handoff, "{ final Bus bus = other; " + handoff + " }"},
		{"shadowed type", local, "class Bus {} " + local},
		{"inherited type", "class Hooks", "class Parent { class Bus {} } class Hooks extends Parent"},
		{"inherited interface", "class Hooks", "interface Parent { class Bus {} } class Hooks implements Parent"},
		{"nested type", method, "class Bus {} " + method},
		{"type parameter", "void assign()", "<Bus> void assign()"},
		{"duplicate class", "class Bus", "class Bus {} class Bus"},
		{"imported receiver", "class Hooks", "import ext.Bus; class Hooks"},
		{"other class", method, "class Else { private void observe() {} }"},
		{"anonymous receiver", local, "final Bus bus = new Bus() {};"},
		{"qualified receiver", handoff, "this.bus.install(this::observe);"},
		{"qualified construction", local, "final Bus bus = holder.new Bus();"},
		{"array", local, "final Bus bus[] = new Bus[1];"},
		{"many declarators", local, "final Bus other = new Bus(), bus = new Bus();"},
		{"unknown source class", "class Bus", "class External"},
		{"before binding", local + "\n  " + handoff, handoff + local},
		{"unicode escape", "class Hooks", `// \u000a
class Hooks`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := strings.Replace(registrationFixture, tc.from, tc.to, 1)
			out, g, err := RunWithRegistrations(inventory(t, src), "")
			if err != nil || len(out.Gaps) != 0 {
				t.Fatalf("invalid control: %v %+v", err, out.Gaps)
			}
			if len(g.Rows) > 0 || out.Registered != nil && len(out.Registered.Registrations) > 0 {
				t.Fatalf("unproved handoff: %+v", g)
			}
		})
	}
}

func TestJavaRegistrationCalls(t *testing.T) {
	const handoff = "bus.install(this::observe);"
	for _, tc := range []struct {
		name, extra string
		want        int
	}{
		{"before", "observe();", 0},
		{"after", "this.observe();", 0},
		{"ambiguous receiver", "other.observe();", 0},
		{"nested", "task(() -> this.observe());", 0},
		{"independent method", "}\n void run() { this.observe();", 0},
		{"initializer", "} { observe();", 0},
		{"nested class", "}\n class Child { void test() { Hooks.this.observe(); }", 0},
		{"same line", "this.observe();", 0},
		{"unrelated class", "}\n}\n class Separate { void observe() {} void run() { observe();", 1},
		{"text", "String label = \"this.observe()\"; // observe()", 1},
		{"same receiver method name", "", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := strings.Replace(registrationFixture, handoff, handoff+"\n"+tc.extra, 1)
			switch tc.name {
			case "before":
				src = strings.Replace(registrationFixture, handoff, tc.extra+"\n"+handoff, 1)
			case "same line":
				src = strings.Replace(registrationFixture, handoff, handoff+tc.extra, 1)
			case "same receiver method name":
				src = strings.ReplaceAll(src, "install", "observe")
			}
			out, g, err := RunWithRegistrations(inventory(t, src), "")
			if err != nil || len(out.Gaps) != 0 {
				t.Fatalf("invalid control: %v %+v", err, out.Gaps)
			}
			if len(g.Rows) != tc.want || out.Registered == nil || len(out.Registered.Registrations) != tc.want {
				t.Fatalf("got %+v", g)
			}
		})
	}
}

func TestJavaRegistrationUnresolved(t *testing.T) {
	src := strings.Replace(registrationFixture, "final Bus bus = new Bus();", "", 1)
	out, g, err := RunWithRegistrations(inventory(t, src), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Rows) != 0 || g.UntiedWithoutObject != 1 || len(g.CollectedCandidates) != 1 ||
		out.Registered == nil || len(out.Registered.Registrations) != 0 || len(out.Registered.Candidates) != 1 {
		t.Fatalf("expected one unresolved candidate only: %+v", g)
	}
	row := g.CollectedCandidates[0].Row
	if row.Object != "bus" || row.ObjectAt != nil || len(row.Limits) != 1 || row.Limits[0] != parse.LimitObjectUnresolved {
		t.Fatalf("incorrect unresolved receiver: %+v", row)
	}
}

func TestJavaRegistrationReceiverArity(t *testing.T) {
	// The receiver's method and the callback have the same name. Passing
	// the callback twice cannot call the zero-argument method.
	const line = "bus.observe(this::observe);"
	src := strings.ReplaceAll(registrationFixture, "install", "observe")
	for _, tc := range []struct {
		name, extra string
		want        int
	}{
		{"two handoffs", "", 2},
		{"other arity", "bus.observe(null);", 2},
		{"separate call", "this.observe(/* no arguments */);", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			text := strings.Replace(src, line, line+"\n"+line+"\n"+tc.extra, 1)
			out, g, err := RunWithRegistrations(inventory(t, text), "")
			if err != nil {
				t.Fatal(err)
			}
			if len(g.Rows) != tc.want || out.Registered == nil || len(out.Registered.Registrations) != tc.want {
				t.Fatalf("got %d rows, want %d", len(g.Rows), tc.want)
			}
			if tc.want == 2 && g.Rows[0].Line.StartByte >= g.Rows[1].Line.StartByte {
				t.Fatal("expected distinct handoffs in source order")
			}
		})
	}
}

func TestJavaRegistrationControllerScope(t *testing.T) {
	const head = `@RestController class C {
 private void observe() {}
 @GetMapping("/x") public void run(@RequestParam("color") String tint) {`
	const call = `final Bus bus = new Bus(); bus.install(this::observe);`
	const bus = `class Bus { void install(Runnable task) {} }`
	for _, tc := range []struct {
		name, body string
		want       int
	}{
		{"handler", call + "} }", 0},
		{"sibling", "} void assign() { " + call + " } }", 0},
		{"outside", "} } class Hooks { private void observe() {} void assign() { " + call + " } }", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := httpImports + head + tc.body + bus
			out, g, err := RunWithRegistrations(inventory(t, src), "")
			if err != nil {
				t.Fatal(err)
			}
			if len(out.Entries) != 1 || len(out.Gaps) != 0 || len(g.Rows) != tc.want || len(g.CollectedCandidates) != tc.want ||
				out.Registered == nil || len(out.Registered.Registrations) != tc.want || len(out.Registered.Candidates) != tc.want {
				t.Fatalf("entries %d, rows %d, candidates %d, want one entry and %d handoffs", len(out.Entries), len(g.Rows), len(g.CollectedCandidates), tc.want)
			}
		})
	}
}

func TestJavaRegistrationImplicitOverload(t *testing.T) {
	// The one-argument predicate can select Object.equals(Object).
	// This is not evidence of a handoff of the private method.
	const src = `class Hooks {
 private boolean equals() {return true;}
 void assign() {
  final Bus bus = new Bus();
  bus.install(this::equals);
 }
}
class Bus { void install(java.util.function.Predicate<Object> test) {} }`
	out, g, err := RunWithRegistrations(inventory(t, src), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Gaps) != 0 || len(g.Rows) != 0 || len(g.CollectedCandidates) != 0 {
		t.Fatal("inherited overload attributed to a project method")
	}
}
