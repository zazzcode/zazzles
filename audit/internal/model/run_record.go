package model

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"uuid"
)

// RunRecord holds the origin and the subsequent enrichment settings of a bundle.
type RunRecord struct {
	// ID, GeneratedAt and Worktree name the run that collected the data: a UUIDv7, its clock, and one
	// of WorktreeStates. A replay keeps them. A run of an earlier build has none of the three.
	ID            string       `json:"id,omitempty"`
	GeneratedAt   string       `json:"generated_at,omitempty"`
	Worktree      string       `json:"worktree,omitempty"`
	Command       string       `json:"command,omitempty"`
	Options       *RunOptions  `json:"options,omitempty"`
	Args          []string     `json:"args,omitempty"`
	Build         *RunBuild    `json:"build,omitempty"`
	Tools         []RunTool    `json:"tools,omitempty"`
	PromptAllowed *bool        `json:"prompt_allowed,omitempty"`
	Steps         []EnrichStep `json:"steps,omitempty"`
}

// The states of a checkout: whether the commit hash of a run names all that was audited.
const (
	WorktreeClean   = "clean"
	WorktreeDirty   = "dirty"
	WorktreeNoGit   = "no_git"
	WorktreeUnknown = "unknown"
)

// WorktreeStates is the closed list of the states.
var WorktreeStates = []string{WorktreeClean, WorktreeDirty, WorktreeNoGit, WorktreeUnknown}

// identityWhole reports whether the record names its run in full, or not at all. Only a record of the
// command that collected the data can name it.
func (r *RunRecord) identityWhole() bool {
	if r.ID == "" && r.GeneratedAt == "" && r.Worktree == "" {
		return true
	}
	id, err := uuid.Parse(r.ID)
	if err != nil || id.String() != r.ID || id[6]>>4 != 7 || id[8]>>6 != 2 {
		return false
	}
	_, err = time.Parse(time.RFC3339Nano, r.GeneratedAt)
	return err == nil && slices.Contains(WorktreeStates, r.Worktree) && r.Command != ""
}

// AdvisoryOptions records the effective options shared with enrich.
type AdvisoryOptions struct {
	Sources          []string `json:"sources"`
	Offline          bool     `json:"offline"`
	MaxAge           string   `json:"max_age"`
	RemediationFacts *bool    `json:"remediation_facts,omitempty"`
	InspectArtifacts *bool    `json:"inspect_artifacts,omitempty"`
	// MinReleaseAge is Audit's own minimum release age floor, recorded with remediation facts, and by a run
	// with a Maven or Gradle project, also one that failed.
	// A saved run without it applied no floor.
	MinReleaseAge string `json:"min_release_age,omitempty"`
}

// RunOptions records the effective audit and external-ingest options.
type RunOptions struct {
	Scope      string   `json:"scope"`
	Ecosystems []string `json:"ecosystems"`
	FailOn     string   `json:"fail_on"`
	AdvisoryOptions
	PackageFreshness        bool     `json:"package_freshness"`
	PackageFreshnessInclude []string `json:"package_freshness_include"`
	Timeout                 string   `json:"timeout,omitempty"`
	NoInput                 *bool    `json:"no_input,omitempty"`
	// Pretty records that findings.json and remediation.json are indented; a raw replay
	// writes them the same way.
	Pretty bool `json:"pretty,omitempty"`
}

type RunBuild struct {
	AuditVersion string `json:"audit_version"`
	VCSRevision  string `json:"vcs_revision,omitempty"`
	VCSModified  *bool  `json:"vcs_modified,omitempty"`
}

type RunTool struct {
	Name    string      `json:"name"`
	Version string      `json:"version,omitempty"`
	Origin  string      `json:"origin"`
	Runtime *RunRuntime `json:"runtime,omitempty"`
}

type RunRuntime struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// AuditToolObservation is the provenance of a project with a saved audit pass.
func AuditToolObservation(p Project, origin string) RunTool {
	tool := RunTool{Name: p.Tool.Name, Origin: origin}
	if p.Tool.Version != "unknown" {
		tool.Version = p.Tool.Version
	}
	if m := p.Markers; origin == "observed" && m != nil && IsPythonVersion(m.Version) {
		tool.Runtime = &RunRuntime{Name: "python", Version: m.Version}
	}
	return tool
}

// SortRunTools sorts and deduplicates observations by their serialized values.
func SortRunTools(tools []RunTool) []RunTool {
	slices.SortFunc(tools, CompareRunTools)
	return slices.CompactFunc(tools, func(a, b RunTool) bool { return CompareRunTools(a, b) == 0 })
}

// MatchesProjectTools checks the observations against resolved audit projects.
func (r *RunRecord) MatchesProjectTools(projects []Project) bool {
	if r == nil || r.Command == "" {
		return true
	}
	origin := "observed"
	if r.Command == "ingest" {
		origin = "supplied"
	}
	var observed []RunTool
	for _, project := range projects {
		if len(project.Inputs) > 0 {
			observed = append(observed, AuditToolObservation(project, origin))
		}
	}
	return slices.EqualFunc(r.Tools, SortRunTools(observed), func(a, b RunTool) bool {
		return CompareRunTools(a, b) == 0
	})
}

type EnrichStep struct {
	Command string          `json:"command"`
	Build   RunBuild        `json:"build"`
	Options AdvisoryOptions `json:"options"`
	Args    []string        `json:"args"`
}

func (o AdvisoryOptions) Arguments() []string {
	args := []string{
		"--sources=" + strings.Join(o.Sources, ","),
		"--offline=" + strconv.FormatBool(o.Offline),
		"--max-age=" + o.MaxAge,
	}
	if o.RemediationFacts != nil {
		args = append(args, "--remediation-facts="+strconv.FormatBool(*o.RemediationFacts))
	}
	if o.InspectArtifacts != nil {
		args = append(args, "--inspect-artifacts="+strconv.FormatBool(*o.InspectArtifacts))
	}
	if o.MinReleaseAge != "" {
		args = append(args, "--min-release-age="+o.MinReleaseAge)
	}
	return args
}

func (o RunOptions) Arguments() []string {
	args := []string{"--scope=" + o.Scope}
	if len(o.Ecosystems) > 0 {
		args = append(args, "--ecosystems="+strings.Join(o.Ecosystems, ","))
	}
	if o.FailOn != "" {
		args = append(args, "--fail-on="+o.FailOn)
	}
	args = append(args, o.AdvisoryOptions.Arguments()...)
	args = append(args, "--package-freshness="+strconv.FormatBool(o.PackageFreshness))
	for _, name := range o.PackageFreshnessInclude {
		args = append(args, "--package-freshness-include="+name)
	}
	if o.NoInput != nil {
		args = append(args, "--timeout="+o.Timeout, "--no-input="+strconv.FormatBool(*o.NoInput))
	}
	if o.Pretty {
		args = append(args, "--pretty=true")
	}
	return args
}

// PrettyOutput reports whether the record asks for indented findings and remediation files.
func (r *RunRecord) PrettyOutput() bool {
	return r != nil && r.Options != nil && r.Options.Pretty
}

var (
	runVCSRevision  = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)
	runBuildVersion = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.+_-]{0,79}$`)
	runToolVersion  = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(?:[-+][a-zA-Z0-9.-]+)?$`)
)

func (b RunBuild) Valid() bool {
	return runBuildVersion.MatchString(b.AuditVersion) &&
		(b.VCSRevision == "" || runVCSRevision.MatchString(b.VCSRevision))
}

func (o AdvisoryOptions) valid() bool {
	age, err := time.ParseDuration(o.MaxAge)
	if err != nil || age < 0 || age.String() != o.MaxAge || len(o.Sources) == 0 ||
		o.InspectArtifacts != nil && *o.InspectArtifacts && (o.RemediationFacts == nil || !*o.RemediationFacts) {
		return false
	}
	if o.MinReleaseAge != "" {
		floor, err := time.ParseDuration(o.MinReleaseAge)
		if err != nil || floor < 0 || floor%time.Minute != 0 || floor.String() != o.MinReleaseAge {
			return false
		}
	}
	seen := map[string]bool{}
	for _, source := range o.Sources {
		if seen[source] || !slices.Contains([]string{"osv", "nvd", "kev", "epss"}, source) {
			return false
		}
		seen[source] = true
	}
	return true
}

// EffectiveAdvisoryOptions returns the settings that selected the current assessment.
func (r *RunRecord) EffectiveAdvisoryOptions() AdvisoryOptions {
	if r == nil {
		return AdvisoryOptions{}
	}
	if len(r.Steps) > 0 {
		return r.Steps[len(r.Steps)-1].Options
	}
	if r.Options != nil {
		return r.Options.AdvisoryOptions
	}
	return AdvisoryOptions{}
}

// CandidateOptions returns the flags that selected the current candidate assessment.
func (r *RunRecord) CandidateOptions() (enabled, inspect bool) {
	selected := r.EffectiveAdvisoryOptions()
	return selected.RemediationFacts != nil && *selected.RemediationFacts,
		selected.InspectArtifacts != nil && *selected.InspectArtifacts
}

func sortedUnique(entries []string, valid func(string) bool) bool {
	for i, value := range entries {
		if !valid(value) || i > 0 && entries[i-1] >= value {
			return false
		}
	}
	return true
}

func (o RunOptions) valid(command string) bool {
	if !slices.Contains([]string{"all", "prod", "dev"}, o.Scope) ||
		o.FailOn != "" && SeverityRank(o.FailOn) == 6 || !o.AdvisoryOptions.valid() ||
		o.Ecosystems == nil || !sortedUnique(o.Ecosystems, AuditEcosystemKnown) ||
		o.PackageFreshnessInclude == nil || !sortedUnique(o.PackageFreshnessInclude, IsNPMPackageName) ||
		!o.PackageFreshness && len(o.PackageFreshnessInclude) > 0 {
		return false
	}
	if command == "ingest" {
		return o.Timeout == "" && o.NoInput == nil
	}
	timeout, err := time.ParseDuration(o.Timeout)
	return o.NoInput != nil && err == nil && timeout > 0 && timeout.String() == o.Timeout
}

// CompareRunTools orders tool records by their saved values.
func CompareRunTools(a, b RunTool) int {
	ar, br := RunRuntime{}, RunRuntime{}
	if a.Runtime != nil {
		ar = *a.Runtime
	}
	if b.Runtime != nil {
		br = *b.Runtime
	}
	return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Version, b.Version),
		cmp.Compare(a.Origin, b.Origin), cmp.Compare(ar.Name, br.Name), cmp.Compare(ar.Version, br.Version))
}

// ValidFor checks the saved run record against the bundle's original metadata.
func (r *RunRecord) ValidFor(version, scope, failOn, advisoryDetails string) bool {
	if r == nil {
		return true
	}
	if !r.identityWhole() {
		return false
	}
	for _, step := range r.Steps {
		if step.Command != "enrich" || !step.Build.Valid() || !step.Options.valid() ||
			!slices.Equal(step.Args, step.Options.Arguments()) {
			return false
		}
	}
	if r.Command == "" {
		return len(r.Steps) > 0 && r.Options == nil && len(r.Args) == 0 && r.Build == nil &&
			len(r.Tools) == 0 && r.PromptAllowed == nil &&
			r.Steps[len(r.Steps)-1].Options.matchesDetails(advisoryDetails)
	}
	if r.Command != "run" && r.Command != "ingest" || r.Options == nil || !r.Options.valid(r.Command) ||
		r.Options.Scope != scope || r.Options.FailOn != failOn || !slices.Equal(r.Args, r.Options.Arguments()) ||
		r.Build == nil || !r.Build.Valid() || r.Build.AuditVersion != version ||
		(r.Command == "run") != (r.PromptAllowed != nil) {
		return false
	}
	if r.PromptAllowed != nil && *r.PromptAllowed && *r.Options.NoInput {
		return false
	}
	detail := r.Options.AdvisoryOptions
	if len(r.Steps) > 0 {
		detail = r.Steps[len(r.Steps)-1].Options
	}
	if !detail.matchesDetails(advisoryDetails) {
		return false
	}
	origin := "observed"
	if r.Command == "ingest" {
		origin = "supplied"
	}
	for i, tool := range r.Tools {
		if !auditTool(tool.Name) ||
			tool.Origin != origin || tool.Version != "" && !runToolVersion.MatchString(tool.Version) ||
			i > 0 && CompareRunTools(r.Tools[i-1], tool) >= 0 {
			return false
		}
		if runtime := tool.Runtime; runtime != nil &&
			(tool.Name != "pip-audit" || origin != "observed" || runtime.Name != "python" ||
				!IsPythonVersion(runtime.Version)) {
			return false
		}
	}
	return true
}

func (o AdvisoryOptions) matchesDetails(details string) bool {
	if o.Offline {
		// An offline run that answered lookups from the shared cache records cached or partial.
		return details == "offline" || details != "enabled" && EnrichedDetails(details)
	}
	return details == "enabled"
}

// RunTimings records where a run's time went. It describes the run, not its evidence, so a
// raw replay writes its own values.
type RunTimings struct {
	TotalMS int64      `json:"total_ms"`
	Phases  []RunPhase `json:"phases"`
}

// RunPhase is the time one phase of the run took.
type RunPhase struct {
	Name string `json:"name"`
	MS   int64  `json:"ms"`
}

// RunPhases is the closed list of phase names in report order.
var RunPhases = []string{"discover", "native_audit", "copy_graph", "advisories", "freshness", "candidate_capture",
	"candidate_evaluation", "usage_scan", "digest", "projection", "render", "publish"}

// RunCache records how the run used the shared cache. Dir says how the directory was chosen;
// the path itself is never recorded.
type RunCache struct {
	Dir            string           `json:"dir"`
	Enabled        bool             `json:"enabled"`
	DisabledReason string           `json:"disabled_reason,omitempty"`
	Sources        []RunCacheSource `json:"sources"`
}

// RunCacheSource counts one source's network requests and cache hits.
type RunCacheSource struct {
	Name          string `json:"name"`
	Requests      int    `json:"requests"`
	Hits          int    `json:"hits"`
	OldestHitAgeS *int64 `json:"oldest_hit_age_s,omitempty"`
	LimitS        int64  `json:"limit_s"`
	Keyed         *bool  `json:"keyed,omitempty"`
}

// RunCacheSources is the closed list of source names in report order.
var RunCacheSources = []string{"osv", "nvd", "epss", "kev", "registry", "schedules", "publisher", "repository", "deps_dev"}

// Valid checks phase names, order and values.
func (t *RunTimings) Valid() bool {
	if t == nil {
		return true
	}
	if t.TotalMS < 0 || t.Phases == nil {
		return false
	}
	last := -1
	for _, phase := range t.Phases {
		at := slices.Index(RunPhases, phase.Name)
		if at <= last || phase.MS < 0 {
			return false
		}
		last = at
	}
	return true
}

// Valid checks the closed lists and that counts are not negative.
func (c *RunCache) Valid() bool {
	if c == nil {
		return true
	}
	if !slices.Contains([]string{"user-cache", "env", "flag"}, c.Dir) || c.Sources == nil ||
		c.Enabled != (c.DisabledReason == "") || !slices.Contains([]string{"", "flag", "unwritable"}, c.DisabledReason) {
		return false
	}
	last := -1
	for _, source := range c.Sources {
		at := slices.Index(RunCacheSources, source.Name)
		if at <= last || source.Requests < 0 || source.Hits < 0 || source.LimitS < 0 ||
			source.OldestHitAgeS != nil && (*source.OldestHitAgeS < 0 || source.Hits == 0) ||
			(source.Keyed != nil) != (source.Name == "nvd") {
			return false
		}
		last = at
	}
	return true
}

// AuditEcosystemKnown reports whether the walker recognizes an ecosystem.
func AuditEcosystemKnown(value string) bool { return EcosystemOf(value).Name != "" }
