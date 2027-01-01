package langjs

import (
	"strings"
	"testing"
)

// TestJSPageGlobalNames checks the two uses of a call as a page name
// independently. A candidate can supply literal parts and a fixed call.
func TestJSPageGlobalNames(t *testing.T) {
	for _, file := range []string{"view.js", "view.ts"} {
		for _, group := range []struct {
			names, text string
			fixed       bool
		}{
			{"JSON Object Array String Number Math Promise console process Buffer URL URLSearchParams Date RegExp Map Set WeakMap Reflect Symbol Error Intl BigInt encodeURIComponent encodeURI escape require fetch setTimeout parseInt parseFloat Boolean structuredClone", "web/list.mst", true},
			{"Infinity NaN url URLSearchParam parseint Global CustomView", "", false},
		} {
			for _, name := range strings.Fields(group.names) {
				t.Run(file+"/"+name, func(t *testing.T) {
					f, call := parsedReceiverCall(t, file, name+".join('web','list.mst')")
					if text := f.pageText(call); text != group.text {
						t.Errorf("joined %q, want %q", text, group.text)
					}
					on, args, fixed, ok := f.nameCode().Call(call)
					if !ok || fixed != group.fixed || on == nil || on.Utf8Text(f.module.src) != name || len(args) != 2 {
						t.Errorf("call ok %t, fixed %t, receiver %v and %d arguments, want fixed %t on %s with two arguments", ok, fixed, on, len(args), group.fixed, name)
					}
				})
			}
		}
	}
}

// TestJSPageGlobalBindings checks what takes precedence over a global
// and when the reader can follow a value after a missed or shadowed name.
func TestJSPageGlobalBindings(t *testing.T) {
	for _, tc := range []struct {
		name, source, callee string
		want                 bool
	}{
		{"global", "URL.join()", "URL.join", true},
		{"nested", "URL.parts.join()", "URL.parts.join", true},
		{"shadow", "function view(URL){ URL.join() }", "URL.join", false},
		{"import", "import URL from 'other'; URL.join()", "URL.join", false},
		{"standard", "import path from 'node:path/posix'; path.join()", "path.join", true},
		{"made", "const path=new URL('home'); path.join()", "path.join", true},
		{"other", "const path=new CustomView(); path.join()", "path.join", false},
		{"shadowMade", "function view(){ const URL=new Map(); URL.join() }", "URL.join", true},
		{"call", "const path=URL.make(); path.join()", "path.join", true},
		{"loaded", "const path=require('node:path'); path.join()", "path.join", true},
		{"package", "const path=require('other'); path.join()", "path.join", false},
		{"localLoad", "function view(){ const path=require('node:path'); path.join() }", "path.join", true},
		{"localPackage", "function view(){ const path=require('other'); path.join() }", "path.join", false},
		{"direct", "require('path').join()", "require('path').join", true},
		{"external", "require('other').join()", "require('other').join", false},
		{"chain", "URL.make().join()", "URL.make().join", true},
		{"literal", "'x'.join()", "'x'.join", false},
		{"multi", "let path=URL.make(); path=Map.make(); path.join()", "path.join", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, calls := independentCalls(t, tc.source)
			matched := 0
			for _, call := range calls {
				fn := calleeOf(call)
				if fn.Utf8Text(f.module.src) != tc.callee {
					continue
				}
				matched++
				if got := f.languageCallee(fn); got != tc.want {
					t.Errorf("%s = %t, want %t", tc.callee, got, tc.want)
				}
				if f.ofLanguage(fn, 0) || f.ofLanguage(nil, 1) {
					t.Error("followed a call without a node or depth")
				}
			}
			if matched != 1 {
				t.Fatalf("matched %d calls, want one", matched)
			}
		})
	}
}

// TestJSPageGlobalCalls keeps the page call decision separate from
// joining a name. Both calls receive the same literal page and data.
func TestJSPageGlobalCalls(t *testing.T) {
	for _, tc := range []struct{ receiver, want string }{
		{"URL", ""},
		{"CustomView", "CustomView.fill('list.mst', { q: req.query.q }) | web/list.mst |"},
	} {
		t.Run(tc.receiver, func(t *testing.T) {
			body := "res.locals.out = " + tc.receiver + ".fill('list.mst', { q: req.query.q })"
			got, _ := pageCallTexts(t, map[string]string{
				"package.json": "{}", "web/list.mst": "<p>{{ q }}</p>",
				"app.js": strings.ReplaceAll(pageApp(body), "PACKAGE", "x"),
			})
			if tc.want == "" && len(got) != 0 || tc.want != "" && (len(got) != 1 || got[0] != tc.want) {
				t.Errorf("page calls %q, want %q", got, tc.want)
			}
		})
	}
}

// TestJSPageGlobalModule keeps the require call out of the name reader
// even though the identifier is itself a language global.
func TestJSPageGlobalModule(t *testing.T) {
	f, call := parsedReceiverCall(t, "view.js", "require('list.mst')")
	if !f.languageCallee(calleeOf(call)) {
		t.Error("require missed as a global")
	}
	code := f.nameCode()
	if _, ok := code.Text(call); ok {
		t.Error("used the module name as a page")
	}
	if _, _, _, ok := code.Call(call); ok {
		t.Error("followed the module as a page call")
	}
}
