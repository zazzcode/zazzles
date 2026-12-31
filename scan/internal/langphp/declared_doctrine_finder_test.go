package langphp

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A suffix starts only after the complete method name. Expectations here
// come from the reader, independently of either declared set.
type finderExample struct {
	name     string
	accepted bool
}

var finderNames = []finderExample{
	{"find", true}, {"findall", true}, {"findby", true}, {"findoneby", true}, {"count", true},
	{"findbyx", true}, {"findonebyx", true}, {"findbyurlkey", true}, {"findonebyurlkey", true},
	{"findby_", true}, {"findbyé", true}, {"findonebyby", true},
	{"", false}, {"findb", false}, {"findoneb", false}, {"findone", false}, {"findx", false},
	{"findallx", false}, {"countx", false}, {"prefixfindby", false}, {"find_one_by", false},
	{"findBy", false}, {"Find", false}, {"findOneByx", false}, {"findbyID", true},
}

func finderAccepted(name string) bool { return doctrineFinderName(name).Operation != 0 }

// TestDoctrineFinderNames checks the direct predicate before the caller folds case.
func TestDoctrineFinderNames(t *testing.T) {
	for _, tc := range finderNames {
		t.Run("key-"+tc.name, func(t *testing.T) {
			if finderAccepted(tc.name) != tc.accepted {
				t.Fatal("unexpected finder")
			}
		})
	}
}

func finderInputs(t *testing.T, name, params string) (*phpFlow, *sitter.Node, []phpValue) {
	t.Helper()
	s, m, _, fn, args := phpWitnessHarness(t, `
 #[\Doctrine\ORM\Mapping\Entity]
 class Page implements \Symfony\Component\Security\Core\User\UserInterface {
   #[\Doctrine\ORM\Mapping\Column]
   public int $number;
 }
 class Pages extends \Doctrine\ORM\EntityRepository {
   public function __construct($x){ parent::__construct($x,Page::class); }
   public function findAll(){return null;}
 }
 class Shelf extends Pages {}
 function f($a,$b){$result=$pages->`+name+"("+params+`);
 if ($result) {echo "a";} else {echo "b";}}`)
	f := newPHPWitnessFlow(s, m)
	f.symfony = &symfonyProject{}
	s.composers = map[string]*symfonyProject{".": f.symfony}
	s.doctrine = newDoctrineStorage()
	var call *sitter.Node
	phpWalk(fn.fn, func(n *sitter.Node) {
		if n.Kind() == "member_call_expression" {
			call = n
		}
	})
	if call == nil || phpText(m, phpField(call, "name")) != name || len(args) != 2 || depKey(args[0].deps[0]) == depKey(args[1].deps[0]) {
		t.Fatal("missing distinct inputs")
	}
	return f, call, args
}

// TestDoctrineFinderDispatch checks which finder names make it into
// storage and which return a value. The values deliberately have no
// matching entity for this matrix. Concrete classes are checked separately.
func TestDoctrineFinderDispatch(t *testing.T) {
	f, call, nodes, args := dbalInputs(t)
	for _, name := range []string{"find", "findby", "findoneby", "findall", "count", "findbycode", "findonebycode", "findx", "countx", "findallx", "findoneb"} {
		t.Run(name, func(t *testing.T) {
			exists := name != "findx" && name != "countx" && name != "findallx" && name != "findoneb"
			for _, tc := range []struct {
				kind, binding, class string
				want                 bool
			}{
				{"repo", "doctrine_repository", "Missing", exists},
				{"manager", "doctrine_manager", doctrineManager, name == "find"},
				{"interface", "symfony_opaque", "Doctrine\\ORM\\EntityManagerInterface", name == "find"},
				{"actual", "symfony_opaque", "DOCTRINE\\ORM\\EntityManager", name == "find"},
				{"other", "symfony_opaque", "Doctrine\\Persistence\\ObjectManager", false},
				{"wrong", "doctrine_manager", "Missing", false},
				{"mixed", "doctrine_repository", doctrineManager, name == "find"},
				{"registry", "doctrine_registry", "Missing", false},
			} {
				t.Run(tc.kind, func(t *testing.T) {
					for i := 0; i <= 2; i++ {
						t.Run(strconv.Itoa(i), func(t *testing.T) {
							v := phpValue{binding: tc.binding, class: tc.class}
							got, ok := f.doctrineSQLCall(call, v, strings.ToUpper(name), nodes[:i], args[:i])
							if ok != tc.want || len(f.gaps) > 0 || len(f.report.Uses) > 0 {
								t.Fatalf("handled %t, want %t", ok, tc.want)
							}
							if ok && name != "count" {
								if !got.unknown || len(got.gaps) != 1 || got.gaps[0].Kind != "php_call_unresolved" {
									t.Fatal("missing unresolved result")
								}
							} else if !reflect.DeepEqual(got, phpValue{}) {
								t.Fatal("unexpected result")
							}
						})
					}
				})
			}
		})
	}
}

func finderFields(f *phpFlow, name string, args []phpValue) ([]string, []phpDep, bool) {
	return f.lookupCriteria(name, doctrineFinderName(strings.ToLower(name)), args)
}

// TestDoctrineFinderCriteria isolates the argument choice even when
// there is no repository or the enclosing call returned early.
func TestDoctrineFinderCriteria(t *testing.T) {
	f, _, _, args := dbalInputs(t)
	one, two := args[0].deps[0], args[1].deps[0]
	pair := phpValue{fields: map[string]phpValue{"title": args[1], "code": args[0]}}
	empty := phpValue{fields: map[string]phpValue{}}
	for _, tc := range []struct {
		name   string
		fields []string
		array  bool
	}{
		{"fInD", []string{"id"}, false},
		{"findBy", []string{"code", "title"}, true},
		{"findOneBy", []string{"code", "title"}, true},
		{"COUNT", []string{"code", "title"}, true},
		{"findByX", []string{"x"}, false},
		{"FiNdOnEbYURLKey", []string{"uRLKey"}, false},
		{"findByÅx", []string{"\uFFFD\x85x"}, false},
		{"FindAll", nil, false}, {"findX", nil, false}, {"findOneB", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, ex := range []struct {
				name   string
				values []phpValue
			}{
				{"none", nil}, {"plain", args}, {"empty", []phpValue{empty}}, {"pair", []phpValue{pair, args[1]}},
			} {
				t.Run(ex.name, func(t *testing.T) {
					fields, deps, ok := finderFields(f, tc.name, ex.values)
					want := tc.fields != nil && len(ex.values) != 0 && (!tc.array || ex.name != "plain")
					wantFields := tc.fields
					var wantDeps []phpDep
					if !want || tc.array && ex.name == "empty" {
						wantFields = nil
					}
					if want && ex.name == "pair" {
						wantDeps = []phpDep{one, two}
					}
					if want && ex.name == "plain" {
						wantDeps = []phpDep{one}
					}
					if ok != want || !reflect.DeepEqual(fields, wantFields) || !reflect.DeepEqual(deps, wantDeps) {
						t.Fatalf("got %t %q, %d dependencies", ok, fields, len(deps))
					}
				})
			}
		})
	}
}

// TestDoctrineFinderSpelling checks the stored method and its field
// separately. A name supplied by the caller can differ from the node.
func TestDoctrineFinderSpelling(t *testing.T) {
	for _, tc := range []struct {
		spelling, method, want, field string
		array                         bool
	}{
		{"FiNdOnEbYURLKey", "findonebyurlkey", "FiNdOnEbYURLKey", "uRLKey", false},
		{"findByZipCode", "findbyzipcode", "findByZipCode", "zipCode", false},
		{"findByZipCode", "findbyid", "findbyid", "id", false},
		{"findByZipCode", "findonebyname", "findonebyname", "name", false},
		{"findBycode", "findbycode", "findBycode", "code", false},
		{"findBy", "FINDBY", "findBy", "place", true},
		{"findOneBy", "FINDONEBY", "findOneBy", "place", true},
		{"CoUnT", "COUNT", "CoUnT", "place", true},
		{"Find", "FIND", "Find", "id", false},
	} {
		t.Run(tc.spelling+"-"+tc.method, func(t *testing.T) {
			f, call, args := finderInputs(t, tc.spelling, "$a,$b")
			values := args
			if tc.array {
				values = []phpValue{{fields: map[string]phpValue{"place": args[0]}}, args[1]}
			}
			got, ok := f.doctrineSQLCall(call, phpValue{binding: "doctrine_repository", class: "Page"}, tc.method, phpArgs(call), values)
			if !ok || len(f.gaps) != 0 {
				t.Fatal("missed repository")
			}
			checkFinderRecord(t, f, tc.want, tc.field, args[0].deps[0])
			if tc.method == "COUNT" {
				if !reflect.DeepEqual(got, phpValue{}) || f.set.objects != 0 {
					t.Fatal("unexpected entity")
				}
			} else {
				checkFinderEntity(t, f, call, got, args)
			}
		})
	}
}

func checkFinderRecord(t *testing.T, f *phpFlow, method, field string, d phpDep) {
	t.Helper()
	seen := f.set.accountState().lookups[f.entry.ID]
	if len(seen) != 1 || !reflect.DeepEqual(seen[0].sources, map[string]bool{depKey(d): true}) {
		t.Fatalf("wrong lookup %v", seen)
	}
	if len(f.report.Uses) != 1 || f.report.Uses[0].Enumeration == nil {
		t.Fatal("expected one lookup record")
	}
	use := f.report.Uses[0]
	l := use.Enumeration.Lookup
	if l.Method != method || l.Class != "Page" || !reflect.DeepEqual(l.CriteriaFields, []string{field}) || len(use.Dependencies) != 1 || !reflect.DeepEqual(use.Dependencies[0].Source, d.dep.Source) {
		t.Fatalf("wrong method or criterion %q %q %q", l.Class, l.Method, l.CriteriaFields)
	}
}

func checkFinderEntity(t *testing.T, f *phpFlow, call *sitter.Node, got phpValue, args []phpValue) {
	t.Helper()
	if got.class != "Page" || got.classDecl == nil || got.objectID != 1 || f.set.objects != 1 || got.authz == nil || got.authz.finder != call {
		t.Fatal("missing finder result")
	}
	var want []phpDep
	for _, arg := range args {
		want = append(want, arg.deps...)
	}
	if got.authz.provenance != analysis.SubjectRequestSelected || !reflect.DeepEqual(got.authz.selecting, want) {
		t.Fatal("wrong subject inputs")
	}
	obj := f.set.doctrine.objects[got.objectID]
	if obj == nil || !obj.managed || obj.authz != got.authz {
		t.Fatal("missing stored subject")
	}
}

// TestDoctrineFinderOffset distinguishes the manager's second argument
// from the full list that supplies the result's subject.
func TestDoctrineFinderOffset(t *testing.T) {
	for _, tc := range []struct {
		kind, class string
		index       int
	}{
		{"doctrine_manager", doctrineManager, 1},
		{"symfony_opaque", "Doctrine\\ORM\\EntityManager", 1},
		{"doctrine_repository", "Page", 0},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			for n := 0; n <= 3; n++ {
				t.Run(strconv.Itoa(n), func(t *testing.T) {
					f, call, args := finderInputs(t, "find", "Page::class,$a,$b")
					last := phpValue{deps: []phpDep{{dep: analysis.Dependency{Source: f.module.evidence("input_source", phpArgs(call)[2])}}}}
					values := append(args, last)[:n]
					got, ok := f.doctrineSQLCall(call, phpValue{binding: tc.kind, class: tc.class}, "find", phpArgs(call), values)
					if !ok || got.class != "Page" {
						t.Fatal("class argument lost")
					}
					if n > tc.index {
						checkFinderRecord(t, f, "find", "id", values[tc.index].deps[0])
					} else if len(f.report.Uses) != 0 || len(f.set.accountState().lookups[f.entry.ID]) != 0 {
						t.Fatal("unexpected lookup")
					}
					if n > 0 {
						checkFinderEntity(t, f, call, got, values)
					} else if got.authz == nil || got.authz.provenance != analysis.SubjectEnumerated {
						t.Fatal("empty inputs changed")
					}
				})
			}
		})
	}
}

// TestDoctrineFinderRepository separates inherited operations from
// overrides and checks the inactive reader before any storage work.
func TestDoctrineFinderRepository(t *testing.T) {
	t.Run("resolved", func(t *testing.T) {
		f, call, args := finderInputs(t, "findAll", "$a,$b")
		values := []phpValue{{fields: map[string]phpValue{"place": args[0]}}, args[1]}
		got, ok := f.doctrineSQLCall(call, phpValue{binding: "doctrine_repository", class: "Page"}, "findAll", phpArgs(call), values)
		want := &phpAuthz{provenance: analysis.SubjectEnumerated, class: "Page", finder: call}
		if !ok || got.class != "Page" || got.classDecl == nil || got.objectID != 1 || f.set.objects != 1 || !reflect.DeepEqual(got.authz, want) {
			t.Fatal("missing enumerated subject")
		}
		obj := f.set.doctrine.objects[got.objectID]
		if obj == nil || !obj.managed || obj.authz != got.authz {
			t.Fatal("missing stored subject")
		}
		if len(f.report.Uses) != 0 || len(f.set.accountState().lookups[f.entry.ID]) != 0 || len(f.gaps) != 0 {
			t.Fatal("unexpected lookup or gap")
		}
	})
	for _, class := range []string{"Pages", "Shelf"} {
		t.Run(class, func(t *testing.T) {
			f, call, args := finderInputs(t, "findByTitle", "$a,$b")
			decls := f.set.classIndex().byName[strings.ToLower(class)]
			if len(decls) != 1 || !f.doctrineRepository(decls[0]) {
				t.Fatal("missing repository class")
			}
			repo := phpValue{class: class, classDecl: decls[0]}
			checkMiss := func(name string) {
				t.Helper()
				if got, ok := f.doctrineSQLCall(call, repo, name, phpArgs(call), args); ok || !reflect.DeepEqual(got, phpValue{}) || f.set.objects != 0 || len(f.report.Uses) != 0 {
					t.Fatalf("unexpected dispatch for %s", name)
				}
			}
			project := f.symfony
			f.symfony = nil
			checkMiss("findByTitle")
			f.symfony = project
			checkMiss("findAll")
			got, ok := f.doctrineSQLCall(call, repo, "findByTitle", phpArgs(call), args)
			if !ok {
				t.Fatal("missed inherited finder")
			}
			checkFinderEntity(t, f, call, got, args)
			checkFinderRecord(t, f, "findByTitle", "title", args[0].deps[0])
		})
	}
}

func finderSubject(f *phpFlow, n *sitter.Node, v phpValue, name string, inputs []phpValue) phpValue {
	return f.noteFinderSubject(n, v, doctrineFinderName(strings.ToLower(name)).Operation, inputs)
}

// TestDoctrineFinderSubject reaches subject handling independently
// of both method dispatch and the account lookup.
func TestDoctrineFinderSubject(t *testing.T) {
	f, call, args := finderInputs(t, "findAll", "$a,$b")
	page := phpValue{class: "Page", classDecl: f.set.classIndex().byName["page"][0]}
	selected := phpValue{authz: &phpAuthz{provenance: analysis.SubjectRequestSelected, selecting: args[0].deps}}
	session := phpValue{authz: &phpAuthz{provenance: analysis.SubjectSessionUser}}
	for _, name := range []string{"findAll", "findBy", "findOneBy", "findByKey", "findOneByKey", "find"} {
		t.Run(name, func(t *testing.T) {
			for _, tc := range []struct {
				name   string
				values []phpValue
				want   []phpDep
				scope  bool
			}{
				{"none", nil, nil, false},
				{"later", []phpValue{{}, args[1]}, args[1].deps, false},
				{"session", []phpValue{session, args[1]}, args[1].deps, true},
				{"selected", []phpValue{selected, args[1]}, args[0].deps, false},
			} {
				t.Run(tc.name, func(t *testing.T) {
					got := finderSubject(f, call, page, name, tc.values)
					want := &phpAuthz{provenance: analysis.SubjectEnumerated, class: "Page", finder: call}
					if name != "findAll" && tc.want != nil {
						want.provenance = analysis.SubjectRequestSelected
						want.selecting = tc.want
						want.queryScope = tc.scope
					}
					if !reflect.DeepEqual(got.authz, want) {
						t.Fatal("wrong subject")
					}
					if other := finderSubject(f, call, phpValue{}, name, tc.values); !reflect.DeepEqual(other, phpValue{}) {
						t.Fatal("missing declaration")
					}
				})
			}
		})
	}
}
