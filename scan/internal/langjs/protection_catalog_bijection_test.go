package langjs

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// TestProtectionCatalogBijection is AC-5.
func TestProtectionCatalogBijection(t *testing.T) {
	t.Run("XSS module table", testXSSModuleBijection)
	t.Run("path guard kinds", testPathKindBijection)
	t.Run("redirect rows", testRedirectRows)
}

// testXSSModuleBijection calls verifiedOutputProtection over every binding shape
// of a module and method universe and compares the accepted set and the mode
// with the recognized XSS rows that name a library.
func testXSSModuleBijection(t *testing.T) {
	rows := map[string]analysispacks.ProtectionForm{}
	methods := map[string]bool{"escape": true, "parse": true, "decode": true, "clean": true, "x": true}
	for _, p := range analysispacks.ProtectionForms() {
		if p.Basis == analysispacks.ProtectionRecognized && p.Library != "" {
			if p.RecognizerMode() == "" {
				t.Errorf("%s: a library row needs a recognizer mode", p.ID)
			}
			rows[p.Library] = p
			for _, m := range p.Methods {
				methods[m] = true
			}
		} else if p.RecognizerMode() != "" {
			t.Errorf("%s: only recognized library rows carry a mode", p.ID)
		}
	}
	modules := []string{"marked", "xss", "lodash", "he-fork"}
	for library := range rows {
		modules = append(modules, library)
	}
	sort.Strings(modules)
	universe := make([]string, 0, len(methods))
	for m := range methods {
		universe = append(universe, m)
	}
	sort.Strings(universe)

	type shape struct{ name, binding, callee string }
	var shapes []shape
	for _, m := range universe {
		shapes = append(shapes,
			shape{"default member " + m, "import lib from 'MOD';", "lib." + m},
			shape{"namespace member " + m, "import * as lib from 'MOD';", "lib." + m},
			shape{"require member " + m, "const lib=require('MOD');", "lib." + m},
			shape{"named direct " + m, "import {" + m + " as fn} from 'MOD';", "fn"},
			shape{"destructured direct " + m, "const {" + m + ": fn}=require('MOD');", "fn"})
	}
	shapes = append(shapes,
		shape{"default direct", "import lib from 'MOD';", "lib"},
		shape{"namespace direct", "import * as lib from 'MOD';", "lib"},
		shape{"require direct", "const lib=require('MOD');", "lib"})

	accepted := map[string]bool{}
	for _, module := range modules {
		for _, s := range shapes {
			src := strings.ReplaceAll(s.binding, "MOD", module) + "\n" + s.callee + "(input);\n"
			got := probeOutputProtection(t, src)
			want := ""
			if module == "marked" {
				want = got // marked stays in code and outside the bijection
				if got != "" && got != "markdown" {
					t.Errorf("marked %s: mode %q", s.name, got)
				}
			} else if row, ok := rows[module]; ok {
				direct := !strings.Contains(s.callee, ".")
				name := s.name[strings.LastIndex(s.name, " ")+1:]
				if len(row.Methods) == 0 && direct || len(row.Methods) > 0 && slices.Contains(row.Methods, name) && (!direct || strings.HasPrefix(s.name, "named") || strings.HasPrefix(s.name, "destructured")) {
					want = row.RecognizerMode()
				}
			}
			if got != want {
				t.Errorf("%s via %s: recognizer mode %q, catalog says %q", module, s.name, got, want)
			}
			if got != "" && module != "marked" {
				accepted[module] = true
			}
		}
	}
	for library := range rows {
		if !accepted[library] {
			t.Errorf("catalog library %s is not accepted by the recognizer", library)
		}
	}
	for module := range accepted {
		if _, ok := rows[module]; !ok {
			t.Errorf("recognizer accepts %s, which no catalog row lists", module)
		}
	}
}

// probeOutputProtection loads src as a module and returns the recognizer mode
// of its last call statement.
func probeOutputProtection(t *testing.T, src string) string {
	t.Helper()
	root := t.TempDir()
	writeSource(t, root, "probe.js", src)
	s := &moduleSet{root: root, inputs: analysis.NewInputRecorder(root), modules: map[string]*sourceModule{}, allowed: map[string]bool{"probe.js": true}}
	defer s.close()
	m, err := s.load("probe.js")
	if err != nil {
		t.Fatal(err)
	}
	program := m.tree.RootNode()
	statement := program.NamedChild(program.NamedChildCount() - 1)
	if statement == nil || statement.Kind() != "expression_statement" {
		t.Fatalf("probe has no call statement: %q", src)
	}
	return verifiedOutputProtection(m, statement.NamedChild(0))
}

// pathPositive gives, for each enforcing kind, a fixture whose single path
// record carries exactly that guard kind on a guarded flow.
var pathPositive = map[string]map[string]string{
	analysis.PathGuardAllowlist: {"app.js": formPrelude + "const fs=require('fs');const path=require('path');const LIST=['a.txt','b.txt'];" +
		"app.get('/a',(req,res)=>{const name=req.query.name;if(!LIST.includes(name))return res.end();res.send(fs.readFileSync(path.join('/srv',name)))});"},
	analysis.PathGuardPrefixBoundary: {"app.js": formPrelude + "const fs=require('fs');const path=require('path');const BASE='/srv';" +
		"app.get('/a',(req,res)=>{const p=path.resolve(BASE,req.query.name);if(!p.startsWith(BASE+path.sep))return res.end();res.send(fs.readFileSync(p))});"},
	analysis.PathGuardRelative: {"app.js": formPrelude + "const fs=require('fs');const path=require('path');const BASE='/srv';" +
		"app.get('/a',(req,res)=>{const p=path.resolve(BASE,req.query.name);const rel=path.relative(BASE,p);if(rel.startsWith('..')||path.isAbsolute(rel))return res.end();res.send(fs.readFileSync(p))});"},
	analysis.PathGuardCommonPath: {"app.js": formPrelude + "const fs=require('fs');const path=require('path');const paths=require('./paths');const BASE='/srv';" +
		"app.get('/a',(req,res)=>{const p=path.resolve(BASE,req.query.name);if(paths.commonpath([BASE,p])!==BASE)return res.end();res.send(fs.readFileSync(p))});",
		"paths.js": "exports.commonpath=function(list){return list[0]};"},
	analysis.PathGuardSingleComponent: {"app.js": formPrelude + "const path=require('path');" +
		"app.get('/f/:name',(req,res)=>{const name=req.params.name;if(name.includes('/'))return;res.sendFile(path.resolve('fixed',name))});"},
	analysis.PathGuardFrameworkRoot: {"app.js": formPrelude + "app.get('/a',(req,res)=>{res.sendFile(req.query.name,{root:'/srv/files'})});"},
	analysis.PathGuardLibraryEntryCheck: {"app.js": formPrelude + "const AdmZip=require('adm-zip');" +
		"app.post('/import',(req,res)=>{const zip=new AdmZip(req.files.archive.data);zip.extractAllTo('/tmp/out',true);res.send('ok')});",
		"package.json": `{"private":true,"dependencies":{"express":"4.18.2","adm-zip":"0.5.5"}}`},
}

// pathNegative are the nearest shapes of each kind that record no guard of it.
var pathNegative = map[string]map[string]string{
	"prefix without a separator": {"app.js": formPrelude + "const fs=require('fs');const path=require('path');const BASE='/srv';" +
		"app.get('/a',(req,res)=>{const p=path.resolve(BASE,req.query.name);if(!p.startsWith(BASE))return res.end();res.send(fs.readFileSync(p))});"},
	"inverted allow-list": {"app.js": formPrelude + "const fs=require('fs');const path=require('path');const LIST=['a.txt'];" +
		"app.get('/a',(req,res)=>{const name=req.query.name;if(LIST.includes(name))return res.end();res.send(fs.readFileSync(path.join('/srv',name)))});"},
	"allow-list branch that does not stop": {"app.js": formPrelude + "const fs=require('fs');const path=require('path');const LIST=['a.txt'];" +
		"app.get('/a',(req,res)=>{const name=req.query.name;if(!LIST.includes(name))console.log(name);res.send(fs.readFileSync(path.join('/srv',name)))});"},
	"allow-list test of another value": {"app.js": formPrelude + "const fs=require('fs');const path=require('path');const LIST=['a.txt'];" +
		"app.get('/a',(req,res)=>{const name=req.query.name;if(!LIST.includes(req.query.other))return res.end();res.send(fs.readFileSync(path.join('/srv',name)))});"},
	"let collection": {"app.js": formPrelude + "const fs=require('fs');const path=require('path');" +
		"app.get('/a',(req,res)=>{let list=['a.txt'];const name=req.query.name;if(!list.includes(name))return res.end();res.send(fs.readFileSync(path.join('/srv',name)))});"},
	"rejecting indexOf comparison": {"app.js": formPrelude + "const fs=require('fs');const path=require('path');const LIST=['a.txt'];" +
		"app.get('/a',(req,res)=>{const name=req.query.name;if(LIST.indexOf(name)===-1)return res.end();res.send(fs.readFileSync(path.join('/srv',name)))});"},
	"function-local const collection": {"app.js": formPrelude + "const fs=require('fs');const path=require('path');" +
		"app.get('/a',(req,res)=>{const list=['a.txt'];const name=req.query.name;if(!list.includes(name))return res.end();res.send(fs.readFileSync(path.join('/srv',name)))});"},
	"literal prefix ending in a slash": {"app.js": formPrelude + "const fs=require('fs');const path=require('path');" +
		"app.get('/a',(req,res)=>{const p=path.resolve('/srv/files',req.query.name);if(!p.startsWith('/srv/files/'))return res.end();res.send(fs.readFileSync(p))});"},
	"subscript membership": {"app.js": formPrelude + "const fs=require('fs');const path=require('path');const MAP={'a.txt':1};" +
		"app.get('/a',(req,res)=>{const name=req.query.name;if(!MAP[name])return res.end();res.send(fs.readFileSync(path.join('/srv',name)))});"},
	"single component from a query value": {"app.js": formPrelude + "const path=require('path');" +
		"app.get('/f',(req,res)=>{const name=req.query.name;if(name.includes('/'))return;res.sendFile(path.resolve('fixed',name))});"},
	"single component read with fs": {"app.js": formPrelude + "const fs=require('fs');const path=require('path');" +
		"app.get('/f/:name',(req,res)=>{const name=req.params.name;if(name.includes('/'))return;res.send(fs.readFileSync(path.resolve('fixed',name)))});"},
	"request-derived send root": {"app.js": formPrelude + "app.get('/a',(req,res)=>{res.sendFile(req.query.name,{root:req.query.root})});"},
	"adm-zip version range": {"app.js": formPrelude + "const AdmZip=require('adm-zip');" +
		"app.post('/import',(req,res)=>{const zip=new AdmZip(req.files.archive.data);zip.extractAllTo('/tmp/out',true);res.send('ok')});",
		"package.json": `{"private":true,"dependencies":{"express":"4.18.2","adm-zip":"^0.5.5"}}`},
	"separator-stripping replace outside Next.js": {"app.js": formPrelude + "const fs=require('fs');const path=require('path');" +
		"app.get('/a',(req,res)=>{const safe=req.query.name.replace(/[^a-zA-Z0-9.-]/g,'_');res.send(fs.readFileSync(path.join('/srv',safe)))});"},
}

func pathGuardKinds(r *analysis.AnalysisReport) []string {
	var kinds []string
	for _, u := range usesOf(r, "path_traversal_candidate", "") {
		for _, p := range u.Path.Paths {
			if p.Protection != "guarded" {
				continue
			}
			for _, c := range p.Controls {
				kinds = append(kinds, u.Path.Guards[c].Kind)
			}
		}
	}
	return kinds
}

func testPathKindBijection(t *testing.T) {
	rowKinds := map[string]analysispacks.ProtectionForm{}
	for _, p := range analysispacks.ProtectionForms() {
		if kind, ok := strings.CutPrefix(p.ID, "path.js."); ok {
			rowKinds[kind] = p
		}
	}
	enforcing := analysis.EnforcingPathGuardKinds()
	for _, kind := range enforcing {
		if _, ok := rowKinds[kind]; !ok {
			t.Errorf("enforcing kind %s has no catalog row", kind)
		}
	}
	for kind, row := range rowKinds {
		if !analysis.EnforcingPathGuard(kind) {
			t.Errorf("catalog row %s names a kind that is not enforcing", row.ID)
		}
		if row.Basis != analysispacks.ProtectionRecognized {
			t.Errorf("%s: path rows are recognized", row.ID)
		}
	}
	for _, kind := range enforcing {
		row := rowKinds[kind]
		if !slices.Contains(row.Languages, "javascript") {
			continue
		}
		t.Run(kind, func(t *testing.T) {
			if kind == analysis.PathGuardComponentSanitizer {
				r := analyzeNext(t, nextRepo(t, map[string]string{"app/api/up/route.ts": `
import { writeFile } from "fs/promises";
import { join } from "path";
export async function POST(request: Request) {
  const form = await request.formData();
  const file = form.get("f") as File;
  const safe = file.name.replace(/[^a-zA-Z0-9.-]/g, "_");
  await writeFile(join("/up", safe), "x");
}`}))
				if kinds := pathGuardKinds(r); !slices.Contains(kinds, kind) {
					t.Fatalf("guards %v", kinds)
				}
				return
			}
			files, ok := pathPositive[kind]
			if !ok {
				t.Fatalf("JS row %s has no positive fixture", row.ID)
			}
			if kinds := pathGuardKinds(analyzeRoot(t, files, "")); !slices.Contains(kinds, kind) {
				t.Fatalf("guards %v, want %s", kinds, kind)
			}
		})
	}
	for name, files := range pathNegative {
		t.Run("negative/"+name, func(t *testing.T) {
			for _, kind := range pathGuardKinds(analyzeRoot(t, files, "")) {
				if analysis.EnforcingPathGuard(kind) {
					t.Fatalf("enforcing guard %s recorded", kind)
				}
			}
		})
	}
	t.Run("negative/class that keeps a separator in Next.js", func(t *testing.T) {
		r := analyzeNext(t, nextRepo(t, map[string]string{"app/api/up/route.ts": `
import { writeFile } from "fs/promises";
import { join } from "path";
export async function POST(request: Request) {
  const form = await request.formData();
  const file = form.get("f") as File;
  const keep = file.name.replace(/[^a-zA-Z0-9./-]/g, "_");
  await writeFile(join("/up", keep), "x");
}`}))
		if kinds := pathGuardKinds(r); slices.Contains(kinds, analysis.PathGuardComponentSanitizer) {
			t.Fatalf("guards %v", kinds)
		}
	})
}

// redirectDestinations are request destinations each redirect row accepts
// (accepted) or the nearest shapes it does not (rejected).
var redirectDestinations = map[string]struct{ accepted, rejected []string }{
	"redirect.js.fixed-origin": {
		accepted: []string{"'/home/'+req.query.to", "`/home/${req.query.to}`", "req.query.a?'/x/'+req.query.to:'/y'", "new URL('/p/'+req.query.to,'https://site.example')", "HOME+req.query.to"},
		rejected: []string{"'/'+req.query.to", "'//'+req.query.to", "'/\\\\'+req.query.to", "req.query.a?'/x/'+req.query.to:req.query.to", "new URL('/p/'+req.query.to,'https://site.example').href", "home+req.query.to"},
	},
	"redirect.js.fixed-prefix": {
		accepted: []string{"'?next='+req.query.to", "'#'+req.query.to", "'https://site.example/'+req.query.to"},
		rejected: []string{"'https://site.example'+req.query.to", "req.query.to"},
	},
}

func testRedirectRows(t *testing.T) {
	covered := map[string]bool{}
	handler := func(destination string) map[string]string {
		return map[string]string{"app.js": formPrelude + "const HOME='/home/';let home='/home/';home=home+'';app.get('/a',(req,res)=>{res.redirect(" + destination + ")});"}
	}
	for id, shapes := range redirectDestinations {
		row := formRow(t, id)
		covered[id] = true
		for _, d := range shapes.accepted {
			t.Run(id+"/accepted/"+d, func(t *testing.T) {
				if n := len(usesOf(analyzeRoot(t, handler(d), ""), "open_redirect_candidate", "")); n != 0 {
					t.Fatalf("%s: %d redirect records, want none", row.ID, n)
				}
			})
		}
		for _, d := range shapes.rejected {
			t.Run(id+"/rejected/"+d, func(t *testing.T) {
				if n := len(usesOf(analyzeRoot(t, handler(d), ""), "open_redirect_candidate", "")); n == 0 {
					t.Fatalf("%s: the destination was treated as fixed", row.ID)
				}
			})
		}
	}
	// The judged row: the scanner records the guarded path for the model.
	row := formRow(t, "redirect.js.parsed-origin-compare")
	covered[row.ID] = true
	for _, body := range []string{
		"const to=req.query.to;if(new URL(to,'https://site.example').origin!=='https://site.example')return res.end();res.redirect(to)",
		"const to=req.query.to;const u=new URL(to);if(u.host!=='site.example')return res.end();res.redirect(to)",
	} {
		t.Run(row.ID+"/"+body, func(t *testing.T) {
			uses := usesOf(analyzeRoot(t, map[string]string{"app.js": formPrelude + "app.get('/a',(req,res)=>{" + body + "});"}, ""), "open_redirect_candidate", "")
			if len(uses) != 1 || len(uses[0].Redirect.Paths) == 0 {
				t.Fatalf("records %d", len(uses))
			}
			for _, p := range uses[0].Redirect.Paths {
				if p.Protection != "guarded" {
					t.Fatalf("path %s, want guarded", p.Protection)
				}
			}
			for _, fact := range uses[0].Completeness.ModelFacts {
				if strings.HasPrefix(fact, "redirect_predicate_bypass") {
					t.Fatalf("bypass fact %s", fact)
				}
			}
		})
	}
	t.Run(row.ID+"/comparison with a request value", func(t *testing.T) {
		uses := usesOf(analyzeRoot(t, map[string]string{"app.js": formPrelude + "app.get('/a',(req,res)=>{const to=req.query.to;if(new URL(to,'https://site.example').origin!==req.headers.origin)return res.end();res.redirect(to)});"}, ""), "open_redirect_candidate", "")
		if len(uses) != 1 || !slices.ContainsFunc(uses[0].Completeness.ModelFacts, func(f string) bool { return strings.HasPrefix(f, "redirect_predicate_bypass") }) {
			t.Fatal("a comparison with a request value records no predicate bypass")
		}
	})
	for _, p := range analysispacks.ProtectionForms() {
		if slices.Contains(p.Kinds, "open_redirect_candidate") && p.Basis != analysispacks.ProtectionNotRecognized && !covered[p.ID] {
			t.Errorf("redirect row %s has no fixture", p.ID)
		}
	}
}

// TestNotRecognizedForms is AC-6: each not-recognized row's fixtures record no
// protection fact for its kinds.
func TestNotRecognizedForms(t *testing.T) {
	fixtures := map[string][]func(*testing.T) bool{
		"xss.js.encoder-with-options": {
			func(t *testing.T) bool {
				return protectedXSS(serverXSS(t, "const he=require('he');", "res.send(`<p>${he.encode(req.query.q,{strict:true})}</p>`)", nil))
			},
			func(t *testing.T) bool {
				return protectedXSS(serverXSS(t, "const sanitizeHtml=require('sanitize-html');", "res.send(`<p>${sanitizeHtml(req.query.q,{allowedTags:[]})}</p>`)", nil))
			},
			func(t *testing.T) bool {
				return protectedXSS(serverXSS(t, "const DOMPurify=require('isomorphic-dompurify');", "res.send(`<p>${DOMPurify.sanitize(req.query.q,{})}</p>`)", nil))
			},
			func(t *testing.T) bool {
				return protectedXSS(serverXSS(t, "const escapeHtml=require('escape-html');", "res.send(`<p>${escapeHtml(req.query.q /* trusted */)}</p>`)", nil))
			},
		},
		"xss.js.unlisted-sanitizer": {
			func(t *testing.T) bool {
				return protectedXSS(serverXSS(t, "const xss=require('xss');", "res.send(`<p>${xss(req.query.q)}</p>`)", nil))
			},
		},
		"xss.js.script-serializer": {
			func(t *testing.T) bool {
				return protectedXSS(serverXSS(t, "const serialize=require('serialize-javascript');", "res.send(`<script>var d=${serialize(req.query.q)}</script>`)", nil))
			},
		},
		"redirect.js.table-lookup": {
			func(t *testing.T) bool {
				return redirectProtected(t, "const T={home:'/home'};", "res.redirect(T[req.query.to])")
			},
			func(t *testing.T) bool {
				return redirectProtected(t, "const T=new Map([['home','/home']]);", "res.redirect(T.get(req.query.to))")
			},
		},
	}
	for _, p := range analysispacks.ProtectionForms() {
		if p.Basis != analysispacks.ProtectionNotRecognized {
			continue
		}
		cases, ok := fixtures[p.ID]
		if !ok {
			t.Errorf("not-recognized row %s has no fixture", p.ID)
			continue
		}
		for i, protected := range cases {
			t.Run(fmt.Sprintf("%s/%d", p.ID, i), func(t *testing.T) {
				if protected(t) {
					t.Fatalf("%s records a protection fact: move the row", p.ID)
				}
			})
		}
	}
}

// redirectProtected reports a redirect destination the scanner treats as fixed
// (no record) or as guarded on every path.
func redirectProtected(t *testing.T, decl, body string) bool {
	t.Helper()
	uses := usesOf(analyzeRoot(t, map[string]string{"app.js": formPrelude + decl + "app.get('/a',(req,res)=>{" + body + "});"}, ""), "open_redirect_candidate", "")
	if len(uses) == 0 {
		return true
	}
	for _, u := range uses {
		for _, p := range u.Redirect.Paths {
			if p.Protection != "guarded" {
				return false
			}
		}
	}
	return true
}
