package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/lifecycle"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/maven"
)

// runtimeDeclarationLimit bounds each runtime declaration file lifecycle discovery reads.
const runtimeDeclarationLimit = 1 << 20

// Replay markers: the command that re-derived a saved runtime lifecycle object.
const (
	lifecycleReplayIngest = "ingest_raw"
	lifecycleReplayEnrich = "enrich"
)

// targetFiles serves target-relative files for lifecycle discovery: regular files only, at
// most 1 MiB, opened inside the target root without following a symlink. A missing file reports
// fs.ErrNotExist.
func targetFiles(target string) (func(string) ([]byte, error), func(), error) {
	root, err := os.OpenRoot(target)
	if err != nil {
		return nil, nil, err
	}
	read := func(rel string) ([]byte, error) {
		name := filepath.FromSlash(rel)
		if _, err := root.Lstat(name); errors.Is(err, fs.ErrNotExist) {
			return nil, fs.ErrNotExist
		}
		f, err := openRegular(root.Lstat, root.Open, name)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		return readBounded(f, runtimeDeclarationLimit)
	}
	return read, func() { root.Close() }, nil
}

// captureRuntimes inventories the runtime declarations of every recognized project and saves
// them inline in run.json, assessed at the run's single clock read.
func (b *bundle) captureRuntimes(f model.Findings, target string, walk platformWalk, observed []model.RuntimeObservation, now time.Time, capturedBy string) error {
	b.Manifest.RuntimeLifecycle = nil
	files, closeRoot, err := targetFiles(target)
	if err != nil {
		return fmt.Errorf("runtime lifecycle: the target cannot be opened: %v", err)
	}
	defer closeRoot()
	markers := map[int]*model.PythonMarkers{}
	for i, p := range f.Projects {
		markers[i] = p.Markers
	}
	schedule := b.runtimeSnapshot()
	levels := map[int][]maven.JavaLevel{}
	for i, p := range f.Projects {
		if p.Ecosystem == model.EcosystemMaven && p.Status != "excluded" && lifecycle.RuntimeOf(p.Ecosystem, schedule) != "" {
			levels[i] = b.javaLevels(p.Dir, files)
		}
	}
	raw, err := lifecycle.Discover(lifecycle.Input{
		Projects: f.Projects, Images: walk.images, Steps: walk.sites.Steps, Aliases: walk.sites.Aliases,
		Bases: walk.sites.Bases, Built: walk.sites.Built, PlatformLimits: walk.limits, Observed: observed, Markers: markers, Files: files, JavaLevels: levels,
		Unreadable: walk.sites.Unreadable, NotRead: walk.sites.NotRead,
		Schedule: schedule, AssessedAt: now, CapturedBy: capturedBy,
	})
	if err != nil {
		return err
	}
	if len(raw.Projects) > 0 {
		b.Manifest.RuntimeLifecycle, b.lifecycleSchedule = &raw, schedule
	}
	return nil
}

// javaLevels reads the Java level of each POM file of a Maven project from the files of the target
// and from the parents that the resolution already read. It sends no request. A project
// with a supplied inventory has one POM file, its pom.xml.
func (b *bundle) javaLevels(dir string, read func(string) ([]byte, error)) []maven.JavaLevel {
	input := b.maven[dir]
	options := maven.Options{Files: input.Files, Parsed: maven.NewParsed()}
	for _, m := range input.Project.Members {
		options.Members = append(options.Members, m.File)
	}
	members := options.Members
	if len(members) == 0 {
		file := path.Join(dir, "pom.xml")
		if members = []string{file}; input.Files[file] == nil {
			data, err := read(file)
			if err != nil {
				return nil
			}
			options.Files = map[string][]byte{file: data}
		}
	}
	var levels []maven.JavaLevel
	for _, file := range members {
		if level, ok := maven.JavaLevelOf(context.Background(), b.mavenRegistry.Held(), file, options); ok {
			levels = append(levels, level)
		}
	}
	return levels
}

// lifecycleProjects lists the manifest's recognized projects as a lifecycle object records them:
// those whose runtime the schedule lists.
func lifecycleProjects(m manifest, schedule *freshness.Snapshot) []lifecycle.Project {
	projects := []lifecycle.Project{}
	for _, p := range m.Projects {
		if lifecycle.RuntimeOf(p.Project.Ecosystem, schedule) != "" && p.Project.Status != "excluded" {
			projects = append(projects, lifecycle.Project{Project: p.Project.Dir, Ecosystem: p.Project.Ecosystem, Status: "recognized"})
		}
	}
	return projects
}

// restoreLifecycle checks the saved runtime lifecycle object against the bundle's projects and
// its saved schedule snapshot. A bundle that lost its snapshot is re-evaluated only on a
// snapshot with the identical canonical bytes.
func (b *bundle) restoreLifecycle() error {
	raw := b.Manifest.RuntimeLifecycle
	b.lifecycleSchedule = nil
	if raw == nil {
		return nil
	}
	schedule := b.schedule
	if b.Manifest.RuntimeSchedules == nil {
		schedule = nil
		if embedded := embeddedSnapshot(); b.reevaluate && embedded.ID == raw.Schedule.ID && embedded.SHA256() == raw.Schedule.SHA256 {
			schedule = embedded
		}
	}
	if err := lifecycle.Validate(*raw, lifecycleProjects(b.Manifest, schedule), schedule); err != nil {
		return fmt.Errorf("%w"+otherBuildHelp, err)
	}
	b.lifecycleSchedule = schedule
	return nil
}

// replayRuntimes re-derives findings.runtimes from the saved object. A saved algorithm other
// than this build's is derived again only with --reevaluate; saved findings must match the
// derivation unless they are being re-evaluated.
func (b *bundle) replayRuntimes(f model.Findings, saved *model.Runtimes, compare bool) (model.Findings, error) {
	raw := b.Manifest.RuntimeLifecycle
	if raw == nil {
		if compare && saved != nil {
			return model.Findings{}, errors.New("findings contain runtime lifecycle evidence run.json does not hold")
		}
		f.Runtimes = nil
		return f, nil
	}
	if raw.Algorithm != lifecycle.Algorithm {
		if !b.reevaluate {
			return model.Findings{}, fmt.Errorf("saved runtime lifecycle algorithm %q differs from this build's %q; use ingest --raw --reevaluate to derive it again",
				raw.Algorithm, lifecycle.Algorithm)
		}
		b.lifecycleFrom = raw.Algorithm
		compare = false
	}
	if f.Platform != nil && !slices.Contains(f.Platform.Limits, "platform_evidence_limit") {
		if err := lifecycle.ValidateRefs(*raw, f.Platform.Images); err != nil {
			return model.Findings{}, fmt.Errorf("%w"+otherBuildHelp, err)
		}
	} else if f.Platform == nil && slices.ContainsFunc(raw.Declarations, func(d model.RuntimeDeclaration) bool { return d.Ref != "" }) {
		return model.Findings{}, errors.New("saved runtime lifecycle names platform images the bundle does not hold")
	}
	current := *raw
	current.Algorithm = lifecycle.Algorithm
	derived, err := lifecycle.Derive(current, b.lifecycleSchedule)
	if err != nil {
		return model.Findings{}, err
	}
	if compare {
		b.legacyLifecycleRows = false
		if !reflect.DeepEqual(saved, &derived) {
			if b.lifecycleSchedule.HasNodeLTS() || saved == nil || slices.ContainsFunc(saved.Summary, func(row model.RuntimeRow) bool {
				return row.SuggestedReason != "" || row.Fallback != "" || row.FallbackEnd != ""
			}) {
				return model.Findings{}, errors.New("saved runtime lifecycle findings differ from the saved declarations" + otherBuildHelp)
			}
			old, err := lifecycle.DeriveWithoutTargets(current, b.lifecycleSchedule)
			if err != nil || !reflect.DeepEqual(saved, &old) {
				return model.Findings{}, errors.New("saved runtime lifecycle findings differ from the saved declarations" + otherBuildHelp)
			}
			if !b.reevaluate {
				b.legacyLifecycleRows, derived = true, old
			}
		}
	} else if b.legacyLifecycleRows && !b.reevaluate {
		derived, err = lifecycle.DeriveWithoutTargets(current, b.lifecycleSchedule)
		if err != nil {
			return model.Findings{}, err
		}
	}
	f.Runtimes = &derived
	return f, nil
}

// bindLifecycle derives findings.runtimes from the run.json object and saves the schedule
// snapshot it is read against.
func (b *bundle) bindLifecycle(f *model.Findings) error {
	raw := b.Manifest.RuntimeLifecycle
	f.Runtimes = nil
	if raw == nil {
		return nil
	}
	raw.Algorithm = lifecycle.Algorithm
	schedule := b.lifecycleSchedule
	if schedule == nil {
		return errors.New("runtime lifecycle has no schedule snapshot")
	}
	saved := &runtimeSchedules{SHA256: schedule.SHA256(), Snapshot: bytes.TrimSpace(schedule.Bytes())}
	switch existing := b.Manifest.RuntimeSchedules; {
	case existing == nil:
		b.Manifest.RuntimeSchedules = saved
	case existing.SHA256 != saved.SHA256:
		return errors.New("runtime lifecycle and runtime baselines read different schedule snapshots")
	}
	derive := lifecycle.Derive
	if b.legacyLifecycleRows {
		derive = lifecycle.DeriveWithoutTargets
	}
	derived, err := derive(*raw, schedule)
	if err != nil {
		return err
	}
	f.Runtimes = &derived
	return nil
}
