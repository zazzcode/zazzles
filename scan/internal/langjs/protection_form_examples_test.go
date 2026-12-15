package langjs

import (
	"bytes"
	"encoding/json"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// Every recognized JS row carries one example. These tests prove each example
// twice: the analyzer records the row's protection for it, and the example's
// own logic, emulated in Go with the same expressions, resists the finding's
// attack. Rows whose logic is a library or framework escaper, which cannot run
// without Node, a browser or a new dependency, carry a reasoned argument.

func analyzeExample(t *testing.T, row analysispacks.ProtectionForm) *analysis.AnalysisReport {
	t.Helper()
	files := row.ExampleFiles()
	if len(files) == 0 {
		t.Fatalf("%s: example has no file", row.ID)
	}
	if pkg := files["package.json"]; strings.Contains(pkg, `"next"`) {
		files["tsconfig.json"] = `{"compilerOptions":{"paths":{"@/*":["./*"]}}}`
	}
	entry := ""
	if _, ok := files["app.js"]; ok {
		entry = "app.js"
	}
	return analyzeRoot(t, files, entry)
}

func recognizedJSRows() []analysispacks.ProtectionForm {
	var out []analysispacks.ProtectionForm
	for _, p := range analysispacks.ProtectionForms() {
		if p.Basis == analysispacks.ProtectionRecognized && slices.Contains(p.Languages, "javascript") {
			out = append(out, p)
		}
	}
	return out
}

// TestProtectionFormExamples: the analyzer records each row's protection for
// the row's own example.
func TestProtectionFormExamples(t *testing.T) {
	for _, row := range recognizedJSRows() {
		t.Run(row.ID, func(t *testing.T) {
			r := analyzeExample(t, row)
			// An example opens no other finding: input_validation_candidate is the
			// field-policy record made for every request value read.
			for _, u := range r.Uses {
				if !slices.Contains(row.Kinds, u.Kind) && u.Kind != "input_validation_candidate" {
					t.Fatalf("example also records %s at %s", u.Kind, u.Sink.Text)
				}
			}
			switch {
			case slices.Contains(row.Kinds, "xss_candidate"):
				uses := xssUses(r)
				if len(uses) == 0 {
					t.Fatal("no XSS record")
				}
				for _, u := range uses {
					if !protectedXSS(u) || !slices.Contains(row.Contexts, u.XSS.OutputContext) {
						t.Fatalf("%s/%s (%s)", u.XSS.OutputContext, u.XSS.Protection, u.XSS.ProtectionReason)
					}
				}
			case slices.Contains(row.Kinds, "path_traversal_candidate"):
				kind := strings.TrimPrefix(row.ID, "path.js.")
				uses := usesOf(r, "path_traversal_candidate", "")
				if len(uses) == 0 {
					t.Fatal("no path record")
				}
				for _, u := range uses {
					for _, p := range u.Path.Paths {
						if p.Protection != "guarded" || p.DecodedAfterGuard {
							t.Fatalf("flow %s decoded=%v", p.Protection, p.DecodedAfterGuard)
						}
					}
				}
				if !slices.Contains(pathGuardKinds(r), kind) {
					t.Fatalf("guards %v, want %s", pathGuardKinds(r), kind)
				}
			case slices.Contains(row.Kinds, "open_redirect_candidate"):
				if n := len(usesOf(r, "open_redirect_candidate", "")); n != 0 {
					t.Fatalf("%d redirect records, want none", n)
				}
			default:
				t.Fatalf("no example check for kinds %v", row.Kinds)
			}
		})
	}
}

// exampleLogic emulates each example's protective logic in Go and runs the
// finding's attack inputs through it.
var exampleLogic = map[string]func(t *testing.T, example string){
	"xss.js.json-script-escape": func(t *testing.T, example string) {
		mustContain(t, example, `JSON.stringify(req.query.q).replace(/</g, '\\u003c')`, "<script>const data = ${data};</script>")
		for _, attack := range []string{"</script><script>alert(1)</script>", "<!--<script>", `"};alert(1);//`, "'`${alert(1)}`", "\u2028alert(1)"} {
			var b bytes.Buffer
			enc := json.NewEncoder(&b)
			enc.SetEscapeHTML(false) // JSON.stringify leaves < > & as they are
			if err := enc.Encode(attack); err != nil {
				t.Fatal(err)
			}
			out := strings.ReplaceAll(strings.TrimSuffix(b.String(), "\n"), "<", `\u003c`)
			var back string
			if strings.Contains(out, "<") || json.Unmarshal([]byte(out), &back) != nil || back != attack {
				t.Fatalf("%q -> %q is not one string literal without '<'", attack, out)
			}
		}
	},
	"xss.js.allowlist-replace": func(t *testing.T, example string) {
		re := exampleRegexp(t, example, `/[^\w-]/g`)
		for _, attack := range []string{`"><script>alert(1)</script>`, "javascript:alert(1)", "' onmouseover=alert(1) '", "x y=z"} {
			if out := re.ReplaceAllString(attack, ""); !regexp.MustCompile(`^[A-Za-z0-9_-]*$`).MatchString(out) {
				t.Fatalf("%q -> %q", attack, out)
			}
		}
	},
	"xss.js.delete-angles": func(t *testing.T, example string) {
		re := exampleRegexp(t, example, `/[<>"']/g`)
		for _, attack := range []string{`"><script>alert(1)</script>`, "<img src=x onerror=alert(1)>", "' onmouseover='alert(1)", "<<script>>"} {
			if out := re.ReplaceAllString(attack, ""); strings.ContainsAny(out, `<>"'`) {
				t.Fatalf("%q -> %q", attack, out)
			}
		}
	},
	"path.js.allowlist": func(t *testing.T, example string) {
		mustContain(t, example, "const ALLOWED = ['report.pdf', 'terms.pdf'];", "if (!ALLOWED.includes(name))", "path.join(BASE, name)")
		allowed := []string{"report.pdf", "terms.pdf"}
		for _, v := range append([]string{"../etc/passwd", "/etc/passwd", "report.pdf/../../x", ".."}, allowed...) {
			if !slices.Contains(allowed, v) {
				continue
			}
			assertContained(t, v, path.Join(exampleBase, v))
		}
	},
	"path.js.prefix_boundary": func(t *testing.T, example string) {
		mustContain(t, example, "const p = path.resolve(BASE, req.query.name);", "if (!p.startsWith(BASE + path.sep))")
		for _, v := range pathAttacks {
			if p := nodeResolve(exampleBase, v); strings.HasPrefix(p, exampleBase+"/") {
				assertContained(t, v, p)
			}
		}
	},
	"path.js.relative": func(t *testing.T, example string) {
		mustContain(t, example, "const rel = path.relative(BASE, p);", "if (rel.startsWith('..') || path.isAbsolute(rel))")
		for _, v := range pathAttacks {
			p := nodeResolve(exampleBase, v)
			rel := nodeRelative(exampleBase, p)
			if !strings.HasPrefix(rel, "..") && !path.IsAbs(rel) {
				assertContained(t, v, p)
			}
		}
	},
	"path.js.single_component": func(t *testing.T, example string) {
		mustContain(t, example, "const name = req.params.name;", `if (name.includes('/') || name.includes('\\') || name.includes('..'))`, "res.sendFile(path.resolve(BASE, name))")
		// Express decodes route parameters before the handler runs.
		for _, v := range append(pathAttacks, "..%2fetc", "%2e%2e") {
			name, err := url.PathUnescape(v)
			if err != nil || strings.Contains(name, "/") || strings.Contains(name, `\`) || strings.Contains(name, "..") {
				continue
			}
			if p := nodeResolve(exampleBase, name); p != exampleBase && path.Dir(p) != exampleBase {
				t.Fatalf("%q -> %q is not one entry of the base", v, p)
			}
		}
	},
	"path.js.component_sanitizer": func(t *testing.T, example string) {
		re := exampleRegexp(t, example, `/[^a-zA-Z0-9_-]/g`)
		mustContain(t, example, "join('/srv/uploads', safe)")
		for _, v := range append(pathAttacks, ".", "..", "a/b") {
			safe := re.ReplaceAllString(v, "_")
			if p := path.Join("/srv/uploads", safe); path.Dir(p) != "/srv/uploads" {
				t.Fatalf("%q -> %q", v, p)
			}
		}
	},
	"redirect.js.fixed-origin": func(t *testing.T, example string) {
		mustContain(t, example, "res.redirect('/account/' + req.query.section)")
		for _, v := range redirectAttacks {
			assertSameOrigin(t, "/account/"+v)
		}
	},
	"redirect.js.fixed-prefix": func(t *testing.T, example string) {
		mustContain(t, example, "res.redirect('https://site.example/account/' + req.query.section)")
		for _, v := range redirectAttacks {
			assertSameOrigin(t, "https://site.example/account/"+v)
		}
	},
}

// exampleReasoned names the rows whose protective logic is a library or
// framework the tests cannot run, with the argument for the form.
var exampleReasoned = map[string]string{
	"xss.js.escape-html":                  "escape-html replaces & < > \" ' with entities; HTML text and a quoted non-URL attribute cannot be left without one of them.",
	"xss.js.he-encode":                    "he.encode with default options writes & < > \" ' and ` as references, so the value cannot open a tag or leave a quoted attribute.",
	"xss.js.entities-encode":              "entities encodeHTML writes & < > \" ' as references.",
	"xss.js.sanitize-html":                "sanitize-html 2.17.4 with default options keeps only an allow-list of tags and attributes and drops script and event handlers; the known bypasses are the recorded advisory versions.",
	"xss.js.dompurify":                    "DOMPurify in a browser parses the markup with the DOM and removes script, event handlers and javascript: URLs before it is assigned as the element's whole HTML.",
	"xss.js.isomorphic-dompurify":         "isomorphic-dompurify runs DOMPurify over a jsdom window on the server; DOMPurify removes script, event handlers and javascript: URLs from the tree jsdom parses, though jsdom's parse can differ from a browser's.",
	"xss.js.ejs-escaped-output":           "EJS <%= %> escapes & < > \" ' before writing.",
	"xss.js.handlebars-escaped-output":    "Handlebars {{ }} escapes & < > \" ' ` = before writing.",
	"xss.js.vue-text-interpolation":       "Vue sets text interpolation as text content, never parsed as HTML.",
	"xss.js.react-text-child":             "React renders a child expression as a text node, never parsed as HTML.",
	"xss.js.angular-default-sanitization": "Angular sanitizes values bound to [innerHTML] and URL properties unless a bypassSecurityTrust* wrapper marks them trusted.",
	"path.js.framework_root":              "Express send resolves the path under root and answers 403 for any path that would leave it; a root other than / leaves only that directory.",
	"path.js.library_entry_check":         "adm-zip 0.4.11 and later reject entry names that resolve outside the extraction directory (CVE-2018-1002204).",
}

// TestProtectionFormExampleLogic: each example's own logic resists the attack.
func TestProtectionFormExampleLogic(t *testing.T) {
	for _, row := range recognizedJSRows() {
		logic, ran := exampleLogic[row.ID]
		_, reasoned := exampleReasoned[row.ID]
		if ran == reasoned {
			t.Errorf("%s needs exactly one of an emulated check or a reasoned argument", row.ID)
			continue
		}
		if ran {
			t.Run(row.ID, func(t *testing.T) { logic(t, row.Example) })
		}
	}
}

const exampleBase = "/srv/files"

var pathAttacks = []string{"../etc/passwd", "/etc/passwd", "../files-evil/x", "a/../../files-evil/x", "..", ".", "....//x", `..\..\x`, "report.pdf"}

var redirectAttacks = []string{"//evil.example", `\evil.example`, `/\evil.example`, "..//evil.example", "\t//evil.example", "https://evil.example", "@evil.example", "%2f%2fevil.example", "a"}

func mustContain(t *testing.T, example string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(example, part) {
			t.Fatalf("example does not contain %q", part)
		}
	}
}

// exampleRegexp returns the Go form of a JS regex literal the example holds.
func exampleRegexp(t *testing.T, example, literal string) *regexp.Regexp {
	t.Helper()
	mustContain(t, example, literal)
	return regexp.MustCompile(strings.TrimSuffix(strings.TrimPrefix(literal, "/"), "/g"))
}

// nodeResolve is Node's POSIX path.resolve(base, v) for an absolute base.
func nodeResolve(base, v string) string {
	if strings.HasPrefix(v, "/") {
		return path.Clean(v)
	}
	return path.Clean(base + "/" + v)
}

// nodeRelative is Node's POSIX path.relative(from, to) for clean absolute paths.
func nodeRelative(from, to string) string {
	f, g := strings.Split(strings.Trim(from, "/"), "/"), strings.Split(strings.Trim(to, "/"), "/")
	if to == "/" {
		g = nil
	}
	i := 0
	for i < len(f) && i < len(g) && f[i] == g[i] {
		i++
	}
	var parts []string
	for range f[i:] {
		parts = append(parts, "..")
	}
	return strings.Join(append(parts, g[i:]...), "/")
}

func assertContained(t *testing.T, v, p string) {
	t.Helper()
	// The base directory itself is inside; opening it as a file fails.
	if p != exampleBase && !strings.HasPrefix(p, exampleBase+"/") {
		t.Fatalf("%q reaches %q outside %s", v, p, exampleBase)
	}
}

// assertSameOrigin resolves a redirect destination as a browser does for an
// http(s) base: tabs and line breaks are removed and a backslash is a slash.
func assertSameOrigin(t *testing.T, destination string) {
	t.Helper()
	cleaned := strings.NewReplacer("\t", "", "\n", "", "\r", "", `\`, "/").Replace(destination)
	base, _ := url.Parse("https://site.example/start")
	ref, err := url.Parse(cleaned)
	if err != nil {
		return // the browser does not navigate to an unparsable destination either
	}
	if got := base.ResolveReference(ref); got.Scheme != "https" || got.Host != "site.example" {
		t.Fatalf("%q navigates to %s://%s", destination, got.Scheme, got.Host)
	}
}
