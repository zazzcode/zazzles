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
