package cli

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const moduleDir = "testdata/language-modules"

type moduleCase struct {
	name  string
	files map[string]string
	rows  []moduleRow
}

type moduleRow struct{ entry, origin, call, name, definition, sink, input, control, relation string }

// Headers and source share a file so the reviewer can check the line numbers
// without opening another document. Each language file contains four pairs.
func readModuleCases(t *testing.T, archive string, names []string) []moduleCase {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(moduleDir, archive+".txt"))
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split("\n"+string(data), "\n== ")
	if len(parts) != len(names)+1 || parts[0] != "" {
		t.Fatalf("%s: want %d cases", archive, len(names))
	}
	var cases []moduleCase
	for i, part := range parts[1:] {
		sections := strings.Split(part, "\n-- ")
		header := strings.Split(sections[0], "\n")
		c := moduleCase{name: header[0], files: map[string]string{}}
		if c.name != names[i] || len(header) < 2 {
			t.Fatalf("bad case %q", c.name)
		}
		for _, section := range sections[1:] {
			file, src, ok := strings.Cut(section, " --\n")
			if !ok || !filepath.IsLocal(file) || filepath.Base(file) != file || c.files[file] != "" || src == "" {
				t.Fatalf("%s: invalid file %q", c.name, file)
			}
			c.files[file] = strings.TrimSuffix(src, "\n") + "\n"
		}
		for _, line := range header[1:] {
			f := strings.Fields(line)
			if len(f) != 9 || !slices.Contains([]string{"reach", "absent", "unresolved", "handover"}, f[8]) {
				t.Fatalf("%s: invalid relationship %q", c.name, line)
			}
			row := moduleRow{f[0], f[1], f[2], f[3], f[4], f[5], f[6], f[7], f[8]}
			locations := []string{row.origin, row.call, row.definition, row.sink}
			if row.control != "-" {
				locations = append(locations, strings.TrimPrefix(row.control, "?"))
			}
			for _, loc := range locations {
				file, number, _ := strings.Cut(loc, ":")
				n, err := strconv.Atoi(number)
				lines := strings.Split(c.files[file], "\n")
				if err != nil || n < 1 || n >= len(lines) || strings.TrimSpace(lines[n-1]) == "" {
					t.Fatalf("%s: bad location %s", c.name, loc)
				}
			}
			c.rows = append(c.rows, row)
		}
		cases = append(cases, c)
	}
	return cases
}

func scanModule(t *testing.T, c moduleCase, reverse bool) *analysis.AnalysisReport {
	t.Helper()
	root := filepath.Join(t.TempDir(), "app")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	names := slices.Sorted(maps.Keys(c.files))
	if reverse {
		slices.Reverse(names)
	}
	for _, file := range names {
		writeCoverageFixture(t, root, file, c.files[file])
	}
	t.Chdir(filepath.Dir(root))
	_, raw, dir := buildCoverageTestRun(t, "app")
	var stderr bytes.Buffer
	if code := Run([]string{"--validate-run", dir}, io.Discard, &stderr); code != 0 {
		t.Fatalf("bundle: %s", &stderr)
	}
	saved, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.Files) != len(c.files) {
		t.Fatalf("scanned %d of %d files", len(saved.Files), len(c.files))
	}
	for _, e := range saved.Files {
		if src, ok := c.files[e.Span.File]; !ok || e.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(src))) {
			t.Fatalf("changed input %s", e.Span.File)
		}
	}
	return saved
}

func TestLanguageModules(t *testing.T) {
	for _, set := range []string{"A", "B"} {
		t.Run(set, func(t *testing.T) {
			names := moduleCaseNames(set)
			for _, lang := range []string{"js", "ts", "py", "php"} {
				t.Run(lang, func(t *testing.T) { runModuleCases(t, set+"-"+lang, names) })
			}
		})
	}
}

func TestLanguageModuleVariants(t *testing.T) {
	for set, names := range map[string]string{
		"A": "A1b-js A1b-ts A1b-py A1b-php A2a-php A3b-php A4b-js A4b-ts A4b-py A4b-php",
		"B": "B2a-js B2a-ts B2a-php B3a-js B3a-ts B3a-py B3a-php",
	} {
		t.Run(set, func(t *testing.T) { runModuleCases(t, "variants-"+set, strings.Fields(names)) })
	}
}

func runModuleCases(t *testing.T, archive string, names []string) {
	t.Helper()
	known := moduleIssues(t, archive, names)
	for _, c := range readModuleCases(t, archive, names) {
		t.Run(c.name, func(t *testing.T) {
			a := scanModule(t, c, false)
			b := scanModule(t, c, true)
			if !reflect.DeepEqual(a, b) {
				t.Error("reports differ after reversing file creation order")
			}
			diff := moduleSource(c, a)
			checkModuleCards(t, a)
			for _, d := range diff {
				if !slices.Contains(known[c.name], d) || os.Getenv("ZAZZLES_MODULE_STRICT") == "1" {
					t.Error(d)
				}
			}
			for _, d := range known[c.name] {
				if !slices.Contains(diff, d) {
					t.Errorf("recheck resolved or changed issue: %s", d)
				}
			}
			t.Logf("panel %s/%s %d %s", archive, c.name, len(diff), strings.Join(diff, " | "))
		})
	}
}

// An issue identifies one exact discrepancy, never a whole case. An
// improvement requires removing the obsolete issue after checking the source.
// Strict diagnosis reports every difference including the open ones.
func moduleIssues(t *testing.T, archive string, names []string) map[string][]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(moduleDir, "issues.txt"))
	if err != nil {
		t.Fatal(err)
	}
	issues := map[string][]string{}
	for line := range strings.Lines(string(raw)) {
		if strings.HasPrefix(line, "#") {
			continue
		}
		id, issue, ok := strings.Cut(strings.TrimSpace(line), " ")
		group, name, valid := strings.Cut(id, "/")
		if !ok || !valid || issue == "" {
			t.Fatalf("invalid issue %q", line)
		}
		if group != archive {
			continue
		}
		if !slices.Contains(names, name) || slices.Contains(issues[name], issue) {
			t.Fatalf("unknown or duplicate issue %q", line)
		}
		issues[name] = append(issues[name], issue)
	}
	return issues
}

func moduleCaseNames(set string) []string {
	var names []string
	for i := range 8 {
		names = append(names, fmt.Sprintf("%s%d%c", set, i/2+1, 'a'+i%2))
	}
	return names
}
