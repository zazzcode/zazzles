package sensitivefields

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
)

const (
	// ProjectFile is the preferred project list. File is retained for older clients.
	ProjectFile = ".zazzles/policies/sensitive-data-fields.yaml"
	File        = ".zazzles/policies/pii-redacted-fields.yaml"
	// OldFile held whole names for the Agent alone. It counts together with the
	// foundation list, and only without either project file.
	OldFile = ".zazzles/policies/redacted-fields.yaml"
)

//go:embed foundation.yaml
var foundationFile []byte

// FoundationFile is the list that a new installation starts with.
func FoundationFile() []byte { return slices.Clone(foundationFile) }

// Foundation is the list in use for a project without a file of its own.
var Foundation = sync.OnceValue(func() *List {
	entries, err := parse(foundationFile)
	if err != nil {
		panic("sensitivefields: the embedded list is invalid: " + err.Error())
	}
	return newList(entries).describe(FromFoundation, "", foundationFile)
})

// Values of Summary.Source.
const (
	FromFoundation = "foundation"
	FromProject    = "project_file"
	FromOldFile    = "foundation_and_old_file"
)

// Summary says which list was used. Both readers of a saved report check it.
type Summary struct {
	Source string `json:"source"`
	// Path and SHA256 are those of the project's file. The foundation list has
	// no path, and SHA256 is then that of the list in this build.
	Path   string `json:"path,omitempty"`
	SHA256 string `json:"sha256"`
	// Entries are the names in use, so that a later scan can be compared.
	Entries map[Group][]string `json:"entries"`
	// Problem says why a file of the project was not used.
	Problem string `json:"problem,omitempty"`
	// IgnoredPath is the old file when the project also has the new one.
	IgnoredPath string `json:"ignored_path,omitempty"`
	// Missing are the foundation entries that the project's file does not have, or
	// does not have as credentials although the foundation list does.
	Missing []string `json:"missing_foundation_entries,omitempty"`
}

// Summary describes the list in use.
func (l *List) Summary() Summary {
	if l == nil {
		l = Foundation()
	}
	s := l.summary
	s.Missing, s.Entries = slices.Clone(s.Missing), maps.Clone(s.Entries)
	return s
}

// Count is the number of names in use.
func (s *Summary) Count() int {
	n := 0
	for _, names := range s.Entries {
		n += len(names)
	}
	return n
}

func (l *List) describe(source, path string, file []byte) *List {
	l.summary = Summary{Source: source, Path: path, Entries: map[Group][]string{}, SHA256: fmt.Sprintf("%x", sha256.Sum256(file))}
	for _, e := range l.entries {
		if names := l.summary.Entries[e.group]; !slices.Contains(names, e.text) { // the old file can repeat a foundation name
			l.summary.Entries[e.group] = append(names, e.text)
		}
	}
	return l
}

// Load returns the list that counts for the project at root. A file that cannot
// be used never stops the caller: the foundation list counts then, and the
// summary has the reason.
func Load(root *os.Root, observe Observer) *List {
	paths := []string{ProjectFile, File, OldFile}
	for i, name := range paths[:2] {
		raw, entries, err := load(root, name, observe)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		var l *List
		if err == nil {
			l = newList(entries).describe(FromProject, name, raw)
			l.summary.Missing = missing(l.entries)
		} else {
			l = unusable(name, err)
			// The directory itself may be a link. Never inspect a sibling
			// through a path that the policy reader refused to traverse.
			if checkParents(root, name) != nil {
				return l
			}
		}
		for _, lower := range paths[i+1:] {
			if _, err := root.Lstat(lower); err == nil {
				l.summary.IgnoredPath = lower
				break
			}
		}
		return l
	}
	raw, entries, err := load(root, OldFile, observe)
	switch {
	case err == nil:
		return newList(append(slices.Clone(Foundation().entries), entries...)).describe(FromOldFile, OldFile, raw)
	case !errors.Is(err, fs.ErrNotExist):
		return unusable(OldFile, err)
	}
	return Foundation()
}

func load(root *os.Root, name string, observe Observer) ([]byte, []entry, error) {
	raw, err := read(root, name, observe)
	if err != nil {
		return nil, nil, err
	}
	entries, err := parse(raw)
	if err == nil && name == OldFile && slices.ContainsFunc(entries, func(e entry) bool { return strings.Contains(e.text, "*") }) {
		err = invalidName // the old file holds whole names only
	}
	return raw, entries, err
}

func unusable(path string, err error) *List {
	l := *Foundation()
	l.summary.Problem = path + " was not used: " + err.Error()
	return &l
}

func missing(entries []entry) []string {
	has, credential := map[pattern]bool{}, map[pattern]bool{}
	for _, e := range entries {
		has[e.pattern] = true
		credential[e.pattern] = credential[e.pattern] || e.group == Credentials
	}
	var out []string
	for _, e := range Foundation().entries {
		if !has[e.pattern] || e.group == Credentials && !credential[e.pattern] {
			out = append(out, e.text)
		}
	}
	return out
}

// NewFile seeds a missing project list from the exact bytes of its peer.
// Without either name, migrate whole names from OldFile into the foundation.
// The bool indicates that migration. Never seed from an invalid file.
func NewFile(root *os.Root) (body []byte, old bool, err error) {
	for _, name := range []string{ProjectFile, File} {
		raw, _, err := load(root, name, nil)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, false, fmt.Errorf("%s was not used: %w", name, err)
		}
		return raw, false, nil
	}
	_, entries, err := load(root, OldFile, nil)
	if errors.Is(err, fs.ErrNotExist) {
		return FoundationFile(), false, nil
	}
	if err != nil {
		return nil, true, fmt.Errorf("%s was not used: %w", OldFile, err)
	}
	names := map[Group][]string{}
	for _, e := range entries {
		if m, found := Foundation().Match(e.text); !found || e.group == Credentials && m.Group != Credentials {
			names[e.group] = append(names[e.group], e.text)
		}
	}
	var group Group
	var out bytes.Buffer
	flush := func() {
		if len(names[group]) > 0 {
			fmt.Fprintf(&out, "  # From %s\n", OldFile)
			for _, name := range names[group] {
				fmt.Fprintf(&out, "  - %q\n", name)
			}
		}
	}
	for line := range strings.Lines(string(foundationFile)) {
		if key, ok := strings.CutSuffix(line, ":\n"); ok && !strings.HasPrefix(key, "#") {
			flush()
			group = Group(key)
		}
		if item, ok := strings.CutPrefix(strings.TrimSpace(line), "- "); ok && slices.Contains(names[Credentials], strings.Trim(item, `"`)) {
			continue // the project has this name as a credential
		}
		out.WriteString(line)
	}
	flush()
	if _, err := parse(out.Bytes()); err != nil || out.Len() > maxFileBytes {
		return nil, true, fmt.Errorf("%s was not used: with the names of the Zazzles list %s", OldFile, tooLarge)
	}
	return out.Bytes(), true, nil
}

// Keeps reports whether the list of a later scan still has the names that found a
// record with an earlier list. A credential has to stay one, because it is found in
// more places than another name.
func (s *Summary) Keeps(earlier *Summary, names []string) bool {
	return len(names) == 0 || s != nil && earlier != nil && !slices.ContainsFunc(names, func(name string) bool {
		if slices.Contains(earlier.Entries[Credentials], name) {
			return !slices.Contains(s.Entries[Credentials], name)
		}
		return !earlier.has(name) || !s.has(name)
	})
}

func (s *Summary) has(name string) bool {
	for _, names := range s.Entries {
		if slices.Contains(names, name) {
			return true
		}
	}
	return false
}

var (
	digestText  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	problemText = regexp.MustCompile(`^[ -~]{1,300}$`)
)

// Validate checks a summary that was read from a saved report. It accepts a
// problem text that it does not know, so a later build can add one.
func (s *Summary) Validate() error {
	if s == nil {
		return nil
	}
	path := map[string]string{FromProject: File, FromOldFile: OldFile}[s.Source]
	if s.Source == FromProject && s.Path == ProjectFile {
		path = ProjectFile
	}
	switch {
	case s.Source != FromFoundation && path == "":
		return errors.New("source: expected a known list")
	case s.Path != path:
		return errors.New("path: does not fit the source")
	case !digestText.MatchString(s.SHA256):
		return errors.New("sha256: invalid digest")
	case s.Problem != "" && (path != "" || !problemText.MatchString(s.Problem)):
		return errors.New("problem: expected one line, and the foundation list in use")
	case s.IgnoredPath != "" && s.IgnoredPath != OldFile && !(s.IgnoredPath == File && (path == ProjectFile || strings.HasPrefix(s.Problem, ProjectFile+" was not used: "))):
		return errors.New("ignored_path: expected a lower priority file")
	case len(s.Missing) > 0 && s.Source != FromProject:
		return errors.New("missing_foundation_entries: only a project file can miss entries")
	}
	for group, names := range s.Entries {
		if group != Credentials && group != Identifiers && group != TaxIDs {
			return errors.New("entries: expected a known group")
		}
		if err := ValidateEntries(names); err != nil {
			return err
		}
	}
	return ValidateEntries(s.Missing)
}

// ValidateEntries checks list entries that were read from a saved report.
func ValidateEntries(entries []string) error {
	seen := map[string]bool{}
	for _, e := range entries {
		if _, ok := parseEntry(e); !ok || seen[e] {
			return errors.New("expected distinct entries of a list of sensitive fields")
		}
		seen[e] = true
	}
	return nil
}
