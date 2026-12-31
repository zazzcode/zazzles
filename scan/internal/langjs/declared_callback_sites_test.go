package langjs

import (
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func callbackSearch(f *flow) *rootSearch {
	return &rootSearch{
		set: f.set, files: []*sourceModule{f.module},
		uses: map[nodeKey]*functionUse{}, resolved: map[uintptr][]originRef{},
		targets: map[string]map[nodeKey][]originRef{},
	}
}

// TestJSCallbackReferences separates a function used as a value from the call that
// passes it as an argument.
func TestJSCallbackReferences(t *testing.T) {
	for _, method := range []string{"map", "other"} {
		for _, tc := range []struct {
			name, prefix, arg string
			script, bound     bool
		}{
			{"name", "function fn(x){return x}", "fn", false, false},
			{"script", "function fn(x){return x}", "fn", true, false},
			{"property", "const box={fn(x){return x}};", "box.fn", false, false},
			{"bound", "function fn(x){return x}", "fn.bind(ctx)", false, true},
		} {
			t.Run(tc.name+"/"+method, func(t *testing.T) {
				expr := "rows." + method + "(" + tc.arg + ")"
				source := tc.prefix + " " + expr
				if !tc.script {
					source = tc.prefix + " function send(){" + expr + "}"
				}
				f, calls := independentCalls(t, source)
				m := f.module
				var fn *sitter.Node
				if tc.name == "property" {
					walkNodes(m.tree.RootNode(), func(n *sitter.Node) {
						if n.Kind() == "method_definition" {
							fn = n
						}
					})
				} else {
					fn = m.funcs["fn"]
				}
				if fn == nil || calls[0].Utf8Text(m.src) != expr {
					t.Fatal("missing definition or outer call")
				}
				x := callbackSearch(f)
				u := x.use(m, fn)
				hit := method == "map"
				direct := hit && !tc.bound
				if u.language != direct || u.passed == hit || u.script != (direct && tc.script) || len(u.calls) != 0 {
					t.Errorf("unexpected use %+v", u)
				}
				if direct {
					if len(u.handed) != 0 || len(u.languageAt) != 1 || u.languageAt[0].m != m || !sameNode(u.languageAt[0].n, calls[0]) {
						t.Errorf("wrong language use %+v", u)
					}
				} else if len(u.languageAt) != 0 || len(u.handed) != 1 || u.handed[0].Kind != "function_reference" || u.handed[0].Text != expr || u.handed[0].Span != parse.Span(m.file, calls[0]) {
					t.Errorf("wrong handed reference %+v", u)
				}
				if direct && !tc.script {
					if len(u.next) != 1 || u.next[0].m != m || !sameNode(u.next[0].n, m.funcs["send"]) {
						t.Error("missing containing caller")
					}
				} else if len(u.next) != 0 {
					t.Error("unexpected containing caller")
				}
			})
		}
	}
}

// TestJSCallbackSites checks the selected site because a nested function can appear
// inside another argument.
func TestJSCallbackSites(t *testing.T) {
	for _, method := range []string{"map", "other"} {
		for _, tc := range []struct {
			label, arg     string
			inline, object bool
		}{
			{"name", "fn", false, false},
			{"wrapped", "(fn)", false, false},
			{"inline", "x=>x", true, false},
			{"inObject", "{cb:x=>x}", true, true},
		} {
			t.Run(tc.label+"/"+method, func(t *testing.T) {
				prefix := "function fn(x){return x} "
				if tc.inline {
					prefix = ""
				}
				f, call := parsedReceiverCall(t, "uses.js", prefix+"function send() { rows."+method+"("+tc.arg+") }")
				m := f.module
				f.set.valueUses = &jsValueUses{names: map[string]bool{}}
				x := callbackSearch(f)
				collectValues(f.set, []*rootSearch{x})
				v := f.set.valueUses
				if len(v.uses.FilesUnread) != 0 {
					t.Fatal(v.uses.FilesUnread)
				}
				arg := argumentAt(call.ChildByFieldName("arguments"), 0)
				def := m.funcs["fn"]
				kind := parse.SiteValue
				if tc.inline {
					if len(v.inline) != 1 {
						t.Fatalf("got %d inline definitions", len(v.inline))
					}
					def = v.inline[0].n
					kind = parse.SiteInline
					// The graph treats an object as a handoff. Inline collection
					// looks through the object to the enclosing call.
					u := x.use(m, def)
					hit := method == "map" && !tc.object
					if u.language != hit || u.passed == hit {
						t.Errorf("unexpected graph use %+v", u)
					}
					if hit {
						if len(u.handed) != 0 {
							t.Error("unexpected inline reference")
						}
					} else if len(u.handed) != 1 || u.handed[0].Kind != "function_reference" || u.handed[0].Span.StartByte != int(call.StartByte()) || u.handed[0].Span.EndByte != int(def.StartByte()) {
						t.Errorf("wrong inline reference %+v", u.handed)
					}
				} else if !v.names["fn"] {
					t.Fatal("function name was not indexed")
				}
				if method == "map" {
					if len(v.uses.Uses) != 0 {
						t.Errorf("unexpected site %+v", v.uses.Uses)
					}
					return
				}
				if len(v.uses.Uses) != 1 {
					t.Fatalf("expected one site, got %+v", v.uses.Uses)
				}
				site := v.uses.Uses[0]
				target := unwrapTS(arg)
				if tc.inline {
					target = def
				}
				if site.Site != kind || site.HandedTo != parse.HandedCall || site.Line != parse.Span(m.file, call) || site.Definition != parse.Span(m.file, def) || site.Value != parse.Span(m.file, target) {
					t.Errorf("different site %+v", site)
				}
			})
		}
	}
}

// TestJSCallbackAssignment keeps the earlier assignment visible even when a later
// call uses the same function as a callback.
func TestJSCallbackAssignment(t *testing.T) {
	f, call := parsedReceiverCall(t, "outside.js", "function fn(x){return x}\nconst saved=fn\nrows.map(fn)")
	m := f.module
	f.set.valueUses = &jsValueUses{names: map[string]bool{}}
	collectValues(f.set, []*rootSearch{callbackSearch(f)})
	v := f.set.valueUses
	if len(v.uses.FilesUnread) != 0 || len(v.uses.Uses) != 1 {
		t.Fatalf("got %+v", v.uses)
	}
	line := m.tree.RootNode().NamedChild(1)
	ref := line.NamedChild(0).ChildByFieldName("value")
	got := v.uses.Uses[0]
	if !f.set.languageCallback(m, call, argumentAt(call.ChildByFieldName("arguments"), 0)) || got.Site != parse.SiteValue || got.HandedTo != "" || got.Line != parse.Span(m.file, line) || got.Definition != parse.Span(m.file, m.funcs["fn"]) || got.Value != parse.Span(m.file, ref) {
		t.Errorf("wrong assignment %+v", got)
	}
}

// BenchmarkJSCallbackUse rebuilds the use record to include the lookup while leaving
// parsing outside the timed loop.
func BenchmarkJSCallbackUse(b *testing.B) {
	f, call := parsedReceiverCall(b, "graph.js", "function fn(x){return x} function send(){ rows.map(fn) }")
	m := f.module
	fn := m.funcs["fn"]
	x := callbackSearch(f)
	key := keyOf(m, fn)
	if u := x.use(m, fn); !u.language || u.passed || len(u.languageAt) != 1 || !sameNode(u.languageAt[0].n, call) {
		b.Fatalf("wrong callback use %+v", u)
	}
	b.ReportAllocs()
	for b.Loop() {
		delete(x.uses, key)
		if !x.use(m, fn).language {
			b.Fatal("missed callback")
		}
	}
}
