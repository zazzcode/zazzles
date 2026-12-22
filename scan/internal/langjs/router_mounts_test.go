package langjs

import (
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestMountedCommonJSRoutesRetainValidationAndNoSQLResults(t *testing.T) {
	for _, entry := range []string{"app.js", ""} {
		t.Run("entry="+entry, func(t *testing.T) {
			root := t.TempDir()
			writeSource(t, root, "app.js", "const express=require('express');const app=express();const users=require('./users');app.use('/users',users)")
			writeSource(t, root, "users.js", "const express=require('express');const mongoose=require('mongoose');const User=mongoose.model('User');const router=express.Router();module.exports=router;router.post('/login',(req,res)=>{User.find({password:req.body.password},function(err,users){res.json(users)})});router.post('/',(req,res)=>{const role=req.body.role;res.json({role})})")
			r, err := Analyze(root, entry)
			if err != nil {
				t.Fatal(err)
			}
			paths := map[string]string{}
			for _, e := range r.Entries {
				if e.HTTPRoute().PathPattern == "/login" {
					t.Fatal("mounted router also reported as an unmounted root")
				}
				paths[e.HTTPRoute().ID] = e.HTTPRoute().PathPattern
			}
			nosql, validation := false, false
			for _, use := range r.Uses {
				if use.Kind == "nosql_query_candidate" && paths[use.EntryID] == "/users/login" {
					nosql = use.APIModel != nil && use.APIModel.Library == "mongoose"
				}
				validation = validation || (use.Kind == "input_validation_candidate" && paths[use.EntryID] == "/users")
			}
			if !nosql || !validation {
				t.Fatalf("missing NoSQL=%v validation=%v", nosql, validation)
			}
		})
	}
}

const mountServers = `import express from 'express';
import { exec } from 'node:child_process';
import { expressjwt } from 'express-jwt';
const signedIn = expressjwt({ secret: 'k', algorithms: ['HS256'] });
const show = (req, res) => { exec('cat ' + req.query.f, () => res.end()); };
const mark = (req, res, next) => next();
const app = express(), a = express.Router(), b = express.Router(), c = express.Router();
`

// TestMounts holds the path of a route behind its mounts. The invented framework makes
// its routers with new Site() and gives the same paths. A third provider makes them with a
// function of a package that the scanner has no code for, Router() and App(), as packages
// that copy the router of Express do.
func TestMounts(t *testing.T) {
	const child = "import { exec } from 'node:child_process';\n"
	for _, tt := range []struct {
		name, source string
		files        map[string]string // written for express.Router(), as are the sources
		want         string
	}{
		{"same file", "a.get('/b', show); app.use('/a', a);", nil, "GET /a/b"},
		{"mounted before its routes", "app.use('/a', a); a.get('/b', show);", nil, "GET /a/b"},
		{"nested", "c.get('/c', show); b.use('/b', c); a.use('/a', b); app.use('/', a);", nil, "GET /a/b/c"},
		{"two mounts", "a.get('/b', show); app.use('/1', a); app.use('/2', a);", nil, "GET /1/b, GET /2/b"},
		{"list of paths", "a.get('/b', show); app.use(['/1', '/2'], a);", nil, "GET /1/b, GET /2/b"},
		{"path from a constant", "const V = '/v1'; a.get('/b', show); app.use(`${V}/a`, a);", nil, "GET /v1/a/b"},
		{"without a path, below one", "b.get('/b', show); a.use(b); app.use('/a', a);", nil, "GET /a/b"},
		{"behind middleware", "a.get('/b', show); app.use('/a', mark, a);", nil, "GET /a/b"},
		{"table of routers", "a.get('/x', show); b.get('/x', show); [{ path: '/a', r: a }, { path: '/b', r: b }].forEach((m) => app.use(m.path, m.r));", nil, "GET /a/x, GET /b/x"},
		{"what a method of it returns", "a.get('/b', show); app.use('/a', a.routes());", nil, "GET /a/b"},
		{"a function around it", "import mount from 'mounting'; a.get('/b', show); app.use(mount('/a', a));", nil, "GET /a/b"},
		{"mounted nowhere", "a.get('/b', show);", nil, "GET /b"},
		{"root of a router", "a.get('/', show); app.use('/a', a);", nil, "GET /a"},
		{"another file", "import r from './r.js'; app.use('/a', r);",
			map[string]string{"r.js": "import express from 'express';" + child + "const r = express.Router(); r.get('/b', (req, res) => { exec(req.query.f); }); export default r;"}, "GET /a/b"},
		{"a named export of another file", "import { users } from './r.js'; app.use('/a', users);",
			map[string]string{"r.js": "import express from 'express';" + child + "export const users = express.Router(); users.get('/b', (req, res) => { exec(req.query.f); });"}, "GET /a/b"},
		{"a file that only mounts", "const mount = require('./mount.js'); a.get('/b', show); mount(app, a);",
			map[string]string{"mount.js": "module.exports = (server, r) => { server.use('/a', r); };"}, "GET /a/b"},
		{"a function that returns it", "function make() { const r = express.Router(); r.get('/b', show); return r; } app.use('/a', make());", nil, "GET /a/b"},
		{"a circle", "a.get('/b', show); a.use('/x', a); ", nil, "GET /b"},
	} {
		for _, server := range []string{"express", "invented", "factory"} {
			if server != "express" && tt.name == "a file that only mounts" {
				continue // only an application of Express is followed into a function
			}
			t.Run(tt.name+"/"+server, func(t *testing.T) {
				files := map[string]string{"server.js": mountServers + tt.source + "\n"}
				for name, text := range tt.files {
					files[name] = text
				}
				switch server {
				case "invented":
					for name, text := range files {
						text = strings.ReplaceAll(text, "import express from 'express';", "import { Site } from 'invented';")
						files[name] = strings.ReplaceAll(strings.ReplaceAll(text, "express.Router()", "new Site()"), "express()", "new Site()")
					}
				case "factory":
					for name, text := range files {
						text = strings.ReplaceAll(text, "import express from 'express';", "import { App, Router } from 'routing';")
						files[name] = strings.ReplaceAll(strings.ReplaceAll(text, "express.Router()", "Router()"), "express()", "App()")
					}
				}
				report := scanSources(t, files)
				if got := commandRecords(report); got != tt.want {
					t.Errorf("records %q, want %q", got, tt.want)
				}
				if gapKind(report.Gaps, "router_mount_limit") != (tt.name == "a circle") {
					t.Errorf("gaps %s", gapKinds(report.Gaps))
				}
				ids := map[string]bool{}
				for _, e := range report.Entries {
					if ids[e.ID] {
						t.Errorf("%s: the ID is used twice", e.Name)
					}
					ids[e.ID] = true
					// A router that a function makes is not followed as one of Express.
					if e.HTTP.Method == "GET" && e.HTTP.Framework == generalFramework != (server != "express" || tt.name == "a function that returns it") {
						t.Errorf("%s: framework %s", e.Name, e.HTTP.Framework)
					}
				}
			})
		}
	}
}

// TestMountPrefix reads the prefix that a router gets when it is made, and says when one
// is not read.
func TestMountPrefix(t *testing.T) {
	const invented = "import { Site } from 'invented'; import { exec } from 'node:child_process'; const show = (x) => { exec(x.query.f); }; const top = new Site(); "
	for _, tt := range []struct {
		source, want string
		open         bool
	}{
		{"const r = new Site({ prefix: '/a' }); r.get('/b', show);", "GET /a/b", false},
		{"const r = new Site({ prefix: '/a' }); r.get('/b', show); top.use('/v1', r);", "GET /v1/a/b", false},
		{"const r = new Site({ prefix: process.env.P }); r.get('/b', show);", "GET /b", true},
		{"const r = new Site(); r.get('/b', show); top.use(process.env.P, r);", "GET /b", true},
	} {
		report := scanSources(t, map[string]string{"server.js": invented + tt.source + "\n"})
		if got := commandRecords(report); got != tt.want || gapKind(report.Entries[0].Gaps, "dynamic_path") != tt.open {
			t.Errorf("%s: records %q, gaps %s", tt.source, got, gapKinds(report.Entries[0].Gaps))
		}
	}
}

// TestMountThatIsNone holds calls beside a path that mount nothing.
func TestMountThatIsNone(t *testing.T) {
	for _, source := range []string{
		"a.get('/b', show); console.log(a); console.log('/x', mark);",
		"a.get('/b', show); cache.set('name', a);",
		"a.get('/b', show); import axios from 'axios'; const api = axios.create(); api.post('/x', { f: 1 }); app.use('/y', api);",
		"a.get('/b', show); app.use('/x', b);",
	} {
		if got := commandRecords(scanSources(t, map[string]string{"server.js": mountServers + source + "\n"})); got != "GET /b" {
			t.Errorf("%s: records %q, want GET /b", source, got)
		}
	}
}

// TestMountLogin holds which login in a mounting call counts: one that stands before a
// router of another file, for the routes of that call only. Any other login of the
// innermost mount perhaps runs: the access is unresolved, also one behind a spread or a call
// that is not read. A login in an outer mount is not credited.
func TestMountLogin(t *testing.T) {
	for source, want := range map[string]string{
		"app.use('/1', signedIn, r); app.use('/2', r);":                                   "GET /1/b required, GET /2/b none",
		"app.use('/1', r, signedIn);":                                                     "GET /1/b unresolved",
		"app.use('/1', [signedIn, r]);":                                                   "GET /1/b unresolved",
		"app.use('/1', mark, r);":                                                         "GET /1/b none",
		"app.use('/1', c); c.use('/2', signedIn, r); c.use('/3', r);":                     "GET /1/2/b required, GET /1/3/b none",
		"app.use('/1', signedIn, c); app.use('/1', r);":                                   "GET /1/b none",
		"app.use('/1', r); app.use(signedIn);":                                            "GET /1/b none",
		"app.use('/1', signedIn); app.use('/2', r);":                                      "GET /2/b none",
		"app.use('/1', signedIn, c); c.use('/2', r);":                                     "GET /1/2/b none",     // an outer mount
		"app.use('/1', signedIn, a);":                                                     "GET /1/b unresolved", // a router of the same file
		"function add(s) { s.use('/1', signedIn, r); } add(app);":                         "GET /1/b unresolved", // in a function that gets it
		"function list() { return [r]; } app.use('/1', ...list(), signedIn, r);":          "GET /1/b unresolved", // a part before it is not read
		"function list() { return [r]; } app.use('/1', list(), signedIn, r);":             "GET /1/b unresolved",
		"function list() { return [r]; } app.use('/1', [list(), signedIn], r);":           "GET /1/b unresolved",
		"app.use('/1', [signedIn, mark], r);":                                             "GET /1/b required",
		"function list() { return [mark]; } app.use('/1', signedIn, ...list(), r);":       "GET /1/b required",
		"app.use('/1', expressjwt({ secret: 'k', algorithms: ['HS256'] }), signedIn, r);": "GET /1/b required",
	} {
		files := map[string]string{
			"server.js": "import r from './r.js';\n" + mountServers + source + "\n",
			"r.js":      "import express from 'express';\nconst r = express.Router(); r.get('/b', (req, res) => res.end()); export default r;\n",
		}
		if strings.Contains(source, "signedIn, a)") {
			files = map[string]string{"server.js": mountServers + "a.get('/b', show); " + source + "\n"}
		}
		report := scanSources(t, files)
		var got []string
		for _, e := range report.Entries {
			if e.HTTP.Method == "GET" {
				access := "none"
				if e.Access != nil {
					access = e.Access.Authentication
				}
				if access == analysis.AccessUnresolved && !gapKind(e.Access.Gaps, uncertainGuard) {
					access += " without " + uncertainGuard
				}
				got = append(got, e.Name+" "+access)
			}
		}
		sort.Strings(got)
		if text := strings.Join(got, ", "); text != want {
			t.Errorf("%s: %s, want %s", source, text, want)
		}
	}
}

// TestMountsThatGrow ends in a short time: each router is mounted twice on the one
// before it, or on every other one.
func TestMountsThatGrow(t *testing.T) {
	skipUnderRace(t)
	var line, mesh strings.Builder
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&line, "const r%d = express.Router(); ", i)
	}
	mesh.WriteString(line.String())
	for i := 0; i < 29; i++ {
		fmt.Fprintf(&line, "r%d.use('/a', r%d); r%d.use('/b', r%d); ", i, i+1, i, i+1)
	}
	for i := 0; i < 12; i++ {
		for j := 0; j < 12; j++ {
			fmt.Fprintf(&mesh, "r%d.use('/%d', r%d); ", i, j, j)
		}
	}
	for name, source := range map[string]string{"line": line.String() + "app.use('/p', r0); r29.get('/x', show);", "mesh": mesh.String() + "app.use('/p', r0); r1.get('/x', show);"} {
		start := time.Now()
		report := scanSources(t, map[string]string{"server.js": mountServers + source + "\n"})
		if took := time.Since(start); took > 20*time.Second {
			t.Errorf("%s: took %s", name, took)
		}
		if !gapKind(report.Gaps, "router_mount_limit") || gapKind(report.Gaps, "dynamic_path") {
			t.Errorf("%s: gaps %.200s", name, gapKinds(report.Gaps))
		}
		if notes := strings.Count(gapKinds(report.Gaps), "router_mount_limit"); notes != 1 { // one for the file, with a count
			t.Errorf("%s: %d notes of the limit", name, notes)
		}
		if !strings.Contains(entryNames(report), "GET /") {
			t.Errorf("%s: the route is lost", name)
		}
	}
}
