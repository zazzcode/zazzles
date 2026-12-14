package cli

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const focusParseSentinel = "broken-registration.js"

func TestFocusedRescanRecordsGitStateFromAcquiredBytes(t *testing.T) {
	root, git := targetTestRepository(t)
	const excluded = "const express = require('express'); const app = express(); app.get('/other', (req, res) => res.send('old'));\n"
	const selected = "const express = require('express'); const app = express(); app.get('/focus', (req, res) => res.send('focus'));\n"
	fixture := filepath.Join(root, "fixture.js")
	targetTestWrite(t, fixture, excluded)
	targetTestWrite(t, filepath.Join(root, "entry.js"), selected)
	targetTestGit(t, root, git, "add", "fixture.js", "entry.js")
	targetTestGit(t, root, git, "commit", "--quiet", "-m", "Synthetic routes in separate files")

	scan := func(t *testing.T, want, fixtureSource string) analysis.RunManifest {
		t.Helper()
		manifest, report := focusedTestRun(t, root, "--entry", "entry.js", "--route", "/focus")
		if len(report.Entries) != 1 || report.Entries[0].HTTP == nil || report.Entries[0].HTTP.Path != "/focus" {
			t.Fatal("focused fixture did not select exactly the expected route")
		}
		if manifest.Target.Worktree != want || !slices.Contains(manifest.Limits, "entry_inventory_unrecorded") {
			t.Errorf("focused worktree=%q limits=%v, want %q and limited registration inventory",
				manifest.Target.Worktree, manifest.Limits, want)
		}
		if !slices.ContainsFunc(manifest.Scope.Applied.Exclusions, func(exclusion analysis.InputExclusion) bool {
			return exclusion.Path != nil && *exclusion.Path == "fixture.js" &&
				exclusion.Stage == "registration" && exclusion.Reason == "entry_not_selected"
		}) {
			t.Error("other registration file was not excluded")
		}
		for _, file := range []struct{ path, source string }{{"fixture.js", fixtureSource}, {"entry.js", selected}} {
			digest := fmt.Sprintf("%x", sha256.Sum256([]byte(file.source)))
			if !slices.ContainsFunc(manifest.Target.Inputs, func(input analysis.InputObservation) bool {
				return input.Path == file.path && input.State == "read" && input.SHA256 != nil && *input.SHA256 == digest
			}) {
				t.Errorf("receipt lacks the acquired bytes of %s", file.path)
			}
		}
		return manifest
	}

	scan(t, "clean", excluded)
	dirty := strings.Replace(excluded, "'old'", "'new'", 1)
	targetTestWrite(t, fixture, dirty)
	scan(t, "dirty", dirty)

	targetTestWrite(t, fixture, excluded)
	targetTestWrite(t, filepath.Join(root, "independent.py"), "fixture = 'independent'\n")
	targetTestGit(t, root, git, "add", "independent.py")
	targetTestGit(t, root, git, "commit", "--quiet", "-m", "Synthetic independent Python file")
	unread := scan(t, "unknown", excluded)
	if !slices.Contains(unread.Limits, "worktree_unrecorded") ||
		!slices.ContainsFunc(unread.Scope.Applied.Exclusions, func(exclusion analysis.InputExclusion) bool {
			return exclusion.Path != nil && *exclusion.Path == "independent.py" &&
				exclusion.Stage == "runner" && exclusion.Reason == "runner_not_selected"
		}) || slices.ContainsFunc(unread.Target.Inputs, func(input analysis.InputObservation) bool {
		return input.Path == "independent.py" && input.State == "read"
	}) {
		t.Fatal("tracked bytes from the excluded Python runner must remain unobserved")
	}
}

func TestFocusedRescanKeepsSelectedEvidence(t *testing.T) {
	for _, tc := range []struct {
		fixture, edit string
		files         []string
		selector      analysis.EntrySelector
	}{
		{"string-flow", "handler.ts", []string{"server.ts", "handler.ts"},
			analysis.EntrySelector{Kind: "http", Method: "POST", Path: "/login", RegistrationFile: "server.ts"}},
		{"javascript/graphql", "resolvers.js", []string{"server.js", "resolvers.js", "schema.graphql", "package.json"},
			analysis.EntrySelector{Kind: "graphql", Type: "Query", Field: "raw", RegistrationFile: "server.js"}},
		{"typescript/grpc", "handlers.ts", []string{"server.ts", "handlers.ts", "search.proto", "package.json"},
			analysis.EntrySelector{Kind: "grpc", Service: "fixtures.search.SearchService", Method: "Raw", RegistrationFile: "server.ts"}},
		{"javascript/browser-events", "", []string{"events.js"},
			analysis.EntrySelector{Kind: "browser", Category: "event", Name: "input on input", Event: "input", RegistrationFile: "events.js"}},
	} {
		t.Run(tc.selector.Kind, func(t *testing.T) {
			root := t.TempDir()
			for _, name := range tc.files {
				source := readRescanFile(t, filepath.Join("..", "internal", "langjs", "testdata", tc.fixture, name))
				writeCoverageFixture(t, root, name, source)
			}
			writeCoverageFixture(t, root, focusParseSentinel, "const broken = )")
			writeCoverageFixture(t, root, "other.js", `
const express = require('express');
const other = express();
other.post('/login', (req, res) => res.send('other'));
`)

			full, report := focusedTestRun(t, root)
			if !hasFocusParseGap(report) {
				t.Fatal("full run did not process the malformed independent registration")
			}
			otherID := focusEntryID(t, report, analysis.EntrySelector{
				Kind: "http", Method: "POST", Path: "/login", RegistrationFile: "other.js",
			})
			entryID := focusEntryID(t, report, tc.selector)
			args := []string{"--entry", tc.selector.RegistrationFile, "--entry-kind", tc.selector.Kind}
			if tc.selector.Kind == "http" {
				args = append(args, "--route", tc.selector.Path)
			}

			var editedDigest string
			if tc.edit != "" {
				source := readRescanFile(t, filepath.Join(root, tc.edit))
				edited := strings.ReplaceAll(source, "FROM users", "FROM fixture_users")
				if edited == source {
					t.Fatalf("fixture %s has no SQL text to edit", tc.edit)
				}
				editedDigest = fmt.Sprintf("%x", sha256.Sum256([]byte(edited)))
				writeCoverageFixture(t, root, tc.edit, edited)
			}

			exact := append(slices.Clone(args), "--entry-id", entryID)
			focused, selected := focusedTestRun(t, root, exact...)
			if tc.edit != "" {
				var current analysis.RunManifest
				current, report = focusedTestRun(t, root)
				if current.Target.InputsSHA256 == full.Target.InputsSHA256 {
					t.Fatal("full run did not observe the edited implementation")
				}
				full = current
			}
			assertFocusedScope(t, full, focused, selected, tc.selector, entryID)
			if slices.Contains(focused.Scope.Applied.EligibleEntries, otherID) {
				t.Fatal("independent server registration was eligible in the focused run")
			}
			assertFocusedEvidence(t, full, focused, report, selected, entryID, tc.edit, editedDigest)

			wrongFile := slices.Clone(exact)
			wrongFile[1] = "other.js"
			assertFocusMissing(t, root, wrongFile)

			registration := filepath.Join(root, tc.selector.RegistrationFile)
			writeCoverageFixture(t, root, tc.selector.RegistrationFile, "// Move the registration in this snapshot.\n"+readRescanFile(t, registration))
			assertFocusMissing(t, root, exact)
			_, refreshed := focusedTestRun(t, root, args...)
			if focusEntryID(t, refreshed, tc.selector) == entryID {
				t.Fatal("focused discovery reused the stale entry ID")
			}
		})
	}
}

func focusedTestRun(t *testing.T, root string, args ...string) (analysis.RunManifest, *analysis.AnalysisReport) {
	t.Helper()
	manifest, findings, bundle := buildCoverageTestRun(t, root, args...)
	var receipt analysis.RunManifest
	decodeCoverageFixture(t, manifest, &receipt)
	if receipt.Profile != analysis.RunCoverageProfile || receipt.Scope == nil || receipt.Coverage == nil || receipt.Target == nil {
		t.Fatal("saved run lacks input, scope or coverage evidence")
	}
	report, err := analysis.DecodeRunFindings(findings)
	if err != nil {
		t.Fatal(err)
	}
	validateCoveragePair(t, bundle, manifest, "")
	return receipt, report
}

func focusEntryID(t *testing.T, report *analysis.AnalysisReport, selector analysis.EntrySelector) string {
	t.Helper()
	var ids []string
	for _, entry := range report.Entries {
		if entry.Location.Span.File == selector.RegistrationFile && selector.Matches(entry) {
			ids = append(ids, entry.ID)
		}
	}
	if len(ids) != 1 {
		t.Fatalf("expected one entry for %+v, got %v", selector, ids)
	}
	return ids[0]
}

func assertFocusedScope(t *testing.T, full, focused analysis.RunManifest, report *analysis.AnalysisReport, selector analysis.EntrySelector, id string) {
	t.Helper()
	requested, applied := focused.Scope.Requested, focused.Scope.Applied
	if requested.Entry == nil || *requested.Entry != selector.RegistrationFile ||
		requested.EntryKind == nil || *requested.EntryKind != selector.Kind ||
		requested.EntryID == nil || *requested.EntryID != id ||
		selector.Path != "" && (requested.Route == nil || *requested.Route != selector.Path) ||
		!reflect.DeepEqual(requested.Entry, applied.Entry) || !reflect.DeepEqual(requested.EntryKind, applied.EntryKind) ||
		!reflect.DeepEqual(requested.EntryID, applied.EntryID) || !reflect.DeepEqual(requested.Route, applied.Route) {
		t.Fatal("run did not record the requested and applied selector intersection")
	}
	if len(report.Entries) != 1 || report.Entries[0].ID != id ||
		!slices.Equal(applied.SelectedEntries, []string{id}) || focused.Coverage.Counts.SelectedEntries != 1 ||
		len(full.Scope.Applied.SelectedEntries) <= 1 {
		t.Fatalf("wrong scope: full selected=%v, focused selected=%v", full.Scope.Applied.SelectedEntries, applied.SelectedEntries)
	}
	if !slices.Contains(focused.Limits, "entry_inventory_unrecorded") || hasFocusParseGap(report) {
		t.Fatal("focused run did not preserve the registration boundary")
	}
	for _, path := range []string{focusParseSentinel, "other.js"} {
		if !slices.ContainsFunc(applied.Exclusions, func(exclusion analysis.InputExclusion) bool {
			return exclusion.Path != nil && *exclusion.Path == path &&
				exclusion.Stage == "registration" && exclusion.Reason == "entry_not_selected"
		}) {
			t.Errorf("registration exclusion missing for %s", path)
		}
	}
	for _, row := range focused.Coverage.Rows {
		if row.EntryID != nil && *row.EntryID != id && (row.State != "excluded" || row.Complete || len(row.UseIDs) != 0) {
			t.Errorf("unselected entry gained coverage: %+v", row)
		}
	}
}

func assertFocusedEvidence(t *testing.T, full, focused analysis.RunManifest, report, selected *analysis.AnalysisReport, id, editedFile, digest string) {
	t.Helper()
	var fullUses []analysis.CandidateUse
	for _, use := range report.Uses {
		if use.EntryID == id {
			fullUses = append(fullUses, use)
		}
	}
	if len(fullUses) == 0 || !reflect.DeepEqual(fullUses, selected.Uses) {
		t.Fatalf("focused uses differ from the selected entry's full uses: %d vs %d", len(selected.Uses), len(fullUses))
	}
	if editedFile != "" && (!slices.ContainsFunc(selected.Uses, func(use analysis.CandidateUse) bool {
		return use.Sink.Span.File == editedFile && use.Sink.SHA256 == digest
	}) || !slices.ContainsFunc(focused.Target.Inputs, func(input analysis.InputObservation) bool {
		return input.Path == editedFile && input.SHA256 != nil && *input.SHA256 == digest
	})) {
		t.Fatalf("edited implementation %s was not retained in the focused input receipt and evidence", editedFile)
	}
	rows := 0
	for _, want := range full.Coverage.Rows {
		if want.EntryID == nil || *want.EntryID != id {
			continue
		}
		rows++
		if !slices.ContainsFunc(focused.Coverage.Rows, func(row analysis.CoverageRow) bool {
			return row.ID == want.ID && row.State == want.State && row.Complete == want.Complete &&
				slices.Equal(row.UseIDs, want.UseIDs) && slices.Equal(row.Reasons, want.Reasons)
		}) {
			t.Errorf("focused coverage differs from the matching full row %s (%s)", want.ID, want.State)
		}
	}
	if rows == 0 {
		t.Fatal("full run produced no coverage for the selected entry")
	}
}

func hasFocusParseGap(report *analysis.AnalysisReport) bool {
	return slices.ContainsFunc(report.Gaps, func(gap analysis.Gap) bool {
		return gap.Kind == "parse_error" && gap.At.File == focusParseSentinel
	})
}

func assertFocusMissing(t *testing.T, root string, selection []string) {
	t.Helper()
	dir := t.TempDir()
	args := append([]string{"--analyze", "--json", "--run-manifest", "--output-dir", dir}, selection...)
	var stdout, stderr bytes.Buffer
	code := Run(append(args, root), &stdout, &stderr)
	published, err := os.ReadDir(dir)
	if code != exitError || stdout.Len() != 0 || !strings.Contains(stderr.String(), "selected entry scope is absent") || err != nil || len(published) != 0 {
		t.Fatalf("empty intersection returned exit %d, stdout %d bytes, output contents %v (%v), stderr %q",
			code, stdout.Len(), published, err, stderr.String())
	}
}

func readRescanFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
