package langjava

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	java "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func TestJavaStatementReadOrder(t *testing.T) {
	const simple = `store.send("SELECT label FROM items WHERE title = ?", résumé);`
	const nested = `store.send("SELECT label FROM items WHERE title = " + résumé, résumé);`
	const read = `Files.readString(Path.of(résumé));`
	const other = `Files.readString(Path.of(note));`
	const log = `LOG.info(note);`
	const L, Q, R = "log_sink_candidate", "sql_query_candidate", "path_traversal_candidate"
	for _, tc := range []struct {
		name, body string
		sequence   []string
		wantBlock  bool
	}{
		{"ordinary", simple + read, []string{L, Q, R}, true},
		{"nested", nested + read, []string{L, Q, R}, true},
		{"unrelated reader", strings.Replace(nested, "store.send", "store.readString", 1) + read, []string{L, Q, R}, true},
		{"read first", read + nested + log, []string{L, R, Q, L}, false},
		{"next handler", nested + "} @GetMapping(\"/other\") public void other(@RequestParam(\"item\") String résumé) throws java.io.IOException { " + read, []string{L, Q, R}, false},
		{"different input", nested + strings.Replace(other, "note", "other", 1), []string{L, Q, R}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			header := pathHandler
			if tc.name == "different input" {
				header = strings.Replace(header, "String résumé)", "String résumé, @RequestParam(\"other\") String other)", 1)
			}
			r := loggingReport(t, pathImports+header+tc.body+"}}")
			var kinds []string
			for _, u := range r.Uses {
				kinds = append(kinds, u.Kind)
				if u.Kind == R {
					found := slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == "java_path_prior_call" })
					if found != tc.wantBlock {
						t.Errorf("earlier input call gap %v want %v", found, tc.wantBlock)
					}
				}
			}
			if !slices.Equal(tc.sequence, kinds) {
				t.Errorf("observed %v want %v", kinds, tc.sequence)
			}
		})
	}
}

const sqlOrderHeader = pathImports + pathHandler
const sqlOrderLog = "LOG.info(note)"
const sqlOrderRead = "Files.readString(Path.of(résumé))"
const sqlOrderSimple = `desk.fetch("SELECT * FROM labels WHERE name = ?", résumé)`
const sqlOrderNested = `desk.send("SELECT * FROM labels WHERE name = " + résumé)`

func sqlOrderSource(t *testing.T, body string, budget int) (*analysis.AnalysisReport, int) {
	t.Helper()
	parser, err := parse.OpenParser(java.Language())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	src := &source{raw: []byte(sqlOrderHeader + body + "}}"), imports: map[string]importBinding{}, remaining: budget}
	out := &analysis.AnalysisReport{}
	if _, err := src.readCallables(parser, out, "C.java", nil); err != nil {
		t.Fatal(err)
	}
	out.Gaps = withoutCallUnread(out.Gaps)
	return out, src.remaining
}

// A low remaining budget should leave the same completed uses in the
// same order, including both handlers' original logging evidence.
func TestJavaSQLTextBudget(t *testing.T) {
	const next = ` } @GetMapping("/again") public void again(@RequestParam("token") String note, @RequestParam("key") String résumé) throws java.io.IOException {
 LOG.info(note); Files.readString(Path.of(résumé)); LOG.info(note);`
	for _, seq := range [][]string{
		{sqlOrderSimple, sqlOrderRead, sqlOrderNested, sqlOrderRead, sqlOrderLog},
		{sqlOrderNested, sqlOrderRead, sqlOrderSimple, sqlOrderRead, sqlOrderLog},
		{sqlOrderRead, sqlOrderSimple, sqlOrderNested, sqlOrderRead, sqlOrderLog},
	} {
		body := strings.Join(seq, ";") + ";" + next
		full, left := sqlOrderSource(t, body, maxExpansion)
		cost := maxExpansion - left
		if len(full.Uses) != 9 || full.Uses[0].Sink.Text != sqlOrderLog || full.Uses[6].Sink.Text != sqlOrderLog || full.Uses[0].InvocationContextID == full.Uses[6].InvocationContextID || cost <= 0 || cost > 500 {
			t.Fatalf("unexpected controls: %d uses, %d steps", len(full.Uses), cost)
		}
		for n := 0; n <= cost; n++ {
			partial, _ := sqlOrderSource(t, body, n)
			for _, existing := range []analysis.CandidateUse{full.Uses[0], full.Uses[6]} {
				if !slices.ContainsFunc(partial.Uses, func(u analysis.CandidateUse) bool { return u.ID == existing.ID }) {
					t.Fatalf("%s budget %d lost earlier log %s", seq[0], n, existing.ID)
				}
			}
			if n < cost && (len(partial.Gaps) != 1 || partial.Gaps[0].Kind != "work_limit" || partial.Gaps[0].At != partial.Files[0].Span) {
				t.Fatalf("budget %d: missing file gap %v", n, partial.Gaps)
			}
			if n == cost && (len(partial.Gaps) > 0 || len(partial.Uses) != len(full.Uses)) {
				t.Fatalf("incomplete at exact budget %d", n)
			}
			pos := 0
			for _, u := range partial.Uses {
				idx := slices.IndexFunc(full.Uses[pos:], func(v analysis.CandidateUse) bool { return u.ID == v.ID })
				if idx < 0 || !reflect.DeepEqual(u, full.Uses[pos+idx]) {
					t.Fatalf("budget %d changed evidence or order of %s", n, u.Sink.Text)
				}
				pos += idx + 1
			}
		}
	}
}

func TestJavaSQLTextOrderControls(t *testing.T) {
	for _, bad := range []string{
		`desk.send("SELECT * FROM labels WHERE name = " + trim(résumé))`,
		`desk.send("SELECT * FROM labels WHERE name = " + résumé, transform(note))`,
		`desk.send("SELECT * FROM labels WHERE name = " + résumé, note + note)`,
		`desk.send("SELECT * FROM labels WHERE name = " + résumé, "DELETE FROM labels")`,
		`desk.send("SELECT * FROM labels WHERE name = " + résumé, unknown)`,
		`desk.send("SELECT * FROM labels WHERE name = " + résumé, "a\n")`,
		`desk.send("SELECT * FROM labels WHERE name = " + résumé, 2)`,
		`this.desk.send("SELECT * FROM labels WHERE name = " + résumé)`,
		`Files.readString(Path.of(transform(résumé)))`,
		`desk.send("SELECT * FROM labels WHERE name = " + résumé + (note = "plain"))`,
	} {
		r := loggingReport(t, sqlOrderHeader+sqlOrderSimple+";"+bad+";"+sqlOrderRead+";"+sqlOrderLog+";}}")
		// The value walk still records statement text after the boundary.
		uses := slices.DeleteFunc(slices.Clone(r.Uses), func(u analysis.CandidateUse) bool { return u.Sink.Text == bad })
		if len(uses) != 2 || uses[0].Sink.Text != sqlOrderLog || uses[1].Sink.Text != sqlOrderSimple {
			t.Errorf("unsupported %s crossed boundary: %d uses", bad, len(uses))
		}
	}
}

func TestJavaSQLTextOrderPrior(t *testing.T) {
	for _, prefix := range []string{"inspect(résumé)", sqlOrderSimple, sqlOrderNested} {
		src := sqlOrderHeader + prefix + ";" + sqlOrderSimple + ";" + sqlOrderNested + ";" + sqlOrderRead + ";" + sqlOrderLog + ";}}"
		r := loggingReport(t, src)
		want := []string{sqlOrderLog, sqlOrderSimple, sqlOrderNested, sqlOrderRead, sqlOrderLog}
		if prefix != "inspect(résumé)" {
			want = slices.Insert(want, 1, prefix)
		}
		if len(r.Uses) != len(want) {
			t.Fatalf("%s: %d uses", prefix, len(r.Uses))
		}
		offset := 0
		for i, u := range r.Uses {
			offset += strings.Index(src[offset:], want[i])
			if u.Sink.Text != want[i] || u.Sink.Span.StartByte != offset {
				t.Fatalf("%s: expected %s at %d, got %v", prefix, want[i], offset, u.Sink)
			}
			offset += len(want[i])
			if u.Sink.Text == sqlOrderRead {
				sqlOrderCheckPrior(t, u, prefix, len(sqlOrderHeader))
			}
		}
	}
}

func sqlOrderCheckPrior(t *testing.T, u analysis.CandidateUse, prior string, offset int) {
	t.Helper()
	if len(u.Gaps) != 1 || u.Gaps[0].Kind != "java_path_prior_call" || u.Gaps[0].At.StartByte != offset || u.Path.Paths[0].Protection != "unknown" {
		t.Fatalf("wrong prior gap: %v", u.Gaps)
	}
	if !slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool {
		return e.Kind == "prior_call" && e.Text == prior && e.Span == u.Gaps[0].At
	}) {
		t.Fatal("missing prior call")
	}
}
