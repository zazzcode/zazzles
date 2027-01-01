package langjs

import (
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// The module reference can still be available when the operation is unknown.
func TestJSPathOperationNames(t *testing.T) {
	for _, file := range []string{"calls.js", "calls.ts"} {
		for _, op := range strings.Fields("join resolve normalize basename dirname extname relative isAbsolute Join isabsolute format missing") {
			want := op
			switch op {
			case "Join", "isabsolute", "format", "missing":
				want = ""
			}
			t.Run(file+"/"+op, func(t *testing.T) {
				for _, source := range []string{
					"import {" + op + " as use} from 'node:path'; use('a')",
					"import * as p from 'path'; p." + op + "('a')",
					"import p from 'node:path/posix'; p." + op + "('a')",
					"import p from 'path/posix'; p.posix." + op + "('a')",
				} {
					f, call := parsedReceiverCall(t, file, source)
					checkPathOperation(t, f, call, want, want != "")
					ref := calleeOf(call)
					if ref.Kind() == "member_expression" {
						ref = ref.ChildByFieldName("object")
					}
					if !coreModuleReference(f.module, ref) {
						t.Errorf("%s lost module reference", source)
					}
				}
			})
		}
	}
}

func checkPathOperation(t *testing.T, f *flow, call *sitter.Node, want string, constant bool) {
	t.Helper()
	m := f.module
	hit := want != ""
	if op, ok := nodePathModuleOp(m, call); op != want || ok != hit {
		t.Errorf("%s operation = %q, %t, want %q, %t", m.src, op, ok, want, hit)
	}
	if knownCall(m, call) != hit {
		t.Errorf("%s known call, want %t", m.src, hit)
	}
	if constantPathValue(m, call, 0) != constant {
		t.Errorf("%s constant, want %t", m.src, constant)
	}
	gap := analysis.Gap{Kind: "unknown_call_result", At: parse.Span(m.file, call)}
	if f.set.pathModeledGap(&analysis.CandidateUse{}, gap) != hit {
		t.Errorf("%s modeled gap, want %t", m.src, hit)
	}
}

func TestJSPathOperationBindings(t *testing.T) {
	for _, tc := range []struct {
		name, source, want string
	}{
		{"wrongModule", "import p from 'paths'; p.join('x')", ""},
		{"otherAlias", "import {join as use} from 'other'; use('x')", ""},
		{"unbound", "join('x')", ""},
		{"shadow", "import p from 'path'; function f(p){p.join('x')}", ""},
		{"shadowAlias", "import {join as use} from 'path'; function f(use){use('x')}", ""},
		{"reassigned", "import p from 'path'; p=other; p.join('x')", ""},
		{"reassignedAlias", "import {join as use} from 'path'; use=other; use('x')", ""},
		{"computed", "import p from 'path'; p['join']('x')", ""},
		{"namedReceiver", "import {join as p} from 'path'; p.join('x')", ""},
		{"otherMember", "import p from 'path'; p.win32.join('x')", ""},
		{"case", "import p from 'Path'; p.resolve('x')", ""},
		{"otherModule", "import p from 'node:path/win32'; p.resolve('x')", ""},
		{"aliasMiss", "import {format as join} from 'path'; join('x')", ""},
		{"variable", "import p from 'node:path'; p.join('x',value)", "join"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, call := parsedReceiverCall(t, "calls.ts", tc.source)
			checkPathOperation(t, f, call, tc.want, false)
			for _, n := range []*sitter.Node{nil, calleeOf(call)} {
				if op, ok := nodePathModuleOp(f.module, n); ok || op != "" {
					t.Errorf("noncall = %q, %t", op, ok)
				}
			}
		})
	}
}

func TestJSPathOperationRequire(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"direct", "require('path').join('x')", "join"},
		{"nested", "require('node:path').posix.resolve('x')", "resolve"},
		{"other", "require('other').join('x')", ""},
		{"unknown", "require('node:path').format('x')", ""},
		{"local", "const p=require('node:path'); p.basename('x')", "basename"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, calls := independentCalls(t, tc.source)
			seen := 0
			for _, call := range calls {
				if calleeOf(call).Kind() == "member_expression" {
					seen++
					checkPathOperation(t, f, call, tc.want, tc.want != "")
				}
			}
			if seen != 1 {
				t.Fatalf("got %d member calls", seen)
			}
		})
	}
}

// These consumers recognize narrower subsets and differ on a later absolute part.
func TestJSPathOperationSubsets(t *testing.T) {
	for _, tc := range []struct {
		op, literal, static string
		dir                 servedDirectory
	}{
		{"join", "a/b", "a/b", servedDirectory{"cwd", "a/b"}},
		{"resolve", "", "", servedDirectory{"abs", "/b"}},
		{"normalize", "", "", servedDirectory{}},
		{"format", "", "", servedDirectory{}},
	} {
		t.Run(tc.op, func(t *testing.T) {
			f, call := parsedReceiverCall(t, "calls.js", "import p from 'path'; p."+tc.op+"('a','/b')")
			if got := isPathCall(f.module, call); got != (tc.op == "join" || tc.op == "resolve") {
				t.Errorf("configuration path call = %t", got)
			}
			if got, ok := literalPathCall(f.module, call); got != tc.literal || ok != (tc.literal != "") {
				t.Errorf("literal = %q, %t", got, ok)
			}
			if got, ok := staticPath(f.module, call); got != tc.static || ok != (tc.static != "") {
				t.Errorf("static = %q, %t", got, ok)
			}
			if got, ok := resolveDirectory(f.module, call, 0); got != tc.dir || ok != (tc.dir.base != "") {
				t.Errorf("directory = %+v, %t", got, ok)
			}
		})
	}
}

func TestJSPathOperationFilename(t *testing.T) {
	for _, tc := range []struct{ op, want string }{{"basename", "client_basename"}, {"dirname", "mixed"}, {"baseName", "mixed"}} {
		t.Run(tc.op, func(t *testing.T) {
			f, b := uploadFieldExample(t, "import p from 'node:path';", "(req,part,done)=>{done(null,p."+tc.op+"(part.originalname))}")
			m := f.module
			cb := uploadCallbackOf(m, property(b.options, "filename", m.src))
			if cb == nil {
				t.Fatal("missing callback")
			}
			results := cb.results(m)
			if len(results) != 1 {
				t.Fatalf("got %d callback results", len(results))
			}
			if got, ext := cb.storedName(m, results[0]); got != tc.want || ext != "client" {
				t.Errorf("got %q, %q", got, ext)
			}
		})
	}
}

func TestJSPathOperationPatterns(t *testing.T) {
	for _, tc := range []struct {
		text string
		want bool
	}{
		{"path.extname(x)", true}, {"extname(x)", true}, {"other.extname(x)", false}, {"path.extnames(x)", false},
	} {
		if extnameCall.MatchString(tc.text) != tc.want {
			t.Errorf("%s match, want %t", tc.text, tc.want)
		}
	}
	f, call := parsedReceiverCall(t, "calls.ts", "read(flag)")
	n := call.ChildByFieldName("arguments").NamedChild(0)
	for _, tc := range []struct {
		def      string
		presence bool
	}{
		{"p.isAbsolute (x)", false}, {"p.isAbsolutes(x)", true}, {"p.endsWith(x)", false},
	} {
		if pathPresenceOnly(n, []string{"flag"}, map[string]string{"flag": tc.def}, f.module.src, 0) != tc.presence {
			t.Errorf("%s presence, want %t", tc.def, tc.presence)
		}
	}
}

// Only two of the recognized operations compose the fixed and variable parts.
func TestJSPathOperationComponents(t *testing.T) {
	for _, op := range strings.Fields("join resolve normalize basename dirname extname relative isAbsolute format") {
		t.Run(op, func(t *testing.T) {
			root := t.TempDir()
			expr := "p." + op + "('fixed',name)"
			writeSource(t, root, "server.ts", `
import express from 'express'
import p from 'node:path'
const app = express()
app.get('/view/:name',(req,res)=>{
  const name = req.params.name
  if (name.includes('/')) return
  res.sendFile(`+expr+`)
})`)
			r, err := Analyze(root, "")
			if err != nil {
				t.Fatal(err)
			}
			u, ok := pathUses(r)["/view/:name"]
			if !ok || u.Completeness == nil || u.Path == nil || len(u.Path.Paths) != 1 || len(u.Dependencies) != 1 || u.Path.Paths[0].Dependency != 0 {
				t.Fatal("expected one path with one dependency")
			}
			proof := u.Completeness.Evidence[analysis.PathComponentProof]
			if op != "join" && op != "resolve" {
				if len(proof) != 0 {
					t.Errorf("unexpected component evidence %v", proof)
				}
				return
			}
			if len(proof) != 4 || proof[0].Text != "req.params.name" || proof[1].Text != "name = req.params.name" ||
				proof[2].Text != expr || proof[3].Text != "if (name.includes('/')) return" || proof[3].ModelText == "" {
				t.Errorf("expected component evidence for %s, got %v", expr, proof)
			}
		})
	}
}
