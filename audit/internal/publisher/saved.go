package publisher

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Schema names the saved file.
const Schema = "zazzles.audit.publisher-advisories/v1"

// Saved is raw/publisher-advisories.json: who was asked and what they answered.
type Saved struct {
	Schema string `json:"schema"`
	// Keyed records that a token was set, never the token.
	Keyed        bool         `json:"keyed"`
	Packages     []Package    `json:"packages"`
	Repositories []Repository `json:"repositories"`
	NotPublic    []Private    `json:"not_public"`
	Gaps         []Gap        `json:"gaps"`
	// RetryAfter is how long after the check a host that stopped it takes requests again, zero when
	// none said so. It is for the run's own message and is not saved.
	RetryAfter time.Duration `json:"-"`
}

// Package is a public package name, the repositories asked for it and its state. The ecosystem is
// npm for npm, pnpm and Yarn.
type Package struct {
	Ecosystem    string   `json:"ecosystem"`
	Name         string   `json:"name"`
	Repositories []string `json:"repositories,omitempty"`
	State        string   `json:"state"`
	Cause        string   `json:"cause,omitempty"`
}

// Private is an installed version that is not proven to come from a public registry.
type Private struct {
	Project   string `json:"project"`
	Ecosystem string `json:"ecosystem"`
	Name      string `json:"name"`
	Version   string `json:"version"`
}

// Gap is a project that was not, or not completely, looked up.
type Gap struct {
	Project   string `json:"project"`
	Ecosystem string `json:"ecosystem"`
	Reason    string `json:"reason"`
}

// Repository is one answer. FetchedAt is set when the repository or the cache answered.
type Repository struct {
	Name       string     `json:"name"`
	State      string     `json:"state"`
	Cause      string     `json:"cause,omitempty"`
	FetchedAt  string     `json:"fetched_at,omitempty"`
	Advisories []Advisory `json:"advisories,omitempty"`
}

// Advisory is a published advisory with its entries for the installed packages.
type Advisory struct {
	ID        string      `json:"id"`
	CVE       string      `json:"cve,omitempty"`
	Severity  string      `json:"severity,omitempty"`
	CVSS      *model.CVSS `json:"cvss,omitempty"`
	CWE       []string    `json:"cwe,omitempty"`
	Title     string      `json:"title,omitempty"`
	URL       string      `json:"url"`
	Published string      `json:"published_at,omitempty"`
	Entries   []Entry     `json:"entries"`
}

var (
	ghsaID     = regexp.MustCompile(`^GHSA(-[23456789cfghjmpqrvwx]{4}){3}$`)
	cveID      = regexp.MustCompile(`^CVE-[0-9]{4}-[0-9]{4,20}$`)
	cweID      = regexp.MustCompile(`^CWE-[0-9]{1,6}$`)
	cvssVector = regexp.MustCompile(`^[A-Za-z0-9.:/]{0,200}$`)
	lineBreak  = regexp.MustCompile(`[\r\n\v\f\x{85}\x{2028}\x{2029}]+`)
	severities = []string{"low", "medium", "high", "critical"}
)

// tooLong replaces a text the matcher does not read, so that it is never cut into another range.
const tooLong = "[too long]"

// cleanRange keeps a range or a list of fixes as written, without control characters and paths. Any
// space becomes a plain one, so that two versions never join. Cleaning twice changes nothing.
func cleanRange(text string) string {
	text = lineBreak.ReplaceAllString(strings.TrimSpace(text), ";")
	text = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		return r
	}, text)
	text = strings.TrimSpace(model.CleanTextUnbounded(text))
	if len(text) > textLimit {
		return tooLong
	}
	return text
}

// cleanNames keeps a name or a list of names. A list that is too long names no package, so that the
// advisory is undecided for each package of its repository.
func cleanNames(text string) string {
	if text = cleanRange(text); text == tooLong {
		return ""
	}
	return text
}

// clean returns the advisory with safe text only. The link is always the advisory's own page.
func (a Advisory) clean(repository string) Advisory {
	a.URL = "https://github.com/" + repository + "/security/advisories/" + a.ID
	if !cveID.MatchString(a.CVE) {
		a.CVE = ""
	}
	if !slices.Contains(severities, a.Severity) {
		a.Severity = ""
	}
	if a.CVSS != nil && (a.CVSS.Score <= 0 || a.CVSS.Score > 10 || !cvssVector.MatchString(a.CVSS.Vector)) {
		a.CVSS = nil
	}
	a.CWE = slices.DeleteFunc(slices.Clone(a.CWE), func(id string) bool { return !cweID.MatchString(id) })
	if len(a.CWE) == 0 {
		a.CWE = nil
	}
	a.Title = model.CleanText(a.Title)
	if at, err := time.Parse(time.RFC3339, a.Published); err != nil {
		a.Published = ""
	} else {
		a.Published = at.UTC().Format(time.RFC3339)
	}
	entries := make([]Entry, 0, len(a.Entries))
	for _, e := range a.Entries {
		entries = append(entries, Entry{Ecosystem: model.CleanText(e.Ecosystem), Package: cleanNames(e.Package),
			Range: cleanRange(e.Range), Patched: cleanRange(e.Patched)})
	}
	a.Entries = entries
	return a
}

// Encode writes the saved file.
func (s Saved) Encode() ([]byte, error) { return json.Marshal(s) }

// Load reads a saved file. It accepts only what Encode writes.
func Load(data []byte) (Saved, error) {
	var s Saved
	invalid := errors.New("invalid saved publisher advisories")
	reader := json.NewDecoder(bytes.NewReader(data))
	reader.DisallowUnknownFields()
	if reader.Decode(&s) != nil || reader.Decode(new(any)) != io.EOF || !s.valid() {
		return Saved{}, invalid
	}
	if again, err := s.Encode(); err != nil || !bytes.Equal(again, data) {
		return Saved{}, invalid
	}
	return s, nil
}

func (s Saved) valid() bool {
	if s.Schema != Schema {
		return false
	}
	asked := []string{RepositoryNotFound, NoAccess, RateLimited, Offline, Failed}
	repositories := map[string]string{}
	for _, r := range s.Repositories {
		_, err := time.Parse(time.RFC3339Nano, r.FetchedAt)
		answered := r.State == Checked || r.State == RepositoryNotFound
		if !validRepository(r.Name) || repositories[r.Name] != "" || r.State != Checked && !slices.Contains(asked, r.State) ||
			answered != (err == nil) || !answered && r.FetchedAt != "" || r.State != Checked && len(r.Advisories) > 0 || !safe(r.Cause) {
			return false
		}
		repositories[r.Name] = r.State
		for _, a := range r.Advisories {
			if !ghsaID.MatchString(a.ID) {
				return false
			}
			was, _ := json.Marshal(a)
			if now, _ := json.Marshal(a.clean(r.Name)); !bytes.Equal(was, now) {
				return false
			}
		}
	}
	for _, p := range s.Packages {
		if registryOf(p.Ecosystem) != p.Ecosystem || model.EcosystemOf(p.Ecosystem).Feed == "" || p.Name == "" || !safe(p.Name) || !safe(p.Cause) ||
			p.State != Checked && !slices.Contains(append([]string{NoRepository, NotOnGitHub, PublishedElsewhere}, asked...), p.State) ||
			(p.State == Checked || p.State == PublishedElsewhere) && len(p.Repositories) == 0 {
			return false
		}
		for _, name := range p.Repositories {
			if state := repositories[name]; state == "" || (p.State == Checked || p.State == PublishedElsewhere) && state != Checked {
				return false
			}
		}
	}
	for _, p := range s.NotPublic {
		if p.Name == "" || !directory(p.Project) || !safe(p.Ecosystem) || !safe(p.Name) || !safe(p.Version) {
			return false
		}
	}
	return !slices.ContainsFunc(s.Gaps, func(g Gap) bool {
		return !directory(g.Project) || !safe(g.Ecosystem) || g.Reason != ProjectNotAudited && g.Reason != InventoryPartial
	})
}

// directory accepts what the run manifest accepts as a project's directory.
func directory(name string) bool {
	return name != "" && !path.IsAbs(name) && path.Clean(name) == name && name != ".." && !strings.HasPrefix(name, "../") &&
		!strings.ContainsAny(name, "\\:\x00")
}

func safe(text string) bool { return model.CleanTextUnbounded(text) == text }

// State is the state of the whole check. undecided reports an advisory that could not be decided
// for an installed version.
func (s Saved) State(undecided bool) string {
	checked := 0
	open := map[string]bool{}
	for _, p := range s.Packages {
		if p.State == Checked {
			checked++
		} else {
			open[p.State] = true
		}
	}
	incomplete := len(open) > 0 || len(s.NotPublic) > 0 || len(s.Gaps) > 0
	switch {
	case open[Offline]:
		return Offline
	case open[RateLimited]:
		return RateLimited
	case len(s.Packages) == 0 && len(s.NotPublic) > 0 && !slices.ContainsFunc(s.Gaps, func(g Gap) bool { return g.Reason == ProjectNotAudited }):
		return NothingToAsk
	case checked == 0 && incomplete:
		return Failed
	case incomplete || undecided:
		return "partial"
	}
	return "done"
}
