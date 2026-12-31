package langphp

import (
	"reflect"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Match the two original decisions in their production order.
func receiverCall(f *phpFlow, n *sitter.Node, v phpValue, name string, nodes []*sitter.Node, args []phpValue) (phpValue, bool) {
	if out, ok := f.doctrineStorageCall(n, v, name, args); ok {
		return out, true
	}
	return f.doctrineSQLCall(n, v, name, nodes, args)
}

func receiverHandle(class string) string { return doctrineHandle(class) }

const (
	receiverManager    = `Doctrine\ORM\EntityManagerInterface`
	receiverConcrete   = `Doctrine\ORM\EntityManager`
	receiverObject     = `Doctrine\Persistence\ObjectManager`
	receiverRegistry   = `Doctrine\Persistence\ManagerRegistry`
	receiverConnection = `Doctrine\DBAL\Connection`
)

// TestDoctrineReceiverHandles separates folded class recognition from binding.
func TestDoctrineReceiverHandles(t *testing.T) {
	for _, tc := range []struct{ name, want string }{
		{receiverManager, "doctrine_manager"}, {receiverConcrete, "doctrine_manager"},
		{receiverObject, "doctrine_manager"}, {receiverRegistry, "doctrine_registry"},
		{receiverConnection, "doctrine_connection"}, {`Doctrİne\DBAL\Connection`, "doctrine_connection"},
		{"", ""}, {`\Doctrine\ORM\EntityManager`, ""}, {`Doctrine\ORM\EntityRepository`, ""}, {receiverRegistry + "Interface", ""},
	} {
		for _, class := range []string{tc.name, strings.ToLower(tc.name), strings.ToUpper(tc.name)} {
			if h := receiverHandle(class); h != tc.want {
				t.Errorf("%q gave %q, want %q", class, h, tc.want)
			}
		}
	}
}

// TestDoctrineReceiverDispatch checks fixed outputs, rejected manager
// methods and the separate role of the actual storage class.
func TestDoctrineReceiverDispatch(t *testing.T) {
	for _, tc := range []struct{ label, binding, class, method, want, handle string }{
		{"registry", "symfony_opaque", receiverRegistry, "getManager", receiverManager, "doctrine_manager"},
		{"repository", "doctrine_repository", "Page", "getEntityManager", receiverManager, "doctrine_manager"},
		{"object", "symfony_opaque", receiverObject, "getConnection", receiverConnection, "doctrine_connection"},
		{"bound", "doctrine_manager", "Other", "GETCONNECTION", receiverConnection, "doctrine_connection"},
		{"onlyClass", "other", receiverManager, "getConnection", "", ""},
		{"wrong", "doctrine_manager", receiverRegistry, "getManager", "", ""},
		{"unrelated", "symfony_opaque", "Other", "getConnection", "", ""},
	} {
		t.Run(tc.label, func(t *testing.T) {
			f, n, _ := finderInputs(t, tc.method, "")
			got, ok := receiverCall(f, n, phpValue{class: tc.class, binding: tc.binding}, tc.method, nil, nil)
			var want phpValue
			if tc.want != "" {
				want = phpValue{class: tc.want, binding: tc.handle, evidence: []analysis.Evidence{f.module.evidence("sink_binding", n)}}
			}
			if ok != (tc.want != "") || !reflect.DeepEqual(got, want) || len(f.gaps) != 0 {
				t.Fatalf("wrong %q %q %v", got.class, got.binding, ok)
			}
		})
	}
}

// TestDoctrineReceiverStorage checks the exact case and side effects on
// individual objects. The three actions have identical return values.
func TestDoctrineReceiverStorage(t *testing.T) {
	for _, tc := range []struct {
		label, class string
		manager      bool
	}{
		{"interface", receiverManager, true}, {"concrete", receiverConcrete, true},
		{"folded", strings.ToUpper(receiverManager), true}, {"object", receiverObject, false}, {"other", "Page", false}, {"missing", "", false},
	} {
		for _, binding := range []string{"doctrine_repository", "doctrine_manager", "symfony_opaque", "other"} {
			for _, method := range []string{"persist", "flush", "remove", "Persist", "FLUSH", "Remove", "persisted"} {
				for _, arity := range []int{0, 1, 2} {
					t.Run(tc.label+"/"+binding+"/"+method+"/"+string(rune('0'+arity)), func(t *testing.T) {
						f, n, args := finderInputs(t, method, "$a,$b")
						decl := f.set.classIndex().byName["page"][0]
						for i := range args {
							args[i].classDecl = decl
							args[i].class = "Page"
							args[i].objectID = 11 + i
							args[i].authz = &phpAuthz{provenance: analysis.SubjectRequestSelected, class: "Page", selecting: args[i].deps}
						}
						f.authzGuards = []analysis.AuthorizationGuard{}
						input := phpValue{class: tc.class, binding: binding}
						got, ok := receiverCall(f, n, input, method, phpArgs(n)[:arity], args[:arity])
						hit := tc.manager && (method == "persist" || method == "flush" || method == "remove")
						if ok != hit || !reflect.DeepEqual(got, phpValue{}) || len(f.gaps) > 0 {
							t.Fatalf("handled %v, gaps %d", ok, len(f.gaps))
						}
						managed := f.set.doctrine.objects[11]
						if hit && arity > 0 && method == "persist" {
							if len(f.set.doctrine.objects) != 1 || managed == nil || !managed.managed || !reflect.DeepEqual(managed.fields, map[string]string{"number": "php-sql:Page.number"}) {
								t.Fatal("first object not managed alone")
							}
						} else if len(f.set.doctrine.objects) != 0 {
							t.Fatal("unexpected management")
						}
						if hit && arity > 0 && method == "remove" {
							if len(f.set.authzChanges) != 1 || len(f.report.Uses) != 1 {
								t.Fatal("missing first change")
							}
							c := f.set.authzChanges[0]
							deps := f.report.Uses[0].Dependencies
							if c.entryID != f.entry.ID || c.change.Operation != "delete" || c.change.Span != f.module.evidence(analysis.AuthorizationKind, n).Span || len(deps) != 1 || !reflect.DeepEqual(deps[0].Source, args[0].deps[0].dep.Source) {
								t.Fatal("wrong delete subject or span")
							}
						} else if len(f.set.authzChanges) != 0 || len(f.report.Uses) != 0 {
							t.Fatal("unexpected deletion")
						}
					})
				}
			}
		}
	}
}

// TestDoctrineReceiverAliases keeps the original object and its writes
// when another name for that object reaches persist.
func TestDoctrineReceiverAliases(t *testing.T) {
	f, n, args := finderInputs(t, "persist", "$a,$b")
	one := phpValue{classDecl: f.set.classIndex().byName["page"][0], objectID: 7}
	prior := f.doctrineObject(one, false)
	if prior == nil {
		t.Fatal("missing mapped object")
	}
	saved := phpWrite{entry: f.entry.ID, evidence: f.module.evidence("storage_write", phpArgs(n)[0]), value: args[0]}
	prior.writes["php-sql:Page.number"] = []phpWrite{saved}
	f.env["alias"] = one
	em := phpValue{class: receiverConcrete}
	f.symfony = nil
	if _, ok := receiverCall(f, n, em, "persist", phpArgs(n), []phpValue{one}); ok || prior.managed {
		t.Fatal("disabled storage")
	}
	f.symfony = &symfonyProject{}
	if _, ok := receiverCall(f, n, em, "persist", phpArgs(n), []phpValue{f.env["alias"]}); !ok || !prior.managed || prior != f.set.doctrine.objects[7] {
		t.Fatal("alias lost original object")
	}
	if !reflect.DeepEqual(prior.fields, map[string]string{"number": "php-sql:Page.number"}) || !reflect.DeepEqual(prior.writes, map[string][]phpWrite{"php-sql:Page.number": {saved}}) {
		t.Fatal("alias lost previous writes")
	}
	other := one
	other.objectID = 0
	if _, ok := receiverCall(f, n, em, "persist", phpArgs(n), []phpValue{other}); !ok || len(f.set.doctrine.objects) != 1 {
		t.Fatal("managed anonymous object")
	}
	other.objectID = 8
	other.classDecl = f.set.classIndex().byName["pages"][0]
	if _, ok := receiverCall(f, n, em, "persist", phpArgs(n), []phpValue{other}); !ok || len(f.set.doctrine.objects) != 1 || f.set.doctrine.objects[7] != prior {
		t.Fatal("managed an object without mapped fields")
	}
	if _, ok := receiverCall(f, n, em, "remove", phpArgs(n), args); !ok || len(f.set.authzChanges) != 0 || len(f.report.Uses) != 0 {
		t.Fatal("unselected values changed a subject")
	}
}

// These classes share a property in another module. The local alias has
// the same spelling as the one at the declaration and a different target.
func receiverProperties(t *testing.T) (*phpFlow, map[string]*sitter.Node) {
	t.Helper()
	dir := phpFixture(t, map[string]string{
		"base.php": `<?php
 namespace Store;
 use Doctrine\ORM\EntityRepository as Base;
 use Doctrine\Bundle\DoctrineBundle\Repository\ServiceEntityRepository as Service;
 use Doctrine\DBAL\cONnection as Connection;
 class Records extends Base {
  public ?Connection $db;
  public string $_em;
  public $label = 'value';
  public function getEntityManager(){}
  public function persist(){}
 }
 class Direct extends Service {}
 class Other { public Connection $_em; public ?Connection $db; }
 class Untyped extends Records { public $db; }
 class Shadow extends Records { public ?\Doctrine\ORM\EntityManager $db; }
 class Open extends Base { public $_em; }
 class One extends Records {}
 class Two extends One {}
 class Three extends Two {}
 class Four extends Three {}
 class Five extends Four {}
 class LooksSimilar extends EntityRepository {}
 `,
		"read.php": `<?php
 namespace Ui;
 use Unrelated\Local as Connection;
 class View {
  public function read($other,$p) {
   $this->_em; $other->_em; $this->_EM; $this->db; $this->label; $this->$p;
   $this->getEntityManager(); $this->persist();
  }
 }`,
	})
	set, err := newPHPSet(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(set.close)
	module := set.modules["read.php"]
	flow := newPHPWitnessFlow(set, module)
	flow.symfony = &symfonyProject{}
	set.doctrine = newDoctrineStorage()
	nodes := map[string]*sitter.Node{}
	phpWalk(module.tree.RootNode(), func(n *sitter.Node) {
		switch n.Kind() {
		case "member_access_expression", "member_call_expression":
			nodes[phpText(module, n)] = n
		}
	})
	if len(nodes) != 8 {
		t.Fatal("missing property or method node")
	}
	return flow, nodes
}

func receiverDeclaration(t *testing.T, f *phpFlow, name string) *phpClassDecl {
	t.Helper()
	decls := f.set.classIndex().byName["store\\"+strings.ToLower(name)]
	if len(decls) != 1 {
		t.Fatalf("missing class %q", name)
	}
	return decls[0]
}

// TestDoctrineReceiverBases distinguishes the last eligible base from
// the next one. Only the declaration's own imports resolve its parent.
func TestDoctrineReceiverBases(t *testing.T) {
	f, _ := receiverProperties(t)
	for _, tc := range []struct {
		name       string
		repository bool
	}{
		{"Records", true}, {"Direct", true}, {"Other", false}, {"LooksSimilar", false},
		{"Four", true}, {"Five", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if f.doctrineRepository(receiverDeclaration(t, f, tc.name)) != tc.repository {
				t.Fatal("wrong repository ancestry")
			}
		})
	}
}

// TestDoctrineReceiverProperties checks both evidence locations and their
// order. The first declaration ends a search even if it cannot supply a handle.
func TestDoctrineReceiverProperties(t *testing.T) {
	f, nodes := receiverProperties(t)
	const typed = `Doctrine\DBAL\cONnection`
	for _, tc := range []struct{ class, variable, key, owner, want string }{
		{"Records", "this", "_em", "", receiverManager}, {"Records", "other", "_em", "", ""},
		{"Records", "this", "_EM", "", ""}, {"Direct", "this", "_em", "", receiverManager},
		{"Other", "this", "_em", "Other", typed}, {"Other", "other", "_em", "Other", typed},
		{"Records", "this", "db", "Records", typed}, {"Other", "this", "db", "Other", typed},
		{"Four", "this", "db", "Records", typed}, {"Five", "this", "db", "", ""},
		{"Four", "this", "_em", "", receiverManager}, {"Five", "this", "_em", "", ""},
		{"Shadow", "this", "db", "", ""}, {"Untyped", "this", "db", "", ""},
	} {
		t.Run(tc.class+"/"+tc.variable+"/"+tc.key, func(t *testing.T) {
			base := phpValue{classDecl: receiverDeclaration(t, f, tc.class)}
			n := nodes["$"+tc.variable+"->"+tc.key]
			if n == nil {
				t.Fatal("missing access")
			}
			got, ok := f.doctrineProperty(n, base, tc.key)
			var want phpValue
			if tc.want != "" {
				want = phpValue{binding: "doctrine_manager", class: tc.want, evidence: []analysis.Evidence{f.module.evidence("sink_binding", n)}}
				if tc.owner != "" {
					decl := receiverDeclaration(t, f, tc.owner)
					prop := symfonyProperties(decl)[tc.key]
					if prop == nil {
						t.Fatal("missing declaring property")
					}
					want.binding = "doctrine_connection"
					want.evidence = append(want.evidence, decl.module.evidence("server_binding", prop))
				}
				f.env[tc.variable] = base
				actual, handled := f.propertyRead(n)
				if !handled || !reflect.DeepEqual(actual, want) {
					t.Fatal("caller lost property")
				}
			}
			if ok != (tc.want != "") || !reflect.DeepEqual(got, want) {
				t.Fatalf("unexpected class %q, handle %q or evidence", got.class, got.binding)
			}
		})
	}
}

// TestDoctrineReceiverPropertyOrder distinguishes an earlier property
// decision from the manager fallback on the same spelling.
func TestDoctrineReceiverPropertyOrder(t *testing.T) {
	for _, name := range []string{"known", "bound", "unknown", "outside", "dynamic", "open", "default", "disabled"} {
		t.Run(name, func(t *testing.T) {
			f, nodes := receiverProperties(t)
			decl := receiverDeclaration(t, f, "Records")
			key := "$this->_em"
			base := phpValue{classDecl: decl}
			switch name {
			case "known":
				base.props = map[string]phpValue{"_em": {constant: true, literals: []phpLiteral{{text: "known"}}}}
			case "bound":
				source := nodes["$this->getEntityManager()"]
				base.props = map[string]phpValue{"_em": {class: receiverManager, binding: "doctrine_manager", evidence: []analysis.Evidence{f.module.evidence("sink_binding", source)}}}
			case "unknown":
				base.propsUnknown = true
			case "outside":
				base.outside = true
			case "dynamic":
				key = "$this->$p"
			case "open":
				base.classDecl = receiverDeclaration(t, f, "Open")
				f.general = true
				f.class = base.classDecl
			case "default":
				key = "$this->label"
			case "disabled":
				f.symfony = nil
				if _, ok := f.doctrineProperty(nodes[key], base, "_em"); ok {
					t.Fatal("accepted disabled receiver")
				}
				return
			}
			f.env["this"] = base
			got, ok := f.propertyRead(nodes[key])
			if name == "bound" {
				if !ok || got.class != receiverManager || got.binding != "doctrine_manager" || !reflect.DeepEqual(got.evidence, base.props["_em"].evidence) {
					t.Fatal("lost earlier manager evidence")
				}
				return
			}
			if !ok || got.binding != "" || got.class != "" {
				t.Fatalf("unexpected handle %q", got.binding)
			}
			switch name {
			case "known", "default":
				want := "known"
				if name == "default" {
					want = "value"
				}
				if !got.constant || len(got.literals) != 1 || got.literals[0].text != want {
					t.Fatal("property value lost")
				}
			case "unknown", "dynamic":
				if !got.unknown || len(got.gaps) != 1 || got.gaps[0].Kind != "php_value_unresolved" {
					t.Fatal("missing unresolved property")
				}
			case "outside", "open":
				if !got.outside || name == "open" && len(got.deps) != 1 {
					t.Fatal("missing outside value")
				}
			}
		})
	}
}

// TestDoctrineReceiverOverrides checks exact storage before a local
// override and checks the override before the opaque handle fallback.
func TestDoctrineReceiverOverrides(t *testing.T) {
	for _, tc := range []struct {
		method  string
		handled bool
	}{
		{"persist", true}, {"Persist", false}, {"getEntityManager", false},
	} {
		t.Run(tc.method, func(t *testing.T) {
			f, nodes := receiverProperties(t)
			v := phpValue{binding: "symfony_opaque", class: receiverConcrete, classDecl: receiverDeclaration(t, f, "Records")}
			n := nodes["$this->persist()"]
			if tc.method == "getEntityManager" {
				n = nodes["$this->getEntityManager()"]
			}
			out, ok := receiverCall(f, n, v, tc.method, nil, nil)
			if ok != tc.handled || !reflect.DeepEqual(out, phpValue{}) || len(f.set.doctrine.objects) != 0 || len(f.report.Uses) != 0 {
				t.Fatalf("unexpected result for %s", tc.method)
			}
		})
	}
}

// TestDoctrineReceiverOtherRemove preserves the two unrelated readers
// of remove. One uses words before looking at arguments. The other keeps
// the original read or write role.
func TestDoctrineReceiverOtherRemove(t *testing.T) {
	for _, tc := range []struct{ name, call, role string }{
		{"member", "$filesystem->remove($a)", "write"},
		{"static", "File::remove($a)", "write"},
		{"function", "file_remove($a)", "write"},
		{"read", "$filesystem->read($a)", "read"},
		{"cache", "$cacheFilesystem->remove($a)", ""},
		{"other", "$records->remove($a)", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			set, m, _, fn, args := phpWitnessHarness(t, "function f($a,$b){"+tc.call+";}")
			flow := newPHPWitnessFlow(set, m)
			var call *sitter.Node
			phpWalk(fn.fn, func(n *sitter.Node) {
				if strings.HasSuffix(n.Kind(), "call_expression") && phpText(m, n) == tc.call {
					call = n
				}
			})
			if call == nil || len(phpArgs(call)) != 1 {
				t.Fatal("missing call")
			}
			name := flow.callName(call)
			if set.namedDanger(m, call, name, phpWords(name)) != (tc.role != "") {
				t.Fatal("unexpected word selection")
			}
			selected, byWords := set.phpDangerousNode(m, call, call.Kind())
			if selected != (tc.role != "") || byWords != selected {
				t.Fatal("changed selection by words")
			}
			flow.namedCall(call, phpValue{}, phpArgs(call), args[:1])
			uses := flow.report.Uses
			if tc.role == "" {
				if len(uses) != 0 {
					t.Fatal("unexpected operation")
				}
				return
			}
			if len(uses) != 1 || uses[0].Path == nil || uses[0].Path.Role != tc.role || uses[0].Path.Operation != name {
				t.Fatal("wrong file role")
			}
		})
	}
}

// TestDoctrineReceiverFind keeps the binding fixed while varying the
// actual class and the ancestor of the declaration independently.
func TestDoctrineReceiverFind(t *testing.T) {
	for _, tc := range []struct {
		label, class, decl string
		offset             int
	}{
		{"bound", "Page", "", 0},
		{"unrelated", "Page", "page", 0},
		{"inherited", "Shelf", "shelf", 0},
		{"same", "Page", "shelf", 0},
		{"manager", receiverConcrete, "", 1},
		{"both", receiverManager, "shelf", 1},
	} {
		for _, method := range []string{"find", "findByTitle"} {
			t.Run(tc.label+"/"+method, func(t *testing.T) {
				f, n, args := finderInputs(t, method, "Page::class,$a")
				v := phpValue{class: tc.class, binding: "doctrine_repository"}
				if tc.decl != "" {
					v.classDecl = f.set.classIndex().byName[tc.decl][0]
				}
				got, ok := receiverCall(f, n, v, method, phpArgs(n), args)
				cache := f.set.doctrine.repos
				if tc.decl == "shelf" && tc.offset == 0 {
					if len(cache) != 1 || cache[v.classDecl] != "Page" {
						t.Fatal("missed the declaring repository")
					}
				} else if len(cache) != 0 {
					t.Fatal("unexpected repository resolution")
				}
				if tc.offset == 1 && method != "find" {
					if ok || !reflect.DeepEqual(got, phpValue{}) || len(f.report.Uses) != 0 || f.set.objects != 0 || len(f.gaps) != 0 {
						t.Fatal("field finder accepted for manager")
					}
					return
				}
				if !ok || len(f.gaps) != 0 {
					t.Fatal("lost repository or manager")
				}
				field := "id"
				if method != "find" {
					field = "title"
				}
				checkFinderRecord(t, f, method, field, args[tc.offset].deps[0])
				checkFinderEntity(t, f, n, got, args)
			})
		}
	}
}
