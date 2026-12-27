package langjava

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

const (
	sqlBlindArticle = `@RestController class Article {
 private final LessonDataSource dataSource;
 @GetMapping("/blind/article") public Stock inStock(@RequestParam String id) {
  var query = "SELECT name FROM articles WHERE in_stock = true AND article_id = " + id;
  try (var connection = dataSource.getConnection();
    var statement = connection.createStatement();
    var resultSet = statement.executeQuery(query)) {
   return new Stock(resultSet.next());
  } catch (SQLException e) {
   return new Stock(false);
  }
 }
}`
	sqlProtectedMethod = `@RestController class Lesson implements AssignmentEndpoint {
 private final LessonDataSource dataSource;
 @PostMapping("/assignment") public AttackResult completed(@RequestParam String account, @RequestParam String operator) {
  return injectableQuery(account + " " + operator);
 }
 protected AttackResult injectableQuery(String accountName) {
  String query = "";
  try (Connection connection = dataSource.getConnection()) {
   query = "SELECT * FROM user_data WHERE last_name = '" + accountName + "'";
   try (Statement statement = connection.createStatement()) {
    ResultSet results = statement.executeQuery(query);
    return success(this).build();
   }
  } catch (Exception e) {
   return failed(this).build();
  }
 }
}`
	sqlPreparedText = `@RestController class Login implements AssignmentEndpoint {
 private final LessonDataSource dataSource;
 @PostMapping("/challenge") public AttackResult login(@RequestParam String user, @RequestParam String password) throws Exception {
  if (!StringUtils.hasText(user) || !StringUtils.hasText(password)) {
   return failed(this).build();
  }
  if (!"Larry".equals(user)) {
   return failed(this).feedbackArgs(user).build();
  }
  try (var connection = dataSource.getConnection()) {
   PreparedStatement statement = connection.prepareStatement(
     "select password from users where userid = '" + user + "' and password = '" + password + "'");
   ResultSet resultSet = statement.executeQuery();
   return resultSet.next() ? success(this).build() : failed(this).build();
  }
 }
}`
)

func TestJavaSQLValueWalk(t *testing.T) {
	header := httpImports + "import org.springframework.web.bind.annotation.PostMapping;\n"
	renamed := strings.NewReplacer("query", "zeile", "id;", "nummer;", "String id)", "String nummer)", "injectableQuery", "sucheKonto", "accountName", "konto", "statement", "befehl", "connection", "leitung", "dataSource", "quelle")
	invented := strings.NewReplacer("executeQuery", "ask", "prepareStatement", "shape", "createStatement", "line", "Connection", "Wire", "PreparedStatement", "Shape", "Statement", "Line")
	for _, tc := range []struct {
		name, src, shape string
		inputs           []string
		path             int
		limits           []string
	}{
		{"resource", sqlBlindArticle, "SELECT name FROM articles WHERE in_stock = true AND article_id = {1}", []string{"id"}, 0, nil},
		{"protected method", sqlProtectedMethod, "SELECT * FROM user_data WHERE last_name = '{1} {2}'", []string{"account", "operator"}, 1, []string{"java_method_overridable"}},
		{"after returns", sqlPreparedText, "select password from users where userid = '{1}' and password = '{2}'", []string{"user", "password"}, 0, nil},
	} {
		for form, change := range map[string]*strings.Replacer{"original": strings.NewReplacer(), "renamed": renamed, "invented driver": invented} {
			t.Run(tc.name+" "+form, func(t *testing.T) {
				src := header + change.Replace(tc.src)
				r := loggingReport(t, src)
				if len(r.Uses) != 1 {
					t.Fatalf("got %d uses, gaps %v", len(r.Uses), r.Gaps)
				}
				u := r.Uses[0]
				if len(u.CallPath) != tc.path || len(u.Dependencies) != len(tc.inputs) || !parse.SQLTextCovered(u.Context, u.Sink.Span) {
					t.Fatalf("wrong path or dependencies: %+v", u)
				}
				for i, d := range u.Dependencies {
					name := strings.TrimSpace(change.Replace(" String " + tc.inputs[i] + ")"))
					if d.SinkSlot != parse.SQLTextSlot || !strings.HasSuffix(d.Source.Text+")", name) {
						t.Errorf("dependency %d from %s in %s", i, d.Source.Text, d.SinkSlot)
					}
					for _, e := range d.Transfers {
						if e.Text != excerpt([]byte(src), uint(e.Span.StartByte), uint(e.Span.EndByte)) || !parse.SQLTextCovered(u.Context, e.Span) {
							t.Errorf("transfer without its source: %+v", e)
						}
					}
				}
				if shape := u.Completeness.Evidence[parse.SQLTextPlacementKind]; len(shape) != 1 || shape[0].Text != tc.shape {
					t.Errorf("statement %+v", shape)
				}
				var limits []string
				for _, g := range u.Completeness.Judged {
					limits = append(limits, g.Kind)
				}
				if !slices.Equal(limits, tc.limits) || !slices.Equal(u.Completeness.Coverage, u.Completeness.Judged) {
					t.Errorf("limits %v, want %v", u.Completeness.Coverage, tc.limits)
				}
			})
		}
	}
}

func TestJavaSQLValueWalkForms(t *testing.T) {
	const text, separate = parse.SQLTextSlot, parse.SQLTextParametersSlot
	const unread = "java_sql_text_unread"
	for _, tc := range []struct {
		name, body    string
		slots, limits []string // No slots means no record.
	}{
		{"separate argument", `String q = "SELECT * FROM t WHERE id = ?"; db.run(q, clé);`, []string{separate}, nil},
		{"both", `String q = "SELECT * FROM t WHERE id = " + clé; db.run(q, tag);`, []string{text, separate}, nil},
		{"literals only", `String q = "SELECT * FROM t WHERE id = " + 1; db.run(q);`, nil, nil},
		{"text that goes nowhere", `String q = "SELECT * FROM t WHERE id = " + clé; return;`, nil, nil},
		{"text that is returned", `String q = text(clé); } private String text(String x) { return "SELECT * FROM t WHERE id = " + x;`, nil, nil},
		{"text from a method", `db.run(text(clé)); } private String text(String x) { return "SELECT * FROM t WHERE id = " + x;`, []string{text}, nil},
		{"nested receiver", `this.desk.pop("SELECT * FROM shelf", clé);`, []string{separate}, nil},
		{"chained receiver", `desk.open().pop("SELECT * FROM shelf", clé);`, []string{separate}, nil},
		{"no receiver", `query("SELECT * FROM shelf", clé);`, []string{separate}, nil},
		{"call in the text", `desk.pop("SELECT * FROM shelf " + tweak(clé));`, []string{text}, []string{"java_call_unread"}},
		{"addition of numbers", `desk.pop("SELECT * FROM shelf " + (1 + 2), clé);`, []string{separate}, nil},
		{"call beside the text", `desk.pop("SELECT * FROM shelf " + clé, tweak(tag));`, []string{text, separate}, []string{"java_call_unread"}},
		{"field in the text", `desk.pop("SELECT * FROM shelf " + field, clé);`, []string{separate}, []string{unread}},
		{"escape in the text", `desk.pop("SELECT * FROM shelf WHERE id = '" + clé + "'\n");`, []string{text}, []string{unread}},
		{"text differs", `String q = "SELECT * FROM shelf"; if (tag == clé) { q += " WHERE id = " + clé; } desk.pop(q);`, []string{text}, []string{unread}},
		{"text of a later round", `String q = "SELECT * FROM t WHERE a = ?"; for (int i = 0; i < 3; i++) { db.run(q, tag); q += " AND b = '" + clé + "'"; }`, []string{separate}, []string{"java_loop_unresolved"}},
		{"nested loops", `String q = "SELECT * FROM t WHERE a = ?"; while (tag != null) { do { db.run(q, tag); q += clé; } while (clé == tag); }`, []string{separate}, []string{"java_loop_unresolved", "java_loop_unresolved"}},
		{"loop that changes nothing outside", `String q = "SELECT * FROM t WHERE a = ?"; for (int i = 0; i < 3; i++) { db.run(q, tag); }`, []string{separate}, nil},
		{"later round after a loop", `String p = ""; String q = "SELECT * FROM t WHERE a = ?"; for (int i = 0; i < 3; i++) { q += p; p = clé; } db.run(q, tag);`, []string{separate}, []string{loopGap}},
		{"changed argument after a loop", `String p = tag; while (tag != null) { p = clé; } db.run("SELECT * FROM t WHERE a = ?", p);`, []string{separate, separate}, []string{loopGap}},
		{"unchanged names after a loop", `String p = tag; while (tag != null) { p = clé; } db.run("SELECT * FROM t WHERE a = ?", tag);`, []string{separate}, nil},
		{"changed name set again after a loop", `String p = ""; String q = "SELECT"; while (tag != null) { q += p; p = clé; } q = "SELECT * FROM t WHERE a = ?"; db.run(q, tag);`, []string{separate}, nil},
		{"changed name in a method after a loop", `String p = ""; String q = "SELECT * FROM t WHERE a = ?"; while (tag != null) { q += p; p = clé; } use(q, tag); } private void use(String x, String y) { db.run(x, y);`, []string{separate}, []string{loopGap}},
		{"value read from a changed name", `String p = ""; String r = ""; while (tag != null) { r = p; p = clé; } String s = r.trim(); db.run("SELECT * FROM t WHERE a = ?", s, tag);`, []string{separate}, []string{loopGap}},
		{"changed counter", `int n = 0; while (tag != null) { n = port.size(clé); } n++; db.run("SELECT * FROM t WHERE a = ?", n, tag);`, []string{separate, separate}, []string{"java_call_unread", loopGap}},
		{"changed plain counter", `int n = 0; while (tag != null) { n++; } n++; db.run("SELECT * FROM t WHERE a = ?", n, tag);`, []string{separate}, []string{loopGap}},
		{"return in a loop", `db.run(text(clé), tag); } private String text(String x) { String p = ""; String q = "SELECT * FROM t WHERE a = ?"; while (true) { if (p == x) { return q; } q += p; p = x; }`, []string{separate}, []string{loopGap}},
		{"yield in a loop", `String s = switch (tag) { default -> { String p = ""; String q = "SELECT * FROM t WHERE a = ?"; while (true) { if (p == clé) { yield q; } q += p; p = clé; } } }; db.run(s, tag);`, []string{separate}, []string{loopGap}},
		{"finally around a loop", `String p = ""; String q = "SELECT * FROM t WHERE a = ?"; try { while (tag != null) { q += p; p = clé; } } finally { db.run(q, tag); }`, []string{separate}, []string{loopGap}},
		{"catch around a loop", `String p = tag; try { while (tag != null) { p = p + tag; } p = "x"; } catch (Exception e) { db.run("SELECT * FROM t WHERE a = ?", p); }`, []string{separate}, []string{loopGap}},
		{"head name set by a call", `for (String q = "SELECT * FROM t WHERE a = ?"; q != null; q = nextQuery()) { db.run(q, tag); }`, []string{separate}, []string{loopGap}},
		{"head name set from a changed name", `String p = ""; String q = "x"; while (tag != null) { p = q; q = clé; } for (String s = "SELECT * FROM t WHERE a = ?"; s != null; s = p) { db.run(s, tag); }`, []string{separate}, []string{loopGap}},
		{"head number", `for (int i = 9; i > 0; i -= 1) { db.run("SELECT * FROM t WHERE a = ?", tag); }`, []string{separate}, nil},
		{"head number from an unread name", `for (int i = 9; i > 0; i = i * field) { db.run("SELECT * FROM t WHERE a = ?", tag); }`, []string{separate}, []string{loopGap}},
		{"head name set to a literal", `for (String q = "SELECT * FROM t WHERE a = ?"; q != null; q = "SELECT * FROM u WHERE a = ?") { db.run(q, tag); }`, []string{separate}, nil},
		{"finally after a break", `String q = "SELECT * FROM t WHERE a = ?"; switch (tag) { case "1": try { port.go(); break; } finally { q += clé; } } db.run(q, tag);`, []string{text, separate}, []string{unread}},
		{"field after a pattern of its name", `Object o = clé; if (o instanceof String field) { } db.run("SELECT * FROM t WHERE a = " + field, tag);`, []string{separate}, []string{unread}},
		{"literal text of an overridable method", `db.run(text(), tag); } protected String text() { return "SELECT * FROM t WHERE a = ?";`, []string{separate}, []string{"java_method_overridable"}},
		{"overridable method that throws", `db.run("SELECT * FROM t WHERE a = ?", text(), tag); } protected String text() { throw new Error();`, []string{separate}, []string{"java_method_overridable"}},
		{"labeled break out of a loop", `String p = ""; String q = "SELECT * FROM t WHERE a = ?"; out: { while (true) { if (p == clé) { break out; } q += p; p = clé; } q = "SELECT * FROM t WHERE a = ?"; } db.run(q, tag);`, []string{separate}, []string{loopGap, "java_statement_unread"}},
		{"return before a loop", `db.run(text(clé), tag); } private String text(String x) { if (x == null) { return "SELECT * FROM t WHERE a = ?"; } int n = 0; while (x != null) { n++; } throw new Error();`, []string{separate}, nil},
		{"yield before a loop", `String s = switch (tag) { case "1" -> { yield "SELECT * FROM t WHERE a = ?"; } default -> { int n = 0; while (true) { n++; } } }; db.run(s, tag);`, []string{separate}, nil},
		{"head counter after a loop", `for (int i = 0; i < 3; i++) { port.go(i); } db.run("SELECT * FROM t WHERE a = ?", tag);`, []string{separate}, nil},
		{"call before a loop", `String q = "SELECT * FROM t WHERE a = ?"; db.run(q, tag); while (tag == clé) { q += clé; }`, []string{separate}, nil},
		{"text of an overridable method", `db.run(text(clé)); } String text(String x) { return "SELECT * FROM t WHERE id = " + x;`, []string{text}, []string{"java_method_overridable"}},
		{"counted text", `int n = 1; n++; db.run("SELECT * FROM t LIMIT " + n, clé);`, []string{separate}, nil},
		{"counted unread text", `int n = field; n++; db.run("SELECT * FROM t LIMIT " + n, clé);`, []string{separate}, []string{unread}},
		{"text in a record", `Object o = "SELECT * FROM t WHERE id = " + clé; if (o instanceof Box(String s)) { db.run(s); }`, nil, nil},
		{"empty statement before", `while (port.x()); if (tag == clé); for (;port.x();); desk.pop("SELECT * FROM shelf " + clé);`, []string{text}, nil},
		{"unread statement before", `assert clé != null; desk.pop("SELECT * FROM shelf " + clé);`, []string{text}, []string{"java_statement_unread"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := loggingReport(t, sqlHandler+tc.body+"}}")
			if len(tc.slots) == 0 {
				if len(r.Uses) != 0 {
					t.Fatalf("unexpected record %s", r.Uses[0].Sink.Text)
				}
				return
			}
			if len(r.Uses) != 1 {
				t.Fatalf("got %d uses, gaps %v", len(r.Uses), r.Gaps)
			}
			u := r.Uses[0]
			var slots, limits []string
			for _, d := range u.Dependencies {
				slots = append(slots, d.SinkSlot)
			}
			for _, g := range u.Completeness.Judged {
				limits = append(limits, g.Kind)
				if !slices.Contains(u.Completeness.Coverage, g) {
					t.Errorf("%s is not under the coverage", g.Kind)
				}
			}
			if !slices.Equal(slots, tc.slots) || !slices.Equal(limits, tc.limits) {
				t.Fatalf("slots %v limits %v", slots, limits)
			}
			if shown := len(u.Completeness.Evidence[parse.SQLTextPlacementKind]) > 0; shown && (tc.name == "escape in the text" || tc.name == "text differs") {
				t.Fatal("placement claims text that was not read")
			}
		})
	}
}

// Both walks read the first handler and only one of them reads the second.
func TestJavaSQLValueWalkOnce(t *testing.T) {
	r := loggingReport(t, sqlHandler+`store.send("SELECT * FROM shelf WHERE id = " + clé); String q = clé; }
 @GetMapping("/other") public void other(@RequestParam("k") String k) { String q = k; store.send("SELECT * FROM shelf WHERE id = " + q); }}`)
	if len(r.Uses) != 2 || r.Uses[0].ID == r.Uses[1].ID || len(r.Gaps) != 0 {
		t.Fatal(len(r.Uses), r.Gaps)
	}
	if !slices.ContainsFunc(r.Uses, func(u analysis.CandidateUse) bool { return u.Completeness.Scope != r.Uses[0].Completeness.Scope }) {
		t.Fatal("expected one record of each walk")
	}
}

// The second visit gets a value that the same loop marked in the first.
func TestJavaSQLValueWalkLoopTwice(t *testing.T) {
	r := loggingReport(t, sqlHandler+`String q = "SELECT * FROM t WHERE a = ?"; q = add(q, tag); add(q, tag); }
 private String add(String x, String y) { while (y != null) { db.run(x, y); x += y; } return x; }}`)
	if len(r.Uses) != 2 {
		t.Fatalf("got %d uses, gaps %v", len(r.Uses), r.Gaps)
	}
	for _, u := range r.Uses {
		marks := 0
		for _, g := range u.Completeness.Judged {
			if g.Kind == loopGap {
				marks++
			}
		}
		if marks != 1 {
			t.Errorf("%d loop gaps on one record", marks)
		}
	}
}

// Neither a call before the loop nor the file limit may change what the loop
// says about the calls in it.
func TestJavaSQLValueWalkLoop(t *testing.T) {
	const body = `String s = note; desk.first("SELECT * FROM t WHERE a = ?", s); String q = "SELECT * FROM t WHERE a = ?";
 while (note != null) { desk.second(q, s); inspect(s); q += résumé; }`
	full, left := sqlOrderSource(t, body, maxExpansion)
	if len(full.Uses) != 3 || full.Uses[0].Sink.Text != sqlOrderLog {
		t.Fatalf("got %d uses, want the log call of the header and two statements", len(full.Uses))
	}
	for budget := range maxExpansion - left + 1 {
		r, _ := sqlOrderSource(t, body, budget)
		for _, u := range r.Uses[min(1, len(r.Uses)):] {
			inLoop := strings.HasPrefix(u.Sink.Text, "desk.second")
			if marked := slices.ContainsFunc(u.Completeness.Judged, func(g analysis.Gap) bool { return g.Kind == "java_loop_unresolved" }); marked != inLoop {
				t.Fatalf("budget %d: %s has a loop gap: %v", budget, u.Sink.Text, marked)
			}
		}
	}
}
