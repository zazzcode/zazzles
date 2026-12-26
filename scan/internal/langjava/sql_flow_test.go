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
