package langphp

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

type ormExample struct {
	method, receivers, action string
	selectFunction            bool
}

// Each method is tried on every ORM receiver. A failed call on a
// builder or query still returns that object, unlike other misses.
var ormExamples = []ormExample{
	{"getmanager", "registry", "manager", false},
	{"getentitymanager", "repository", "manager", false},
	{"getconnection", "manager", "connection", false},
	{"getrepository", "manager", "repository", false},
	{"createquerybuilder", "manager repository", "builder", false},
	{"createquery", "manager", "query", true},
	{"createnativequery", "manager", "query", true},
	{"getquery", "builder", "convert", false},
	{"getresult", "query", "entity", false},
	{"getarrayresult", "query", "entity", false},
	{"toiterable", "query", "entity", false},
	{"execute", "query", "entity", false},
	{"getoneornullresult", "query", "entity", false},
	{"getsingleresult", "query", "entity", false},
	{"getsinglescalarresult", "query", "scalar", false},
	{"getscalarresult", "query", "scalar", false},
	{"getsinglecolumnresult", "query", "scalar", false},
	{"setdql", "query", "text", true},
	{"setsql", "query", "text", true},
	{"setparameter", "builder query", "one", false},
	{"setparameters", "builder query", "zero", false},
}

func ormMethods() []ormExample {
	return append(append([]ormExample{}, ormExamples...), ormExample{method: "getquery_"}, ormExample{method: "setparam"}, ormExample{method: "getresults"})
}

// TestDoctrineORMSelection checks startup membership and call priority.
func TestDoctrineORMSelection(t *testing.T) {
	for _, ex := range ormMethods() {
		t.Run(ex.method, func(t *testing.T) {
			if phpDangerousNames[ex.method] != ex.selectFunction {
				t.Error("startup membership")
			}
			for _, expr := range []string{ex.method + "('one')", "$q->" + strings.ToUpper(ex.method) + "('one')"} {
				checkORMSelection(t, expr, ex.selectFunction, false)
			}
		})
	}
	for _, tc := range []struct {
		expr        string
		read, words bool
	}{
		{"$q->setSQL($x)", true, false}, {"$q->setDQL($x)", true, false},
		{"createQuery($x)", true, false}, {"$q->createNativeQuery($x)", true, false},
		{"$q->select($x)", true, true}, {"$q->setParameter($x)", false, false},
	} {
		t.Run(tc.expr, func(t *testing.T) { checkORMSelection(t, tc.expr, tc.read, tc.words) })
	}
}

func checkORMSelection(t *testing.T, expr string, read, words bool) {
	t.Helper()
	s, m, _, target, _ := phpWitnessHarness(t, "function f($x,$q){return "+expr+";}")
	var call *sitter.Node
	phpWalk(target.fn, func(n *sitter.Node) {
		if n.Kind() == "member_call_expression" || n.Kind() == "function_call_expression" {
			call = n
		}
	})
	if call == nil || phpText(m, call) != expr {
		t.Fatal("missing call")
	}
	a, b := s.phpDangerousNode(m, call, call.Kind())
	if a != read || b != words {
		t.Errorf("%s selected %t by words %t", expr, a, b)
	}
}

// TestDoctrineORMReceivers exercises the original caller through
// case folding and checks misses even on another ORM receiver.
func TestDoctrineORMReceivers(t *testing.T) {
	f, call, nodes, args := dbalInputs(t)
	if reflect.DeepEqual(args[0].deps, args[1].deps) {
		t.Fatal("indistinguishable parameters")
	}
	for _, ex := range ormMethods() {
		t.Run(ex.method, func(t *testing.T) {
			for _, kind := range []string{"registry", "repository", "manager", "builder", "query"} {
				t.Run(kind, func(t *testing.T) {
					for n := 0; n <= 2; n++ {
						t.Run(strconv.Itoa(n), func(t *testing.T) {
							want := ""
							for _, k := range strings.Fields(ex.receivers) {
								if k == kind {
									want = ex.action
								}
							}
							if n == 0 && (want == "repository" || want == "query") {
								want = ""
							}
							checkORMCall(t, f, call, nodes[:n], args[:n], kind, ex.method, want)
						})
					}
				})
			}
		})
	}
}

func checkORMCall(t *testing.T, f *phpFlow, call *sitter.Node, nodes []*sitter.Node, args []phpValue, kind, method, want string) {
	t.Helper()
	v := setterReceiver("doctrine_"+kind, 7)
	v.evidence = []analysis.Evidence{{Text: "origin"}}
	v.sqlParams = []phpValue{dbalLiteral("first")}
	other := setterReceiver(v.binding, 8)
	f.env = map[string]phpValue{"first": v, "alias": v, "other": other}
	f.dirty = nil
	f.gaps = nil
	f.report.Uses = nil
	f.set.objects = 8
	got, ok := f.doctrineSQLCall(call, v, strings.ToUpper(method), nodes, args)
	if ok != (want != "") || len(f.gaps) != 0 {
		t.Fatalf("got %t, expected %q, gaps %v", ok, want, f.gaps)
	}
	created := want == "query" || want == "builder" || want == "convert"
	if (created && f.set.objects != 9) || (!created && f.set.objects != 8) {
		t.Fatal("unexpected object count")
	}
	written := (want == "text" || want == "zero") && len(args) > 0 || want == "one" && len(args) > 1
	state := v
	var dirty map[string]bool
	if written {
		state = got
		dirty = map[string]bool{"first": true, "alias": true}
	}
	if !reflect.DeepEqual(f.env, map[string]phpValue{"first": state, "alias": state, "other": other}) || !reflect.DeepEqual(f.dirty, dirty) {
		t.Fatal("incorrect write or alias")
	}
	if len(f.report.Uses) != 0 {
		t.Fatal("unexpected record from fixed prior state")
	}
	checkORMValue(t, f, call, nodes, args, v, got, want)
}

func checkORMValue(t *testing.T, f *phpFlow, call *sitter.Node, nodes []*sitter.Node, args []phpValue, v, got phpValue, want string) {
	t.Helper()
	var expected phpValue
	binding := f.module.evidence("sink_binding", call)
	switch want {
	case "":
		if v.binding == "doctrine_builder" || v.binding == "doctrine_query" {
			expected = v
		}
	case "manager":
		expected = phpValue{binding: "doctrine_manager", class: doctrineManager, evidence: []analysis.Evidence{binding}}
	case "connection":
		expected = phpValue{binding: "doctrine_connection", class: doctrineConnection, evidence: []analysis.Evidence{binding}}
	case "repository":
		expected = phpValue{binding: "doctrine_repository"}
	case "builder", "query":
		expected = phpValue{binding: "doctrine_" + want, class: "Page", objectID: 9, evidence: []analysis.Evidence{{Text: "origin"}, binding}}
		if want == "query" {
			text := args[0]
			text.built = true
			expected.sqlText = &text
			expected.sqlTextEvidence = []analysis.Evidence{f.module.evidence("query_text", nodes[0])}
		}
	case "convert":
		expected = v
		expected.binding = "doctrine_query"
		expected.objectID = 9
	case "one", "zero":
		expected = v
		index := 0
		if want == "one" {
			index = 1
		}
		if len(args) > index {
			expected.sqlParams = []phpValue{dbalLiteral("first"), args[index]}
			expected.bindingControls = []analysis.Evidence{f.module.evidence("parameter_binding", call)}
		}
	case "text":
		expected = v
		if len(args) > 0 {
			if got.sqlText == nil || !reflect.DeepEqual(got.sqlText.deps, args[0].deps) || !got.sqlText.built {
				t.Fatal("wrong query input")
			}
			expected.sqlText = got.sqlText
			expected.sqlTextEvidence = []analysis.Evidence{{Text: "saved"}, f.module.evidence("query_text", nodes[0])}
		}
	case "entity":
		if !got.unknown || len(got.gaps) != 1 || got.gaps[0].Kind != "php_call_unresolved" {
			t.Fatal("expected missing entity")
		}
		return
	case "scalar":
	default:
		t.Fatalf("unrecognized outcome %q", want)
	}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("unexpected %q value, binding %q, class %q, object %d", want, got.binding, got.class, got.objectID)
	}
}

// TestDoctrineORMTerminalWork checks the record even when the return
// value is empty. A nil text still reaches the call but records nothing.
func TestDoctrineORMTerminalWork(t *testing.T) {
	f, call, nodes, args := dbalInputs(t)
	saved := []analysis.Evidence{f.module.evidence("query_text", nodes[0])}
	text := dbalLiteral("select code from items where id = ?")
	for _, ex := range ormExamples {
		if ex.action != "entity" && ex.action != "scalar" {
			continue
		}
		t.Run(ex.method, func(t *testing.T) {
			for _, mode := range []string{"missing", "empty", "nil"} {
				t.Run(mode, func(t *testing.T) {
					v := phpValue{binding: "doctrine_query", class: "Page", sqlText: &text, sqlParams: args[1:], sqlTextEvidence: saved}
					if mode == "empty" {
						v.class = ""
					}
					if mode == "nil" {
						v.sqlText = nil
					}
					f.report.Uses = nil
					f.gaps = nil
					got, ok := f.doctrineSQLCall(call, v, strings.ToUpper(ex.method), nil, nil)
					if !ok || len(f.gaps) != 0 {
						t.Fatal("terminal bypassed")
					}
					if ex.action == "entity" && mode != "empty" {
						if !got.unknown || len(got.gaps) != 1 || got.gaps[0].Kind != "php_call_unresolved" {
							t.Fatal("missing result entity")
						}
					} else if !reflect.DeepEqual(got, phpValue{}) {
						t.Fatal("unexpected result")
					}
					if mode == "nil" {
						if len(f.report.Uses) != 0 {
							t.Fatal("claim without text")
						}
						return
					}
					if len(f.report.Uses) != 1 {
						t.Fatal("expected one use")
					}
					use := f.report.Uses[0]
					if use.APIModel == nil || use.APIModel.ID != "php-doctrine-orm-v1" || use.Completeness == nil || !reflect.DeepEqual(use.Completeness.Evidence["query_text"], saved) {
						t.Error("wrong contract or prepared text")
					}
					if len(use.Dependencies) != 1 || use.Dependencies[0].SinkSlot != "sql_parameters" || !reflect.DeepEqual(use.Dependencies[0].Source, args[1].deps[0].dep.Source) {
						t.Error("wrong recorded parameter")
					}
				})
			}
		})
	}
}

// TestDoctrineORMBoundaries checks receiver restrictions and calls
// that continue through other Doctrine decisions.
func TestDoctrineORMBoundaries(t *testing.T) {
	f, call, nodes, args := builderInputs(t)
	for _, tc := range []struct {
		binding, class, method, result string
		ok                             bool
	}{
		{"doctrine_manager", doctrineManager, "find", "unknown", true},
		{"doctrine_manager", doctrineManager, "findby", "", false},
		{"symfony_opaque", `Doctrine\Persistence\ObjectManager`, "find", "", false},
		{"doctrine_repository", "Page", "findby", "unknown", true},
		{"doctrine_manager", doctrineManager, "getrepository", "repository", true},
		{"symfony_opaque", doctrineManager, "createquerybuilder", "builder", true},
		{"doctrine_query", "Page", "getquery", "same", false},
		{"doctrine_builder", "Page", "setmaxresults", "same", true},
		{"doctrine_builder", "Page", "where", "text", true},
		{"doctrine_query", "Page", "setmaxresults", "same", true},
		{"doctrine_manager", doctrineManager, "executequery", "", false},
	} {
		t.Run(tc.binding+"_"+tc.method, func(t *testing.T) {
			v := phpValue{binding: tc.binding, class: tc.class, objectID: 7}
			f.set.objects = 8
			f.env = map[string]phpValue{"stored": v}
			f.dirty = nil
			got, ok := f.doctrineSQLCall(call, v, strings.ToUpper(tc.method), nodes[:2], args[:2])
			if ok != tc.ok {
				t.Fatalf("handled %t", ok)
			}
			switch tc.result {
			case "unknown":
				if !got.unknown || len(got.gaps) != 1 || got.gaps[0].Kind != "php_call_unresolved" {
					t.Fatal("finder missed")
				}
			case "repository":
				if got.class != "NewEntity" || got.binding != "doctrine_repository" {
					t.Fatal("class not resolved")
				}
			case "builder":
				if got.binding != "doctrine_builder" || got.objectID != 9 {
					t.Fatal("builder missing")
				}
			case "same":
				if !reflect.DeepEqual(got, v) {
					t.Error("lost receiver")
				}
			case "text":
				if got.sqlText == nil || len(got.sqlTextEvidence) != 2 || !f.dirty["stored"] {
					t.Fatal("text missing")
				}
			case "":
				if !reflect.DeepEqual(got, phpValue{}) {
					t.Error("unexpected value")
				}
			default:
				t.Fatalf("unknown result %q", tc.result)
			}
		})
	}
	t.Run("disabled", func(t *testing.T) {
		f.symfony = nil
		if got, ok := f.doctrineSQLCall(call, phpValue{binding: "doctrine_registry"}, "getmanager", nil, nil); ok || !reflect.DeepEqual(got, phpValue{}) {
			t.Error("disabled call accepted")
		}
	})
	t.Run("direct", func(t *testing.T) {
		if got, ok := f.doctrineORMCall(call, phpValue{}, doctrineTarget{kind: "doctrine_registry"}, "getManager", nil, nil); ok || !reflect.DeepEqual(got, phpValue{}) {
			t.Error("direct call folded")
		}
	})
}

// TestDoctrineORMRepository checks that a repository supplies an entity
// for an inherited method and leaves a local override to normal dispatch.
func TestDoctrineORMRepository(t *testing.T) {
	s, m, call, _, _ := phpWitnessHarness(t, `
 class Stock extends \Doctrine\ORM\EntityRepository {
  public function __construct($r) {parent::__construct($r, Item::class);}
  public function getEntityManager(){return null;}
 }
 function f($a,$b){}`)
	f := newPHPWitnessFlow(s, m)
	f.symfony = &symfonyProject{}
	s.doctrine = newDoctrineStorage()
	decls := s.classIndex().byName["stock"]
	if len(decls) != 1 || !f.doctrineRepository(decls[0]) {
		t.Fatal("expected repository")
	}
	v := phpValue{class: "Stock", classDecl: decls[0]}
	if got, ok := f.doctrineSQLCall(call, v, "getEntityManager", nil, nil); ok || !reflect.DeepEqual(got, phpValue{}) {
		t.Error("override bypassed")
	}
	got, ok := f.doctrineSQLCall(call, v, "createQueryBuilder", nil, nil)
	if !ok || got.binding != "doctrine_builder" || got.class != "Item" {
		t.Errorf("inherited builder got %q, %q", got.binding, got.class)
	}
}
