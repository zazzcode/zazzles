package langjava

import (
	"strings"
	"testing"
)

func TestJavaHelperBinding(t *testing.T) {
	const helper = "private void save(String a, String b) { LOG.info(b); }"
	const call = "save(shade, label);"
	for _, tc := range []struct {
		name, call, methods string
		want                int
	}{
		{"positional", call, helper, 1},
		{"qualified", `this.save(/* first */ "abc", /* second */ label);`, helper, 1},
		{"reversed", "save(label, shade);", helper, 0},
		{"constant", `save(label, "label");`, helper, 0},
		{"overridable", call, strings.Replace(helper, "private", "public", 1), 0},
		{"overloaded", call, helper + " private void save(String only) {}", 0},
		{"abstract overload", call, helper + " abstract void save(String only);", 0},
		{"varargs", call, strings.Replace(helper, "String b", "String... b", 1), 0},
		{"wrong type", call, strings.Replace(helper, "String b", "Object b", 1), 0},
		{"wrong count", "save(label);", helper, 0},
		{"unknown receiver", "sender." + call, helper, 0},
		{"nested call", "save(shade, other(label));", helper, 0},
		{"unknown argument", "save(other, label);", helper, 0},
		{"assignment", `label = "fixed"; ` + call, helper, 0},
		{"write in arguments", `other(label = "fixed"); ` + call, helper, 0},
		{"conditional", "if (true) { " + call + " }", helper, 0},
		{"closure", "Runnable x = () -> { " + call + " };", helper, 0},
		{"second helper", call, "private void save(String a, String b){store(b);} private void store(String b){LOG.info(b);}", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := httpImports + `@RestController class C {` + loggingField + `
   @GetMapping("/blue") public void read(@RequestParam("token") String label, @RequestParam("color") String shade) {
   ` + tc.call + "}" + tc.methods + "}"
			r := httpReport(t, src)
			if len(r.Entries) != 1 || len(r.Uses) != tc.want {
				t.Fatalf("entries %d, uses %d, want 1 and %d", len(r.Entries), len(r.Uses), tc.want)
			}
			if tc.want == 0 {
				return
			}
			d := r.Uses[0].Dependencies[0]
			if len(d.Transfers) != 3 || d.Transfers[0].Kind != "argument" || d.Transfers[0].Text != "label" || d.Transfers[1].Kind != "parameter" || d.Transfers[1].Text != "String b" || d.Transfers[2].Text != "b" {
				t.Fatalf("wrong argument chain %v", d)
			}
		})
	}
}

func TestJavaHelperEvidenceLimit(t *testing.T) {
	padding := "/*" + strings.Repeat("x", maxExcerptBytes) + "*/"
	for _, tc := range []struct{ name, call, signature string }{
		{"call", "save(" + padding + "label)", "save(String message)"},
		{"formal", "save(label)", "save(String " + padding + "message)"},
		{"declaration", "save(label)", "save" + padding + "(String message)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := httpImports + `@RestController class C {` + loggingField + `
    @GetMapping("/blue") public void read(@RequestParam("token") String label) {
     ` + tc.call + `; LOG.info(label);
    }
    private void ` + tc.signature + ` { LOG.info(message); }
   }`
			r := httpReport(t, src)
			if len(r.Uses) != 1 || r.Uses[0].Sink.Text != "LOG.info(label)" || len(r.Gaps) != 1 || r.Gaps[0].Kind != "work_limit" {
				t.Fatalf("expected only the direct call and a helper gap, got %d uses and %v", len(r.Uses), r.Gaps)
			}
		})
	}
}

func TestJavaExpansionLimit(t *testing.T) {
	src := httpImports + `@RestController class C {
 @GetMapping("/blue") public void read(@RequestParam("token") String label) {` +
		strings.Repeat("save(label);", 300) + `}
 private void save(String b){` + strings.Repeat("other(b);", 200) + `}
 @GetMapping("/green") public void green(){}
 }`
	r := httpReport(t, src)
	if len(r.Entries) != 2 || len(r.Gaps) != 1 || r.Gaps[0].Kind != "work_limit" || !strings.Contains(r.Gaps[0].Detail, "invocation") {
		t.Fatalf("entries %d gaps %v", len(r.Entries), r.Gaps)
	}
}

func TestJavaPathBoundaries(t *testing.T) {
	const prefix = httpImports + `import org.springframework.web.bind.annotation.RequestHeader;
import java.nio.file.Files;
import java.nio.file.Path;
@RestController class C {
` + loggingField + `
 @GetMapping("/sample")
 public void load(@RequestParam("token") String message, @RequestHeader("file") String file) throws java.io.IOException {
 `
	const read = "Files.readString(Path.of(file));"
	const log = "LOG.info(message);"
	before := loggingReport(t, prefix+log+"}}")
	if len(before.Uses) != 1 {
		t.Fatal("missing logging control")
	}
	for _, tc := range []struct{ name, body, want string }{
		{"after", read + log, "path_traversal_candidate log_sink_candidate"},
		{"before", log + read, "log_sink_candidate path_traversal_candidate"},
		{"unknown", "Files.readString(other(file));" + log, ""},
		{"unknown before", log + "Files.readString(other(file));", "log_sink_candidate"},
		{"assignment", `file = "fixed";` + read + log, ""},
		{"guard", "if (file != null) { " + read + " }" + log, ""},
		{"return", "return " + read + log, "path_traversal_candidate"},
		{"comment", "Files.readString(/* location */ Path.of(/* café */file));" + log, "path_traversal_candidate log_sink_candidate"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := loggingReport(t, prefix+tc.body+"}}")
			kinds := strings.Fields(tc.want)
			if len(kinds) != len(r.Uses) {
				t.Fatalf("got %d uses, want %v, gaps %v", len(r.Uses), kinds, r.Gaps)
			}
			for i, u := range r.Uses {
				if u.Kind != kinds[i] || len(u.Dependencies) != 1 {
					t.Fatalf("use %d: %s with %d dependencies", i, u.Kind, len(u.Dependencies))
				}
				want := `@RequestHeader("file") String file`
				if u.Kind == "log_sink_candidate" {
					want = `@RequestParam("token") String message`
					if i == 0 {
						prior := before.Uses[0]
						if u.Sink.Span != prior.Sink.Span || u.Sink.Text != prior.Sink.Text ||
							u.Dependencies[0].Source.Span != prior.Dependencies[0].Source.Span ||
							len(u.Dependencies[0].Transfers) != 1 || u.Dependencies[0].Transfers[0].Span != prior.Dependencies[0].Transfers[0].Span {
							t.Fatal("the earlier logging argument changed")
						}
					}
				}
				if !strings.Contains(u.Dependencies[0].Source.Text, want) {
					t.Fatalf("use %d source %q, want %q", i, u.Dependencies[0].Source.Text, want)
				}
			}
		})
	}
}

func TestJavaPathBoundariesCallers(t *testing.T) {
	const header = httpImports + `import java.nio.file.Files;
 import java.nio.file.Path;
 @RestController class C {
 private void send(String unused, String actual) throws java.io.IOException {
    Files.readString(Path.of(actual));
 }
 `
	const one = `@GetMapping("/a") public void a(@RequestParam("first") String p, @RequestParam("second") String q) throws java.io.IOException { `
	const two = `@GetMapping("/b") public void b(@RequestParam("third") String p, @RequestParam("fourth") String q) throws java.io.IOException { `
	const forward = "send(p, q); }"
	const reverse = "send(q, p); }"
	for _, tc := range []struct {
		name, body string
		want       map[string]string
	}{
		{"first", one + forward + two + reverse, map[string]string{"a": "second", "b": "third"}},
		{"swap", one + reverse + two + forward, map[string]string{"a": "first", "b": "fourth"}},
		{"reordered", two + forward + one + reverse, map[string]string{"a": "first", "b": "fourth"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := header + tc.body + "}"
			r := httpReport(t, src)
			if len(r.Uses) != 2 || r.Uses[0].InvocationContextID == r.Uses[1].InvocationContextID || r.Uses[0].EntryID == r.Uses[1].EntryID {
				t.Fatalf("expected two independent callers, got %d uses", len(r.Uses))
			}
			for _, u := range r.Uses {
				if u.Kind != "path_traversal_candidate" || len(u.Dependencies) != 1 || u.CallableFacts == nil {
					t.Fatalf("unexpected %s with %d dependencies", u.Kind, len(u.Dependencies))
				}
				d := u.Dependencies[0]
				key, ok := tc.want[u.CallableFacts.Name]
				delete(tc.want, u.CallableFacts.Name)
				if !ok || !strings.Contains(d.Source.Text, `"`+key+`"`) || len(d.Transfers) < 2 || d.Transfers[1].Text != "String actual" {
					t.Fatalf("handler %s has source %s and transfers %v", u.CallableFacts.Name, d.Source.Text, d.Transfers)
				}
			}
		})
	}
}
