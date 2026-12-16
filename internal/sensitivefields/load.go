package sensitivefields

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
)

const (
	// File is the project's list. Its maintainer owns it.
	File = ".zazzles/policies/pii-redacted-fields.yaml"
	// OldFile held whole names for the Agent alone. It counts together with the
	// foundation list, and only without File.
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
	Path    string `json:"path,omitempty"`
	Entries int    `json:"entries"`
	SHA256  string `json:"sha256"`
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
	s.Missing = slices.Clone(s.Missing)
	return s
}

func (l *List) describe(source, path string, file []byte) *List {
	l.summary = Summary{Source: source, Path: path, Entries: len(l.entries), SHA256: fmt.Sprintf("%x", sha256.Sum256(file))}
	return l
}

// Load returns the list that counts for the project at root. A file that cannot
// be used never stops the caller: the foundation list counts then, and the
// summary has the reason.
func Load(root *os.Root, observe Observer) *List {
	_, oldErr := root.Lstat(OldFile)
	raw, entries, err := load(root, File, observe)
	switch {
	case err == nil:
		l := newList(entries).describe(FromProject, File, raw)
		l.summary.Missing = missing(l.entries)
		if oldErr == nil {
			l.summary.IgnoredPath = OldFile
		}
		return l
	case !errors.Is(err, fs.ErrNotExist):
		l := unusable(File, err)
		if oldErr == nil {
			l.summary.IgnoredPath = OldFile
		}
		return l
	}
	raw, entries, err = load(root, OldFile, observe)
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

// NewFile returns the contents of File for a project that does not have it: the
// foundation list with the names of the old file that it does not find. It
// returns an error, and no contents, when the old file cannot be used. Old says
// whether the project has an old file.
func NewFile(root *os.Root) (body []byte, old bool, err error) {
	_, entries, err := load(root, OldFile, nil)
	if errors.Is(err, fs.ErrNotExist) {
		return FoundationFile(), false, nil
	}
	if err != nil {
		return nil, true, fmt.Errorf("%s was not used: %w", OldFile, err)
	}
	names := map[Group][]string{}
	for _, e := range entries {
		if _, found := Foundation().Match(e.text); !found {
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
		out.WriteString(line)
	}
	flush()
	if _, err := parse(out.Bytes()); err != nil || out.Len() > maxFileBytes {
		return nil, true, fmt.Errorf("%s was not used: with the names of the Zazzles list %s", OldFile, tooLarge)
	}
	return out.Bytes(), true, nil
}

// Keeps reports whether the list of a later scan surely still has the entries that
// found a name with an earlier list. A summary has no entry of the project's own,
// so one of these is sure only when both lists are the same.
func (s *Summary) Keeps(earlier *Summary, entries []string) bool {
	switch {
	case len(entries) == 0:
		return true
	case s == nil || earlier == nil:
		return false
	case s.Source == earlier.Source && s.SHA256 == earlier.SHA256:
		return true
	}
	return !slices.ContainsFunc(entries, func(text string) bool {
		return slices.Contains(s.Missing, text) ||
			!slices.ContainsFunc(Foundation().entries, func(e entry) bool { return e.text == text })
	})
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
	switch {
	case s.Source != FromFoundation && path == "":
		return errors.New("source: expected a known list")
	case s.Path != path:
		return errors.New("path: does not fit the source")
	case s.Entries < 0 || !digestText.MatchString(s.SHA256):
		return errors.New("entries/sha256: invalid count or digest")
	case s.Problem != "" && (path != "" || !problemText.MatchString(s.Problem)):
		return errors.New("problem: expected one line, and the foundation list in use")
	case s.IgnoredPath != "" && s.IgnoredPath != OldFile:
		return errors.New("ignored_path: expected the old file")
	case len(s.Missing) > 0 && s.Source != FromProject:
		return errors.New("missing_foundation_entries: only a project file can miss entries")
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
