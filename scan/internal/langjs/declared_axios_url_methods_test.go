package langjs

import (
	"reflect"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The method spellings here are independent of both the Axios and Express tables.
func TestJSAxiosURLMethodNames(t *testing.T) {
	for _, file := range []string{"calls.js", "calls.ts"} {
		for _, method := range strings.Fields("get delete head options post put patch GET Delete request postForm missing") {
			want := "axios." + method
			switch method {
			case "GET", "Delete", "request", "postForm", "missing":
				want = ""
			}
			for _, form := range []struct{ name, prefix string }{
				{"alias", "import a from 'axios'; a."},
				{"namespace", "import * as a from 'axios'; a."},
				{"default", "import * as a from 'axios'; a.default."},
			} {
				t.Run(file+"/"+method+"/"+form.name, func(t *testing.T) {
					checkAxiosURLMethod(t, file, form.prefix+method+"('x', {})", want)
				})
			}
		}
	}
}

func checkAxiosURLMethod(t *testing.T, file, source, want string) {
	t.Helper()
	f, call := parsedReceiverCall(t, file, source)
	fn := calleeOf(call)
	op, contract, binding, dest, ok := f.outboundOperation(call, fn, call.ChildByFieldName("arguments"))
	if want == "" {
		if ok || op != "" || contract != "" || binding != nil || dest != -1 {
			t.Errorf("unexpected result for %s: %q %q %+v %d %t", source, op, contract, binding, dest, ok)
		}
		return
	}
	m := f.module
	declaration := m.tree.RootNode().NamedChild(0)
	evidence := []analysis.Evidence{m.evidence("sink_binding", declaration), m.evidence("sink_binding", fn)}
	if !ok || op != want || contract != "axios-url-v1" || dest != 0 || !reflect.DeepEqual(binding, evidence) {
		t.Errorf("%s got %q %q %+v %d %t, want %q axios-url-v1 %+v 0 true", source, op, contract, binding, dest, ok, want, evidence)
	}
}

func TestJSAxiosURLMethodBindings(t *testing.T) {
	const client = "import a from 'axios'; "
	for _, tc := range []struct{ name, source, want string }{
		{"bare", client + "a('x')", "axios"},
		{"defaultBare", client + "a.default('x')", "axios"},
		{"bareObject", client + "a({})", ""},
		{"memberObject", client + "a.get({})", "axios.get"},
		{"empty", client + "a.get()", ""},
		{"wrongModule", "import a from 'other'; a.get('x')", ""},
		{"unbound", "axios.get('x')", ""},
		{"shadow", client + "function f(a){a.get('x')}", ""},
		{"reassigned", client + "a=other; a.get('x')", ""},
		{"named", "import {get as a} from 'axios'; a.get('x')", ""},
		{"computed", client + "a['get']('x')", ""},
		{"nested", client + "a.api.get('x')", ""},
		{"doubleDefault", client + "a.default.default.get('x')", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkAxiosURLMethod(t, "calls.ts", tc.source, tc.want)
		})
	}
}

// A named client can still produce an observation when the method is unavailable.
func TestJSAxiosURLMethodObservation(t *testing.T) {
	for _, tc := range []struct {
		name, receiver, expression string
		observe, verified          bool
	}{
		{"namedHit", "axios", "get('x')", true, true},
		{"aliasHit", "a", "get('x')", true, true},
		{"namedMiss", "axios", "missing('x')", true, false},
		{"aliasMiss", "a", "missing('x')", false, false},
		{"namedEmpty", "axios", "get()", true, false},
		{"aliasEmpty", "a", "get()", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "import " + tc.receiver + " from 'axios'; " + tc.receiver + "." + tc.expression
			f, call := parsedReceiverCall(t, "calls.js", source)
			f.evalCall(call)
			if !tc.observe {
				if len(f.uses) != 0 {
					t.Errorf("unexpected uses %+v", f.uses)
				}
				return
			}
			if len(f.uses) != 1 || f.uses[0].Kind != "outbound_http_candidate" || f.uses[0].Outbound == nil {
				t.Fatalf("want one outbound observation, got %+v", f.uses)
			}
			var unverified int
			for _, gap := range f.uses[0].Gaps {
				if gap.Kind == "sink_binding_unverified" {
					unverified++
				}
			}
			if tc.verified && unverified != 0 || !tc.verified && unverified != 1 {
				t.Errorf("unverified gaps = %d, want verified %t", unverified, tc.verified)
			}
		})
	}
}
