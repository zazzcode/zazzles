package cli

import (
	"encoding/json"
	"errors"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
	"github.com/zazzcode/zazzles/audit/internal/enrich"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/run"
	"github.com/zazzcode/zazzles/internal/planpage"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

func runBuild(env Env) model.RunBuild {
	result := model.RunBuild{AuditVersion: version}
	info, ok := env.buildInfo()
	if !ok {
		return result
	}
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			if gitSHA.MatchString(setting.Value) {
				result.VCSRevision = setting.Value
			}
		case "vcs.modified":
			if modified, err := strconv.ParseBool(setting.Value); err == nil {
				result.VCSModified = &modified
			}
		}
	}
	return result
}

func (o enrichmentFlags) savedOptions() model.AdvisoryOptions {
	sources := make([]string, 0, len(o.selected))
	for _, source := range o.selected {
		sources = append(sources, string(source))
	}
	saved := model.AdvisoryOptions{Sources: sources, Offline: o.offline, MaxAge: o.maxAge.String(),
		RemediationFacts: &o.remediationFacts, InspectArtifacts: &o.inspectArtifacts}
	if o.remediationFacts {
		saved.MinReleaseAge = o.minReleaseAge.String()
	}
	return saved
}

func (b *bundle) recordOrigin(command string, common commonFlags, detail enrichmentFlags, freshness freshnessFlags,
	timeout time.Duration, noInput, promptAllowed *bool, env Env) {
	options := model.RunOptions{
		Scope: common.scope, Ecosystems: append([]string{}, common.selected...), FailOn: common.failOn,
		AdvisoryOptions: detail.savedOptions(), PackageFreshness: freshness.enabled,
		PackageFreshnessInclude: append([]string{}, slices.Sorted(maps.Keys(freshness.include))...),
		NoInput:                 noInput, Pretty: detail.pretty,
	}
	// It decides the fix targets of a project with an inventory. One that failed before its inventory was saved has it too.
	if slices.ContainsFunc(b.Manifest.Projects, func(p projectRun) bool {
		return model.EcosystemOf(p.Project.Ecosystem).Inventory && p.Project.Status != "excluded"
	}) {
		options.MinReleaseAge = detail.minReleaseAge.String()
	}
	if noInput != nil {
		options.Timeout = timeout.String()
	}
	build := runBuild(env)
	b.Manifest.Run = &model.RunRecord{
		Command: command, Options: &options, Args: options.Arguments(), Build: &build,
		Tools: b.recordedTools(), PromptAllowed: promptAllowed,
	}
}

// nameRun gives the saved run its ID, its time and the state of the checkout, which is asked after the
// project was read. Without an ID nothing is saved. f and the manifest share the record.
func (b bundle) nameRun(f model.Findings, target, out string, env Env, rc *runContext) {
	if rc.id == "" {
		return
	}
	var versionFiles []string
	for _, p := range f.Projects {
		if p.Lockfile != nil {
			versionFiles = append(versionFiles, p.Lockfile.Path)
		}
		for _, input := range p.PythonInputs {
			versionFiles = append(versionFiles, path.Join(p.Dir, input.Source))
		}
	}
	b.Manifest.Run.ID, b.Manifest.Run.GeneratedAt = rc.id, b.Manifest.GeneratedAt
	b.Manifest.Run.Worktree = run.Worktree(env.Context, env.vars, target, out, f.TargetRevision, versionFiles, rc.planFiles...)
}

// dataSHA256 is the hash of findings.json without its top generated_at, which a replay changes: the
// other top members, sorted by name, as compact JSON. It is read from the bytes and not from the types
// of this build, so a later build gets the same hash. A key that is given twice is refused: the hash
// has the last value, and the types merge both.
func dataSHA256(findings []byte) (string, error) {
	if err := remediationplan.RefuseDoubledKey("findings.json", findings); err != nil {
		return "", err
	}
	var members map[string]json.RawMessage
	if err := json.Unmarshal(findings, &members); err != nil {
		return "", err
	}
	delete(members, "generated_at")
	data, err := compactJSON(members)
	return digest(data), err
}

// planRun is what the record of the plan says of the run of f, whose bytes are data. It is nil for a run
// without an ID.
func planRun(f model.Findings, data []byte) (*remediationplan.AuditRun, error) {
	if f.Run == nil || f.Run.ID == "" {
		return nil, nil
	}
	sum, err := dataSHA256(data)
	return &remediationplan.AuditRun{ID: f.Run.ID, GeneratedAt: f.Run.GeneratedAt, Worktree: f.Run.Worktree, DataSHA256: sum}, err
}

// describeRun gives the report the run of f, whose bytes are data, in the words of the plan's page.
func describeRun(f *model.Findings, data []byte) error {
	named, err := planRun(*f, data)
	if f.AuditRun = nil; named == nil || err != nil {
		return err
	}
	made, state, err := planpage.RunText(*named)
	f.AuditRun = &model.AuditRunView{ID: named.ID, Made: made, State: state, DataSHA256: named.DataSHA256}
	return err
}

func (b bundle) recordedTools() []model.RunTool {
	origin := "observed"
	if b.Manifest.Mode == "external" {
		origin = "supplied"
	}
	var tools []model.RunTool
	for _, p := range b.Manifest.Projects {
		if len(p.Passes) == 0 && !slices.ContainsFunc(p.Python, func(input pythonRun) bool { return input.Pass != nil }) {
			continue
		}
		tools = append(tools, model.AuditToolObservation(p.Project, origin))
	}
	return model.SortRunTools(tools)
}

func (b bundle) validRunOrigin() bool {
	m := b.Manifest
	if m.Run == nil || m.Run.Command == "" {
		return true
	}
	command := "run"
	if m.Mode == "external" {
		command = "ingest"
	}
	return m.Run.Command == command && slices.Equal(m.Run.Options.Ecosystems, m.EcosystemFilter) &&
		slices.EqualFunc(m.Run.Tools, b.recordedTools(), func(a, b model.RunTool) bool {
			return model.CompareRunTools(a, b) == 0
		})
}

func recordEnrichStep(f *model.Findings, detail enrichmentFlags, env Env) {
	saved := model.RunRecord{}
	if f.Run != nil {
		saved = *f.Run
	}
	options := detail.savedOptions()
	saved.Steps = append(slices.Clone(saved.Steps), model.EnrichStep{
		Command: "enrich", Build: runBuild(env), Options: options, Args: options.Arguments(),
	})
	// The encoding follows the latest writer's --pretty, recorded with the origin options.
	if saved.Options != nil {
		origin := *saved.Options
		origin.Pretty = detail.pretty
		saved.Options, saved.Args = &origin, origin.Arguments()
	}
	f.Run = &saved
}

func computeTotals(f *model.Findings) {
	totals := model.ComputeTotals(*f)
	f.Totals = &totals
}

// runContext measures a command's phases and owns its shared cache, advisory client and
// registry client. A nil runContext measures and caches nothing.
type runContext struct {
	clock      func() time.Time
	started    time.Time
	phases     map[string]time.Duration
	evaluation time.Duration
	store      *cachedir.Store
	kind       string
	disabled   string
	sources    []string
	advisory   *enrich.Client
	registry   *freshness.Registry
	fetchedAt  time.Time
	// id names the run that collects data, "" without Env.NewID and for every other command.
	id string
	// planFiles are the files of the saved plan in the target, which are no change of the checkout.
	planFiles []string
	// recordCache is false for a raw replay, which consults no source.
	recordCache bool
	// digest is what finish prints about the digest and the plan the publish wrote.
	digest digestSummary
	// build is the running program, which the record of the plan names as its writer.
	build model.RunBuild
}

func newRunContext(env Env) *runContext {
	return &runContext{clock: env.Now, started: env.Now(), phases: map[string]time.Duration{}, kind: cachedir.KindUser, build: runBuild(env)}
}

func (rc *runContext) now() time.Time {
	if rc == nil {
		return time.Time{}
	}
	return rc.clock()
}

func (rc *runContext) add(name string, d time.Duration) {
	if rc == nil {
		return
	}
	rc.phases[name] += max(0, d)
}

// addEvaluation accumulates time spent evaluating candidates, capture included.
func (rc *runContext) addEvaluation(d time.Duration) {
	if rc != nil {
		rc.evaluation += max(0, d)
	}
}

func (rc *runContext) evaluationTime() time.Duration {
	if rc == nil {
		return 0
	}
	return rc.evaluation
}

func (rc *runContext) measure(name string, run func()) {
	start := rc.now()
	run()
	rc.add(name, rc.now().Sub(start))
}

// sourceLimits returns each source's age limit: an explicit --max-age applies to every source.
func (o enrichmentFlags) sourceLimits() map[string]time.Duration {
	limits := map[string]time.Duration{
		cachedir.OSV: 24 * time.Hour, cachedir.NVD: 168 * time.Hour, cachedir.EPSS: 24 * time.Hour,
		cachedir.KEV: 24 * time.Hour, cachedir.Registry: 24 * time.Hour, cachedir.Schedules: 24 * time.Hour,
		cachedir.Publisher: 24 * time.Hour, cachedir.Repository: 168 * time.Hour, cachedir.DepsDev: 168 * time.Hour,
		cachedir.ReleaseFiles: cachedir.Unlimited,
	}
	if o.maxAgeSet {
		for source := range limits {
			limits[source] = o.maxAge
		}
	}
	return limits
}

// openCache chooses and opens the shared cache. It fails only for a --cache-dir or
// ZAZZLES_AUDIT_CACHE inside the target or output directory; an unusable directory leaves the
// cache disabled.
func (rc *runContext) openCache(o enrichmentFlags, target, out string, env Env) error {
	rc.recordCache = true
	limits := o.sourceLimits()
	rc.store = cachedir.Disabled(env.Now, limits)
	rc.kind = cachedir.Kind(o.cacheDir, env.vars.Get)
	rc.sources = nil
	for _, source := range o.selected {
		rc.sources = append(rc.sources, string(source))
	}
	if o.publisher {
		rc.sources = append(rc.sources, cachedir.Publisher, cachedir.Repository, cachedir.DepsDev)
	}
	if o.noCache && o.cacheDir == "" {
		rc.disabled = cachedir.DisabledFlag
		return nil
	}
	root, kind, err := cachedir.Resolve(o.cacheDir, env.vars.Get, userCacheDir)
	rc.kind = kind
	if err == nil && kind != cachedir.KindUser {
		resolved := resolvedPath(root)
		for _, parent := range []string{target, out} {
			if parent != "" && (resolved == "" || within(parent, resolved)) {
				name := "--cache-dir"
				if kind == cachedir.KindEnv {
					name = cachedir.EnvVar
				}
				return errors.New(name + " must be outside --target and --out")
			}
		}
	}
	switch {
	case o.noCache:
		rc.disabled = cachedir.DisabledFlag
	case err != nil:
		rc.disabled = cachedir.DisabledUnwritable
	default:
		store, openErr := cachedir.Open(root, env.Now, limits)
		if openErr != nil {
			rc.disabled = cachedir.DisabledUnwritable
		} else {
			rc.store = store
		}
	}
	return nil
}

// resolvedPath makes a path absolute and resolves symbolic links in its existing ancestors.
func resolvedPath(p string) string {
	abs, err := filepath.Abs(p)
	if err != nil {
		return ""
	}
	var missing []string
	for dir := abs; ; dir = filepath.Dir(dir) {
		if real, err := filepath.EvalSymlinks(dir); err == nil {
			return filepath.Join(append([]string{real}, missing...)...)
		}
		if dir == filepath.Dir(dir) {
			return abs
		}
		missing = append([]string{filepath.Base(dir)}, missing...)
	}
}

// useRegistry records that registry documents are fetched in this run.
func (rc *runContext) useRegistry() {
	if rc != nil && !slices.Contains(rc.sources, cachedir.Registry) {
		rc.sources = append(rc.sources, cachedir.Registry)
	}
}

// packageRegistry returns the run's single registry client, created on first use.
func (rc *runContext) packageRegistry(env Env, offline bool) *freshness.Registry {
	if rc.registry == nil {
		rc.useRegistry()
		rc.registry = freshness.NewRegistry(env.packageTransport, rc.store, rc.fetchTime(env), offline, env.fetchWorkers)
	}
	return rc.registry
}

// assessmentTime reads the clock once for a fresh assessment and makes that instant the run's
// fetch time, so generated_at, the candidate assessment and the runtime lifecycle agree. The ID of
// the run is read right after it.
func (rc *runContext) assessmentTime(env Env) time.Time {
	rc.fetchedAt = env.Now().UTC()
	if env.NewID != nil {
		rc.id = env.NewID()
	}
	return rc.fetchedAt
}

// fetchTime is the instant that stamps the run's registry responses and candidate assessment.
func (rc *runContext) fetchTime(env Env) time.Time {
	if rc.fetchedAt.IsZero() {
		rc.fetchedAt = env.Now().UTC()
	}
	return rc.fetchedAt
}

// record returns the run's timings and cache use for raw/run.json.
func (rc *runContext) record() (*model.RunTimings, *model.RunCache) {
	if rc == nil {
		return nil, nil
	}
	timings := &model.RunTimings{TotalMS: rc.now().Sub(rc.started).Milliseconds(), Phases: []model.RunPhase{}}
	timings.TotalMS = max(0, timings.TotalMS)
	for _, name := range model.RunPhases {
		if d, ran := rc.phases[name]; ran {
			timings.Phases = append(timings.Phases, model.RunPhase{Name: name, MS: d.Milliseconds()})
		}
	}
	if !rc.recordCache {
		return timings, nil
	}
	cache := &model.RunCache{Dir: rc.kind, Enabled: rc.store.Enabled(), DisabledReason: rc.disabled, Sources: []model.RunCacheSource{}}
	for _, stats := range rc.store.Stats(rc.sources) {
		entry := model.RunCacheSource{Name: stats.Name, Requests: stats.Requests, Hits: stats.Hits,
			LimitS: int64(stats.Limit / time.Second)}
		if stats.Hits > 0 {
			age := int64(stats.OldestHitAge / time.Second)
			entry.OldestHitAgeS = &age
		}
		if stats.Name == cachedir.NVD {
			keyed := rc.advisory.Keyed()
			entry.Keyed = &keyed
		}
		cache.Sources = append(cache.Sources, entry)
	}
	return timings, cache
}
