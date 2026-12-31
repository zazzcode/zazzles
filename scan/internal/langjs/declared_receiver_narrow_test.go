package langjs

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestJSReceiverReact gives the receiver and callback different inputs so a handled
// call cannot hide the wrong source.
func TestJSReceiverReact(t *testing.T) {
	for _, tc := range []struct {
		method, source string
		handled        bool
	}{
		{"map", "result", true}, {"flatMap", "result", true},
		{"find", "rows", true}, {"filter", "rows", true},
		{"forEach", "", true}, {"some", "", true}, {"every", "", true},
		{"sort", "", false}, {"findIndex", "", false},
	} {
		t.Run(tc.method, func(t *testing.T) {
			f, call := parsedReceiverCall(t, "rows.js", "rows."+tc.method+"(item => {return result})")
			f.client = receiverClient()
			f.client.react = true
			f.env = map[string]value{"rows": receiverInput("rows"), "result": receiverInput("result")}
			v, ok := f.reactCall(call, calleeOf(call), call.ChildByFieldName("arguments"))
			if ok != tc.handled {
				t.Errorf("handled = %t, want %t", ok, tc.handled)
			}
			checkReceiverInput(t, v, tc.source)
		})
	}
}

func receiverInput(name string) value {
	return value{deps: []analysis.Dependency{{Source: analysis.Evidence{Kind: "input_source", Text: name}}}}
}

func checkReceiverInput(t *testing.T, v value, want string) {
	t.Helper()
	if want == "" && len(v.deps) == 0 {
		return
	}
	if want == "" || len(v.deps) != 1 || v.deps[0].Source.Text != want {
		t.Errorf("got %v, want source %q", v.deps, want)
	}
}

// TestJSReceiverClientSelection distinguishes a selector on a jQuery node from the
// same method on an ordinary value.
func TestJSReceiverClientSelection(t *testing.T) {
	for _, method := range []string{"find", "closest", "map"} {
		for _, jquery := range []bool{true, false} {
			receiver := "ordinary"
			if jquery {
				receiver = "jquery"
			}
			t.Run(receiver+"/"+method, func(t *testing.T) {
				f, call := parsedReceiverCall(t, "client.js", "rows."+method+"('li')")
				f.client = receiverClient()
				f.env = map[string]value{"rows": {jqueryNode: jquery}}
				v, ok := f.clientCall(call, calleeOf(call), call.ChildByFieldName("arguments"))
				want := jquery && method != "map"
				if ok != want || v.domNode != want || v.jqueryNode != want {
					t.Errorf("jQuery = %t: handled = %t, DOM = %t, jQuery result = %t, want %t", jquery, ok, v.domNode, v.jqueryNode, want)
				}
			})
		}
	}
}

// TestJSReceiverStorageArgument checks both parameter positions because the suffix
// decides which one receives the input.
func TestJSReceiverStorageArgument(t *testing.T) {
	for _, tc := range []struct {
		method string
		first  bool
	}{{"rows.map", true}, {"rows.forEach", true}, {"rows.then", true}, {"rows.remap", false}, {"map", false}, {"rows.mapOne", false}} {
		t.Run(tc.method, func(t *testing.T) {
			for _, name := range []string{"first", "second"} {
				f, call := parsedReceiverCall(t, "storage.js", "use((first,second)=>{return "+name+"})")
				fn := call.ChildByFieldName("arguments").NamedChild(0)
				v := f.modelCallback(fn, receiverInput("rows"), tc.method)
				want := ""
				if (name == "first") == tc.first {
					want = "rows"
				}
				checkReceiverInput(t, v, want)
			}
		})
	}
}

// TestJSReceiverKeyLoop keeps key iteration narrower than callback membership and
// checks which value a reduction returns.
func TestJSReceiverKeyLoop(t *testing.T) {
	for _, tc := range []struct {
		call       string
		ok, reduce bool
	}{
		{"map(key => {})", true, false},
		{"forEach(key => {})", true, false},
		{"filter(key => {})", false, false},
		{"reduce((acc,key) => {return acc}, initial)", true, true},
		{"reduce((acc,key) => {return acc})", false, false},
		{"reduce((acc,key) => {return key}, initial)", false, false},
	} {
		t.Run(tc.call, func(t *testing.T) {
			f, calls := independentCalls(t, "Object.keys(rows)."+tc.call)
			if len(calls) != 2 {
				t.Fatalf("got %d calls", len(calls))
			}
			loop := pollutionKeyLoop(f.module, calls[0])
			if (loop.body != nil) != tc.ok || tc.ok && (loop.key != "key" || loop.source != "rows") ||
				tc.reduce && (loop.accumulator != "acc" || loop.start != "initial") {
				t.Errorf("unexpected loop %+v", loop)
			}
		})
	}
}

// TestJSReceiverJoinText requires the literal dot and complete expression because a
// partial match would accept unrelated text.
func TestJSReceiverJoinText(t *testing.T) {
	if catchAllJoinText.NumSubexp() != 0 {
		t.Fatal("unexpected capture")
	}
	for text, want := range map[string]bool{
		"a.join(' ')": true, "a.b.join( \"/\" )": true, "a.join(`-`)": true,
		"aXjoin(' ')": false, "a.join(x)": false, "a.joined(' ')": false, "a.join('x')+b": false,
	} {
		if got := catchAllJoinText.MatchString(text); got != want {
			t.Errorf("%q = %t, want %t", text, got, want)
		}
	}
}

func receiverClient() *clientContext {
	return &clientContext{entry: analysis.EntryPoint{Kind: "browser", Browser: &analysis.BrowserEntryMetadata{Category: "script"}}}
}
