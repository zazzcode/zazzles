package cli

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/enrich"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/run"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

const frozenInputSchema = "zazzles.audit.frozen-npm-input/v1"

type frozenInputSnapshot struct {
	Schema         string               `json:"schema"`
	StartBundleID  string               `json:"start_bundle_id"`
	StartRunSHA256 string               `json:"start_run_sha256"`
	StartEvidence  []compare.Evidence   `json:"start_evidence"`
	StartCapture   compare.Capture      `json:"start_capture"`
	Projects       []frozenInputProject `json:"projects"`
	CatalogSHA256  string               `json:"catalog_sha256"`
	Catalog        []byte               `json:"catalog"`
}

type frozenInputProject struct {
	Dir     string   `json:"dir"`
	Members []string `json:"members"`
}

type frozenExportPlan struct {
	dest string
	raw  []byte
	feed *compare.FrozenNPMCatalog
}

func frozenError(code, detail string) error {
	return fmt.Errorf("%s: %s", code, detail)
}

func frozenProfileFailure(stderr io.Writer, err error) int {
	return operational(stderr, fmt.Errorf("frozen_input_held: %w", err))
}

func frozenSHA(value string) bool {
	decoded, err := hex.DecodeString(value)
	return err == nil && len(decoded) == 32 && value == strings.ToLower(value)
}

func readFrozenFile(name string) ([]byte, error) {
	f, err := openRegular(os.Lstat, os.Open, name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readBounded(f, captureFileLimit)
}

func prepareFrozenExport(dir, source, pin, target, out string) (*frozenExportPlan, error) {
	dest, err := canonicalOutput(dir)
	if err != nil {
		return nil, err
	}
	if within(dest, target) || within(target, dest) || within(out, dest) || within(dest, out) {
		return nil, frozenError("snapshot_destination_invalid", "export must be separate from the target and Audit bundle")
	}
	if _, err := os.Lstat(dest); !errors.Is(err, os.ErrNotExist) {
		return nil, frozenError("snapshot_destination_invalid", "export directory must be new")
	}
	if info, err := os.Stat(filepath.Dir(dest)); err != nil || !info.IsDir() {
		return nil, frozenError("snapshot_destination_invalid", "export directory needs an existing parent")
	}
	raw, err := readFrozenFile(source)
	if err != nil || !frozenSHA(pin) || digest(raw) != pin {
		return nil, frozenError("catalog_digest_mismatch", "catalog is unreadable or differs from its pin")
	}
	feed, err := compare.ParseFrozenNPMCatalog(raw)
	if err != nil {
		return nil, frozenError("catalog_invalid", err.Error())
	}
	return &frozenExportPlan{dest: dest, raw: raw, feed: feed}, nil
}

func (plan *frozenExportPlan) write(out, target string, b bundle) error {
	baseline, err := loadSide(out)
	if err != nil {
		return frozenError("start_reconciliation_failed", "start bundle did not validate")
	}
	if baseline.Scope != "all" || baseline.DiscoveryIncomplete || baseline.Capture == nil ||
		baseline.Provenance != compare.ProvenanceManifest || len(baseline.Projects) == 0 ||
		len(baseline.EcosystemFilter) != 0 || len(baseline.Projects) != len(b.Manifest.Projects) {
		return frozenError("start_reconciliation_failed", "whole-scope start bundle and bound capture required")
	}
	snapshot := frozenInputSnapshot{
		Schema: frozenInputSchema, StartBundleID: baseline.ID, StartRunSHA256: baseline.RunSHA256,
		StartEvidence: baseline.Evidence, StartCapture: *baseline.Capture,
		CatalogSHA256: digest(plan.raw), Catalog: plan.raw,
	}
	for i, project := range baseline.Projects {
		if err := plan.reconcile(b, i, target, project, baseline.Capture); err != nil {
			return err
		}
		snapshot.Projects = append(snapshot.Projects, frozenInputProject{project.Dir, project.Members})
	}
	if err := snapshot.validate(); err != nil {
		return err
	}
	data, err := json.Marshal(snapshot)
	if err != nil || len(data) > captureFileLimit {
		return frozenError("snapshot_invalid", "encoded snapshot exceeds its bound")
	}
	if err := os.Mkdir(plan.dest, 0700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(plan.dest, "snapshot.json"), data, 0600); err != nil {
		// This is a newly reserved private directory. Do not remove unrelated contents.
		_ = os.Remove(filepath.Join(plan.dest, "snapshot.json"))
		_ = os.Remove(plan.dest)
		return err
	}
	return nil
}

func (plan *frozenExportPlan) reconcile(b bundle, i int, target string, project compare.Project, capture *compare.Capture) error {
	pr := b.Manifest.Projects[i]
	fail := func() error {
		return frozenError("start_reconciliation_failed", "saved npm audit passes do not match the frozen catalog at "+project.Dir)
	}
	if project.Ecosystem != "npm" || project.Status != "audited" || project.Tool != "npm" ||
		project.ToolVersion == "" || project.Graph == nil || pr.Lock == nil ||
		i >= len(capture.Observed.Projects) || len(pr.Passes) != 2 {
		return fail()
	}
	observed := capture.Observed.Projects[i]
	lock := b.Raw[pr.Lock.Path]
	if observed.Dir != project.Dir || observed.ToolVersion != project.ToolVersion ||
		!frozenObservedLock(observed.Inputs, project.LockTarget, digest(lock)) {
		return fail()
	}
	if err := verifyFrozenManifests(target, project.Dir, project.Members, observed.Inputs, lock); err != nil {
		return err
	}
	for _, pass := range pr.Passes {
		if pass.Reason != "" || pass.Exit != 0 && pass.Exit != 1 || pass.Scope != "all" && pass.Scope != "prod" {
			return fail()
		}
		actual := b.Raw[pass.Input.Path]
		replayed, err := plan.feed.Match(lock, project.Members, pass.Scope)
		if err != nil {
			return frozenError("source_coverage_incomplete", err.Error())
		}
		if !frozenReportsAgree(actual, replayed, lock, project) {
			return fail()
		}
	}
	if pr.Passes[0].Scope == pr.Passes[1].Scope {
		return fail()
	}
	return nil
}

type frozenFindingKey struct {
	name, version, advisory, severity, predicate string
}

func frozenReportsAgree(before, after, lock []byte, project compare.Project) bool {
	findingKeys := func(data []byte) (map[frozenFindingKey]bool, bool) {
		libraries, _, err := npm.Read(data, lock, project.Members, false)
		if err != nil {
			return nil, false
		}
		keys := map[frozenFindingKey]bool{}
		for _, library := range libraries {
			for _, advisory := range library.Advisories {
				for _, id := range advisory.IDs {
					keys[frozenFindingKey{library.Name, library.Version, id, advisory.Severity, advisory.Affected}] = true
				}
			}
		}
		return keys, true
	}
	first, firstOK := findingKeys(before)
	second, secondOK := findingKeys(after)
	a := npm.ExactCopyAdvisories(before, *project.Graph)
	b := npm.ExactCopyAdvisories(after, *project.Graph)
	return firstOK && secondOK && maps.Equal(first, second) && a != nil && b != nil &&
		maps.EqualFunc(a, b, slices.Equal[[]string])
}

func frozenObservedLock(inputs []compare.ObservedInput, name, pin string) bool {
	if slices.ContainsFunc(inputs, func(input compare.ObservedInput) bool { return input.State == "unsupported" }) {
		return false
	}
	if slices.ContainsFunc(inputs, func(input compare.ObservedInput) bool {
		return input.Role == "lock" && input.Path != name && input.State != "absent"
	}) {
		return false
	}
	return slices.ContainsFunc(inputs, func(input compare.ObservedInput) bool {
		return input.Path == name && input.Role == "lock" && input.State == "present" && input.SHA256 == pin
	})
}

func verifyFrozenManifests(target, dir string, members []string, observed []compare.ObservedInput, lock []byte) error {
	root, err := os.OpenRoot(target)
	if err != nil {
		return err
	}
	defer root.Close()
	manifests := make(map[string][]byte, len(members))
	for _, member := range members {
		name := filepath.ToSlash(filepath.Join(dir, member, "package.json"))
		file, err := openRegular(root.Lstat, root.Open, name)
		if err != nil {
			return frozenError("input_inventory_changed", "authoritative npm manifest unavailable")
		}
		bytes, err := readBounded(file, copyFileLimit)
		file.Close()
		if err != nil || !slices.ContainsFunc(observed, func(input compare.ObservedInput) bool {
			return input.Path == name && input.State == "present" && input.SHA256 == digest(bytes)
		}) {
			return frozenError("input_inventory_changed", "authoritative npm manifest changed")
		}
		manifests[member] = bytes
	}
	if err := compare.ValidateFrozenNPMDeclarations(lock, manifests); err != nil {
		return frozenError("input_inventory_changed", err.Error())
	}
	return nil
}

func (s frozenInputSnapshot) validate() error {
	c := s.StartCapture
	captureBytes, err := compare.Canonical(c)
	if err != nil || c.Schema != compare.ContextSchema || c.Kind != "capture" || !c.Observed.InputsStable ||
		c.Observed.Discovery != "complete" || c.Observed.Scope != "all" || len(c.Observed.EcosystemFilter) != 0 ||
		!frozenSHA(c.Observed.AuditBuildSHA256) || !frozenSHA(s.StartRunSHA256) ||
		len(s.Projects) == 0 || len(s.Projects) != len(c.Observed.Projects) {
		return frozenError("snapshot_invalid", "snapshot has no complete start capture")
	}
	if _, err := readCapture(captureBytes); err != nil || c.Observed.Profile != "" {
		return frozenError("snapshot_invalid", "start capture must come from the ordinary Audit path")
	}
	captureDigest := digest(captureBytes)
	if s.Schema != frozenInputSchema || digest(s.Catalog) != s.CatalogSHA256 ||
		compare.SideID(compare.ProvenanceManifest, s.StartRunSHA256, s.StartEvidence) != s.StartBundleID ||
		!slices.Contains(s.StartEvidence, compare.Evidence{Path: contextPath, SHA256: captureDigest}) {
		return frozenError("snapshot_binding_mismatch", "snapshot does not bind its catalog and start bundle")
	}
	roots := make([]string, 0, len(s.Projects))
	for i, project := range s.Projects {
		observed := c.Observed.Projects[i]
		if project.Dir != observed.Dir || observed.Ecosystem != "npm" || observed.Tool != "npm" ||
			observed.ToolVersion == "" || !safeRelative(project.Dir) || slices.Contains(roots, project.Dir) {
			return frozenError("snapshot_binding_mismatch", "snapshot project roots do not match the start capture")
		}
		roots = append(roots, project.Dir)
	}
	slices.Sort(roots)
	declaredRoots := slices.Clone(c.Declared.ProjectRoots)
	slices.Sort(declaredRoots)
	if !slices.Equal(roots, declaredRoots) || c.Declared.Resolver.Executable != "npm" {
		return frozenError("snapshot_binding_mismatch", "declared npm roots do not cover the start capture")
	}
	return nil
}

func readFrozenInput(contextFile string, env Env) (frozenInputSnapshot, *compare.Context, string, error) {
	var snap frozenInputSnapshot
	declaration, err := decodeDeclaration(contextFile)
	if err != nil {
		return snap, nil, "", err
	}
	origin := &declaration.EvidenceOrigin
	if origin.Class != "frozen_fixture" || !frozenSHA(origin.FeedFixtureSHA) || origin.FeedFixture == "" ||
		origin.FeedFixtureFile == "" || len(origin.Receipts) != 0 {
		return snap, nil, "", frozenError("snapshot_invalid", "offline mode requires a pinned snapshot without supplied receipts")
	}
	path := resolveRelative(filepath.Dir(contextFile), origin.FeedFixtureFile)
	data, err := readFrozenFile(path)
	if err != nil || digest(data) != origin.FeedFixtureSHA {
		return snap, nil, "", frozenError("snapshot_digest_mismatch", "snapshot is unreadable or differs from its pin")
	}
	if err := schema.Validate(schema.FrozenNPMInput, data, schema.Current); err != nil {
		return snap, nil, "", frozenError("snapshot_invalid", err.Error())
	}
	if compare.RejectDuplicateKeys(data) != nil || strictDecode(data, &snap) != nil {
		return snap, nil, "", frozenError("snapshot_invalid", "invalid frozen snapshot JSON")
	}
	if err := snap.validate(); err != nil {
		return snap, nil, "", err
	}
	want := snap.StartCapture.Declared
	got := *declaration
	got.EvidenceOrigin, want.EvidenceOrigin = compare.ContextOrigin{}, compare.ContextOrigin{}
	if !reflect.DeepEqual(got, want) {
		return snap, nil, "", frozenError("snapshot_binding_mismatch", "lineage or runtime declaration differs from the start capture")
	}
	executable, err := env.executable()
	if err != nil {
		return snap, nil, "", frozenError("snapshot_binding_mismatch", "Audit executable could not be identified")
	}
	build, err := hashFixture(executable)
	if err != nil || build != snap.StartCapture.Observed.AuditBuildSHA256 {
		return snap, nil, "", frozenError("snapshot_binding_mismatch", "Audit executable differs from the start capture")
	}
	origin.FeedFixtureFile = ""
	return snap, declaration, path, nil
}

func runFrozenInput(options commonFlags, contextFile string, env Env, stdout, stderr io.Writer) int {
	snapshot, declared, source, err := readFrozenInput(contextFile, env)
	if err != nil {
		return frozenProfileFailure(stderr, err)
	}
	target, err := absDir(options.target)
	if err != nil {
		return usage(stderr, err.Error())
	}
	out, err := destination(options.out, target, source, options.replace)
	if err != nil {
		return usage(stderr, err.Error())
	}
	fixedTime, err := time.Parse(time.RFC3339Nano, snapshot.StartCapture.Observed.AssessedAt)
	if err != nil {
		return frozenProfileFailure(stderr, frozenError("snapshot_invalid", "start assessment time is invalid"))
	}
	feed, err := compare.ParseFrozenNPMCatalog(snapshot.Catalog)
	if err != nil {
		return frozenProfileFailure(stderr, frozenError("catalog_invalid", err.Error()))
	}
	discovery := run.Detect(target, out)
	for _, project := range discovery.Projects {
		if project.Ecosystem != "npm" {
			return frozenProfileFailure(stderr, frozenError("source_coverage_incomplete", "unsupported ecosystem in whole-workspace capture"))
		}
	}
	if discovery.Partial || len(discovery.Projects) != len(snapshot.Projects) {
		return frozenProfileFailure(stderr, frozenError("input_inventory_changed", "the whole workspace roots are unavailable or have changed"))
	}
	b := newBundle(target, options, discovery, fixedTime, "run")
	b.Manifest.AdvisoryDetails = enrich.DetailsOffline
	b.captureProfile = compare.FrozenNPMProfile
	f, err := populateFrozenInput(&b, target, snapshot, feed, declared, env)
	if err != nil {
		return frozenProfileFailure(stderr, err)
	}
	// Decisions and bundle identities are stable across replays with the same bytes.
	env.Now = func() time.Time { return fixedTime }
	rc := newRunContext(env)
	if err := b.publish(out, f, options.replace, rc); err != nil {
		return operational(stderr, err)
	}
	return finishRun(f, out, rc, stdout, stderr)
}

func populateFrozenInput(b *bundle, target string, s frozenInputSnapshot, feed *compare.FrozenNPMCatalog, declare *compare.Context, env Env) (f model.Findings, err error) {
	pre, err := hashInputs(target, b.Manifest.Projects)
	if err != nil {
		return f, err
	}
	for i := range b.Manifest.Projects {
		if err := env.Context.Err(); err != nil {
			return f, err
		}
		if err := populateFrozenProject(b, i, target, s, feed, declare, pre); err != nil {
			return f, err
		}
	}
	b.captureCopyDeclarations(target, false)
	post, err := hashInputs(target, b.Manifest.Projects)
	if err != nil || !maps.EqualFunc(pre, post, slices.Equal[[]compare.ObservedInput]) {
		return f, frozenError("input_inventory_changed", "captured inputs changed during local matching")
	}
	f = b.normalize()
	for i, project := range f.Projects {
		assessment, _ := b.assessProjectCopies(i, project, "all")
		if project.Status != "audited" || !assessment.Complete {
			return f, frozenError("source_coverage_incomplete", "npm copy graph is incomplete at "+project.Dir)
		}
	}
	b.recordOutcomes(f)
	f.Remediation = &model.Remediation{}
	if err := b.recordCapture(declare, declare.EvidenceOrigin.FeedFixtureSHA, pre, post, f, env.executable, true); err != nil {
		return f, err
	}
	return f, nil
}

func populateFrozenProject(b *bundle, i int, target string, s frozenInputSnapshot, feed *compare.FrozenNPMCatalog,
	declare *compare.Context, pre map[string][]compare.ObservedInput) error {
	p := &b.Manifest.Projects[i].Project
	expected := s.Projects[i]
	if p.Ecosystem != "npm" || p.Tool.Name != "npm" || p.Status != "" || p.Dir != expected.Dir ||
		!slices.Equal(p.Workspaces, expected.Members) || !freshness.PublicRegistryDefaults(filepath.Join(target, p.Dir)) {
		return frozenError("input_inventory_changed", "project or npm registry policy differs at "+p.Dir)
	}
	p.Tool.Version = s.StartCapture.Observed.Projects[i].ToolVersion
	name := run.LockName("npm")
	lock, err := run.ReadRegular(filepath.Join(target, p.Dir, name))
	observed := pre[compare.ProjectKey(p.Dir, p.Ecosystem)]
	for _, original := range s.StartCapture.Observed.Projects[i].Inputs {
		if (original.Role == "registry_policy" || original.Role == "runtime_pin") &&
			!slices.Contains(observed, original) {
			return frozenError("input_inventory_changed", "npm registry or runtime policy changed")
		}
	}
	if err != nil || !frozenObservedLock(observed, filepath.ToSlash(filepath.Join(p.Dir, name)), digest(lock)) {
		return frozenError("input_inventory_changed", "authoritative npm lock unavailable at "+p.Dir)
	}
	if err := verifyFrozenManifests(target, p.Dir, p.Workspaces, observed, lock); err != nil {
		return err
	}
	b.addLock(i, name, lock)
	for _, scope := range scopes("all") {
		data, err := feed.Match(lock, p.Workspaces, scope)
		if err != nil {
			return frozenError("source_coverage_incomplete", err.Error())
		}
		var counts struct {
			Vulnerabilities map[string]json.RawMessage `json:"vulnerabilities"`
		}
		if err := json.Unmarshal(data, &counts); err != nil {
			return err
		}
		exit := 0
		if len(counts.Vulnerabilities) != 0 {
			exit = 1
		}
		b.addPass(i, scope, run.Result{Stdout: data, Exit: exit})
		fixture := declare.EvidenceOrigin.FeedFixtureSHA
		request := compare.Hash("zazzles.audit frozen npm pass", []byte(s.StartBundleID),
			[]byte(p.Dir), []byte(scope), []byte(digest(lock)), []byte(fixture))
		declare.EvidenceOrigin.Receipts = append(declare.EvidenceOrigin.Receipts, compare.ContextReceipt{
			RequestSHA256: request, ResponseSHA256: digest(data), FixtureSHA256: fixture,
		})
	}
	return nil
}
