package cli

import (
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/enrich"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/report"
)

type enrichmentFlags struct {
	offline          bool
	maxAge           time.Duration
	sources          string
	selected         []enrich.Source
	remediationFacts bool
	inspectArtifacts bool
	minReleaseAge    time.Duration
}

func (o *enrichmentFlags) bind(fs *flag.FlagSet) {
	fs.BoolVar(&o.offline, "offline", false, "skip advisory and package metadata requests")
	fs.StringVar(&o.sources, "sources", "osv,nvd,kev,epss", "comma-separated advisory sources")
	fs.DurationVar(&o.maxAge, "max-age", 24*time.Hour, "maximum metadata cache age (0 forces a refresh)")
	fs.BoolVar(&o.remediationFacts, "remediation-facts", false, "check eligible npm, PyPI and Packagist releases for remediation candidates")
	fs.DurationVar(&o.minReleaseAge, "min-release-age", 24*time.Hour, "never recommend an npm or pnpm release younger than this (0 disables the floor)")
	fs.BoolVar(&o.inspectArtifacts, "inspect-artifacts", false, "inspect verified archives for bundled dependency evidence")
}

func (o *enrichmentFlags) validate(stderr io.Writer) bool {
	if o.inspectArtifacts && !o.remediationFacts {
		usage(stderr, "--inspect-artifacts requires --remediation-facts")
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

func enrichFindings(f *model.Findings, out string, o enrichmentFlags, env Env) *enrich.Cache {
	if o.offline {
		enrich.Clear(f)
		f.AdvisoryDetails = enrich.DetailsOffline
		return nil
	}
	client := enrich.NewClient(version, env.advisoryTransport, env.advisoryClock, env.advisoryWait)
	cache := enrich.NewCache(filepath.Join(out, "advisories"), env.Now, o.maxAge, client)
	enrich.Apply(env.Context, f, cache, o.selected)
	return cache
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
		cache := enrichFindings(&f, out, options, env)
		f.CandidateReport = nil
		refreshPlatform(&f, env.Now())
		recordEnrichStep(&f, options, env)
		if options.remediationFacts && f.Remediation == nil {
			f.Remediation = &model.Remediation{}
		}
		b.candidates = newCandidateEvidence(out, options, env)
		names := managed
		if cache == nil {
			names = []string{"raw", companionName, "report.html", "summary.md", "findings.json"}
		}
		if err := b.publishWith(out, f, true, cache, names); err != nil {
			return operational(stderr, err)
		}
	case errors.Is(err, os.ErrNotExist):
		if options.remediationFacts {
			return operational(stderr, errors.New("candidate assessment requires a raw audit bundle"))
		}
		// A findings-only bundle can be refreshed on its own, like report.
		cache := enrichFindings(&f, out, options, env)
		refreshPlatform(&f, env.Now())
		recordEnrichStep(&f, options, env)
		f.Remediation = nil
		stripCopyCounts(&f)
		computeTotals(&f)
		names := []string{companionName, "report.html", "summary.md", "findings.json"}
		if cache != nil {
			names = append([]string{"advisories"}, names...)
		}
		if err := publish(out, names, true, func(stage string) error {
			return writeFindingsBundle(stage, f, cache)
		}); err != nil {
			return operational(stderr, err)
		}
	default:
		return operational(stderr, err)
	}
	return finish(f, out, stdout, stderr)
}

func writeFindingsBundle(stage string, f model.Findings, cache *enrich.Cache) error {
	if err := cache.Write(stage); err != nil {
		return err
	}
	if err := writeArtifact(filepath.Join(stage, "findings.json"), func(w io.Writer) error {
		return report.WriteFindings(w, f)
	}); err != nil {
		return err
	}
	return renderAt(stage, f, "")
}
