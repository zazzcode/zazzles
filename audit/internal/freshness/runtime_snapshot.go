package freshness

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// snapshotSchema identifies a runtime schedule snapshot document.
const snapshotSchema = "zazzles.audit.runtime-schedules/v1"

// snapshotBoundary is the one boundary rule every runtime follows: an end date is the first
// unsupported day at 00:00 UTC.
const snapshotBoundary = "end_is_first_unsupported_day"

// snapshotLimit bounds the bytes of a saved snapshot a reader accepts.
const snapshotLimit = 1 << 20

// snapshotRuntimes is the canonical runtime order. A snapshot saved before Java was recorded
// ends with PHP, so only the runtimes before Java have to be listed.
var snapshotRuntimes = []string{"node", "python", "php", javaRuntime}

const javaRuntime = "java"

// The upstream states of a Java line. OpenJDK publishes a state and no end date.
const (
	upstreamMaintained = "maintained"
	upstreamRetired    = "retired"
	upstreamUnknown    = "unknown"
)

//go:embed runtime-schedules.json
var embeddedSnapshotJSON []byte

//go:embed legacy-2026-12-07.json
var legacySnapshotJSON []byte

// Snapshot is a versioned runtime schedule document: each runtime's lines with release,
// prerelease and end dates, their precision and each source's identity. Its identity is the
// ID plus the SHA-256 of its exact bytes.
type Snapshot struct {
	Schema    string            `json:"schema"`
	ID        string            `json:"id"`
	Retrieved *string           `json:"retrieved"`
	Runtimes  []RuntimeSchedule `json:"runtimes"`
	raw       []byte
}

// RuntimeSchedule is one runtime's lines and the sources they were taken from.
type RuntimeSchedule struct {
	Runtime        string           `json:"runtime"`
	Boundary       string           `json:"boundary"`
	Interpretation string           `json:"interpretation"`
	Sources        []ScheduleSource `json:"sources"`
	Lines          []ScheduleLine   `json:"lines"`
}

// ScheduleSource identifies one source: a pinned file at a commit, or a page whose identity is
// the digest of its committed transcription.
type ScheduleSource struct {
	URL       string  `json:"url"`
	Revision  *string `json:"revision"`
	SHA256    string  `json:"sha256"`
	Retrieved *string `json:"retrieved"`
}

// ScheduleLine is one release line. Release, PrereleaseStart and LTSStart are days; ActiveEnd
// and SecurityEnd are a day (YYYY-MM-DD) or a month (YYYY-MM) as the source states them.
// LTSStart is the day a Node.js line enters long-term support; it is omitted when absent, so a
// snapshot saved before it was recorded keeps its canonical bytes. The fields after Provisional
// are Java's: whether the line is long-term, its upstream state, and the URL of the source that
// its status rests on. A Java line has a SecurityEnd only when it is not long-term and a later
// feature release is out.
type ScheduleLine struct {
	Line            string  `json:"line"`
	Release         string  `json:"release"`
	PrereleaseStart *string `json:"prerelease_start"`
	LTSStart        *string `json:"lts_start,omitempty"`
	ActiveEnd       *string `json:"active_end"`
	SecurityEnd     string  `json:"security_end,omitempty"`
	Provisional     bool    `json:"provisional"`
	LongTerm        bool    `json:"long_term,omitempty"`
	Upstream        string  `json:"upstream,omitempty"`
	Page            string  `json:"page,omitempty"`
}

// LineStatus is the support status of a version's line at an instant, with its reasons.
// End and Precision describe the line's security end when the line is listed.
type LineStatus struct {
	Line, Status, End, Precision string
	Reasons                      []string
}

var (
	embeddedOnce, legacyOnce sync.Once
	embedded, legacy         *Snapshot
)

// Embedded returns the snapshot built into this binary. It panics when the embedded bytes are
// invalid, which TestRuntimeSnapshotGenerated rules out.
func Embedded() *Snapshot {
	embeddedOnce.Do(func() { embedded = mustLoad(embeddedSnapshotJSON) })
	return embedded
}

// Legacy returns the canonical form of the schedule tables builds embedded before bundles saved
// their snapshot, which a bundle without a saved snapshot is evaluated on.
func Legacy() *Snapshot {
	legacyOnce.Do(func() { legacy = mustLoad(legacySnapshotJSON) })
	return legacy
}

func mustLoad(data []byte) *Snapshot {
	s, err := LoadSnapshot(data)
	if err == nil {
		err = s.Validate()
	}
	if err != nil {
		panic("freshness: invalid embedded runtime schedule snapshot: " + err.Error())
	}
	return s
}

// LoadSnapshot decodes a snapshot strictly and keeps its exact bytes. It does not validate the
// snapshot's rules; Validate does.
func LoadSnapshot(data []byte) (*Snapshot, error) {
	if len(data) > snapshotLimit {
		return nil, &scheduleError{Code: "schedule_too_large"}
	}
	s, err := decodeSnapshot(data)
	if err != nil {
		return nil, err
	}
	s.raw = bytes.Clone(data)
	return s, nil
}

// CanonicalSnapshot decodes a snapshot held in another document, which may indent it, and
// keeps its canonical bytes, the bytes its identity and size are measured on. The caller bounds
// data. It does not validate the snapshot's rules; Validate does.
func CanonicalSnapshot(data []byte) (*Snapshot, error) {
	s, err := decodeSnapshot(data)
	if err != nil {
		return nil, err
	}
	s.raw = Canonical(s)
	if len(s.raw) > snapshotLimit {
		return nil, &scheduleError{Code: "schedule_too_large"}
	}
	return s, nil
}

func decodeSnapshot(data []byte) (*Snapshot, error) {
	var s Snapshot
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&s); err != nil || decoder.Decode(new(any)) != io.EOF {
		return nil, &scheduleError{Code: "schedule_malformed"}
	}
	return &s, nil
}

// Canonical encodes a snapshot as compact JSON with keys in the documented order, no HTML
// escaping and one trailing newline.
func Canonical(s *Snapshot) []byte {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(s)
	return out.Bytes()
}

// Bytes returns the snapshot's exact bytes: the bytes it was loaded from.
func (s *Snapshot) Bytes() []byte { return s.raw }

// SHA256 is the lowercase hex digest of the snapshot's exact bytes.
func (s *Snapshot) SHA256() string {
	sum := sha256.Sum256(s.raw)
	return hex.EncodeToString(sum[:])
}

// isLegacy reports whether the snapshot is a legacy conversion, whose dates were not retrieved.
func (s *Snapshot) isLegacy() bool { return strings.HasPrefix(s.ID, "legacy-") }

// Runtime returns a runtime's schedule, or nil when the snapshot does not list it.
func (s *Snapshot) Runtime(runtime string) *RuntimeSchedule {
	for i := range s.Runtimes {
		if s.Runtimes[i].Runtime == runtime {
			return &s.Runtimes[i]
		}
	}
	return nil
}

// SourceURL is the URL of a runtime's first source, "" when the runtime is not listed.
func (s *Snapshot) SourceURL(runtime string) string {
	if rt := s.Runtime(runtime); rt != nil && len(rt.Sources) > 0 {
		return rt.Sources[0].URL
	}
	return ""
}

// LineSource is the source that the status of a version's line rests on: the page of its line,
// or the runtime's first source when the line names no page. It is nil for an unlisted runtime.
func (s *Snapshot) LineSource(runtime, version string) *ScheduleSource {
	rt := s.Runtime(runtime)
	if rt == nil || len(rt.Sources) == 0 {
		return nil
	}
	key := LineKey(runtime, version)
	if i := slices.IndexFunc(rt.Lines, func(l ScheduleLine) bool { return l.Line == key }); i >= 0 {
		page := rt.Lines[i].Page
		if at := slices.IndexFunc(rt.Sources, func(source ScheduleSource) bool { return source.URL == page }); at >= 0 {
			return &rt.Sources[at]
		}
	}
	return &rt.Sources[0]
}

// scheduleError is a validation failure with a stable code.
type scheduleError struct {
	Code, Detail string
}

func (e *scheduleError) Error() string {
	if e.Detail == "" {
		return e.Code
	}
	return e.Code + ": " + e.Detail
}

func invalid(code, format string, args ...any) error {
	return &scheduleError{Code: code, Detail: fmt.Sprintf(format, args...)}
}

var (
	dayShape      = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)
	monthShape    = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}$`)
	hexDigest     = regexp.MustCompile(`^[0-9a-f]{64}$`)
	hexRevision   = regexp.MustCompile(`^[0-9a-f]{40}$`)
	javaLineShape = regexp.MustCompile(`^[1-9][0-9]*$`)
	nodeLineShape = regexp.MustCompile(`^(?:0\.[0-9]+|[1-9][0-9]*)$`)
	minorShape    = regexp.MustCompile(`^[0-9]+\.[0-9]+$`)
)

// Validate checks the snapshot's schema, boundary, runtimes, source identities, line order,
// gaps, date shapes and order, retrieval dates and canonical bytes. It reads no clock.
func (s *Snapshot) Validate() error {
	if s.Schema != snapshotSchema {
		return invalid("schedule_unknown_schema", "%q", s.Schema)
	}
	if s.ID == "" || strings.ContainsAny(s.ID, "/\\ ") {
		return invalid("schedule_malformed", "id %q", s.ID)
	}
	if err := s.checkRetrieved("snapshot", s.Retrieved); err != nil {
		return err
	}
	next := 0
	for _, rt := range s.Runtimes {
		at := slices.Index(snapshotRuntimes, rt.Runtime)
		if at < next {
			return invalid("schedule_unknown_runtime", "%q out of order or unknown", rt.Runtime)
		}
		next = at + 1
		if rt.Boundary != snapshotBoundary {
			return invalid("schedule_unknown_boundary", "%s %q", rt.Runtime, rt.Boundary)
		}
		if err := s.checkSources(rt); err != nil {
			return err
		}
		if err := checkLines(rt); err != nil {
			return err
		}
	}
	// Runtimes are known and in order, so the count tells whether every runtime is listed.
	required := len(snapshotRuntimes)
	if s.Runtime(javaRuntime) == nil {
		required--
	}
	if len(s.Runtimes) != required {
		return invalid("schedule_missing_runtime", "%d of %d runtimes listed", len(s.Runtimes), len(snapshotRuntimes))
	}
	if !bytes.Equal(Canonical(s), s.raw) {
		return invalid("schedule_non_canonical", "bytes differ from the canonical encoding")
	}
	return nil
}

func (s *Snapshot) checkRetrieved(what string, retrieved *string) error {
	if retrieved == nil {
		if !s.isLegacy() {
			return invalid("schedule_retrieved_missing", "%s", what)
		}
		return nil
	}
	if _, ok := parseDay(*retrieved); !ok {
		return invalid("schedule_malformed_date", "%s retrieved %q", what, *retrieved)
	}
	return nil
}

func (s *Snapshot) checkSources(rt RuntimeSchedule) error {
	if len(rt.Sources) == 0 {
		return invalid("schedule_missing_source_identity", "%s has no source", rt.Runtime)
	}
	for _, source := range rt.Sources {
		if source.URL == "" || !hexDigest.MatchString(source.SHA256) ||
			source.Revision != nil && !hexRevision.MatchString(*source.Revision) {
			return invalid("schedule_missing_source_identity", "%s source %q", rt.Runtime, source.URL)
		}
		if err := s.checkRetrieved(rt.Runtime+" source", source.Retrieved); err != nil {
			return err
		}
	}
	return nil
}

func checkLines(rt RuntimeSchedule) error {
	if len(rt.Lines) == 0 {
		return invalid("schedule_malformed", "%s has no lines", rt.Runtime)
	}
	shape := minorShape
	switch rt.Runtime {
	case "node":
		shape = nodeLineShape
	case javaRuntime:
		shape = javaLineShape
	}
	for i, line := range rt.Lines {
		if !shape.MatchString(line.Line) {
			return invalid("schedule_malformed_line", "%s %q", rt.Runtime, line.Line)
		}
		if i > 0 {
			switch c := CompareLineKeys(rt.Lines[i-1].Line, line.Line); {
			case c == 0:
				return invalid("schedule_duplicate_line", "%s %s", rt.Runtime, line.Line)
			case c > 0:
				return invalid("schedule_unsorted_lines", "%s %s after %s", rt.Runtime, line.Line, rt.Lines[i-1].Line)
			}
		}
		if err := checkUpstream(rt, line); err != nil {
			return err
		}
		if err := checkLineDates(rt.Runtime, line); err != nil {
			return err
		}
	}
	return checkGaps(rt)
}

// checkUpstream requires the upstream state and a listed page on a Java line, and neither on a
// line of another runtime.
func checkUpstream(rt RuntimeSchedule, line ScheduleLine) error {
	if rt.Runtime != javaRuntime {
		if line.LongTerm || line.Upstream != "" || line.Page != "" {
			return invalid("schedule_malformed", "%s %s has an upstream state", rt.Runtime, line.Line)
		}
		return nil
	}
	if !slices.Contains([]string{upstreamMaintained, upstreamRetired, upstreamUnknown}, line.Upstream) ||
		!slices.ContainsFunc(rt.Sources, func(source ScheduleSource) bool { return source.URL == line.Page }) {
		return invalid("schedule_malformed", "%s %s upstream %q page %q", rt.Runtime, line.Line, line.Upstream, line.Page)
	}
	return nil
}

func checkLineDates(runtime string, line ScheduleLine) error {
	release, ok := parseDay(line.Release)
	if !ok {
		return invalid("schedule_malformed_date", "%s %s release %q", runtime, line.Line, line.Release)
	}
	if line.PrereleaseStart != nil {
		start, ok := parseDay(*line.PrereleaseStart)
		if !ok {
			return invalid("schedule_malformed_date", "%s %s prerelease_start %q", runtime, line.Line, *line.PrereleaseStart)
		}
		if !start.Before(release) {
			return invalid("schedule_date_order", "%s %s prerelease_start is not before release", runtime, line.Line)
		}
	}
	if runtime == javaRuntime && line.SecurityEnd == "" {
		return nil
	}
	security, ok := parseEnd(line.SecurityEnd)
	if !ok {
		return invalid("schedule_malformed_date", "%s %s security_end %q", runtime, line.Line, line.SecurityEnd)
	}
	if line.LTSStart != nil {
		if runtime != "node" {
			return invalid("schedule_malformed", "%s %s lts_start on a runtime without LTS lines", runtime, line.Line)
		}
		lts, ok := parseDay(*line.LTSStart)
		if !ok {
			return invalid("schedule_malformed_date", "%s %s lts_start %q", runtime, line.Line, *line.LTSStart)
		}
		if lts.Before(release) || !lts.Before(security.earliest) {
			return invalid("schedule_date_order", "%s %s lts_start is not within the line's support", runtime, line.Line)
		}
	}
	if line.ActiveEnd != nil {
		active, ok := parseEnd(*line.ActiveEnd)
		if !ok {
			return invalid("schedule_malformed_date", "%s %s active_end %q", runtime, line.Line, *line.ActiveEnd)
		}
		if active.earliest.Before(release) || security.earliest.Before(active.earliest) {
			return invalid("schedule_date_order", "%s %s active_end out of order", runtime, line.Line)
		}
	}
	if security.earliest.Before(release) {
		return invalid("schedule_date_order", "%s %s security_end before release", runtime, line.Line)
	}
	return nil
}

// checkGaps rejects a missing minor between a major's lowest and highest listed minor (Python,
// PHP), a missing Node major from 4 to the newest, or a missing Java line from the oldest listed;
// Node 0.x lines are exempt.
func checkGaps(rt RuntimeSchedule) error {
	if rt.Runtime == "node" || rt.Runtime == javaRuntime {
		oldest, newest := 4, 0
		if rt.Runtime == javaRuntime {
			oldest, _ = strconv.Atoi(rt.Lines[0].Line)
		}
		present := map[int]bool{}
		for _, line := range rt.Lines {
			if major, err := strconv.Atoi(line.Line); err == nil {
				present[major] = true
				newest = max(newest, major)
			}
		}
		for major := oldest; major < newest; major++ {
			if !present[major] {
				return invalid("schedule_gap", "%s %d", rt.Runtime, major)
			}
		}
		return nil
	}
	minors := map[int][]int{}
	for _, line := range rt.Lines {
		key := lineNumbers(line.Line)
		minors[key[0]] = append(minors[key[0]], key[1])
	}
	for _, major := range slices.Sorted(maps.Keys(minors)) {
		listed := minors[major]
		for minor := slices.Min(listed); minor < slices.Max(listed); minor++ {
			if !slices.Contains(listed, minor) {
				return invalid("schedule_gap", "%s %d.%d", rt.Runtime, major, minor)
			}
		}
	}
	return nil
}

// lineNumbers splits a line key into its numbers; a malformed part is -1.
func lineNumbers(line string) []int {
	var out []int
	for part := range strings.SplitSeq(line, ".") {
		n, err := strconv.Atoi(part)
		if err != nil {
			n = -1
		}
		out = append(out, n)
	}
	return out
}

// CompareLineKeys orders line keys numerically; a key that is a prefix of another sorts first,
// so Node "0" precedes "0.8".
func CompareLineKeys(a, b string) int {
	for {
		left, nextA, moreA := strings.Cut(a, ".")
		right, nextB, moreB := strings.Cut(b, ".")
		left, right = strings.TrimLeft(left, "0"), strings.TrimLeft(right, "0")
		if order := cmp.Or(cmp.Compare(len(left), len(right)), strings.Compare(left, right)); order != 0 {
			return order
		}
		switch {
		case !moreA && !moreB:
			return 0
		case !moreA:
			return -1
		case !moreB:
			return 1
		}
		a, b = nextA, nextB
	}
}
