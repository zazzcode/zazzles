package langjava

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	java "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func TestJavaEnclosingMethod(t *testing.T) {
	const direct = `@GetMapping("/first")
	public void read(@RequestParam("token") String a) {
		LOG.info(a);
		save(a);
		save(a);
	}`
	const helper = `private void save(String value) {
		// café
		LOG.info(value);
	}`
	const other = `private void save(String value) { LOG.warning(value); }`
	src := httpImports + `@RestController class Café {
	` + loggingField + "\n\t" + direct + `
	@GetMapping("/second") public void next(@RequestParam("token") String b) { save(b); }
	` + helper + `
}
@RestController class Other {
	` + loggingField + `
	@GetMapping("/third") public void read(@RequestParam("token") String c) { save(c); }
	` + other + `
}`
	src = strings.ReplaceAll(src, "\n", "\r\n")
	t.Run("method identity", func(t *testing.T) {
		r := httpReport(t, src)
		if len(r.Entries) != 3 || len(r.Uses) != 5 || len(r.Functions) != 3 {
			t.Fatalf("got %d entries, %d uses, %d functions, want 3, 5, 3", len(r.Entries), len(r.Uses), len(r.Functions))
		}
		if err := analysis.ValidateFunctions(r); err != nil {
			t.Fatal(err)
		}
		read := checkJavaMethod(t, r, src, "Café.read", direct)
		save := checkJavaMethod(t, r, src, "Café.save", helper)
		third := checkJavaMethod(t, r, src, "Other.save", other)
		paths := map[string]string{}
		for _, entry := range r.Entries {
			paths[entry.ID] = entry.HTTP.Path
		}
		want := map[[3]string]int{
			{"/first", "LOG.info(a)", read}:         1,
			{"/first", "LOG.info(value)", save}:     2,
			{"/second", "LOG.info(value)", save}:    1,
			{"/third", "LOG.warning(value)", third}: 1,
		}
		for _, use := range r.Uses {
			key := [3]string{paths[use.EntryID], use.Sink.Text, use.FunctionID}
			if want[key] == 0 {
				t.Fatalf("unexpected route, sink and owner %q", key)
			}
			want[key]--
		}
	})
	t.Run("route listing", func(t *testing.T) {
		var routes []analysis.Route
		r, err := run(inventory(t, src), "", &routes, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(routes) != 3 || len(r.Uses) != 0 || len(r.Functions) != 0 {
			t.Fatalf("got %d routes, %d uses, %d functions, want 3, 0, 0", len(routes), len(r.Uses), len(r.Functions))
		}
	})
}

func checkJavaMethod(t *testing.T, r *analysis.AnalysisReport, src, name, declaration string) string {
	t.Helper()
	declaration = strings.ReplaceAll(declaration, "\n", "\r\n")
	start := strings.Index(src, declaration)
	if start < 0 {
		t.Fatalf("missing fixture declaration for %s", name)
	}
	span := analysis.Span{
		File: "C.java", StartByte: start, EndByte: start + len(declaration),
		StartLine: 1 + strings.Count(src[:start], "\n"),
		EndLine:   1 + strings.Count(src[:start+len(declaration)], "\n"),
	}
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(src)))
	id := analysis.FunctionID(span.File, digest, span.StartByte, span.EndByte)
	want := analysis.EnclosingFunction{ID: id, Name: name, Span: span, SHA256: digest}
	for _, row := range r.Functions {
		if row.ID == id {
			if row != want {
				t.Fatalf("got %+v, want %+v", row, want)
			}
			return id
		}
	}
	t.Fatalf("missing enclosing method %+v", want)
	return ""
}

func TestJavaEnclosingMethodWithoutOwner(t *testing.T) {
	const helper = "private void save(String value) { LOG.info(value); }"
	// Both identifiers fit alone, but the qualified label has 121 characters.
	longClass := strings.Repeat("C", 116)
	for _, tc := range []struct {
		name, class, body, methods string
		entries, uses              int
	}{
		{"overloaded", "C", "save(a);", helper + " private void save(int x) {}", 1, 0},
		{"unused", "C", "", helper, 1, 0},
		{"unsavable label", longClass, "LOG.info(a);", "", 1, 1},
		{"syntax error", "C", "LOG.info(a)", "", 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := httpImports + "@RestController class " + tc.class + " {" + loggingField +
				`@GetMapping("/first") public void read(@RequestParam("token") String a) {` + tc.body + "}" + tc.methods + "}"
			r := httpReport(t, src)
			if len(r.Entries) != tc.entries || len(r.Uses) != tc.uses || len(r.Functions) != 0 {
				t.Fatalf("got %d entries, %d uses, %d functions, want %d, %d, 0", len(r.Entries), len(r.Uses), len(r.Functions), tc.entries, tc.uses)
			}
			if tc.uses > 0 && r.Uses[0].FunctionID != "" {
				t.Fatalf("unexpected owner %q", r.Uses[0].FunctionID)
			}
			if tc.entries == 0 && (len(r.Gaps) != 1 || r.Gaps[0].Kind != "java_syntax_error") {
				t.Fatalf("expected syntax error, got %v", r.Gaps)
			}
		})
	}
}

func TestJavaEnclosingMethodLookups(t *testing.T) {
	const src = `class C {
		void save(String value) { LOG.info(value); LOG.warning(value); }
	}`
	s, root := enclosingFixture(t, src)
	info := enclosingUse(s, "LOG.info(value)")
	warning := enclosingUse(s, "LOG.warning(value)")
	uses := []analysis.CandidateUse{info, warning, info, info}
	rows, counts, err := s.enclosingMethods(root, uses)
	if err != nil {
		t.Fatal(err)
	}
	if counts.Lookups != 2 || counts.Reused != 2 || counts.Rows != 1 || len(rows) != 1 {
		t.Fatalf("counts %+v, rows %d, want two lookups, two reuses and one row", counts, len(rows))
	}
	for _, use := range uses {
		if use.FunctionID == "" || use.FunctionID != rows[0].ID {
			t.Fatalf("got reference %q, want %q", use.FunctionID, rows[0].ID)
		}
	}
	_, counts, err = s.enclosingMethods(root, nil)
	if err != nil || counts != (parse.FunctionCounts{}) {
		t.Fatalf("empty file view: counts %+v, error %v", counts, err)
	}
}

func TestJavaEnclosingMethodUnknown(t *testing.T) {
	const src = `class C {
		int field = outside();
		void save(String value) { LOG.info(value); }
		class Nested { void save() { nested(); } }
	}`
	s, root := enclosingFixture(t, src)
	valid := enclosingUse(s, "LOG.info(value)")
	wrongFile, wrongDigest, negative, empty, pastEnd := valid, valid, valid, valid, valid
	wrongFile.Sink.Span.File = "Other.java"
	wrongDigest.Sink.SHA256 = strings.Repeat("0", 64)
	negative.Sink.Span.StartByte = -1
	empty.Sink.Span.EndByte = empty.Sink.Span.StartByte
	pastEnd.Sink.Span.EndByte = len(src) + 1
	uses := []analysis.CandidateUse{
		wrongFile, wrongDigest, negative, empty, pastEnd,
		enclosingUse(s, "outside()"), enclosingUse(s, "nested()"), enclosingUse(s, "String value"),
	}
	rows, counts, err := s.enclosingMethods(root, uses)
	if err != nil {
		t.Fatal(err)
	}
	if counts.Lookups != 3 || counts.Reused != 0 || len(rows) != 0 {
		t.Fatalf("counts %+v, rows %v, want three in-file lookups and no rows", counts, rows)
	}
	for _, use := range uses {
		if use.FunctionID != "" {
			t.Fatalf("unexpected reference %q for %+v", use.FunctionID, use.Sink)
		}
	}
}

func enclosingFixture(t *testing.T, src string) (*source, *sitter.Node) {
	t.Helper()
	parser, err := parse.OpenParser(java.Language())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(parser.Close)
	raw := []byte(src)
	tree := parser.Parse(raw, nil)
	if tree == nil {
		t.Fatal("missing Java tree")
	}
	t.Cleanup(tree.Close)
	root := tree.RootNode()
	if root.HasError() {
		t.Fatal(root.ToSexp())
	}
	return &source{raw: raw, file: analysis.Evidence{
		Span: analysis.Span{File: "C.java"}, SHA256: fmt.Sprintf("%x", sha256.Sum256(raw)),
	}}, root
}

func enclosingUse(s *source, text string) analysis.CandidateUse {
	start := strings.Index(string(s.raw), text)
	sink := s.file
	sink.Span.StartByte, sink.Span.EndByte = start, start+len(text)
	return analysis.CandidateUse{Sink: sink}
}
