package langjs

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/report"
)

type configurationWant struct {
	file   string
	line   int
	check  string
	value  string
	entry  string
	access string // authentication of the mount, as joined evidence ("" for a cookie setting)
	reach  string // setting scope kind and qualifier, and the members of a group
}

// TestExpressConfiguration covers D-9: a serve-index mount (with and without an
// authentication middleware before it), express.static alone, and session
// cookie options that are false in the literal, through a variable, or true.
// It also covers the reach of each setting: a router mounted twice and a path
// that is not a literal are unknown; a listing at a path in a router mounted
// twice is a group of both entries, sorted; a prefix that cannot be saved as
// one short label is unknown with a gap. Every report is saved as the scanner
// saves it and read back by the scanner's reader with the same scopes.
func TestExpressConfiguration(t *testing.T) {
	for _, tt := range []struct {
		name string
		dir  string
		want []configurationWant
		gaps int // setting_scope_unrecorded gaps
	}{
		{"primary", "configuration-express/primary", []configurationWant{
			{"server.ts", 8, analysis.CheckSessionCookieScript, "false", "USE /variable", "", "group /variable"},
			{"server.ts", 8, analysis.CheckSessionCookieTransport, "false", "USE /variable", "", "group /variable"},
			{"server.ts", 11, analysis.CheckDirectoryListing, "serve-index", "USE /public-files", analysis.AccessNone, "entry"},
			{"server.ts", 12, analysis.CheckDirectoryListing, "serve-index", "USE /private-files", analysis.AccessRequired, "entry"},
			{"server.ts", 14, analysis.CheckSessionCookieScript, "false", "USE /literal", "", "group /literal"},
			{"server.ts", 14, analysis.CheckSessionCookieTransport, "false", "USE /literal", "", "group /literal"},
		}, 0},
		{"transfer", "configuration-express/transfer", []configurationWant{
			{"index.js", 7, analysis.CheckSessionCookieScript, "false", "USE /", "", "application"},
			{"index.js", 10, analysis.CheckDirectoryListing, "serve-index", "USE /browse", analysis.AccessRequired, "entry"},
		}, 0},
		{"router mounted twice", "configuration-express/twice", []configurationWant{
			{"server.js", 6, analysis.CheckSessionCookieScript, "false", "USE /", "", "unknown"},
		}, 0},
		{"path not a literal", "configuration-express/variable", []configurationWant{
			{"server.js", 6, analysis.CheckSessionCookieScript, "false", "USE /", "", "unknown"},
		}, 0},
		{"listing in a router mounted twice", "configuration-express/listing", []configurationWant{
			{"server.js", 6, analysis.CheckDirectoryListing, "serve-index", "USE /b/list", analysis.AccessNone, "group [USE /b/list USE /a/list]"},
		}, 0},
		{"prefix that cannot be saved", "configuration-express/long", []configurationWant{
			{"server.js", 5, analysis.CheckSessionCookieScript, "false", "USE /" + strings.Repeat("a", 130), "", "unknown"},
		}, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r, err := Analyze(filepath.Join("testdata", tt.dir), "")
			if err != nil {
				t.Fatal(err)
			}
			var got []configurationWant
			for _, u := range r.Uses {
				if u.Kind != analysis.ConfigurationKind {
					continue
				}
				f := u.Configuration
				if f == nil {
					t.Fatal("configuration use without facts")
				}
				if u.Components == nil || u.Components.Failure != "" {
					t.Fatalf("no component selection: %+v", u.Components)
				}
				if u.Completeness == nil || len(u.Completeness.Evidence["setting"]) == 0 || len(u.Completeness.Evidence["scope"]) == 0 {
					t.Fatalf("configuration use at line %d lacks setting or scope evidence", u.Sink.Span.StartLine)
				}
				entry, access := "", ""
				for _, e := range r.Entries {
					if e.ID == u.EntryID {
						entry = e.Name
					}
				}
				for _, j := range f.Joined {
					if j.Kind == "mount_access" {
						access = "none"
						if containsText(j.ModelText, "authentication: required") {
							access = analysis.AccessRequired
						}
					}
				}
				reach := ""
				if s := u.SettingScope; s != nil {
					reach = strings.TrimSpace(s.Kind + " " + s.Qualifier)
					if s.Kind == analysis.SettingGroup && len(s.EntryIDs) > 0 {
						if !slices.IsSorted(s.EntryIDs) {
							t.Errorf("group members are not sorted: %q", s.EntryIDs)
						}
						var names []string
						for _, id := range s.EntryIDs {
							names = append(names, entryName(r, id))
						}
						reach += " [" + strings.Join(names, " ") + "]"
					}
				}
				got = append(got, configurationWant{u.Sink.Span.File, u.Sink.Span.StartLine, f.Check, f.Value, entry, access, reach})
			}
			sort.Slice(got, func(i, j int) bool {
				if got[i].line != got[j].line {
					return got[i].line < got[j].line
				}
				return got[i].check < got[j].check
			})
			want := append([]configurationWant{}, tt.want...)
			sort.Slice(want, func(i, j int) bool {
				if want[i].line != want[j].line {
					return want[i].line < want[j].line
				}
				return want[i].check < want[j].check
			})
			if len(got) != len(want) {
				t.Fatalf("recorded %d configuration candidates, want %d: %+v", len(got), len(want), got)
			}
			for i := range got {
				if got[i] != want[i] {
					t.Errorf("candidate %d = %+v, want %+v", i, got[i], want[i])
				}
			}
			gaps := 0
			for _, g := range r.Gaps {
				if g.Kind == "setting_scope_unrecorded" {
					gaps++
				}
			}
			if gaps != tt.gaps {
				t.Errorf("setting_scope_unrecorded gaps %d, want %d", gaps, tt.gaps)
			}
			// The report is saved as the scanner saves it and read back.
			report.Enrich(r)
			raw, err := json.Marshal(r)
			if err != nil {
				t.Fatal(err)
			}
			saved, err := analysis.ReadSaved(raw)
			if err != nil {
				t.Fatalf("the scanner's reader refuses the report: %v", err)
			}
			scopes := map[string]analysis.SettingScope{}
			for _, u := range r.Uses {
				if u.SettingScope != nil {
					scopes[u.ID] = *u.SettingScope
				}
			}
			read := 0
			for _, u := range saved.Uses {
				if want, ok := scopes[u.ID]; ok {
					read++
					if u.SettingScope == nil || u.SettingScope.Kind != want.Kind || u.SettingScope.Qualifier != want.Qualifier || !slices.Equal(u.SettingScope.EntryIDs, want.EntryIDs) {
						t.Errorf("%s reads back as %+v, want %+v", u.ID, u.SettingScope, want)
					}
				}
			}
			if read != len(scopes) || read != len(want) {
				t.Errorf("read back %d setting scopes of %d, want %d", read, len(scopes), len(want))
			}
		})
	}
}

// entryName is the name of the report's entry with the ID.
func entryName(r *analysis.AnalysisReport, id string) string {
	for _, e := range r.Entries {
		if e.ID == id {
			return e.Name
		}
	}
	return id
}
