package langjava

import (
	"cmp"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"github.com/zazzcode/zazzles/scan/internal/walk"
)

func inventory(t *testing.T, src string) parse.Inventory {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "C.java"), []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	return parse.Inventory{Root: root, Inputs: analysis.NewInputRecorder(root), Files: []walk.File{{Path: "C.java", Language: lang.Java}}}
}

func TestCallables(t *testing.T) {
	const returned = "function returned by make"
	const lambda = "x -> {\n return x;\n}"
	for _, tc := range []struct {
		name, src string
		names     []string
		gap       string
	}{
		{"direct", "class C { // café 文\n Object make(){return " + lambda + ";} }", []string{"make", returned}, ""},
		{"argument", "class C { Object make(){return wrap(x -> x);} }", []string{"make"}, ""},
		{"overloads", "class C { void run(){} void run(int i){} }", []string{"run", "run"}, ""},
		{"abstract", "abstract class C { abstract void run(); }", nil, ""},
		{"field", "class C { Object value = x -> x; }", nil, ""},
		{"bad encoding", "class C { // \xff\n}", nil, "java_syntax_error"},
		{"empty", "", nil, ""},
		{"malformed", "class C { void ok(){} Object make(){return x -> x } }", nil, "java_syntax_error"},
		{"nested", "class C { Object make(){return x -> { return () -> x; };} }", []string{"make", returned}, ""},
		{"nested expression", "class C { Object make(){return x -> () -> x;} }", []string{"make", returned}, ""},
		{"local class", "class C { void run(){ class L { Object make(){return x -> x;} } } }", []string{"run", "make", returned}, ""},
		{"anonymous class", "class C { Object make(){return new C(){ Object inner(){return x -> x;} };} }", []string{"make", "inner", "function returned by inner"}, ""},
		{"nested argument", "class C { Object make(){return wrap(x -> { return () -> x; });} }", []string{"make"}, ""},
		{"constructor", "class C { C(){ Object x = () -> 1; } }", nil, ""},
		{"cast", "class C { Object make(){return (F) (x -> x);} }", []string{"make", returned}, ""},
		{"parentheses", "class C { Object make(){return (x -> x);} }", []string{"make", returned}, ""},
		{"conditional", "class C { Object make(){return b ? x -> x : x -> x;} }", []string{"make"}, ""},
		{"long label", "class C { Object " + strings.Repeat("a", 121) + "(){return x -> x;} }", []string{strings.Repeat("a", 121)}, "work_limit"},
		{"two returns", "class C { Object make(){if(a) return x -> x; return y -> y;} }", []string{"make", returned, returned}, ""},
		{"long header", "class C { void run(/*" + strings.Repeat("文", 100) + "*/){ } }", []string{"run"}, ""},
		{"depth", "class C { void run(){" + strings.Repeat("{", 600) + strings.Repeat("}", 600) + "} }", nil, "work_limit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inv := inventory(t, tc.src)
			r, _, err := RunWithRegistrations(inv, "C.java")
			if err != nil {
				t.Fatal(err)
			}
			if len(r.Entries)+len(r.DispatchBindings)+len(r.Uses)+len(r.Findings)+len(r.InvocationContexts)+len(r.Registrations) != 0 || len(r.Limitations) != 1 {
				t.Fatal("unexpected Java analysis records")
			}
			if len(r.Files) != 1 || len(r.Callables) != len(tc.names) {
				t.Fatalf("files %v, callables %v", r.Files, r.Callables)
			}
			f := r.Files[0]
			hash := fmt.Sprintf("%x", sha256.Sum256([]byte(tc.src)))
			if f.Kind != "java_source" || f.Text != "" || f.SHA256 != hash || f.Span.File != "C.java" || f.Span.StartByte != 0 || f.Span.EndByte != len(tc.src) {
				t.Fatal(f)
			}
			reads := inv.Inputs.Snapshot().Inputs
			if len(reads) != 1 || reads[0].State != "read" || !slices.Equal(reads[0].Roles, []string{"java_syntax"}) || *reads[0].SHA256 != hash || *reads[0].Bytes != int64(len(tc.src)) {
				t.Fatal(reads)
			}
			if tc.gap == "" && len(r.Gaps) != 0 || tc.gap != "" && (len(r.Gaps) != 1 || r.Gaps[0].Kind != tc.gap || r.Gaps[0].At.File != "C.java") {
				t.Fatal(r.Gaps)
			}
			if !r.SyntaxOnly || !slices.IsSortedFunc(r.Callables, func(a, b analysis.Callable) int { return cmp.Compare(a.ID, b.ID) }) {
				t.Fatal("expected a finalized syntax-only report")
			}
			slices.SortFunc(r.Callables, func(a, b analysis.Callable) int {
				return cmp.Compare(a.Definition.Span.StartByte, b.Definition.Span.StartByte)
			})
			ids := map[string]bool{}
			for i, c := range r.Callables {
				d := c.Definition
				kind := "java_method"
				if strings.HasPrefix(tc.names[i], "function returned by ") {
					kind = "java_returned_lambda"
				}
				wantID := parse.SnapshotID("callable", d, "C.java", "lexical-body")
				if ids[c.ID] || c.ID != wantID || c.Name != tc.names[i] || c.Language != "java" || d.Kind != kind || d.SHA256 != hash || d.Span.File != "C.java" || d.Text == "" {
					t.Fatal(c)
				}
				if !utf8.ValidString(d.Text) || len(d.Text) > 256 || !strings.HasPrefix(tc.src[d.Span.StartByte:d.Span.EndByte], d.Text) {
					t.Fatal(d)
				}
				ids[c.ID] = true
			}
			if tc.name == "direct" {
				s := r.Callables[1].Definition.Span
				if s.StartByte != 45 || s.EndByte != 64 || s.StartLine != 2 || s.EndLine != 4 || tc.src[s.StartByte:s.EndByte] != lambda {
					t.Fatal(s)
				}
				m := r.Callables[0].Definition.Span
				if tc.src[m.StartByte:m.EndByte] != "Object make(){return "+lambda+";}" || r.Callables[0].Definition.Text != "Object make()" {
					t.Fatal(m)
				}
			}
		})
	}
}

func TestSelection(t *testing.T) {
	inv := inventory(t, "class C {}")
	inv.Files = append(inv.Files, walk.File{Path: "Other.java", Language: lang.Java}, walk.File{Path: "Other.go", Language: lang.Go})
	r, _, err := RunWithRegistrations(inv, "C.java")
	if err != nil || len(r.Files) != 1 {
		t.Fatalf("selection %v, %v", r, err)
	}
	rows := inv.Inputs.Snapshot().Inputs
	if len(rows) != 2 || rows[1].Path != "Other.java" || rows[1].State != "excluded" || !slices.Equal(rows[1].Roles, []string{"registration"}) || *rows[1].Reason != "entry_not_selected" {
		t.Fatal(rows)
	}
	for _, entry := range []string{"Missing.java", "Other.go", "../C.java", "Other.java"} {
		if _, _, err := RunWithRegistrations(inv, entry); err == nil {
			t.Errorf("accepted %q", entry)
		}
	}
	if _, _, err := RunWithRegistrations(inventory(t, strings.Repeat(" ", 2<<20+1)), "C.java"); err == nil || !strings.Contains(err.Error(), "2 MiB") {
		t.Fatal("accepted oversized source")
	}
	outside := inventory(t, "class C {}")
	if err := os.Symlink(outside.Root, filepath.Join(inv.Root, "outside")); err != nil {
		t.Fatal(err)
	}
	inv.Files = append(inv.Files, walk.File{Path: "outside/C.java", Language: lang.Java})
	if _, _, err := RunWithRegistrations(inv, "outside/C.java"); err == nil {
		t.Fatal("read outside root")
	}
}
