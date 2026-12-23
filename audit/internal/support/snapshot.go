// Package support says until when the version line of a library or framework gets security
// fixes. The dates come from a snapshot built into Audit, so a lookup reads no clock, no file
// and no network. The snapshot is generated from endoflife.date and from what publishers state
// on their own pages (testdata/sources); LICENSE-endoflife.date holds the notice of the former.
package support

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

// Schema identifies a support date snapshot.
const Schema = "zazzles.audit.support-dates/v1"

// Limit bounds the canonical bytes of a snapshot a reader accepts.
const Limit = 1 << 20

// staleAfterDays is how long after its retrieval date a snapshot is current, as for the runtime
// schedules, which are refreshed together with it.
const staleAfterDays = 90

//go:embed support-dates.json
var embeddedJSON []byte

// Snapshot holds the products whose release lines have a known support policy.
type Snapshot struct {
	Schema string `json:"schema"`
	ID     string `json:"id"`
	// Retrieved is the oldest day on which one of the sources was read.
	Retrieved string    `json:"retrieved"`
	Products  []Product `json:"products"`

	canonical []byte
	packages  map[string]packageRef
}

// Product is one library or framework. URL and Checked name the source of every line that does
// not name its own.
type Product struct {
	Name     string    `json:"name"`
	URL      string    `json:"url"`
	Checked  string    `json:"checked"`
	Packages []Package `json:"packages"`
	Lines    []Line    `json:"lines"`
}

// Package is a package URL that a source states for the product. Lines lists the ranges of
// product lines the package has, as inclusive first and last lines; absent, it has all, and
// empty, it has none.
type Package struct {
	PURL  string      `json:"purl"`
	Lines [][2]string `json:"lines,omitzero"`
}

// Line is one release line. Until is its last day or month with security fixes, and Ended marks
// a line that a source calls ended without a date. Without either, the source lists the line as
// supported and states no end.
type Line struct {
	Line    string `json:"line"`
	Until   string `json:"until,omitempty"`
	Ended   bool   `json:"ended,omitempty"`
	Source  string `json:"source,omitempty"`
	Checked string `json:"checked,omitempty"`
}

type packageRef struct {
	product *Product
	lines   [][2]string
}

var embedded = sync.OnceValue(func() *Snapshot {
	s, err := Load(embeddedJSON)
	if err != nil {
		panic("support: invalid built-in snapshot: " + err.Error())
	}
	return s
})

// Embedded returns the snapshot built into this binary. It panics when the built-in bytes are
// invalid, which TestSnapshotGenerated rules out.
func Embedded() *Snapshot { return embedded() }

// Load decodes and validates a snapshot, which may be indented. Its identity is that of its
// canonical bytes.
func Load(data []byte) (*Snapshot, error) {
	var s Snapshot
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&s); err != nil {
		return nil, fmt.Errorf("malformed support date snapshot: %w", err)
	}
	if decoder.Decode(new(any)) != io.EOF {
		return nil, errors.New("malformed support date snapshot: more than one document")
	}
	s.canonical = canonical(&s)
	if len(s.canonical) > Limit {
		return nil, errors.New("support date snapshot is too large")
	}
	if err := s.index(); err != nil {
		return nil, fmt.Errorf("invalid support date snapshot: %w", err)
	}
	return &s, nil
}

func canonical(s *Snapshot) []byte {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(s)
	return bytes.TrimSpace(out.Bytes())
}

// Bytes returns the snapshot as compact JSON.
func (s *Snapshot) Bytes() []byte { return s.canonical }

// SHA256 is the lowercase hex digest of Bytes.
func (s *Snapshot) SHA256() string {
	sum := sha256.Sum256(s.canonical)
	return hex.EncodeToString(sum[:])
}

// Stale reports whether the snapshot is more than 90 days old at an instant.
func (s *Snapshot) Stale(at time.Time) bool {
	retrieved, _, _ := parseEnd(s.Retrieved)
	return day(at).Sub(retrieved) > staleAfterDays*24*time.Hour
}

var (
	idShape   = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{0,99}$`)
	lineShape = regexp.MustCompile(`^(?:0|[1-9][0-9]{0,8})(?:\.(?:0|[1-9][0-9]{0,8})){0,3}$`)
	purlShape = regexp.MustCompile(`^pkg:(?:npm|pypi|composer)/[A-Za-z0-9%][A-Za-z0-9%._/-]{0,250}$`)
	urlShape  = regexp.MustCompile(`^https://[a-z0-9.-]+(?:/[A-Za-z0-9._~/#-]*)?$`)
)

// index validates the snapshot and maps its packages.
func (s *Snapshot) index() error {
	if s.Schema != Schema {
		return fmt.Errorf("unknown schema %q", s.Schema)
	}
	if !idShape.MatchString(s.ID) {
		return fmt.Errorf("malformed id %q", s.ID)
	}
	if !isDay(s.Retrieved) {
		return fmt.Errorf("malformed retrieval date %q", s.Retrieved)
	}
	s.packages = map[string]packageRef{}
	for i := range s.Products {
		p := &s.Products[i]
		if !idShape.MatchString(p.Name) || !urlShape.MatchString(p.URL) || !isDay(p.Checked) {
			return fmt.Errorf("product %q has no valid name, address or date", p.Name)
		}
		if i > 0 && s.Products[i-1].Name >= p.Name {
			return fmt.Errorf("product %q is not in order", p.Name)
		}
		if err := checkLines(p); err != nil {
			return fmt.Errorf("product %q: %w", p.Name, err)
		}
		if len(p.Packages) == 0 {
			return fmt.Errorf("product %q has no package", p.Name)
		}
		for _, pkg := range p.Packages {
			key := purlKey(pkg.PURL)
			if key == "" {
				return fmt.Errorf("product %q: malformed package %q", p.Name, pkg.PURL)
			}
			if _, taken := s.packages[key]; taken {
				return fmt.Errorf("package %q is listed twice", pkg.PURL)
			}
			for _, r := range pkg.Lines {
				if !p.has(r[0]) || !p.has(r[1]) || compareLines(r[0], r[1]) > 0 {
					return fmt.Errorf("package %q has the malformed line range %q", pkg.PURL, r)
				}
			}
			s.packages[key] = packageRef{product: p, lines: pkg.Lines}
		}
	}
	return nil
}

func checkLines(p *Product) error {
	if len(p.Lines) == 0 {
		return errors.New("no lines")
	}
	for i, l := range p.Lines {
		if !lineShape.MatchString(l.Line) {
			return fmt.Errorf("malformed line %q", l.Line)
		}
		if i > 0 && compareLines(p.Lines[i-1].Line, l.Line) >= 0 {
			return fmt.Errorf("line %q is not in order", l.Line)
		}
		if _, _, ok := parseEnd(l.Until); l.Until != "" && !ok {
			return fmt.Errorf("line %q has the malformed date %q", l.Line, l.Until)
		}
		if l.Until != "" && l.Ended {
			return fmt.Errorf("line %q has a date and is marked ended", l.Line)
		}
		if (l.Source == "") != (l.Checked == "") || l.Source != "" && (!urlShape.MatchString(l.Source) || !isDay(l.Checked)) {
			return fmt.Errorf("line %q has a malformed source", l.Line)
		}
	}
	return nil
}

func (p *Product) has(line string) bool {
	return slices.ContainsFunc(p.Lines, func(l Line) bool { return l.Line == line })
}

// parseEnd reads a day or a month and returns its first and last day.
func parseEnd(value string) (first, last time.Time, ok bool) {
	if t, err := time.Parse(time.DateOnly, value); err == nil {
		return t, t, true
	}
	if t, err := time.Parse("2006-01", value); err == nil {
		return t, t.AddDate(0, 1, -1), true
	}
	return time.Time{}, time.Time{}, false
}

func isDay(value string) bool {
	_, err := time.Parse(time.DateOnly, value)
	return err == nil
}

// day is the calendar day of an instant in UTC.
func day(at time.Time) time.Time { return at.UTC().Truncate(24 * time.Hour) }

// purlKey is the lookup key of a package URL without a version, or "" when it is malformed.
func purlKey(purl string) string {
	if !purlShape.MatchString(purl) {
		return ""
	}
	kind, name, _ := strings.Cut(strings.TrimPrefix(purl, "pkg:"), "/")
	name = strings.ReplaceAll(name, "%40", "@")
	if strings.Contains(name, "%") {
		return ""
	}
	return packageKey(kind, name)
}
