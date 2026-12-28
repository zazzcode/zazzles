package freshness

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
)

// Interpretations of each runtime's end dates, recorded in the snapshot as provenance.
const (
	nodeInterpretation   = "schedule.json end is the first unsupported day, 00:00 UTC"
	pythonInterpretation = "python-releases.toml end-of-life is the first unsupported day, 00:00 UTC; a scheduled YYYY-MM-01 value states the month only"
	phpInterpretation    = "branches.inc get_branch_support_state returns eol when now >= security at midnight; security is the first unsupported day, 00:00 UTC"
	javaInterpretation   = "OpenJDK states which lines it maintains and no end date; a line that is not long-term ends six months after its release once the next feature release is out, by the release model of the JDK Project"
)

// sourceManifest is testdata/schedule-sources/sources.json: the snapshot's id and retrieval
// date, the committed files with their digests, and each upstream source's identity.
type sourceManifest struct {
	ID        string `json:"id"`
	Retrieved string `json:"retrieved"`
	Files     []struct {
		Name   string `json:"name"`
		SHA256 string `json:"sha256"`
		Bytes  int    `json:"bytes"`
	} `json:"files"`
	Sources []upstreamSource `json:"sources"`
}

type upstreamSource struct {
	Runtime       string  `json:"runtime"`
	Repository    *string `json:"repository"`
	Path          *string `json:"path"`
	Commit        *string `json:"commit"`
	CommitterDate *string `json:"committer_date"`
	SHA256        *string `json:"sha256"`
	Bytes         *int    `json:"bytes"`
	URL           string  `json:"url"`
	License       string  `json:"license"`
	Retrieved     string  `json:"retrieved"`
	CommittedAs   string  `json:"committed_as"`
	Notes         string  `json:"notes"`
}

// GenerateSnapshot builds the canonical snapshot from the pinned sources: the committed
// Python files, the Node, PHP and Java transcriptions, and sources.json. Every committed file's
// SHA-256 and byte count must equal sources.json, and every derived value must agree with
// the rules it is checked against.
func GenerateSnapshot(sources fs.FS) ([]byte, error) {
	manifestData, err := fs.ReadFile(sources, "sources.json")
	if err != nil {
		return nil, err
	}
	var manifest sourceManifest
	if err := strictJSON(manifestData, &manifest); err != nil {
		return nil, fmt.Errorf("sources.json: %w", err)
	}
	files := map[string][]byte{}
	fileDigests := map[string]string{}
	for _, file := range manifest.Files {
		data, err := fs.ReadFile(sources, file.Name)
		if err != nil {
			return nil, err
		}
		if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != file.SHA256 || len(data) != file.Bytes {
			return nil, fmt.Errorf("schedule source %s: SHA-256 or byte count differs from sources.json", file.Name)
		}
		files[file.Name] = data
		fileDigests[file.Name] = file.SHA256
	}
	retrieved := manifest.Retrieved
	snapshot := &Snapshot{Schema: snapshotSchema, ID: manifest.ID, Retrieved: &retrieved}
	for _, runtime := range snapshotRuntimes {
		rt := RuntimeSchedule{Runtime: runtime, Boundary: snapshotBoundary}
		var upstream []upstreamSource
		for _, source := range manifest.Sources {
			if source.Runtime != runtime {
				continue
			}
			data, ok := files[source.CommittedAs]
			if !ok {
				return nil, fmt.Errorf("schedule source %s is not a listed file", source.CommittedAs)
			}
			digest := source.SHA256
			if runtime == "python" && (digest == nil || *digest != fileDigests[source.CommittedAs] ||
				source.Bytes == nil || *source.Bytes != len(data)) {
				return nil, fmt.Errorf("schedule source %s: upstream identity differs from the verified file", source.CommittedAs)
			}
			if digest == nil {
				// A page is not hashed; its identity is the committed transcription's digest.
				digest = new(fileDigests[source.CommittedAs])
			}
			rt.Sources = append(rt.Sources, ScheduleSource{URL: source.URL, Revision: source.Commit, SHA256: *digest, Retrieved: new(source.Retrieved)})
			upstream = append(upstream, source)
		}
		switch runtime {
		case "node":
			rt.Interpretation = nodeInterpretation
			rt.Lines, err = nodeLines(files["node-schedule-facts.json"], upstream)
		case "python":
			rt.Interpretation = pythonInterpretation
			rt.Lines, err = pythonLines(files["python-releases.toml"], files["pep-0790.rst"])
		case "php":
			rt.Interpretation = phpInterpretation
			rt.Lines, err = phpLines(files["php-facts.json"])
		case javaRuntime:
			rt.Interpretation = javaInterpretation
			rt.Lines, err = javaLines(files["java-facts.json"])
		}
		if err != nil {
			return nil, err
		}
		snapshot.Runtimes = append(snapshot.Runtimes, rt)
	}
	data := Canonical(snapshot)
	loaded, err := LoadSnapshot(data)
	if err != nil {
		return nil, err
	}
	if err := loaded.Validate(); err != nil {
		return nil, err
	}
	return data, nil
}

func strictJSON(data []byte, v any) error {
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	return decoder.Decode(v)
}

func sortLines(lines []ScheduleLine) []ScheduleLine {
	slices.SortFunc(lines, func(a, b ScheduleLine) int { return CompareLineKeys(a.Line, b.Line) })
	return lines
}

// nodeLines maps each schedule.json key vN to line N: release = start, prerelease_start =
// alpha, lts_start = lts, active_end = maintenance, security_end = end. A line whose start is
// after the pinned commit's date is provisional.
func nodeLines(data []byte, upstream []upstreamSource) ([]ScheduleLine, error) {
	var facts struct {
		Transcription string          `json:"transcription"`
		Lines         json.RawMessage `json:"lines"`
	}
	if err := strictJSON(data, &facts); err != nil {
		return nil, fmt.Errorf("node-schedule-facts.json: %w", err)
	}
	if len(upstream) != 1 || upstream[0].CommitterDate == nil || len(*upstream[0].CommitterDate) < 10 {
		return nil, fmt.Errorf("node source needs one pinned commit with its committer date")
	}
	committed := (*upstream[0].CommitterDate)[:10]
	var lines []ScheduleLine
	decoder := json.NewDecoder(bytes.NewReader(facts.Lines))
	decoder.DisallowUnknownFields()
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		return nil, fmt.Errorf("node-schedule-facts.json: lines must be an object")
	}
	seen := map[string]bool{}
	for decoder.More() {
		token, err := decoder.Token()
		key, ok := token.(string)
		if err != nil || !ok {
			return nil, fmt.Errorf("node-schedule-facts.json: invalid line key")
		}
		if seen[key] {
			return nil, fmt.Errorf("node-schedule-facts.json: duplicate node line %s", key)
		}
		seen[key] = true
		line, ok := strings.CutPrefix(key, "v")
		if !ok {
			return nil, fmt.Errorf("node line key %q", key)
		}
		var row struct {
			Alpha       *string `json:"alpha"`
			Start       string  `json:"start"`
			LTS         *string `json:"lts"`
			Maintenance *string `json:"maintenance"`
			End         string  `json:"end"`
		}
		if err := decoder.Decode(&row); err != nil {
			return nil, fmt.Errorf("node-schedule-facts.json: %s: %w", key, err)
		}
		if row.LTS != nil && !dayShape.MatchString(*row.LTS) {
			return nil, fmt.Errorf("node %s lts %q is not a day", line, *row.LTS)
		}
		lines = append(lines, ScheduleLine{Line: line, Release: row.Start, PrereleaseStart: row.Alpha, LTSStart: row.LTS,
			ActiveEnd: row.Maintenance, SecurityEnd: row.End, Provisional: row.Start > committed})
	}
	return sortLines(lines), nil
}

var pep790Final = regexp.MustCompile(`(?m)^- 3\.15\.0 final: ([A-Za-z]+), ([0-9]{4}-[0-9]{2}-[0-9]{2})$`)

// pythonLines reads each [metadata."X.Y"] table: release = first-release, prerelease_start =
// the first [[release."X.Y"]] stage naming an alpha, active_end = end-of-bugfix, security_end
// = end-of-life. A scheduled end (its phase not over by the line's status) on day 01 states
// the month only. Status feature or prerelease marks the line provisional.
func pythonLines(data, pep []byte) ([]ScheduleLine, error) {
	var doc struct {
		Metadata map[string]struct {
			Status      string          `toml:"status"`
			First       *toml.LocalDate `toml:"first-release"`
			EndOfBugfix *toml.LocalDate `toml:"end-of-bugfix"`
			EndOfLife   *toml.LocalDate `toml:"end-of-life"`
		} `toml:"metadata"`
		Release map[string][]struct {
			Stage string         `toml:"stage"`
			Date  toml.LocalDate `toml:"date"`
		} `toml:"release"`
	}
	if err := toml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("python-releases.toml: %w", err)
	}
	var lines []ScheduleLine
	for key, meta := range doc.Metadata {
		if meta.First == nil || meta.EndOfBugfix == nil || meta.EndOfLife == nil {
			return nil, fmt.Errorf("python %s lacks a release or end date", key)
		}
		line := ScheduleLine{Line: key, Release: meta.First.String(), Provisional: meta.Status == "feature" || meta.Status == "prerelease"}
		for _, release := range doc.Release[key] {
			if strings.Contains(release.Stage, "alpha") {
				line.PrereleaseStart = new(release.Date.String())
				break
			}
		}
		bugfixScheduled := slices.Contains([]string{"feature", "prerelease", "bugfix"}, meta.Status)
		line.ActiveEnd = new(pythonEnd(*meta.EndOfBugfix, bugfixScheduled))
		line.SecurityEnd = pythonEnd(*meta.EndOfLife, meta.Status != "end-of-life")
		lines = append(lines, line)
	}
	lines = sortLines(lines)
	i := slices.IndexFunc(lines, func(l ScheduleLine) bool { return l.Line == "3.15" })
	match := pep790Final.FindSubmatch(pep)
	if i < 0 || match == nil || string(match[2]) != lines[i].Release {
		return nil, fmt.Errorf("pep-0790.rst does not state the 3.15 first-release date")
	}
	if day, _ := parseDay(lines[i].Release); day.Weekday().String() != string(match[1]) {
		return nil, fmt.Errorf("pep-0790.rst names another weekday for 3.15.0 final")
	}
	return lines, nil
}

func pythonEnd(date toml.LocalDate, scheduled bool) string {
	if scheduled && date.Day == 1 {
		return fmt.Sprintf("%04d-%02d", date.Year, date.Month)
	}
	return date.String()
}

// phpFacts is php-facts.json: the page table and the transcribed $BRANCHES overrides.
type phpFacts struct {
	Transcription string            `json:"transcription"`
	Retrieved     string            `json:"retrieved"`
	Pages         map[string]string `json:"pages"`
	Branches      []struct {
		Branch          string  `json:"branch"`
		Release         string  `json:"release"`
		ReleasePage     string  `json:"release_page"`
		ActiveEnd       *string `json:"active_end"`
		ActiveEndPage   *string `json:"active_end_page"`
		SecurityEnd     string  `json:"security_end"`
		SecurityEndPage string  `json:"security_end_page"`
	} `json:"branches"`
	Overrides []struct {
		Branch   string  `json:"branch"`
		Stable   *string `json:"stable"`
		Security *string `json:"security"`
		Date     *string `json:"date"`
	} `json:"overrides"`
}

// phpLines applies the php.net end-date rules to each transcribed branch and requires every
// computed value to equal the transcription. Security support ends three years after the
// release before 8.1 and on December 31 of the release year plus four from 8.1. Active
// support ends two years after the release, extended to December 31 from 8.2. An override
// wins. A branch released after the page retrieval date is provisional.
func phpLines(data []byte) ([]ScheduleLine, error) {
	var facts phpFacts
	if err := strictJSON(data, &facts); err != nil {
		return nil, fmt.Errorf("php-facts.json: %w", err)
	}
	overrides := map[string]int{}
	for i, o := range facts.Overrides {
		overrides[o.Branch] = i
	}
	var lines []ScheduleLine
	for _, branch := range facts.Branches {
		release, ok := parseDay(branch.Release)
		if !ok {
			return nil, fmt.Errorf("php %s release %q", branch.Branch, branch.Release)
		}
		active, security := phpBugEnd(branch.Branch, release), phpSecurityEnd(branch.Branch, release)
		if i, ok := overrides[branch.Branch]; ok {
			o := facts.Overrides[i]
			if o.Stable != nil {
				active = *o.Stable
			}
			if o.Security != nil {
				security = *o.Security
			}
			if o.Date != nil && *o.Date != branch.Release {
				return nil, fmt.Errorf("php %s date override %s differs from the release %s", branch.Branch, *o.Date, branch.Release)
			}
		}
		if branch.ActiveEnd != nil && *branch.ActiveEnd != active || branch.SecurityEnd != security {
			return nil, fmt.Errorf("php %s transcribed ends differ from the branches.inc rules (%s, %s)", branch.Branch, active, security)
		}
		lines = append(lines, ScheduleLine{Line: branch.Branch, Release: branch.Release, ActiveEnd: new(active),
			SecurityEnd: security, Provisional: branch.Release > facts.Retrieved})
	}
	if len(lines) == 0 {
		return nil, fmt.Errorf("php-facts.json lists no branch")
	}
	oldestSecurity := sortLines(lines)[0].SecurityEnd
	// Every listed override's branch is older than the oldest transcribed branch and lost
	// security support before it, so older_than_oldest_listed_eol holds for them.
	for _, o := range facts.Overrides {
		if o.Security != nil && *o.Security >= oldestSecurity {
			return nil, fmt.Errorf("php %s security override %s does not precede the oldest listed end %s", o.Branch, *o.Security, oldestSecurity)
		}
	}
	return lines, nil
}

func phpBugEnd(branch string, release time.Time) string {
	end := release.AddDate(2, 0, 0)
	if CompareLineKeys(branch, "8.2") >= 0 {
		end = time.Date(end.Year(), 12, 31, 0, 0, 0, 0, time.UTC)
	}
	return end.Format(time.DateOnly)
}

func phpSecurityEnd(branch string, release time.Time) string {
	if CompareLineKeys(branch, "8.1") < 0 {
		return release.AddDate(3, 0, 0).Format(time.DateOnly)
	}
	return time.Date(release.Year()+4, 12, 31, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
}

// javaModelPage is the page that states the six-month release model and the releases under it.
const javaModelPage = "releases"

// javaLines reads the transcribed lines. A line that is not long-term and is released under the
// six-month model ends six months after its release when the next line is released too. The page
// of a line is the one that states its upstream state, or the page of the release model when that
// model alone ends the line: the list of active update releases lags behind it.
func javaLines(data []byte) ([]ScheduleLine, error) {
	var facts struct {
		Transcription string            `json:"transcription"`
		Retrieved     string            `json:"retrieved"`
		Pages         map[string]string `json:"pages"`
		LongTerm      []string          `json:"long_term"`
		Lines         []struct {
			Line         string `json:"line"`
			Release      string `json:"release"`
			ReleasePage  string `json:"release_page"`
			Upstream     string `json:"upstream"`
			UpstreamPage string `json:"upstream_page"`
		} `json:"lines"`
	}
	if err := strictJSON(data, &facts); err != nil {
		return nil, fmt.Errorf("java-facts.json: %w", err)
	}
	var lines []ScheduleLine
	for i, row := range facts.Lines {
		release, ok := parseDay(row.Release)
		if !ok || facts.Pages[row.ReleasePage] == "" || facts.Pages[row.UpstreamPage] == "" {
			return nil, fmt.Errorf("java %s lacks a release date or a page", row.Line)
		}
		if row.Release > facts.Retrieved {
			return nil, fmt.Errorf("java %s is not released on the retrieval date", row.Line)
		}
		line := ScheduleLine{Line: row.Line, Release: row.Release, LongTerm: slices.Contains(facts.LongTerm, row.Line),
			Upstream: row.Upstream, Page: facts.Pages[row.UpstreamPage]}
		if !line.LongTerm && row.ReleasePage == javaModelPage && i+1 < len(facts.Lines) {
			line.SecurityEnd = release.AddDate(0, 6, 0).Format(time.DateOnly)
			if line.Upstream != upstreamRetired {
				line.Page = facts.Pages[javaModelPage]
			}
		}
		lines = append(lines, line)
	}
	for _, name := range facts.LongTerm {
		if !slices.ContainsFunc(lines, func(l ScheduleLine) bool { return l.Line == name }) {
			return nil, fmt.Errorf("java-facts.json: long-term line %s is not listed", name)
		}
	}
	return lines, nil
}
