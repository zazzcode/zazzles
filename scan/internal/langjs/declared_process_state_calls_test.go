package langjs

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestNodeProcessStateResponse checks the operand and sink because a method name alone cannot identify a response.
func TestNodeProcessStateResponse(t *testing.T) {
	const runtime = analysis.ExposureRuntimeState
	for _, file := range []string{"state.js", "state.ts"} {
		for _, tc := range []struct{ name, prefix, params, args, want, subject string }{
			{"memory", "", "req,res", "process.memoryUsage()", "process.memoryUsage", runtime},
			{"cpu", "", "req,res", "process.cpuUsage(0)", "process.cpuUsage", runtime},
			{"resource", "", "req,res", "process.resourceUsage()", "process.resourceUsage", runtime},
			{"unknown", "", "req,res", "process.other()", "", ""},
			{"case", "", "req,res", "process.CpuUsage()", "", ""},
			{"property", "", "req,res", "process.cpuUsage", "", ""},
			{"wrongReceiver", "", "req,res", "other.cpuUsage()", "", ""},
			{"shadow", "", "req,res,process", "process.cpuUsage()", "", ""},
			{"imported", "import process from 'node:process';", "req,res", "process.cpuUsage()", "", ""},
			{"local", "const process = other;", "req,res", "process.cpuUsage()", "", ""},
			{"metrics", "import {register} from 'prom-client';", "req,res", "register.metrics()", "prom-client.metrics", runtime},
			{"versions", "", "req,res", "process.versions", "process.versions", runtime},
			{"awaited", "", "req,res", "await process.memoryUsage()", "process.memoryUsage", runtime},
			{"second", "", "req,res", "0, process.resourceUsage()", "", ""},
			{"empty", "", "req,res", "", "", ""},
			{"wrongParam", "", "res,req", "process.cpuUsage()", "", ""},
		} {
			t.Run(file+"/"+tc.name, func(t *testing.T) {
				source := tc.prefix + "async function handler(" + tc.params + "){res.json(" + tc.args + ")}"
				f, call := processStateCall(t, file, source, "res.json")
				got := f.set.exposureOps(f.module, call)
				if tc.want == "" {
					if got != nil {
						t.Fatalf("unexpected operations %+v", got)
					}
					return
				}
				if len(got) != 1 {
					t.Fatalf("got %d operations, want one", len(got))
				}
				op := got[0]
				operand := call.ChildByFieldName("arguments").NamedChild(0)
				if strings.HasPrefix(tc.args, "await ") {
					operand = operand.NamedChild(0)
				}
				if op.operation != tc.want || op.subject != tc.subject ||
					op.at == nil || op.at.Id() != operand.Id() ||
					!reflect.DeepEqual(op.sink, routeRegistration{call: call}) {
					t.Errorf("operation %+v, want %s on %s", op, tc.want, tc.args)
				}
			})
		}
	}
}

// TestNodeProcessStateDocument runs independently so response handling cannot mask a change in witness order.
func TestNodeProcessStateDocument(t *testing.T) {
	for _, file := range []string{"state.js", "state.ts"} {
		for _, tc := range []struct {
			name, prefix, params, fields string
			complete                     bool
			witness                      uint
		}{
			{"memory", "", "", "value:process.memoryUsage()", true, 3},
			{"cpu", "", "", "value:process.cpuUsage()", true, 3},
			{"resource", "", "", "value:process.resourceUsage()", true, 3},
			{"unknown", "", "", "value:process.other()", false, 0},
			{"case", "", "", "value:process.CpuUsage()", false, 0},
			{"property", "", "", "value:process.cpuUsage", false, 0},
			{"wrongReceiver", "", "", "value:other.cpuUsage()", false, 0},
			{"shadow", "", "process", "value:process.cpuUsage()", false, 0},
			{"imported", "import process from 'node:process';", "", "value:process.cpuUsage()", false, 0},
			{"local", "const process=other;", "", "value:process.cpuUsage()", false, 0},
			{"sorted", "", "", "z:process.memoryUsage(),a:process.cpuUsage()", true, 4},
			{"afterWitness", "", "", "a:process.cpuUsage(),z:process.other()", false, 0},
			{"ref", "", "", "$ref:process.cpuUsage()", false, 0},
			{"versions", "", "", "value:process.versions", true, 3},
			{"scalar", "", "", "value:0", true, 0},
		} {
			t.Run(file+"/"+tc.name, func(t *testing.T) {
				source := tc.prefix + "function f(" + tc.params + "){read({openapi:'3.0.0',info:{},paths:{}," + tc.fields + "})}"
				f, call := processStateCall(t, file, source, "read")
				root := call.ChildByFieldName("arguments").NamedChild(0)
				got, ok := f.set.inlineDocumentation(f.module, root)
				if !tc.complete {
					if ok || got != nil {
						t.Errorf("unexpected document evidence %+v, complete %t", got, ok)
					}
					return
				}
				content := f.module.evidence(analysis.DocumentContentEvidence, root)
				content.Text = ""
				content.ModelText = fmt.Sprintf("Inline OpenAPI or Swagger declaration with info and paths. "+
					"Inspected %d document fields; scalar values are withheld. "+
					"A field or schema name does not establish a credential. "+
					"Use any separately recorded sensitive witness to judge disclosure.", root.NamedChildCount())
				want := []analysis.Evidence{content}
				if tc.witness != 0 {
					at := root.NamedChild(tc.witness).ChildByFieldName("value")
					e := f.module.evidence(analysis.DocumentSensitiveEvidence, at)
					e.Text = ""
					e.ModelText = "A verified server-state expression is a field of the serialized document."
					want = append(want, e)
				}
				if !ok || !reflect.DeepEqual(got, want) {
					t.Errorf("document evidence %+v, complete %t, want %+v", got, ok, want)
				}
			})
		}
	}
}

// Pick the enclosing call even when an argument contains several calls.
func processStateCall(t testing.TB, file, source, name string) (*flow, *sitter.Node) {
	t.Helper()
	f := independentModule(t, file, source)
	root := f.module.tree.RootNode()
	var call *sitter.Node
	walkCalls(root, func(n *sitter.Node) {
		if calleeOf(n).Utf8Text(f.module.src) == name {
			if call != nil {
				t.Fatalf("more than one %s in %q", name, source)
			}
			call = n
		}
	})
	if root.HasError() || call == nil {
		t.Fatalf("expected %s in %q, got %s", name, source, root.ToSexp())
	}
	return f, call
}
