package langphp

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

type dbalExample struct {
	method                        string
	connection, statement, result string
	selectFunction                bool
}

// The columns are the answers of the three receivers, independent of
// the table. Only a connection that runs a query also has a fallback.
var dbalExamples = []dbalExample{
	{"prepare", "prepare", "", "", true},
	{"bindparam", "", "bind", "", false},
	{"bindvalue", "", "bind", "", false},
	{"executequery", "query", "query", "", true},
	{"executestatement", "discard", "discard", "", true},
	{"fetchone", "one", "", "one", false},
	{"fetchassociative", "row", "", "row", false},
	{"fetchnumeric", "row", "", "row", false},
	{"fetchallassociative", "row", "", "row", false},
	{"fetchallnumeric", "row", "", "row", false},
	{"fetchfirstcolumn", "row", "", "row", false},
	{"iterateassociative", "row", "", "row", false},
}

func dbalInputs(t *testing.T) (*phpFlow, *sitter.Node, []*sitter.Node, []phpValue) {
	t.Helper()
	s, m, _, target, args := phpWitnessHarness(t, "function f($a,$b){return record('select code from items where id = ?', $b);}")
	f := newPHPWitnessFlow(s, m)
	f.symfony = &symfonyProject{}
	var call *sitter.Node
	phpWalk(target.fn, func(n *sitter.Node) {
		if n.Kind() == "function_call_expression" {
			call = n
		}
	})
	if call == nil || len(phpArgs(call)) != 2 || len(args) != 2 {
		t.Fatal("missing DBAL inputs")
	}
	return f, call, phpArgs(call), args
}

func dbalLiteral(text string) phpValue {
	return phpValue{constant: true, literals: []phpLiteral{{text: text}}}
}

func dbalMethods() []dbalExample {
	return append(append([]dbalExample{}, dbalExamples...), dbalExample{method: "fetchonex"}, dbalExample{method: "execute"}, dbalExample{method: "prepare_"})
}

// TestDoctrineDBALSelection checks the startup answer outside Symfony.
// Fixed arguments do not select a call by its words.
func TestDoctrineDBALSelection(t *testing.T) {
	for _, ex := range dbalMethods() {
		t.Run(ex.method, func(t *testing.T) {
			if phpDangerousNames[ex.method] != ex.selectFunction {
				t.Error("wrong startup membership")
			}
			for _, callee := range []string{ex.method, "$q->" + strings.ToUpper(ex.method)} {
				expr := callee + "('one')"
				s, m, _, target, _ := phpWitnessHarness(t, "function f($a,$q){return "+expr+";}")
				var call *sitter.Node
				phpWalk(target.fn, func(n *sitter.Node) {
					if n.Kind() == "member_call_expression" || n.Kind() == "function_call_expression" {
						call = n
					}
				})
				if call == nil || phpText(m, call) != expr {
					t.Fatal("missing call")
				}
				read, words := s.phpDangerousNode(m, call, call.Kind())
				if read != ex.selectFunction || words {
					t.Errorf("%s selected %t by words %t", expr, read, words)
				}
			}
		})
	}
}

// TestDoctrineDBALReceivers crosses the same method with all four
// receivers. Unknown receivers can qualify even without arguments.
// Actual connections need text and explicit binds need two arguments.
func TestDoctrineDBALReceivers(t *testing.T) {
	f, call, nodes, args := dbalInputs(t)
	for _, ex := range dbalMethods() {
		t.Run(ex.method, func(t *testing.T) {
			for _, kind := range []string{"other", "doctrine_connection", "doctrine_statement", "doctrine_result"} {
				t.Run(kind, func(t *testing.T) {
					for n := 0; n <= 2; n++ {
						t.Run(strconv.Itoa(n), func(t *testing.T) {
							checkDBALReceiver(t, f, call, nodes[:n], args[:n], kind, ex)
						})
					}
				})
			}
		})
	}
}

func checkDBALReceiver(t *testing.T, f *phpFlow, call *sitter.Node, nodes []*sitter.Node, args []phpValue, kind string, ex dbalExample) {
	t.Helper()
	n := len(args)
	want := ""
	text := dbalLiteral("select code from items where id = ?")
	v := phpValue{binding: kind, objectID: 9}
	values := append([]phpValue{}, args...)
	switch kind {
	case "other":
		if ex.connection != "" && ex.connection != "prepare" {
			want = "unresolved"
		}
	case "doctrine_connection":
		if n > 0 {
			want = ex.connection
			values[0] = text
		}
	case "doctrine_statement":
		v.sqlText = &text
		want = ex.statement
		if want == "bind" && n < 2 {
			want = ""
		}
	case "doctrine_result":
		v.table = "items"
		v.columns = []string{"code"}
		want = ex.result
	}
	f.dirty = nil
	f.gaps = nil
	f.report.Uses = nil
	f.env = map[string]phpValue{"alias": v}
	objects := f.set.objects
	got, ok := f.doctrineSQLCall(call, v, strings.ToUpper(ex.method), nodes, values)
	if ok != (want != "") {
		t.Fatalf("got %t for %q", ok, want)
	}
	if kind == "doctrine_connection" && ok {
		objects++
	}
	if f.set.objects != objects {
		t.Errorf("unexpected object count %d, want %d", f.set.objects, objects)
	}
	if want != "bind" && (!reflect.DeepEqual(f.env["alias"], v) || len(f.dirty) != 0) {
		t.Error("unexpected write")
	}
	if want != "unresolved" && len(f.gaps) != 0 {
		t.Error("unexpected fallback")
	}
	var recorded []phpValue
	switch want {
	case "one", "row", "query", "discard":
		if kind == "doctrine_connection" && n > 1 {
			recorded = args[1:]
		}
		if kind == "doctrine_statement" && n > 0 {
			recorded = args[:1]
		}
	}
	checkDBALUse(t, f, recorded)
	checkDBALAnswer(t, f, got, want, args, nodes)
}

func checkDBALAnswer(t *testing.T, f *phpFlow, got phpValue, want string, args []phpValue, nodes []*sitter.Node) {
	t.Helper()
	text := dbalLiteral("select code from items where id = ?")
	switch want {
	case "":
		if !reflect.DeepEqual(got, phpValue{}) {
			t.Error("unexpected value on miss")
		}
		return
	case "unresolved":
		if len(f.gaps) != 1 || f.gaps[0].Kind != "php_call_unresolved" || !reflect.DeepEqual(got.gaps, f.gaps) || len(got.deps) != len(args) {
			t.Fatal("unexpected unresolved call")
		}
		for i, d := range got.deps {
			if !reflect.DeepEqual(d.dep.Source, args[i].deps[0].dep.Source) {
				t.Error("changed argument order")
			}
		}
	case "prepare":
		if got.binding != "doctrine_statement" || got.objectID != f.set.objects || got.sqlText == nil || !reflect.DeepEqual(*got.sqlText, text) || len(got.sqlTextEvidence) != 1 || !reflect.DeepEqual(got.sqlTextEvidence[0], f.module.evidence("query_text", nodes[0])) {
			t.Error("unexpected prepared statement")
		}
	case "bind":
		bound := f.env["alias"]
		if !reflect.DeepEqual(got, phpValue{}) || !f.dirty["alias"] || !reflect.DeepEqual(bound.sqlParams, args[1:]) || len(bound.bindingControls) != 1 {
			t.Error("expected an explicit bind of the second value")
		}
	case "query":
		if got.binding != "doctrine_result" || got.sqlText == nil || !reflect.DeepEqual(*got.sqlText, text) {
			t.Error("missing result")
		}
	case "discard":
		if !reflect.DeepEqual(got, phpValue{}) {
			t.Error("statement result retained")
		}
	case "one", "row":
		checkDBALRow(t, got, want == "one")
	default:
		t.Fatal("missing example check")
	}
}

func checkDBALUse(t *testing.T, f *phpFlow, params []phpValue) {
	t.Helper()
	uses := f.report.Uses
	if len(params) == 0 {
		if len(uses) != 0 {
			t.Fatal("unexpected recorded call")
		}
		return
	}
	if len(uses) != 1 || len(uses[0].Dependencies) != 1 {
		t.Fatal("expected one recorded parameter")
	}
	dep := uses[0].Dependencies[0]
	if dep.SinkSlot != "sql_parameters" || !reflect.DeepEqual(dep.Source, params[0].deps[0].dep.Source) {
		t.Error("wrong recorded argument")
	}
}

func checkDBALRow(t *testing.T, got phpValue, project bool) {
	t.Helper()
	if project {
		if len(got.deps) != 1 || got.deps[0].dep.StorageKey != "php-sql:items.code" {
			t.Fatal("missing column projection")
		}
		e := got.deps[0].dep.Transfers
		if len(e) == 0 || e[len(e)-1].Kind != "storage_read" {
			t.Error("missing projected read")
		}
		return
	}
	if got.binding != "db_row" || got.table != "items" || got.sqlText != nil || len(got.evidence) == 0 || got.evidence[len(got.evidence)-1].Kind != "storage_read" {
		t.Fatal("expected a row")
	}
}

// dbalConversion supplies the method to the result step separately
// from dispatch so a wrong eligibility answer cannot hide it.
func dbalConversion(f *phpFlow, n *sitter.Node, v phpValue, method string) phpValue {
	return f.doctrineDBALResult(n, v, doctrineDBALOperation(method))
}

// TestDoctrineDBALResults separates fetchone from reading a whole
// row at zero, one and two columns, including direct conversion.
func TestDoctrineDBALResults(t *testing.T) {
	f, call, nodes, args := dbalInputs(t)
	for _, ex := range dbalExamples {
		if ex.result == "" {
			continue
		}
		t.Run(ex.method, func(t *testing.T) {
			for n := 0; n <= 2; n++ {
				t.Run(strconv.Itoa(n), func(t *testing.T) {
					text := dbalLiteral("saved")
					v := phpValue{binding: "doctrine_result", driver: "saved", table: "items", columns: []string{"code", "title"}[:n], sqlText: &text}
					want := ex.result == "one" && n == 1
					checkDBALRow(t, dbalConversion(f, call, v, ex.method), want)
					got, ok := f.doctrineSQLCall(call, v, ex.method, nodes, args)
					if !ok || len(f.report.Uses) != 0 || len(f.gaps) != 0 {
						t.Fatal("missing result read")
					}
					checkDBALRow(t, got, want)
					upper := strings.ToUpper(ex.method)
					if _, ok := f.doctrineDBALCall(call, v, v.binding, upper, nodes, args); ok {
						t.Fatal("folded inside DBAL")
					}
				})
			}
		})
	}
}

// TestDoctrineDBALBindings observes the saved object separately
// from the returned value and from the recorded parameter.
func TestDoctrineDBALBindings(t *testing.T) {
	f, call, nodes, args := dbalInputs(t)
	fixed := dbalLiteral("one")
	text := dbalLiteral("select code from items")
	for _, name := range []string{"bindparam", "bindvalue"} {
		t.Run(name, func(t *testing.T) {
			prior := phpValue{binding: "doctrine_statement", objectID: 11, sqlText: &text, sqlParams: []phpValue{fixed}}
			other := phpValue{objectID: 12}
			f.env = map[string]phpValue{"stmt": prior, "alias": prior, "other": other}
			f.dirty = nil
			got, ok := f.doctrineSQLCall(call, prior, name, nodes, args)
			want := prior
			want.sqlParams = []phpValue{dbalLiteral("one"), args[1]}
			want.bindingControls = []analysis.Evidence{f.module.evidence("parameter_binding", call)}
			if !ok || !reflect.DeepEqual(got, phpValue{}) || !reflect.DeepEqual(f.env["alias"], want) || !reflect.DeepEqual(f.env["stmt"], want) || !reflect.DeepEqual(f.env["other"], other) ||
				!reflect.DeepEqual(f.dirty, map[string]bool{"stmt": true, "alias": true}) || len(f.report.Uses) != 0 {
				t.Error("unexpected write")
			}
		})
	}
	for _, name := range []string{"executequery", "executestatement"} {
		t.Run(name, func(t *testing.T) {
			for _, kind := range []string{"doctrine_statement", "doctrine_connection"} {
				t.Run(kind, func(t *testing.T) {
					for _, first := range []bool{true, false} {
						t.Run(strconv.FormatBool(first), func(t *testing.T) {
							query := dbalLiteral("select code from items where id = ?")
							v := phpValue{binding: kind, objectID: 11}
							values := []phpValue{args[0], fixed}
							if !first {
								values = []phpValue{fixed, args[1]}
							}
							var want []phpValue
							origin := f.module.evidence("query_text", nodes[0])
							if kind == "doctrine_connection" {
								values[0] = query
								if !first {
									want = args[1:]
								}
							} else {
								v.sqlText = &query
								v.sqlTextEvidence = []analysis.Evidence{origin}
								if first {
									want = args[:1]
								}
							}
							f.dirty = nil
							f.report.Uses = nil
							f.env = map[string]phpValue{"stmt": v, "alias": v}
							got, ok := f.doctrineSQLCall(call, v, name, nodes, values)
							if !ok || len(f.dirty) != 0 || !reflect.DeepEqual(v, f.env["alias"]) || !reflect.DeepEqual(v, f.env["stmt"]) {
								t.Fatal("unexpected write or miss")
							}
							if name == "executequery" {
								if got.binding != "doctrine_result" || len(got.bindingControls) != 1 {
									t.Error("missing bound result")
								}
							} else if !reflect.DeepEqual(got, phpValue{}) {
								t.Error("expected empty result")
							}
							checkDBALUse(t, f, want)
							if want != nil && !reflect.DeepEqual(f.report.Uses[0].Completeness.Evidence["query_text"], []analysis.Evidence{origin}) {
								t.Error("wrong query text origin")
							}
						})
					}
				})
			}
		})
	}
}

// TestDoctrineDBALScope checks the direct case boundary, an opaque
// connection, disabled dispatch and the unresolved receiver guards.
func TestDoctrineDBALScope(t *testing.T) {
	f, call, nodes, args := dbalInputs(t)
	for _, ex := range dbalExamples {
		t.Run(ex.method, func(t *testing.T) {
			for _, binding := range []string{"doctrine_statement", "doctrine_connection", "doctrine_result"} {
				v := phpValue{binding: binding}
				if _, ok := f.doctrineDBALCall(call, v, binding, strings.ToUpper(ex.method), nodes, args); ok {
					t.Errorf("direct %s folded", binding)
				}
			}
		})
	}
	v := phpValue{binding: "symfony_opaque", class: doctrineConnection}
	got, ok := f.doctrineSQLCall(call, v, "pRePare", nodes, args)
	if !ok || got.binding != "doctrine_statement" {
		t.Fatal("opaque connection")
	}
	objects := f.set.objects
	for _, other := range []phpValue{{class: "Other"}, {classDecl: &phpClassDecl{}}} {
		if _, ok := f.doctrineSQLCall(call, other, "executequery", nodes, args); ok {
			t.Fatal("resolved receiver reached fallback")
		}
	}
	f.symfony = nil
	for _, other := range []phpValue{v, {}, {binding: "doctrine_connection"}} {
		if _, ok := f.doctrineSQLCall(call, other, "executequery", nodes, args); ok {
			t.Fatal("disabled project recognized call")
		}
	}
	if len(f.report.Uses) != 0 || len(f.gaps) != 0 || f.set.objects != objects {
		t.Fatal("unexpected fallback or statement")
	}
}
