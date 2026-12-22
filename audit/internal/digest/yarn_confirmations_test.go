package digest

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// The recorded Yarn confirmations (specification audit/22, D-4). TestYarnHarness
// (yarn_harness_test.go, ZAZZLES_YARN_HARNESS=1) runs real Yarn and writes the records;
// TestYarnConfirmations checks the committed records on every run, with no Yarn and no network,
// by recomputing each record's result from its committed files.

// versionMove is one entry of lockfile_delta: a locked version of a package removed, added, or
// both.
type versionMove struct {
	Name string `json:"name"`
	From string `json:"from"`
	To   string `json:"to"`
}

// manifestMove is one entry of manifest_delta: a changed declaration, or a file whose layout
// Yarn rewrote beyond its declarations.
type manifestMove struct {
	File, Section, Name, From, To string
	Reformatted                   bool
}

func (m manifestMove) MarshalJSON() ([]byte, error) {
	if m.Reformatted {
		return json.Marshal(struct {
			File        string `json:"file"`
			Reformatted bool   `json:"reformatted"`
		}{m.File, true})
	}
	return json.Marshal(struct {
		File    string `json:"file"`
		Section string `json:"section"`
		Name    string `json:"name"`
		From    string `json:"from"`
		To      string `json:"to"`
	}{m.File, m.Section, m.Name, m.From, m.To})
}

func (m *manifestMove) UnmarshalJSON(data []byte) error {
	var raw struct {
		File        string `json:"file"`
		Section     string `json:"section"`
		Name        string `json:"name"`
		From        string `json:"from"`
		To          string `json:"to"`
		Reformatted bool   `json:"reformatted"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&raw); err != nil {
		return err
	}
	*m = manifestMove{File: raw.File, Section: raw.Section, Name: raw.Name, From: raw.From, To: raw.To, Reformatted: raw.Reformatted}
	return nil
}

// yarnRecord is one entry of confirmations.json (D-4).
type yarnRecord struct {
	Tool          string         `json:"tool"`
	Line          int            `json:"line"`
	YarnVersion   string         `json:"yarn_version"`
	NodeVersion   string         `json:"node_version"`
	NPMVersion    string         `json:"npm_version"`
	Kind          string         `json:"kind"`
	Template      string         `json:"template"`
	Case          string         `json:"case"`
	Fixture       string         `json:"fixture"`
	Member        string         `json:"member"`
	Commands      []string       `json:"commands"`
	Named         []string       `json:"named"`
	Target        string         `json:"target"`
	Result        string         `json:"result"`
	Failures      []string       `json:"failures"`
	LockfileDelta []versionMove  `json:"lockfile_delta"`
	ManifestDelta []manifestMove `json:"manifest_delta"`
	Date          string         `json:"date"`
}

// yarnRecordFields are the fields every record must carry.
var yarnRecordFields = []string{"tool", "line", "yarn_version", "node_version", "npm_version", "kind", "template", "case", "fixture",
	"member", "commands", "named", "target", "result", "failures", "lockfile_delta", "manifest_delta", "date"}

type yarnConfirmations struct {
	Schema  int          `json:"schema"`
	Records []yarnRecord `json:"records"`
}

func sortYarnRecords(records []yarnRecord) {
	slices.SortFunc(records, func(a, b yarnRecord) int {
		return cmp.Or(cmp.Compare(a.Line, b.Line), cmp.Compare(a.Template, b.Template), cmp.Compare(a.Case, b.Case))
	})
}

// encodeYarnConfirmations is the canonical form: two-space indentation, records sorted by line,
// template and case, no HTML escaping, a final newline.
func encodeYarnConfirmations(records []yarnRecord) ([]byte, error) {
	sorted := slices.Clone(records)
	sortYarnRecords(sorted)
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(yarnConfirmations{Schema: 1, Records: sorted}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// beforeLockPath and afterLockPath are where a fixture's lockfiles are recorded, relative to
// yarnCommandsDir.
func beforeLockPath(fixture string, line int) string {
	return path.Join(fixture, fmt.Sprint(line), "yarn.lock")
}

func afterLockPath(fixture string, line int, name string) string {
	return path.Join(fixture, fmt.Sprint(line), name, "yarn.lock")
}

// recomputeCase judges a recorded case from committed files only: its fixture's before
// manifests and before lockfile, its recorded after lockfile and the after declarations derived
// from its manifest_delta. It returns the rule failures and the lockfile delta.
func recomputeCase(c yarnCase, r yarnRecord, beforeManifests map[string][]byte, beforeLock, afterLock []byte) ([]string, []versionMove, error) {
	beforeDecls, err := readDecls(beforeManifests)
	if err != nil {
		return nil, nil, err
	}
	afterDecls := beforeDecls.apply(r.ManifestDelta)
	return judgeLockfiles(c, beforeDecls, afterDecls, beforeLock, afterLock)
}

func readFixtureManifests(t *testing.T, root, fixture string) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	for _, file := range yarnFixtures[fixture] {
		out[file] = read(t, filepath.Join(root, fixture, filepath.FromSlash(file)))
	}
	return out
}

func invented(name string) bool {
	return strings.HasPrefix(name, "zz-") || strings.HasPrefix(name, "@zz-scope/")
}

var (
	stubOrigin   = regexp.MustCompile(`127\.0\.0\.1|localhost|\[::1\]`)
	absolutePath = regexp.MustCompile(`(?:^|[\s"'=(:])(?:/(?:Users|home|var|private|tmp|etc|opt|usr|root)\b|[A-Za-z]:\\)`)
	recordDate   = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	// wrongLineStatus is the first failure of every wrong-line record, also when Yarn exited 0.
	wrongLineStatus = regexp.MustCompile(`^run: command 1 (?:exited with status -?\d+|timed out)$`)
)

// TestYarnConfirmations checks the committed records with no Yarn and no network (AC3).
func TestYarnConfirmations(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(yarnCommandsDir, "confirmations.json"))
	if err != nil {
		t.Fatal("run the Yarn harness to record confirmations.json:", err)
	}
	checkYarnConfirmations(t, yarnCommandsDir, data)
}

func checkYarnConfirmations(t *testing.T, root string, data []byte) {
	t.Helper()
	var raw struct {
		Schema  int               `json:"schema"`
		Records []json.RawMessage `json:"records"`
	}
	if err := json.Unmarshal(data, &raw); err != nil || raw.Schema != 1 {
		t.Fatalf("confirmations.json: schema %d, %v", raw.Schema, err)
	}
	var records []yarnRecord
	for i, message := range raw.Records {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(message, &fields); err != nil {
			t.Fatal(err)
		}
		for _, field := range yarnRecordFields {
			if _, ok := fields[field]; !ok {
				t.Errorf("record %d has no %s", i, field)
			}
		}
		var r yarnRecord
		decoder := json.NewDecoder(bytes.NewReader(message))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&r); err != nil {
			t.Fatalf("record %d: %v", i, err)
		}
		records = append(records, r)
	}
	if canonical, err := encodeYarnConfirmations(records); err != nil || !bytes.Equal(canonical, data) {
		t.Error("confirmations.json is not in canonical form (sorted by line, template and case; two-space indentation)")
	}
	if stubOrigin.Match(data) || absolutePath.Match(data) {
		t.Error("confirmations.json names the stub's origin or an absolute path")
	}
	seen := map[string]bool{}
	for _, r := range records {
		id := fmt.Sprintf("Yarn %d %s", r.Line, r.Case)
		if seen[id] {
			t.Errorf("%s: recorded twice", id)
		}
		seen[id] = true
		checkYarnRecord(t, root, r)
	}
	for _, c := range yarnCases {
		for _, line := range yarnLines {
			if _, ok := c.kinds[line]; ok && !seen[fmt.Sprintf("Yarn %d %s", line, c.name)] {
				t.Errorf("Yarn %d %s: no record", line, c.name)
			}
		}
	}
	for _, line := range yarnlock.CommandLines {
		if !yarnTemplateConfirmed(records, line, TemplateInstall) {
			t.Errorf("Yarn %d has commands but no confirmed install", line)
		}
	}
	for template, lines := range confirmed["yarn"] {
		for _, line := range lines {
			if !yarnTemplateConfirmed(records, line, template) {
				t.Errorf("the digest writes the %s template for Yarn %d, which has a failed case there", template, line)
			}
		}
	}
	// The digest's yarn row is exactly what the records confirm on the lines with commands.
	for _, template := range []Template{TemplateInstall, TemplateRemove, TemplateRefresh, TemplateOverride} {
		var lines []int
		for _, line := range yarnlock.CommandLines {
			if yarnTemplateConfirmed(records, line, template) {
				lines = append(lines, line)
			}
		}
		if !slices.Equal(confirmed["yarn"][template], lines) {
			t.Errorf("the digest confirms the Yarn %s template for lines %v; the records confirm %v", template, confirmed["yarn"][template], lines)
		}
	}
	if _, scoped := confirmed["yarn"][TemplateOverrideScoped]; scoped {
		t.Error("Yarn has no version-scoped resolutions key")
	}
	checkYarnLockfiles(t, root, records)
}

// yarnTemplateConfirmed reports whether every template case of a template on a line is
// confirmed, and there is at least one.
func yarnTemplateConfirmed(records []yarnRecord, line int, template Template) bool {
	n := 0
	for _, r := range records {
		if r.Line == line && r.Kind == kindTemplate && r.Template == string(template) {
			if r.Result != resultConfirmed {
				return false
			}
			n++
		}
	}
	return n > 0
}

func checkYarnRecord(t *testing.T, root string, r yarnRecord) {
	t.Helper()
	id := fmt.Sprintf("Yarn %d %s", r.Line, r.Case)
	c, ok := yarnCaseNamed(r.Case)
	if !ok {
		t.Errorf("%s: not a case of the case table", id)
		return
	}
	if kind, ok := c.kinds[r.Line]; !ok || kind != r.Kind {
		t.Errorf("%s: kind %q, the case table says %q", id, r.Kind, kind)
	}
	if r.Tool != "yarn" || r.Template != string(c.template) || r.Fixture != c.fixture || r.Member != c.member || r.Target != c.target ||
		!slices.Equal(r.Named, c.named) || !slices.Equal(r.Commands, c.commands[r.Line]) {
		t.Errorf("%s: the record's tool, template, fixture, member, target, named or commands differ from the case table", id)
	}
	if r.YarnVersion == "" || !strings.HasPrefix(r.YarnVersion, fmt.Sprint(r.Line)+".") || r.NodeVersion == "" {
		t.Errorf("%s: Yarn version %q or Node version %q", id, r.YarnVersion, r.NodeVersion)
	}
	runsNPM := slices.ContainsFunc(r.Commands, func(s string) bool { return strings.HasPrefix(s, "npm ") })
	if runsNPM != (r.NPMVersion != "") {
		t.Errorf("%s: npm_version %q is set only on a case that runs npm", id, r.NPMVersion)
	}
	if _, err := time.Parse(time.DateOnly, r.Date); err != nil || !recordDate.MatchString(r.Date) {
		t.Errorf("%s: date %q is not YYYY-MM-DD", id, r.Date)
	}
	switch {
	case !slices.Contains([]string{resultConfirmed, resultFailed, resultObserved}, r.Result):
		t.Errorf("%s: result %q", id, r.Result)
	case (r.Result == resultObserved) != (r.Kind == kindWrongLine):
		t.Errorf("%s: result %q on a %s record; observed is the result of a wrong-line record only", id, r.Result, r.Kind)
	case r.Result != resultObserved && (r.Result == resultConfirmed) != (len(r.Failures) == 0):
		t.Errorf("%s: result %q with failures %q", id, r.Result, r.Failures)
	}
	for _, name := range r.Named {
		if !invented(name) {
			t.Errorf("%s: %q is not an invented name", id, name)
		}
	}
	for _, m := range r.LockfileDelta {
		if !invented(m.Name) {
			t.Errorf("%s: %q is not an invented name", id, m.Name)
		}
	}
	for _, m := range r.ManifestDelta {
		if m.Reformatted && m.Name != "" || !m.Reformatted && !invented(m.Name) || filepath.IsAbs(m.File) || path.Base(m.File) != "package.json" {
			t.Errorf("%s: manifest_delta entry %+v", id, m)
		}
	}
	if filepath.IsAbs(r.Fixture) || filepath.IsAbs(r.Member) {
		t.Errorf("%s: an absolute path", id)
	}
	beforeLock, err1 := os.ReadFile(filepath.Join(root, filepath.FromSlash(beforeLockPath(c.fixture, c.lockLine(r.Line)))))
	afterLock, err2 := os.ReadFile(filepath.Join(root, filepath.FromSlash(afterLockPath(c.fixture, r.Line, c.name))))
	if err1 != nil || err2 != nil {
		t.Errorf("%s: recorded lockfiles: %v, %v", id, err1, err2)
		return
	}
	rules, moves, err := recomputeCase(c, r, readFixtureManifests(t, root, c.fixture), beforeLock, afterLock)
	if err != nil {
		t.Errorf("%s: %v", id, err)
		return
	}
	if !slices.Equal(moves, r.LockfileDelta) {
		t.Errorf("%s: lockfile_delta %v, the recorded lockfiles give %v", id, r.LockfileDelta, moves)
	}
	if r.Kind == kindWrongLine {
		if len(r.Failures) == 0 || !wrongLineStatus.MatchString(r.Failures[0]) {
			t.Errorf("%s: a wrong-line record starts with its command's exit status, not %q", id, r.Failures)
		}
		return
	}
	recorded := slices.DeleteFunc(slices.Clone(r.Failures), func(f string) bool { return strings.HasPrefix(f, runFailure) })
	if !slices.Equal(recorded, rules) {
		t.Errorf("%s: recorded rule failures %q, the committed files give %q", id, recorded, rules)
	}
}

// checkYarnLockfiles checks every recorded lockfile: each belongs to a record or is a before
// lockfile, names only invented packages and no stub origin.
func checkYarnLockfiles(t *testing.T, root string, records []yarnRecord) {
	t.Helper()
	known := map[string]bool{}
	for _, r := range records {
		c, _ := yarnCaseNamed(r.Case)
		known[beforeLockPath(r.Fixture, c.lockLine(r.Line))] = true
		known[afterLockPath(r.Fixture, r.Line, r.Case)] = true
	}
	err := filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || entry.Name() != "yarn.lock" {
			return err
		}
		rel, _ := filepath.Rel(root, file)
		rel = filepath.ToSlash(rel)
		if !known[rel] {
			t.Errorf("%s belongs to no record", rel)
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if stubOrigin.Match(data) || absolutePath.Match(data) {
			t.Errorf("%s names the stub's origin or an absolute path", rel)
		}
		lock, err := yarnlock.Read(data)
		if err != nil {
			return nil // an unreadable after lockfile is the case's own failure
		}
		for _, e := range lock.Entries {
			if !invented(e.Name) {
				t.Errorf("%s locks %q, which is not an invented name", rel, e.Name)
			}
		}
		return nil
	})
	if err != nil {
		t.Error(err)
	}
}
