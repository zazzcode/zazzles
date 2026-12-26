package cli

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	reportpkg "github.com/zazzcode/zazzles/scan/internal/report"
)

// renderedCapture is a saved capture of registrations with its page and its text output.
func renderedCapture(t *testing.T, file string) (r *analysis.AnalysisReport, page, text string) {
	t.Helper()
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if r, err = analysis.ReadSaved(raw); err != nil {
		t.Fatal(err)
	}
	p, err := reportpkg.PrepareSaved(r)
	if err != nil {
		t.Fatal(err)
	}
	var h, x bytes.Buffer
	if err := reportpkg.HTMLPrepared(&h, p, nil); err != nil {
		t.Fatal(err)
	}
	reportpkg.TextPrepared(&x, p)
	return r, h.String(), x.String()
}

func renderedCaptures(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("testdata/registrations/capture/*/findings.json")
	if err != nil || len(files) < 10 {
		t.Fatalf("captures %v: %v", files, err)
	}
	return files
}

// TestReportPartOrder: the parts stand in one order, with the
// registered functions inside the shared code part, and a registered function without a card
// has no row there.
func TestReportPartOrder(t *testing.T) {
	kinds := 0
	for _, file := range renderedCaptures(t) {
		r, page, _ := renderedCapture(t, file)
		at := -1
		for _, part := range []string{`<section class="part shared-code"`, `id="registered-functions"`, `<p class="divider" id="entry-findings">`, `<h2 id="server-entries">`, `Browser / client-side</h2>`} {
			next := strings.Index(page, part)
			if next < 0 && part == `id="registered-functions"` && len(r.SharedCode.Registrations) == 0 {
				continue
			}
			if next <= at {
				t.Errorf("%s: %s stands at %d, after %d", file, part, next, at)
			}
			at = next
		}
		if cards := strings.Count(page, `<div class="place" id=`); cards != len(r.SharedCode.Cards) {
			t.Errorf("%s: %d rows of shared code, %d cards saved", file, cards, len(r.SharedCode.Cards))
		}
		kinds += strings.Count(page, `<span class="source">Registered function</span>`)
	}
	if kinds == 0 {
		t.Error("no capture has a card of a registered function")
	}
}

// TestRouteOrderOfTwoHandlers scans a line with a handler on each side of a check. The check
// runs after the first one, and both are entries of the line: neither says "before".
func TestRouteOrderOfTwoHandlers(t *testing.T) {
	raw, _ := scanSharedCodeFiles(t, map[string]string{"app.js": `const express = require('express');
const { exec } = require('child_process');
function requireLogin(req, res, next) { if (!req.session.user) return res.status(401).end(); next(); }
const app = express();
app.get('/x', (req, res, next) => { exec('1 ' + req.query.a); next(); }, requireLogin, (req, res) => { exec('2 ' + req.query.a); res.send('1'); });
app.post('/y', requireLogin, (req, res) => { exec('4 ' + req.query.a); res.send('1'); });
`}, "command")
	file := filepath.Join(t.TempDir(), "findings.json")
	if err := os.WriteFile(file, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, out := renderedCapture(t, file)
	const recorded = "Recorded for this route: `requireLogin` (app.js:3), at app.js:%d%s"
	unknown := fmt.Sprintf(recorded, 5, "; whether it runs here is not established.")
	before := fmt.Sprintf(recorded, 6, ". Runs before the handler (read by the scan).")
	if strings.Count(out, unknown) != 2 || strings.Count(out, before) != 1 || strings.Count(out, "Runs before") != 1 {
		t.Errorf("want twice %q and once %q in:\n%s", unknown, before, out)
	}
}

// TestCaptureRoutesProvenOnly checks every capture: the record of an
// entry names the functions of the rows whose entry_ids hold it, each with its line, and no
// other. The rows are read here from the saved report, not through the view of the page.
func TestCaptureRoutesProvenOnly(t *testing.T) {
	line := regexp.MustCompile("(?m)^  Recorded for this (?:route|entry): (?:the result of )?`([^`]+)`(?: \\(([^)]*)\\))?")
	named := 0
	for _, file := range renderedCaptures(t) {
		r, page, text := renderedCapture(t, file)
		want := map[string]map[string]bool{}
		function := map[string]bool{}
		for _, e := range r.Entries {
			function[e.ID] = e.Kind == analysis.FunctionEntryKind
		}
		for _, g := range r.SharedCode.Registrations {
			for _, id := range g.EntryIDs {
				if function[id] {
					continue // the record of a function entry names none
				}
				if want[id] == nil {
					want[id] = map[string]bool{}
				}
				want[id][fmt.Sprintf("%s:%d", g.Definition.File, g.Definition.StartLine)] = true
			}
		}
		for _, e := range r.Entries {
			_, part, ok := strings.Cut(text, "\nentry "+e.ID+" ")
			if !ok {
				t.Fatalf("%s: the text has no entry %s", file, e.ID)
			}
			part, _, _ = strings.Cut(part, "\nentry ")
			got := map[string]bool{}
			for _, m := range line.FindAllStringSubmatch(part, -1) {
				at := m[2]
				if at == "" { // a function without a name holds its place in its label
					_, at, _ = strings.Cut(strings.TrimSuffix(m[1], ")"), "(no name) (")
				}
				got[at] = true
				named++
			}
			if !maps.Equal(got, want[e.ID]) {
				t.Errorf("%s: %s names %v, its rows are %v", file, e.Name, got, want[e.ID])
			}
			_, row, ok := strings.Cut(page, `data-entry-id="`+e.ID+`"`)
			row, _, _ = strings.Cut(row, `<details class="entry" id=`)
			if n, inText := strings.Count(row, `data-registered="entry"`), len(line.FindAllString(part, -1)); !ok || n != inText {
				t.Errorf("%s: the page names %d functions on %s, the text %d", file, n, e.Name, inText)
			}
		}
	}
	if named == 0 {
		t.Error("no capture names a function on an entry")
	}
}
