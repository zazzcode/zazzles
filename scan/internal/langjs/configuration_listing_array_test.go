package langjs

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestListingRouterMountArrays(t *testing.T) {
	const source = `
const express = require('express')
const serveIndex = require('serve-index')
const app = express()
const files = express.Router()
files.use('/list', serveIndex('ftp'))
`
	for _, tc := range []struct {
		name, array, kind string
		members           []string
	}{
		{"unresolved path", `[process.env.MOUNT_PREFIX]`, analysis.SettingUnknown, nil},
		{"pattern only", `[/^\/files/]`, analysis.SettingUnknown, nil},
		{"partly known", `['/a', process.env.MOUNT_PREFIX]`, analysis.SettingUnknown, nil},
		{"known paths", `['/a', '/b']`, analysis.SettingGroup, []string{"USE /a/list", "USE /b/list"}},
		{"middleware only", `[(req, res, next) => next(), (req, res, next) => next()]`, analysis.SettingEntry, []string{"USE /list"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := scanSources(t, map[string]string{"server.js": source + "app.use(" + tc.array + ", files)"})
			var scope *analysis.SettingScope
			for _, u := range r.Uses {
				if u.Configuration == nil || u.Configuration.Check != analysis.CheckDirectoryListing {
					continue
				}
				if scope != nil || u.SettingScope == nil {
					t.Fatal("expected exactly one listing with a recorded scope")
				}
				scope = u.SettingScope
			}
			if scope == nil || scope.Kind != tc.kind {
				t.Fatalf("listing scope = %+v, want %s", scope, tc.kind)
			}
			var members []string
			for _, id := range scope.EntryIDs {
				members = append(members, entryName(r, id))
			}
			slices.Sort(members)
			if !slices.Equal(members, tc.members) {
				t.Errorf("members = %q, want %q", members, tc.members)
			}
			for _, gap := range r.Gaps {
				if gap.Kind == "setting_scope_unrecorded" {
					t.Errorf("unexpected scope gap: %+v", gap)
				}
			}
		})
	}
}
