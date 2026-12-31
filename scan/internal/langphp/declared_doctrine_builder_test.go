package langphp

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

type builderSpan struct{ first, end int }

var builderExamples = []struct {
	methods        string
	root, selected bool
	bounds         [6]builderSpan
}{
	{"where andwhere orwhere having andhaving orhaving orderby addorderby groupby addgroupby", false, true, [6]builderSpan{{0, 0}, {0, 1}, {0, 2}, {0, 3}, {0, 4}, {0, 5}}},
	{"select addselect set indexby", false, false, [6]builderSpan{{0, 0}, {0, 1}, {0, 2}, {0, 3}, {0, 4}, {0, 5}}},
	{"from update delete", true, false, [6]builderSpan{{0, 0}, {0, 1}, {0, 2}, {0, 3}, {0, 4}, {0, 5}}},
	{"add", false, false, [6]builderSpan{{0, 0}, {1, 1}, {1, 2}, {1, 2}, {1, 2}, {1, 2}}},
	{"join innerjoin leftjoin", false, false, [6]builderSpan{{3, 0}, {3, 1}, {3, 2}, {3, 3}, {3, 4}, {3, 4}}},
}

// builderAnswers keeps the original reader checks independent of the examples.
func builderAnswers(method string, n int) (int, int, bool, bool) {
	first, end, ok := doctrineBuilderText(method, n)
	return first, end, doctrineBuilderRoot(method), ok
}

// TestDoctrineBuilderRanges checks both endpoints even when the loop is empty.
func TestDoctrineBuilderRanges(t *testing.T) {
	for _, ex := range builderExamples {
		for _, method := range strings.Fields(ex.methods) {
			t.Run(method, func(t *testing.T) {
				if phpDangerousNames[method] != ex.selected {
					t.Error("wrong startup membership")
				}
				for n, expect := range ex.bounds {
					t.Run(fmt.Sprint(n), func(t *testing.T) {
						first, end, root, ok := builderAnswers(method, n)
						if !ok || root != ex.root || (builderSpan{first, end}) != expect {
							t.Fatalf("got %d %d root %t hit %t, want %v root %t", first, end, root, ok, expect, ex.root)
						}
					})
				}
				for _, other := range []string{"", method + "_", "qb." + method, strings.ToUpper(method[:1]) + method[1:]} {
					if first, end, root, ok := builderAnswers(other, 5); first != 0 || end != 0 || root || ok {
						t.Errorf("unexpected answer for %q", other)
					}
				}
			})
		}
	}
}

// TestDoctrineBuilderSelection checks the exact set and the by-words
// result that distinguishes two calls even when both are read.
func TestDoctrineBuilderSelection(t *testing.T) {
	t.Run("index", func(t *testing.T) {
		want := strings.Fields(
			"addgroupby addorderby andhaving andwhere assert copy create_function createnativequery " +
				"createquery createtemplate curl_init curl_setopt curl_setopt_array eval exec executequery " +
				"executestatement file file_get_contents file_put_contents fopen fromshellcommandline " +
				"groupby having header move move_uploaded_file multi_query mysqli_multi_query mysqli_prepare " +
				"mysqli_query mysqli_real_query orderby orhaving orwhere passthru pcntl_exec popen " +
				"prepare print proc_open query readfile real_query redirect render renderview setdql " +
				"setsql shell_exec system template_from_string twig_template_from_string unlink unserialize " +
				"where")
		var got []string
		for name, on := range phpDangerousNames {
			if !on {
				t.Errorf("%s present but false", name)
			}
			got = append(got, name)
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("startup names %q, want %q", got, want)
		}
	})
	for _, tc := range []struct {
		expr        string
		read, words bool
	}{
		{"$q->where($x)", true, false}, {"$q->select($x)", true, true},
		{"$q->wHere('one')", true, false}, {"$q->select('one')", false, false},
		{"where($x)", true, false}, {"select($x)", false, false},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			s, m, _, target, _ := phpWitnessHarness(t, "function f($x,$q){return "+tc.expr+";}")
			var call *sitter.Node
			phpWalk(target.fn, func(n *sitter.Node) {
				if n.Kind() == "member_call_expression" || n.Kind() == "function_call_expression" {
					call = n
				}
			})
			if call == nil || phpText(m, call) != tc.expr {
				t.Fatal("missing call")
			}
			read, words := s.phpDangerousNode(m, call, call.Kind())
			if read != tc.read || words != tc.words {
				t.Errorf("got %t %t, want %t %t", read, words, tc.read, tc.words)
			}
		})
	}
}

func builderInputs(t *testing.T) (*phpFlow, *sitter.Node, []*sitter.Node, []phpValue) {
	t.Helper()
	s, m, _, target, deps := phpWitnessHarness(t, "function f($a,$b){return collect(NewEntity::class,$a,'alias',$b,'last');}")
	f := newPHPWitnessFlow(s, m)
	f.symfony = &symfonyProject{}
	var call *sitter.Node
	phpWalk(target.fn, func(n *sitter.Node) {
		if n.Kind() == "function_call_expression" {
			call = n
		}
	})
	if call == nil {
		t.Fatal("missing call")
	}
	nodes := phpArgs(call)
	if len(nodes) != 5 || len(deps) != 2 {
		t.Fatal("missing operands")
	}
	fixed := func(word string) phpValue { return phpValue{constant: true, literals: []phpLiteral{{text: word}}} }
	return f, call, nodes, []phpValue{fixed("NewEntity"), deps[0], fixed("alias"), deps[1], fixed("last")}
}

func checkBuilderCall(t *testing.T, f *phpFlow, call *sitter.Node, nodes []*sitter.Node, values []phpValue, method, class string, indices []int) {
	t.Helper()
	prior := setterReceiver("doctrine_builder", 7)
	prior.class = "Old"
	prior.sqlText.evidence = []analysis.Evidence{{Text: "before"}}
	other := setterReceiver("doctrine_builder", 8)
	f.env = map[string]phpValue{"first": prior, "alias": prior, "other": other}
	f.dirty = nil
	count := f.set.objects
	got, ok := f.doctrineSQLCall(call, prior, method, nodes, values)
	if !ok || got.binding != prior.binding || got.objectID != 7 || got.class != class || f.set.objects != count || got.sqlText == nil {
		t.Fatalf("got %t, %q, id %d, class %q, want %s", ok, got.binding, got.objectID, got.class, class)
	}
	if !reflect.DeepEqual(got.sqlParams, setterReceiver("doctrine_builder", 7).sqlParams) ||
		!reflect.DeepEqual(got, f.env["first"]) || !reflect.DeepEqual(got, f.env["alias"]) ||
		!reflect.DeepEqual(f.env["other"], setterReceiver("doctrine_builder", 8)) ||
		!reflect.DeepEqual(f.dirty, map[string]bool{"first": true, "alias": true}) {
		t.Fatal("unexpected writes or parameters")
	}
	evidence := []analysis.Evidence{{Text: "saved"}}
	// The first contribution merges two dependency lists, even if both are empty.
	var deps []phpDep
	if len(indices) > 0 {
		deps = []phpDep{}
	}
	for _, index := range indices {
		evidence = append(evidence, f.module.evidence("query_text", nodes[index]))
		deps = append(deps, values[index].deps...)
	}
	if !reflect.DeepEqual(got.sqlTextEvidence, evidence) || !reflect.DeepEqual(got.sqlText.deps, deps) ||
		!reflect.DeepEqual(got.sqlText.evidence, []analysis.Evidence{{Text: "before"}}) {
		t.Errorf("unexpected evidence or dependency order for arguments %v", indices)
	}
}

// TestDoctrineBuilderCalls exercises the original receiver path without
// the bounds adapter. The two aliases expose writes even on empty ranges.
func TestDoctrineBuilderCalls(t *testing.T) {
	f, call, nodes, values := builderInputs(t)
	for _, ex := range builderExamples {
		for _, method := range strings.Fields(ex.methods) {
			t.Run(method, func(t *testing.T) {
				for n, span := range ex.bounds {
					t.Run(fmt.Sprint(n), func(t *testing.T) {
						class := "Old"
						if ex.root && n > 0 {
							class = "NewEntity"
						}
						var indices []int
						for i := span.first; i < span.end; i++ {
							if !ex.root || i == 1 || i == 3 {
								indices = append(indices, i)
							}
						}
						checkBuilderCall(t, f, call, nodes[:n], values[:n], method, class, indices)
					})
				}
				if ex.root {
					checkBuilderCall(t, f, call, []*sitter.Node{nodes[1], nodes[0], nodes[2]}, []phpValue{values[1], values[0], values[2]}, method, "Old", []int{0})
				}
			})
		}
	}
	checkBuilderCall(t, f, call, nodes, values, "leftJoin", "Old", []int{3})
}

// TestDoctrineBuilderNeighbors separates a recognized empty interval from
// the other ways the existing dispatch can return a builder or a query.
func TestDoctrineBuilderNeighbors(t *testing.T) {
	for _, tc := range []struct {
		method, binding    string
		enabled, ok, write bool
	}{
		{"where_", "doctrine_builder", true, false, false},
		{"where", "doctrine_query", true, false, false},
		{"where", "doctrine_builder", false, false, false},
		{"where", "other", true, false, false},
		{"setMaxResults", "doctrine_builder", true, true, false},
		{"getQuery", "doctrine_builder", true, true, false},
		{"setParameter", "doctrine_builder", true, true, true},
	} {
		t.Run(fmt.Sprintf("%s/%s/%t", tc.binding, tc.method, tc.enabled), func(t *testing.T) {
			f, call, nodes, values := builderInputs(t)
			if !tc.enabled {
				f.symfony = nil
			}
			v := setterReceiver(tc.binding, 7)
			f.env["alias"] = v
			f.set.objects = 20
			got, ok := f.doctrineSQLCall(call, v, tc.method, nodes[:2], values[:2])
			want := setterReceiver(tc.binding, 7)
			objects := 20
			switch {
			case !tc.enabled || tc.binding == "other":
				want = phpValue{}
			case tc.method == "getQuery":
				objects = 21
				want.binding, want.objectID = "doctrine_query", objects
			case tc.method == "setParameter":
				want.sqlParams = append(want.sqlParams, values[1])
				want.bindingControls = []analysis.Evidence{f.module.evidence("parameter_binding", call)}
			}
			if ok != tc.ok || f.dirty["alias"] != tc.write || f.set.objects != objects || !reflect.DeepEqual(got, want) {
				t.Errorf("got flag %t, dirty %t, objects %d, params %d", ok, f.dirty["alias"], f.set.objects, len(got.sqlParams))
			}
			if tc.write && !reflect.DeepEqual(f.env["alias"], got) {
				t.Error("bound parameter missing from alias")
			}
		})
	}
}
