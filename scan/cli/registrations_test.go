package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/langjs"
	"github.com/zazzcode/zazzles/scan/internal/langphp"
	"github.com/zazzcode/zazzles/scan/internal/langpy"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// registrationRunners run one language with the collector.
var registrationRunners = map[string]func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.Registrations, error){
	"js": func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.Registrations, error) {
		return langjs.RunWithRegistrations(inv, entry, nil, parse.Options{})
	},
	"py": func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.Registrations, error) {
		return langpy.RunWithRegistrations(inv, entry, nil)
	},
	"php": func(inv parse.Inventory, entry string) (*analysis.AnalysisReport, parse.Registrations, error) {
		return langphp.RunWithRegistrations(inv, entry, nil)
	},
}

// registrationsOf runs one language with the collector on files written to a new folder.
func registrationsOf(t *testing.T, language string, files map[string]string) (*analysis.AnalysisReport, parse.Registrations) {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r, g, err := registrationRunners[language](valueInventory(t, dir), "")
	if err != nil {
		t.Fatal(err)
	}
	return r, g
}

// renderRegistrationRows writes each row as "<file>:<line> <kind>@<file>:<line> [result]
// <object>|- <tie> [<entries>] [<limits>]".
func renderRegistrationRows(r *analysis.AnalysisReport, g parse.Registrations) []string {
	out := []string{}
	for _, row := range g.Rows {
		s := fmt.Sprintf("%s:%d ", row.Line.File, row.Line.StartLine)
		if row.Definition != nil {
			s += fmt.Sprintf("%s@%s:%d", row.DefinitionKind, row.Definition.File, row.Definition.StartLine)
		} else {
			s += "-"
		}
		if row.ResultHanded {
			s += " result"
		}
		object := "-"
		if row.Object != "" {
			object = row.Object
		}
		var labels []string
		for _, e := range row.Tied {
			labels = append(labels, parse.EntryLabel(r.Entries[e]))
		}
		slices.Sort(labels)
		s += fmt.Sprintf(" %s %s %v", object, row.Tie, labels)
		if len(row.Limits) > 0 {
			s += fmt.Sprintf(" %v", row.Limits)
		}
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}

// TestRegistrationCollectorNamesNothing: the collector and the files of the
// collection name no framework, queue or library. The list is the one of
// TestValueUsesNameNothing: the packages that the fixtures of the readers import
// and the frameworks that the readers record.
func TestRegistrationCollectorNamesNothing(t *testing.T) {
	files := []string{"../internal/parse/registrations.go", "../internal/parse/registration_candidates.go", "../internal/analysis/registration_candidates.go", "../internal/langjs/registrations.go", "../internal/langpy/registrations.go", "../internal/langphp/registrations.go",
		"../internal/parse/value_uses.go", "../internal/langjs/value_uses.go", "../internal/langpy/value_uses.go", "../internal/langphp/value_uses.go"}
	names := packageNamesOfFixtures(t)
	for name := range readerFrameworks(t) {
		names[name] = true
	}
	if len(names) < 20 {
		t.Fatalf("only %d names: the fixtures were not read", len(names))
	}
	word := regexp.MustCompile(`[A-Za-z][A-Za-z0-9_-]*`)
	for _, file := range collectorSources(t, files) {
		for _, text := range textsAndComments(t, file) {
			for _, w := range word.FindAllString(text, -1) {
				if names[strings.ToLower(w)] {
					t.Errorf("%s names %q: %q", file, w, text)
				}
			}
		}
	}
}

// registrationCase is one small application and the rows it gives, as
// renderRegistrationRows writes them.
type registrationCase struct {
	language string
	files    map[string]string
	want     []string
}

func checkRegistrationCases(t *testing.T, cases map[string]registrationCase) {
	t.Helper()
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r, g := registrationsOf(t, c.language, c.files)
			got := renderRegistrationRows(r, g)
			want := slices.Clone(c.want)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("got\n%s\nwant\n%s\nmissing %q\nextra %q", strings.Join(got, "\n"), strings.Join(want, "\n"), without(want, got), without(got, want))
			}
		})
	}
}

// copyApplication reads the files of a test application, to be changed in a copy.
func copyApplication(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		files[filepath.ToSlash(rel)] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// replaceOnce replaces one text that must stand in the source.
func replaceOnce(t *testing.T, source, old, new string) string {
	t.Helper()
	if strings.Count(source, old) != 1 {
		t.Fatalf("%q does not stand once in the source", old)
	}
	return strings.Replace(source, old, new, 1)
}
