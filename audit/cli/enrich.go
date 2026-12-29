package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
	"github.com/zazzcode/zazzles/audit/internal/enrich"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/publisher"
	"github.com/zazzcode/zazzles/audit/internal/report"
	"github.com/zazzcode/zazzles/audit/internal/sbom"
)

type enrichmentFlags struct {
	offline          bool
	maxAge           time.Duration
	maxAgeSet        bool
	cacheDir         string
	noCache          bool
	sources          string
	selected         []enrich.Source
	remediationFacts bool
	inspectArtifacts bool
	minReleaseAge    time.Duration
	// pretty indents findings.json and remediation.json; evaluationTrace writes the
	// candidate ledger to raw/evaluation-trace.jsonl.gz.
	pretty          bool
	evaluationTrace bool
	// publisher reads the advisories in the packages' own repositories; audit enrich keeps the
	// saved check and does not have the flag.
	publisher bool
}

func (o *enrichmentFlags) bindPublisher(fs *flag.FlagSet) {
	fs.BoolVar(&o.publisher, "publisher-advisories", false,
		"read the advisories each installed public package's own GitHub repository publishes")
}

func (o *enrichmentFlags) bind(fs *flag.FlagSet) {
	fs.BoolVar(&o.offline, "offline", false, "skip advisory and package metadata requests")
	fs.StringVar(&o.sources, "sources", "osv,nvd,kev,epss", "comma-separated advisory sources")
	o.maxAge = 24 * time.Hour
	fs.Var(&maxAgeFlag{&o.maxAge, &o.maxAgeSet}, "max-age", "maximum metadata cache age for every source (0 forces a refresh; default per source)")
	fs.StringVar(&o.cacheDir, "cache-dir", "", "shared advisory and registry cache (default "+cachedir.EnvVar+" or the user cache directory)")
	fs.BoolVar(&o.noCache, "no-cache", false, "neither read nor write the shared cache")
	fs.BoolVar(&o.remediationFacts, "remediation-facts", false, "check eligible npm, PyPI and Packagist releases for remediation candidates")
	fs.DurationVar(&o.minReleaseAge, "min-release-age", 24*time.Hour, "never recommend an npm, pnpm, Yarn, Maven or Gradle release younger than this (0 disables the floor; for Maven and Gradle, the value of the audit run decides)")
	fs.BoolVar(&o.inspectArtifacts, "inspect-artifacts", false, "download and inspect published archives to verify vendored dependency versions")
	fs.BoolVar(&o.pretty, "pretty", false, "indent findings.json and remediation.json")
	fs.BoolVar(&o.evaluationTrace, "evaluation-trace", false, "write each candidate release outcome to raw/evaluation-trace.jsonl.gz (requires --remediation-facts)")
}

// maxAgeFlag records whether --max-age was given, because an explicit value replaces the
// per-source defaults.
type maxAgeFlag struct {
	value *time.Duration
	set   *bool
}

func (f *maxAgeFlag) String() string {
	if f == nil || f.value == nil {
		return (24 * time.Hour).String()
	}
	return f.value.String()
}

func (f *maxAgeFlag) Set(raw string) error {
	d, err := time.ParseDuration(raw)
	if err != nil {
		return err
	}
	*f.value, *f.set = d, true
	return nil
}

func (o *enrichmentFlags) validate(stderr io.Writer) bool {
	if o.inspectArtifacts && !o.remediationFacts {
		usage(stderr, "--inspect-artifacts requires --remediation-facts")
		return false
	}
	if o.evaluationTrace && !o.remediationFacts {
		usage(stderr, "--evaluation-trace requires --remediation-facts")
		return false
	}
	if o.maxAge < 0 {
		usage(stderr, "--max-age cannot be negative")
		return false
	}
	if o.minReleaseAge < 0 {
		usage(stderr, "--min-release-age cannot be negative")
		return false
	}
	if o.minReleaseAge%time.Minute != 0 {
		usage(stderr, "--min-release-age must be a whole number of minutes")
		return false
	}
	selected, err := enrich.ParseSources(o.sources)
	if err != nil {
		usage(stderr, err.Error())
		return false
	}
	o.selected = selected
	return true
}

// readPackageAdvisories reads the OSV lists of the public packages that have findings, which the
// recommendations need. Each list holds its advisories whole, so OSV is not asked for them once more
// by their numbers. It returns the lookup in those lists, or nil for a run that reads none.
func (b *bundle) readPackageAdvisories(f model.Findings, o enrichmentFlags, env Env, rc *runContext) func(string) (json.RawMessage, time.Time, bool) {
	if o.offline || b.candidates == nil || b.candidates.live == nil {
		return nil
	}
	var packages []freshness.PackageName
	for i, p := range f.Projects {
		if len(p.Libraries) == 0 {
			continue
		}
		public := map[facts.RecordKey]bool{}
		installed, _ := b.installedPackages(i, f.Scope)
		for _, in := range installed {
			key := recordKey(p.Ecosystem, in.Name, in.Version)
			public[key] = public[key] || in.Public
		}
		for _, l := range p.Libraries {
			pkg := freshness.PackageName{Ecosystem: p.Ecosystem, Name: l.Name}
			if len(l.Advisories) > 0 && public[recordKey(p.Ecosystem, l.Name, l.Version)] && !slices.Contains(packages, pkg) {
				packages = append(packages, pkg)
			}
		}
	}
	var records map[string]freshness.AdvisoryRecord
	rc.measure("candidate_capture", func() { records = b.candidates.live.AdvisoryRecords(env.Context, packages) })
	return func(id string) (json.RawMessage, time.Time, bool) {
		r, held := records[id]
		return r.Body, r.Fetched, held
	}
}

// enrichFindings refreshes the advisory evidence. answers is the saved check with the publishers, nil
// without one, and records the lookup of readPackageAdvisories.
func enrichFindings(f *model.Findings, answers *publisher.Saved, records func(string) (json.RawMessage, time.Time, bool), o enrichmentFlags, env Env, rc *runContext, stderr io.Writer) {
	rc.measure("advisories", func() {
		client := enrich.NewClient(version, env.vars.Get("NVD_API_KEY"), env.advisoryTransport, env.advisoryClock, env.advisoryWait)
		rc.advisory = client
		cache := enrich.NewCache(rc.store, env.Now, client, enrich.CacheOptions{
			Offline: o.offline, Workers: env.fetchWorkers,
			OSVRecord: records,
			NVDNotice: func(lookups int) { fmt.Fprintln(stderr, nvdNotice(lookups)) },
		})
		// An offline run the cache cannot help keeps today's offline output exactly.
		if o.offline && !enrich.OfflineCoverage(f, cache, o.selected) {
			enrich.Clear(f)
			f.AdvisoryDetails = enrich.DetailsOffline
			return
		}
		enrich.Apply(env.Context, f, cache, o.selected)
		settleFixes(f, answers)
	})
}

func enrichCommand(args []string, env Env, stdout, stderr io.Writer) int {
	fs := flags("enrich", stderr)
	outName := fs.String("out", "", "existing audit output directory")
	var options enrichmentFlags
	options.bind(fs)
	if fs.Parse(args) != nil {
		return exitUsage
	}
	if *outName == "" || fs.NArg() != 0 {
		return usage(stderr, "enrich requires --out")
	}
	if !options.validate(stderr) {
		return exitUsage
	}
	out, err := canonicalOutput(*outName)
	if err != nil {
		return operational(stderr, err)
	}
	rc := newRunContext(env)
	if err := rc.openCache(options, "", out, env); err != nil {
		return usage(stderr, err.Error())
	}
	f, err := loadFindings(out)
	if err != nil {
		return operational(stderr, err)
	}
	raw := filepath.Join(out, "raw")
	_, err = os.Lstat(raw)
	switch {
	case err == nil:
		if _, err := canonicalOutput(raw); err != nil {
			return operational(stderr, err)
		}
		b, err := readBundle(raw)
		if err != nil {
			return operational(stderr, err)
		}
		f, err = b.replay()
		if err != nil {
			return operational(stderr, err)
		}
		if options.pretty && (f.Run == nil || f.Run.Options == nil) {
			return usage(stderr, "--pretty needs a bundle whose run record holds its options")
		}
		// The saved answers of Packagist are replaced, or dropped without --remediation-facts.
		stripPublisherStatus(b.normalize(), &f)
		b.candidates = newCandidateEvidence(options, env, rc, b.publisherAnswers())
		enrichFindings(&f, b.publisherAnswers(), b.readPackageAdvisories(f, options, env, rc), options, env, rc, stderr)
		f.CandidateReport = nil
		refreshPlatform(&f, env.Now())
		recordEnrichStep(&f, options, env)
		if options.remediationFacts && f.Remediation == nil {
			f.Remediation = &model.Remediation{}
		}
		// Enrich publishes adaptive targets for both the new candidate assessment and the
		// captured lifecycle rows. The latter keep their original assessment time and snapshot.
		b.legacyRuntimeTargets, b.legacyLifecycleRows = false, false
		if b.Manifest.RuntimeLifecycle != nil {
			b.Manifest.LifecycleReplayedBy = lifecycleReplayEnrich
		}
		if err := b.publishWith(out, f, true, rc, publishedNames()); err != nil {
			return operational(stderr, err)
		}
	case errors.Is(err, os.ErrNotExist):
		if options.remediationFacts {
			return operational(stderr, errors.New("candidate assessment requires a raw audit bundle"))
		}
		if options.pretty && (f.Run == nil || f.Run.Options == nil) {
			return usage(stderr, "--pretty needs a bundle whose run record holds its options")
		}
		// A findings-only bundle can be refreshed on its own, like report.
		enrichFindings(&f, nil, nil, options, env, rc, stderr)
		refreshPlatform(&f, env.Now())
		recordEnrichStep(&f, options, env)
		f.Remediation = nil
		for i := range f.Projects {
			// New fixes have no dates here: the snapshot is in raw/, which this bundle lacks.
			f.Projects[i].Support = nil
			// Nor for the pins to move: a new fix can need others.
			f.Projects[i].RequiresMoves = nil
		}
		stripCopyCounts(&f)
		computeTotals(&f)
		names := append(slices.Clone(legacyNames), companionName, digestName, dependenciesName, evidenceName, planName, planPageName, sbom.Filename, "report.html", "summary.md", "findings.json")
		if err := publish(out, names, true, func(stage string) error {
			return writeFindingsBundle(stage, f, rc)
		}); err != nil {
			return operational(stderr, err)
		}
	default:
		return operational(stderr, err)
	}
	return finishRun(f, out, rc, stdout, stderr)
}

func writeFindingsBundle(stage string, f model.Findings, rc *runContext) error {
	var data bytes.Buffer
	if err := report.WriteFindings(&data, f); err != nil {
		return err
	}
	if err := describeRun(&f, data.Bytes()); err != nil {
		return err
	}
	if err := writeArtifact(filepath.Join(stage, "findings.json"), func(w io.Writer) error {
		_, err := w.Write(data.Bytes())
		return err
	}); err != nil {
		return err
	}
	e, err := writeEvidence(stage, stage)
	if err != nil {
		return err
	}
	return renderAt(stage, f, "", nil, e, "", &rc.digest)
}
