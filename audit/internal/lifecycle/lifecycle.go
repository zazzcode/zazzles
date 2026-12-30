// Package lifecycle inventories the runtime declarations of recognized npm, pnpm, Yarn, Python, PHP
// and Java projects with bounded reads and derives each runtime's support status from a schedule
// snapshot. Lifecycle evidence is never a finding: it changes no library, count or exit code.
package lifecycle

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/maven"
	"github.com/zazzcode/zazzles/audit/internal/platform"
)

const (
	// Schema identifies the inline runtime_lifecycle object of raw/run.json.
	Schema = "zazzles.audit.runtime-lifecycle/v1"
	// Algorithm names the derivation rules; a saved object of another algorithm is derived
	// again only on request.
	Algorithm = "audit-lifecycle-1"
	// declarationCap bounds the declarations one bundle records.
	declarationCap = 2000
	// textLimit bounds a declaration's recorded text, in bytes.
	textLimit = 256
	// notReadCap bounds the unread files that the limits name.
	notReadCap = 100
)

// The limits that name what was not read. A file follows the last one.
const (
	limitDiscovery    = "runtime_discovery_limit"
	limitDeclarations = "runtime_declaration_cap"
	limitUnreadable   = "runtime_declaration_unreadable:"
)

// Raw is the runtime_lifecycle object raw/run.json holds inline: the declarations read at
// capture, the instant they were assessed at and the schedule snapshot they are read against.
type Raw struct {
	Schema       string                     `json:"schema"`
	Algorithm    string                     `json:"algorithm"`
	AssessedAt   string                     `json:"assessed_at"`
	CapturedBy   string                     `json:"captured_by"`
	Schedule     ScheduleRef                `json:"schedule"`
	Projects     []Project                  `json:"projects"`
	Declarations []model.RuntimeDeclaration `json:"declarations"`
	Limits       []string                   `json:"limits"`
}

// ScheduleRef identifies the schedule snapshot by id and the SHA-256 of its canonical bytes.
type ScheduleRef struct {
	ID     string `json:"id"`
	SHA256 string `json:"sha256"`
}

// Project is a recognized project whose runtime declarations were inventoried.
type Project struct {
	Project   string `json:"project"`
	Ecosystem string `json:"ecosystem"`
	Status    string `json:"status"`
}

// Input is what one capture reads. Files reads a target-relative file: bounded, confined to the
// target root and regular files only; a missing file reports fs.ErrNotExist.
type Input struct {
	Projects       []model.Project
	Images         []model.PlatformImage
	Steps          []platform.RuntimeStep
	Aliases        []platform.StageAlias
	Bases          []platform.ImageText
	Built          []string // the images that a build of Compose makes
	PlatformLimits []string
	Observed       []model.RuntimeObservation
	Markers        map[int]*model.PythonMarkers
	JavaLevels     map[int][]maven.JavaLevel // of a Maven project's POM files, by project index
	Unreadable     []string                  // pipeline files the platform walk could not read
	NotRead        []string                  // image files and workflows not read in full, "" for one without a name
	Files          func(rel string) ([]byte, error)
	Schedule       *freshness.Snapshot
	AssessedAt     time.Time
	CapturedBy     string
}

// site is where one declaration was read and how it binds the project.
type site struct {
	project                       model.Project
	runtime, source, file, field  string
	environment, context, binding string
	stageRole, serverRole, ref    string
	line, column, occurrence      int
	recordSHA256                  string
}

type collector struct {
	in           Input
	projects     map[projectRuntime]bool
	ancestorUses map[projectRuntime]int
	versionCache map[string]versionFileFacts
	engineCache  map[string]engineFacts
	declarations []model.RuntimeDeclaration
	limits       []string
	truncated    bool
}

type projectRuntime struct{ dir, runtime string }
type sourceLine struct {
	file string
	line int
}

func newCollector(in Input) collector {
	c := collector{in: in, projects: map[projectRuntime]bool{}, ancestorUses: map[projectRuntime]int{},
		versionCache: map[string]versionFileFacts{}, engineCache: map[string]engineFacts{}}
	for _, project := range in.Projects {
		if runtime := model.RuntimeOfEcosystem(project.Ecosystem); runtime != "" && project.Status != "excluded" {
			c.projects[projectRuntime{project.Dir, runtime}] = true
			for _, dir := range selfAndAncestors(project.Dir) {
				c.ancestorUses[projectRuntime{dir, runtime}]++
			}
		}
	}
	return c
}

// Discover inventories the runtime declarations of every recognized project. It reads only the
// files Input.Files serves and the platform walk's results; it runs nothing.
func Discover(in Input) (Raw, error) {
	if in.Schedule == nil || in.Files == nil {
		return Raw{}, errors.New("lifecycle discovery needs a schedule and a file reader")
	}
	c := newCollector(in)
	raw := Raw{Schema: Schema, Algorithm: Algorithm, AssessedAt: in.AssessedAt.UTC().Format(time.RFC3339Nano),
		CapturedBy: in.CapturedBy, Schedule: ScheduleRef{ID: in.Schedule.ID, SHA256: in.Schedule.SHA256()},
		Projects: []Project{}}
	containers := c.containerSites()
	for i, p := range in.Projects {
		runtime := RuntimeOf(p.Ecosystem, in.Schedule)
		if runtime == "" {
			continue
		}
		if p.Status == "excluded" {
			c.limits = append(c.limits, "runtime_project_excluded:"+p.Dir)
			continue
		}
		raw.Projects = append(raw.Projects, Project{Project: p.Dir, Ecosystem: p.Ecosystem, Status: "recognized"})
		switch runtime {
		case "node":
			c.node(p)
		case "python":
			c.python(p, in.Markers[i])
		case "php":
			c.php(p)
		case javaRuntime:
			c.java(p, in.JavaLevels[i])
			for _, file := range in.Unreadable {
				c.limits = append(c.limits, limitUnreadable+file)
			}
		}
		c.attachContainers(p, runtime, containers)
		c.setupSteps(p, runtime)
		c.observed(p, runtime)
	}
	if slices.ContainsFunc(in.PlatformLimits, func(limit string) bool {
		return limit == "platform_discovery_limit" || limit == "platform_discovery_incomplete"
	}) {
		c.limits = append(c.limits, limitDiscovery)
	}
	c.notRead(raw.Projects)
	c.trimDeclarations()
	if c.truncated {
		c.limits = append(c.limits, limitDeclarations)
	}
	raw.Declarations = append([]model.RuntimeDeclaration{}, c.declarations...)
	raw.Limits = sortedSet(c.limits)
	return raw, nil
}

// notRead names the image files and workflows that the platform walk did not read in full, when there is
// a project whose version they could state.
func (c *collector) notRead(projects []Project) {
	if !slices.ContainsFunc(projects, func(p Project) bool {
		return hasOrder(model.RuntimeOfEcosystem(p.Ecosystem))
	}) {
		return
	}
	named := 0
	for _, file := range slices.Compact(slices.Clone(c.in.NotRead)) {
		if file == "" || named == notReadCap {
			c.limits = append(c.limits, limitDiscovery)
			continue
		}
		c.limits = append(c.limits, limitUnreadable+file)
		named++
	}
}

// read returns a declaration file; an absent file is silent, an unreadable one a limit.
func (c *collector) read(rel string) ([]byte, bool) {
	data, ok, _ := c.lookup(rel)
	return data, ok
}

// lookup reads a declaration file and also reports whether it is present, readable or not, so
// an unreadable nearest file is never replaced by an ancestor's.
func (c *collector) lookup(rel string) (data []byte, ok, present bool) {
	data, err := c.in.Files(rel)
	switch {
	case err == nil:
		return data, true, true
	case errors.Is(err, fs.ErrNotExist):
		return nil, false, false
	}
	c.limits = append(c.limits, limitUnreadable+rel)
	return nil, false, true
}

// add records a declaration of text read at a site. The text is cleaned first and normalize
// reads the cleaned text, so the saved text always normalizes to the saved form; text cut to
// the size limit is oversized and states no line.
func (c *collector) add(s site, text string, normalize func(cleaned string) norm) {
	text, n := normalizeDeclaration(text, normalize)
	c.addNormalized(s, text, n)
}

func normalizeDeclaration(text string, normalize func(cleaned string) norm) (string, norm) {
	cleaned, oversized := cleanText(text)
	if oversized {
		return cleaned, norm{kind: "unresolved", limits: []string{"declaration_oversized"}}
	}
	return cleaned, normalize(cleaned)
}

func (c *collector) addNormalized(s site, text string, n norm) {
	d := model.RuntimeDeclaration{
		ID: declarationID(s), Project: s.project.Dir, Runtime: s.runtime, Source: s.source, File: s.file,
		Line: s.line, Field: s.field, Environment: s.environment, Context: s.context, StageRole: s.stageRole,
		ServerRole: s.serverRole, Binding: s.binding, Declaration: text, Kind: n.kind,
		Normalized: append([]string{}, n.lines...), Marker: n.marker, ResolvesTo: n.resolves, Ref: s.ref, RecordSHA256: s.recordSHA256,
		Limits: sortedSet(n.limits),
	}
	c.declarations = append(c.declarations, d)
	// Keep the first declarations in canonical order without retaining the whole inventory.
	// Sorting a batch at twice the cap amortizes the work across new declarations.
	if len(c.declarations) == 2*declarationCap {
		c.trimDeclarations()
	}
}

func (c *collector) trimDeclarations() {
	sortDeclarations(c.declarations)
	if len(c.declarations) > declarationCap {
		clear(c.declarations[declarationCap:])
		c.declarations = c.declarations[:declarationCap]
		c.truncated = true
	}
}

func declarationID(s site) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{s.project.Dir, s.runtime, s.source, s.file,
		strconv.Itoa(s.line), strconv.Itoa(s.column), strconv.Itoa(s.occurrence)}, "|")))
	return "rd:" + hex.EncodeToString(sum[:])
}

// cleanText removes nonprinting runes, including byte order marks and zero-width runes, and
// local paths, then bounds the text to textLimit bytes; it reports whether the cleaned text was
// longer than that and was cut.
func cleanText(text string) (string, bool) {
	cleaned := strings.TrimSpace(model.CleanTextUnbounded(text))
	if len(cleaned) <= textLimit {
		return cleaned, false
	}
	for len(cleaned) > textLimit {
		_, size := utf8.DecodeLastRuneInString(cleaned)
		cleaned = cleaned[:len(cleaned)-size]
	}
	return cleaned, true
}

// selfAndAncestors lists a project directory and its ancestors inside the target, nearest first.
func selfAndAncestors(dir string) []string {
	dirs := []string{dir}
	for dir != "." && dir != "" {
		parent := path.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
		dirs = append(dirs, dir)
	}
	return dirs
}

// environmentRank orders a project's rows: declared support first, then local tools, locks,
// CI, images, measured releases and the auditor's own interpreter.
func environmentRank(environment string) int {
	switch environment {
	case "project":
		return 0
	case "platform":
		return 1
	case "local":
		return 2
	case "lock":
		return 3
	case "ci":
		return 4
	case "build":
		return 5
	case "runtime":
		return 6
	case "audit_tool":
		return 8
	}
	return 7
}

func sortDeclarations(declarations []model.RuntimeDeclaration) {
	slices.SortStableFunc(declarations, func(a, b model.RuntimeDeclaration) int {
		return cmp.Or(cmp.Compare(a.Project, b.Project), cmp.Compare(a.Runtime, b.Runtime),
			cmp.Compare(environmentRank(a.Environment), environmentRank(b.Environment)),
			cmp.Compare(a.Environment, b.Environment), cmp.Compare(a.Context, b.Context),
			cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Source, b.Source),
			cmp.Compare(a.ID, b.ID))
	})
}

func sortedSet(values []string) []string {
	out := append([]string{}, values...)
	slices.Sort(out)
	return slices.Compact(out)
}

// lineAfter is the 1-based line of the last needle, each found after the previous one; 0 when
// any is missing.
func lineAfter(data []byte, needles ...string) int {
	text := string(data)
	at := 0
	for _, needle := range needles {
		i := strings.Index(text[at:], needle)
		if i < 0 {
			return 0
		}
		at += i
		if needle != needles[len(needles)-1] {
			at += len(needle)
		}
	}
	return strings.Count(text[:at], "\n") + 1
}
