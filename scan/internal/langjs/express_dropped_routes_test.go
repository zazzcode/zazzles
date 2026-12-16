package langjs

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestExpressRegistrationForms holds each form of a registration that is read, and
// each that is not. One that is not read leaves a gap, never silence.
func TestExpressRegistrationForms(t *testing.T) {
	const path, loop = "dynamic_path", "dynamic_registration_unresolved"
	for _, tt := range []struct{ name, source, records, gap string }{
		{"options", "app.options('/a', readFirst);", "OPTIONS /a", ""},
		{"head", "app.head('/a', readFirst);", "HEAD /a", ""},
		{"both in a chain", "app.route('/a').options(readFirst).head(readFirst);", "HEAD /a, OPTIONS /a", ""},
		{"template string without a value", "app.get(`/a`, readFirst);", "GET /a", ""},
		{"every path", "app.get('*', readFirst);", "GET *", ""},
		{"comments around the arguments", "app.get(/* path */ '/a', readFirst /* note */);", "GET /a", ""},
		{"handler in parentheses", "app.get('/a', (readFirst));", "GET /a", ""},
		{"TypeScript: asserted handler", "app.get('/a', readFirst as any);", "GET /a", ""},
		{"behind use", "app.use(mark).get('/a', readFirst);", "GET /a", ""},
		{"behind a registration", "app.get('/a', readFirst).post('/b', readSecond);", "GET /a, POST /b", ""},
		{"chain behind use", "app.use(mark).route('/a').get(readFirst).put(readSecond);", "GET /a, PUT /a", ""},

		{"path from a name", "app.get(PATH, readFirst);", "", path},
		{"path from a regular expression", "app.get(/^\\/a/, readFirst);", "", path},
		{"template string with a value", "app.get(`/a/${NAME}`, readFirst);", "", path},
		{"path without a slash", "app.get('a', readFirst);", "", path},
		{"path from a name behind use", "app.use(mark).get(PATH, readFirst);", "", path},
		{"forEach", "ROUTES.forEach((r) => app.get(r.path, r.handler));", "", loop},
		{"verb from a value", "ROUTES.forEach((r) => app[r.method](r.path, r.handler));", "", loop},
		{"counting loop", "for (let i = 0; i < 2; i++) { app.get(PATHS[i], HANDLERS[i]); }", "", loop},
		{"middleware from a loop", "for (const m of LIST) app.use(m);", "", loop},

		{"a setting", "const title = app.get('title');", "", ""},
		{"a call on a setting", "app.get('cache').get('a', readFirst);", "", ""},
		{"middleware", "app.use(mark);", "", ""},
		{"middleware in a callback", "connect().then(() => app.use(mark));", "", ""},
		{"another object", "client.get(PATH, readFirst); client.use(mark).get(PATH, readFirst);", "", ""},
		{"shadowed receiver", "function f(app) { app.get(PATH, readFirst); }", "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			file := "server.js"
			if strings.HasPrefix(tt.name, "TypeScript") {
				file = "server.ts"
			}
			src := chainHeader + tt.source + "\n"
			report := scanSources(t, map[string]string{file: src})
			if got := commandRecords(report); got != tt.records {
				t.Errorf("records %q, want %q", got, tt.records)
			}
			for _, kind := range []string{path, loop} {
				want := 0
				if kind == tt.gap {
					want = 1
				}
				if got := reportGaps(report, src, kind); len(got) != want {
					t.Errorf("gaps %s at %q, want %d", kind, got, want)
				}
			}
		})
	}
}

// TestExpressHandlerThatIsNotRead keeps the entry when the path is known.
func TestExpressHandlerThatIsNotRead(t *testing.T) {
	for _, handler := range []string{"on ? readFirst : readSecond", "...HANDLERS", "HANDLERS[0]"} {
		report := scanSources(t, map[string]string{"server.js": chainHeader + "app.get('/a', " + handler + ");\n"})
		if len(report.Entries) != 1 || report.Entries[0].Name != "GET /a" || !gapKind(report.Entries[0].Gaps, "unresolved_handler") {
			t.Errorf("%s: entries %q, want GET /a with an unresolved handler", handler, entryNames(report))
		}
	}
}

// TestExpressGuardsOfAChainedRegistration credits what runs before the
// registration in the same statement, and nothing after it.
func TestExpressGuardsOfAChainedRegistration(t *testing.T) {
	for source, required := range map[string]bool{
		"app.use(signedIn).get('/a', readFirst);":                      true,
		"app.use(mark).use(signedIn).get('/a', readFirst);":            true,
		"app.use(mark).use(signedIn); app.get('/a', readFirst);":       true,
		"app.use(signedIn).route('/a').get(readFirst);":                true,
		"app.get('/a', readFirst).use(signedIn);":                      false,
		"app.use(mark).get('/a', readFirst).use(signedIn);":            false,
		"app.use(`/a`, signedIn); app.get('/a', readFirst);":           true,
		"app.use(`/admin`, signedIn); app.get('/a', readFirst);":       false,
		"app.use('/b', () => app.use(signedIn)).get('/a', readFirst);": false,
	} {
		report := scanSources(t, map[string]string{"server.js": chainHeader + source + "\n"})
		for _, e := range report.Entries {
			if e.Name != "GET /a" {
				continue
			}
			if got := e.Access != nil && e.Access.Authentication == analysis.AccessRequired; got != required {
				t.Errorf("%s: login required %t, want %t", source, got, required)
			}
		}
	}
}

// TestExpressGapOfAMountedFileIsReportedOnce reads the file as a selected one and
// through the two mounts.
func TestExpressGapOfAMountedFileIsReportedOnce(t *testing.T) {
	module := strings.Replace(chainHeader, "const app = express();\n", "", 1) + "const r = express.Router();\nr.get(PATH, readFirst);\nexport default r;\n"
	report := scanSources(t, map[string]string{
		"server.js":  "import express from 'express';\nimport parcels from './parcels.js';\nconst app = express();\napp.use('/v1', parcels);\napp.use('/v2', parcels);\n",
		"parcels.js": module,
	})
	if got := reportGaps(report, module, "dynamic_path"); len(got) != 1 || got[0] != "r.get(PATH, readFirst)" {
		t.Errorf("gaps at %q", got)
	}
}
