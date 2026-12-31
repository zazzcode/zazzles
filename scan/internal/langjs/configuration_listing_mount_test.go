package langjs

import (
	"encoding/json"
	"slices"
	"sort"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/report"
)

// TestExpressMiddlewareOnlyRouterMounts checks that middleware-only Express
// routers (such as serve-index listings or express-session without ordinary
// routes) retain their mount prefixes, record SettingUnknown without
// setting_scope_unrecorded when a mount prefix is open, cut, or unread, and
// preserve findHandovers detection for unread wrappers inside .use(...).
func TestExpressMiddlewareOnlyRouterMounts(t *testing.T) {
	type wantConfig struct {
		check     string
		reachKind string
		qualifier string
		members   []string // sorted entry names when reachKind == SettingGroup with EntryIDs
	}

	tests := []struct {
		name             string
		files            map[string]string
		want             []wantConfig
		forbidEntryNames []string
		wantPrefixUnread bool
	}{
		{
			name: "listing-only router mounted twice",
			files: map[string]string{
				"server.js": `
const express = require('express')
const serveIndex = require('serve-index')
const app = express()
const files = express.Router()
files.use('/list', serveIndex('ftp'))
app.use('/a', files)
app.use('/b', files)
`,
			},
			want: []wantConfig{{
				check:     analysis.CheckDirectoryListing,
				reachKind: analysis.SettingGroup,
				members:   []string{"USE /a/list", "USE /b/list"},
			}},
			forbidEntryNames: []string{"USE /list"},
		},
		{
			name: "listing-only router mounted once",
			files: map[string]string{
				"server.js": `
const express = require('express')
const serveIndex = require('serve-index')
const app = express()
const files = express.Router()
files.use('/list', serveIndex('ftp'))
app.use('/a', files)
`,
			},
			want: []wantConfig{{
				check:     analysis.CheckDirectoryListing,
				reachKind: analysis.SettingEntry,
			}},
			forbidEntryNames: []string{"USE /list"},
		},
		{
			name: "cross-file listing-only router mounted twice",
			files: map[string]string{
				"files.js": `
const express = require('express')
const serveIndex = require('serve-index')
const files = express.Router()
files.use('/list', serveIndex('ftp'))
module.exports = files
`,
				"server.js": `
const express = require('express')
const files = require('./files')
const app = express()
app.use('/a', files)
app.use('/b', files)
`,
			},
			want: []wantConfig{{
				check:     analysis.CheckDirectoryListing,
				reachKind: analysis.SettingGroup,
				members:   []string{"USE /a/list", "USE /b/list"},
			}},
			forbidEntryNames: []string{"USE /list"},
		},
		{
			name: "listing-only router with dynamic mount prefix",
			files: map[string]string{
				"server.js": `
const express = require('express')
const serveIndex = require('serve-index')
const app = express()
const files = express.Router()
files.use('/list', serveIndex('ftp'))
app.use(process.env.MOUNT_PREFIX, files)
`,
			},
			want: []wantConfig{{
				check:     analysis.CheckDirectoryListing,
				reachKind: analysis.SettingUnknown,
			}},
		},
		{
			name: "listing-only router with unread handover",
			files: map[string]string{
				"server.js": `
import express from 'express'
import serveIndex from 'serve-index'
import attach from 'mounting'
const app = express()
const files = express.Router()
files.use('/list', serveIndex('ftp'))
attach(app, files)
`,
			},
			want: []wantConfig{{
				check:     analysis.CheckDirectoryListing,
				reachKind: analysis.SettingUnknown,
			}},
			wantPrefixUnread: true,
		},
		{
			name: "listing-only router with cyclic mount cut",
			files: map[string]string{
				"server.js": `
const express = require('express')
const serveIndex = require('serve-index')
const app = express()
const files = express.Router()
files.use('/list', serveIndex('ftp'))
files.use('/loop', files)
app.use('/a', files)
`,
			},
			want: []wantConfig{{
				check:     analysis.CheckDirectoryListing,
				reachKind: analysis.SettingUnknown,
			}},
		},
		{
			name: "pathless listing-only router mounted twice",
			files: map[string]string{
				"server.js": `
const express = require('express')
const serveIndex = require('serve-index')
const app = express()
const files = express.Router()
files.use(serveIndex('ftp'))
app.use('/a', files)
app.use('/b', files)
`,
			},
			want: []wantConfig{{
				check:     analysis.CheckDirectoryListing,
				reachKind: analysis.SettingUnknown,
			}},
		},
		{
			name: "pathless session-only router mounted once",
			files: map[string]string{
				"server.js": `
const express = require('express')
const session = require('express-session')
const app = express()
const shared = express.Router()
shared.use(session({ secret: 's', cookie: { httpOnly: false } }))
app.use('/a', shared)
`,
			},
			want: []wantConfig{{
				check:     analysis.CheckSessionCookieScript,
				reachKind: analysis.SettingGroup,
				qualifier: "/a",
			}},
		},
		{
			name: "pathless session-only router mounted twice",
			files: map[string]string{
				"server.js": `
const express = require('express')
const session = require('express-session')
const app = express()
const shared = express.Router()
shared.use(session({ secret: 's', cookie: { httpOnly: false } }))
app.use('/a', shared)
app.use('/b', shared)
`,
			},
			want: []wantConfig{{
				check:     analysis.CheckSessionCookieScript,
				reachKind: analysis.SettingUnknown,
			}},
		},
		{
			name: "pathless session-only router with unread handover",
			files: map[string]string{
				"server.js": `
import express from 'express'
import session from 'express-session'
import attach from 'mounting'
const app = express()
const shared = express.Router()
shared.use(session({ secret: 's', cookie: { httpOnly: false } }))
attach(app, shared)
`,
			},
			want: []wantConfig{{
				check:     analysis.CheckSessionCookieScript,
				reachKind: analysis.SettingUnknown,
			}},
		},
		{
			name: "control: unread wrapper inside app.use still detected by findHandovers",
			files: map[string]string{
				"server.js": `
import express from 'express'
import serveIndex from 'serve-index'
import wrap from 'wrapping'
const app = express()
const files = express.Router()
files.use('/list', serveIndex('ftp'))
app.use('/a', wrap(files))
`,
			},
			want: []wantConfig{{
				check:     analysis.CheckDirectoryListing,
				reachKind: analysis.SettingUnknown,
			}},
			wantPrefixUnread: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := scanSources(t, tt.files)

			for _, forbidden := range tt.forbidEntryNames {
				for _, e := range r.Entries {
					if e.Name == forbidden {
						t.Errorf("unexpected unprefixed entry %q in report entries", forbidden)
					}
				}
			}

			if tt.wantPrefixUnread {
				foundUnread := false
				for _, e := range r.Entries {
					if e.HTTP != nil && e.HTTP.PrefixUnread != nil {
						foundUnread = true
					}
				}
				if !foundUnread {
					t.Errorf("expected HTTP entry with PrefixUnread != nil, got none (entries=%d)", len(r.Entries))
				}
			}

			var got []analysis.CandidateUse
			for _, u := range r.Uses {
				if u.Kind == analysis.ConfigurationKind {
					got = append(got, u)
				}
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %d configuration candidates, want %d", len(got), len(tt.want))
			}

			for i, w := range tt.want {
				u := got[i]
				if u.Configuration == nil || u.Configuration.Check != w.check {
					t.Errorf("candidate %d check = %+v, want %q", i, u.Configuration, w.check)
				}
				if u.SettingScope == nil {
					t.Fatalf("candidate %d has nil SettingScope", i)
				}
				if u.SettingScope.Kind != w.reachKind {
					t.Errorf("candidate %d SettingScope.Kind = %q, want %q (scope=%+v, entry=%q)",
						i, u.SettingScope.Kind, w.reachKind, *u.SettingScope, entryName(r, u.EntryID))
				}
				if u.SettingScope.Qualifier != w.qualifier {
					t.Errorf("candidate %d SettingScope.Qualifier = %q, want %q",
						i, u.SettingScope.Qualifier, w.qualifier)
				}
				if len(w.members) > 0 {
					if !slices.IsSorted(u.SettingScope.EntryIDs) {
						t.Errorf("candidate %d group EntryIDs not sorted: %q", i, u.SettingScope.EntryIDs)
					}
					var names []string
					for _, id := range u.SettingScope.EntryIDs {
						names = append(names, entryName(r, id))
					}
					sort.Strings(names)
					wantMembers := slices.Clone(w.members)
					sort.Strings(wantMembers)
					if !slices.Equal(names, wantMembers) {
						t.Errorf("candidate %d group members = %v, want %v", i, names, wantMembers)
					}
				}
				if w.reachKind == analysis.SettingEntry && strings.HasSuffix(entryName(r, u.EntryID), " /list") {
					t.Errorf("candidate %d entry = %q, expected prefixed path", i, entryName(r, u.EntryID))
				}
			}

			for _, g := range r.Gaps {
				if g.Kind == "setting_scope_unrecorded" {
					t.Errorf("unexpected setting_scope_unrecorded gap: %+v", g)
				}
			}

			// Verify saved-report round-trip.
			report.Enrich(r)
			raw, err := json.Marshal(r)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := analysis.ReadSaved(raw); err != nil {
				t.Fatalf("ReadSaved failed: %v", err)
			}
		})
	}
}

// TestFindHandoversUnreadWrapperInsideUseControl ensures a router with a route
// wrapped in an unread call inside app.use('/a', wrap(r)) still reports
// PrefixUnread via findHandovers.
func TestFindHandoversUnreadWrapperInsideUseControl(t *testing.T) {
	r := scanSources(t, map[string]string{
		"server.js": `
import express from 'express'
import wrap from 'wrapping'
import { exec } from 'node:child_process'
const app = express()
const r = express.Router()
r.get('/b', (req, res) => { exec('cat ' + req.query.f); res.end() })
app.use('/a', wrap(r))
`,
	})
	found := false
	for _, e := range r.Entries {
		if e.Name == "GET /b" && e.HTTP != nil && e.HTTP.PrefixUnread != nil {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected GET /b entry with PrefixUnread != nil")
	}
}

// TestNonExpressPathScopedUseMountPropagation verifies that path-scoped
// .use('/...', ...) and .use(['/...', ...], ...) propagate mount prefixes on
// non-Express routers where receiverUsable is false, while non-slash .use(...)
// calls are not treated as path-scoped router mounts.
func TestNonExpressPathScopedUseMountPropagation(t *testing.T) {
	tests := []struct {
		name         string
		registration string
		wantPrefixes []string
		wantMounted  bool
	}{
		{
			name:         "slash literal path on non-Express router",
			registration: "files.use('/list', mw)",
			wantPrefixes: []string{"/a", "/b"},
			wantMounted:  true,
		},
		{
			name:         "slash path array on non-Express router",
			registration: "files.use(['/list', '/dir'], mw)",
			wantPrefixes: []string{"/a", "/b"},
			wantMounted:  true,
		},
		{
			name:         "non-slash first argument is not a path-scoped mount",
			registration: "files.use('utf8', mw)",
			wantPrefixes: nil,
			wantMounted:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			writeSource(t, root, "server.js", `
import { Site } from 'invented'
const mw = (req, res, next) => next()
const app = new Site()
const files = new Site()
`+tt.registration+`
app.use('/a', files)
app.use('/b', files)
`)
			ps, err := newParsers()
			if err != nil {
				t.Fatal(err)
			}
			set := &moduleSet{
				root:    root,
				parsers: ps,
				modules: map[string]*sourceModule{},
				allowed: map[string]bool{"server.js": true},
			}
			defer set.close()

			selected := []string{"server.js"}
			set.passReceivers(selected)
			set.findMounts(selected)

			m := set.modules["server.js"]
			if m == nil {
				t.Fatal("server.js module not loaded")
			}
			if m.receivers["files"] {
				t.Fatal("expected non-Express receiver 'files' to be absent from m.receivers")
			}
			var recv *sitter.Node
			walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
				if recv != nil {
					return
				}
				fn := unwrapTS(call.ChildByFieldName("function"))
				if fn == nil || textNode(fn.ChildByFieldName("property"), m.src) != "use" {
					return
				}
				if obj := registrationReceiver(m.src, fn.ChildByFieldName("object")); obj != nil && obj.Utf8Text(m.src) == "files" {
					recv = obj
				}
			})
			if recv == nil {
				t.Fatal("did not locate files.use(...) call")
			}
			places := set.placesOf(m, recv)
			var gotPrefixes []string
			mounted := false
			for _, p := range places {
				if len(p.mounts) > 0 {
					mounted = true
					gotPrefixes = append(gotPrefixes, p.prefix)
				}
			}
			if mounted != tt.wantMounted {
				t.Fatalf("mounted = %v, want %v (places=%+v)", mounted, tt.wantMounted, places)
			}
			sort.Strings(gotPrefixes)
			if !slices.Equal(gotPrefixes, tt.wantPrefixes) {
				t.Errorf("mount prefixes = %v, want %v", gotPrefixes, tt.wantPrefixes)
			}
		})
	}
}
