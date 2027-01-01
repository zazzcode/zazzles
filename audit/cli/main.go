// Package cli owns the audit command's flags, orchestration and exit codes.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/run"
	"github.com/zazzcode/zazzles/audit/internal/sysenv"
)

const (
	exitOK       = 0
	exitUsage    = 2
	exitNotClean = 3
)

var version = "dev"

const defaultTimeout = 5 * time.Minute

// Env holds the input, clock, and cancellation hooks used by the command.
type Env struct {
	Stdin      io.Reader
	IsTerminal func() bool
	Now        func() time.Time
	// NewID makes the ID of a run that collects data, a UUIDv7. Without it a run is saved without one.
	NewID              func() string
	Context            context.Context
	advisoryTransport  http.RoundTripper
	packageTransport   http.RoundTripper
	publicPyPIDefaults func(project string) bool
	advisoryClock      func() time.Time
	advisoryWait       func(context.Context, time.Duration) error
	buildInfo          func() (*debug.BuildInfo, bool)
	// fetchWorkers bounds concurrent OSV, EPSS and registry fetches; zero means 4.
	fetchWorkers int
	// vars is the environment the command reads, NVD_API_KEY and ZAZZLES_AUDIT_CACHE included,
	// and the one the package managers run with; the zero Vars is the process environment. The
	// default shared cache location comes from userCacheDir.
	vars sysenv.Vars
}

// userCacheDir locates the default shared cache. Tests replace it so no test touches the
// developer's cache directory.
var userCacheDir = os.UserCacheDir

// nvdNotice estimates how long unkeyed NVD lookups take at 5 requests per 30 seconds.
func nvdNotice(lookups int) string {
	seconds := (lookups + 4) / 5 * 30
	minutes, rest := seconds/60, seconds%60
	estimate := plural(minutes, "minute")
	switch {
	case minutes == 0:
		estimate = plural(rest, "second")
	case rest != 0:
		estimate += " " + plural(rest, "second")
	}
	return fmt.Sprintf("NVD: %d lookups without NVD_API_KEY take about %s (5 per 30 s). Set NVD_API_KEY or pass --sources osv,kev,epss.",
		lookups, estimate)
}

func plural(n int, unit string) string {
	if n == 1 {
		return "1 " + unit
	}
	return fmt.Sprintf("%d %ss", n, unit)
}

// Run handles one audit command and returns its process exit status.
func Run(args []string, env Env, stdout, stderr io.Writer) int {
	if env.Stdin == nil {
		env.Stdin = strings.NewReader("")
	}
	if env.Now == nil {
		env.Now = time.Now
	}
	if env.Context == nil {
		env.Context = context.Background()
	}
	if env.buildInfo == nil {
		env.buildInfo = debug.ReadBuildInfo
	}
	if len(args) == 0 {
		return usage(stderr, "usage: audit <run|ingest|enrich|report|plan|query|compare|tools|version>; audit --help explains them")
	}
	if helpFlag(args[0]) || args[0] == "help" {
		fmt.Fprint(stdout, helpText)
		return exitOK
	}
	if len(args) > 1 && (helpFlag(args[1]) || args[0] == "query" && helpFlag(args[len(args)-1])) {
		switch args[0] {
		case "query":
			fmt.Fprintln(stdout, strings.ReplaceAll(queryUsage, "; audit query", "\n       audit query"))
			return exitOK
		case "plan":
			fmt.Fprint(stdout, planUsage)
			return exitOK
		case "version":
			fmt.Fprintln(stdout, "usage: audit version")
			return exitOK
		case "run", "ingest", "enrich", "report", "compare", "tools":
			// The flag set of the command prints its options and stops before any work.
			runCommandLine(args, env, stdout, stdout)
			return exitOK
		}
	}
	return runCommandLine(args, env, stdout, stderr)
}

func runCommandLine(args []string, env Env, stdout, stderr io.Writer) int {
	switch args[0] {
	case "run":
		return runCommand(args[1:], env, stdout, stderr)
	case "ingest":
		return ingestCommand(args[1:], env, stdout, stderr)
	case "enrich":
		return enrichCommand(args[1:], env, stdout, stderr)
	case "report":
		return reportWith(args[1:], env, stdout, stderr)
	case "plan":
		return plansCommand(args[1:], env, stdout, stderr)
	case "query":
		return queryCommand(args[1:], env, stdout, stderr)
	case "compare":
		return compareCommand(args[1:], stdout, stderr)
	case "tools":
		return toolsCommand(args[1:], env, stdout, stderr)
	case "version":
		if len(args) != 1 {
			return usage(stderr, "usage: audit version")
		}
		fmt.Fprintln(stdout, version)
		return exitOK
	default:
		return usage(stderr, "unknown audit command")
	}
}

// helpText lists the commands of audit.
const helpText = `usage: audit <command> [options]

  run      audit a project and write the report folder
  ingest   build a report folder from saved tool output, or replay one
  enrich   refresh the advisory data of a report folder
  report   write the HTML and Markdown of a report folder again
  plan     keep the plan of a run in the application, and draw its page again
  query    read one answer from a report folder
  compare  compare two report folders, before and after a change
  tools    check the audit tools on PATH
  version  print the version

First audit: audit run --target <project> --out <new folder>
Options of a command: audit <command> --help
Guide: https://github.com/zazzcode/zazzles/blob/stage/docs/audit/README.md
`

func helpFlag(arg string) bool { return arg == "-h" || arg == "-help" || arg == "--help" }

func flags(name string, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	return fs
}

func usage(stderr io.Writer, reason string) int {
	fmt.Fprintln(stderr, "audit:", reason)
	return exitUsage
}

func operational(stderr io.Writer, err error) int {
	fmt.Fprintln(stderr, "audit: operation failed:", err)
	return exitNotClean
}

type commonFlags struct {
	out, target, scope, failOn, ecosystems string
	replace                                bool
	selected                               []string
}

func (o *commonFlags) bind(fs *flag.FlagSet, defaultTarget string) {
	fs.StringVar(&o.out, "out", "", "audit output directory; run can take it from .zazzles/settings.yaml")
	fs.StringVar(&o.target, "target", defaultTarget, "repository to audit")
	fs.StringVar(&o.scope, "scope", "all", "dependency scope: all, prod, dev")
	fs.StringVar(&o.failOn, "fail-on", "", "fail when advisory severity reaches this threshold")
	fs.StringVar(&o.ecosystems, "ecosystems", "", "comma-separated ecosystems to include")
	fs.BoolVar(&o.replace, "replace", false, "replace an existing audit bundle")
}

func (o *commonFlags) validate(fs *flag.FlagSet) error {
	if fs.NArg() != 0 || o.out == "" && (fs.Name() != "run" || explicitlySet(fs, "out")) {
		return errors.New("expected --out and no positional arguments")
	}
	if o.out == "" && o.replace {
		return errors.New("--replace needs --out")
	}
	if o.scope != "all" && o.scope != "prod" && o.scope != "dev" {
		return errors.New("--scope must be all, prod or dev")
	}
	if explicitlySet(fs, "fail-on") && model.SeverityRank(o.failOn) == 6 {
		return errors.New("--fail-on must be critical, high, moderate, low or info")
	}
	if explicitlySet(fs, "ecosystems") {
		for _, ecosystem := range strings.Split(o.ecosystems, ",") {
			if !run.EcosystemKnown(ecosystem) {
				return errors.New("--ecosystems must contain known, nonempty ecosystem names")
			}
			o.selected = append(o.selected, ecosystem)
		}
		slices.Sort(o.selected)
		o.selected = slices.Compact(o.selected)
	}
	return nil
}

func explicitlySet(fs *flag.FlagSet, name string) bool {
	found := false
	fs.Visit(func(f *flag.Flag) { found = found || f.Name == name })
	return found
}

func absDir(raw string) (string, error) {
	if raw == "" {
		return "", errors.New("--target is required")
	}
	abs, err := filepath.Abs(raw)
	if err != nil {
		return "", err
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", err
	}
	stat, err := os.Stat(real)
	if err != nil || !stat.IsDir() {
		return "", errors.New("expected a directory")
	}
	return real, nil
}

func finish(f model.Findings, out string, stdout, stderr io.Writer) int {
	return finishWith(f, out, digestSummary{}, stdout, stderr)
}

// finishRun is finish for a command that published through rc, which holds the digest result.
func finishRun(f model.Findings, out string, rc *runContext, stdout, stderr io.Writer) int {
	summary := digestSummary{}
	if rc != nil {
		summary = rc.digest
	}
	return finishWith(f, out, summary, stdout, stderr)
}

// finishWith prints the existing lines, then the digest's verdict line and path, or the one
// notice saying the digest was not written, and the lines about the plan. A plan that is missing
// because it could not be made ends the command as an incomplete audit does.
func finishWith(f model.Findings, out string, summary digestSummary, stdout, stderr io.Writer) int {
	for _, p := range f.Projects {
		if p.Status != "audited" && p.Status != "excluded" {
			fmt.Fprintf(stderr, "%s (%s): %s\n", model.CleanText(p.Dir), p.Ecosystem, p.Reason)
		}
	}
	for _, hit := range f.GateHits() {
		reason := hit.Severity
		if reason == "unknown" {
			reason += " (unknown severity meets every threshold)"
		}
		fmt.Fprintf(stderr, "threshold met: %s (%s) · %s %s · %s · %s\n",
			hit.Dir, hit.Ecosystem, hit.Package, hit.Version, hit.ID, reason)
	}
	if f.ExitCode() == exitNotClean {
		fmt.Fprintln(stderr, "audit: completed with incomplete project coverage")
	}
	if summary.notice != "" {
		fmt.Fprintln(stderr, summary.notice)
	}
	for _, line := range summary.plan {
		fmt.Fprintln(stderr, line)
	}
	fmt.Fprintln(stdout, filepath.Join(out, "report.html"))
	if summary.verdict != "" {
		fmt.Fprintln(stdout, summary.verdict)
	}
	if summary.planMissing {
		return exitNotClean
	}
	return f.ExitCode()
}

var terminalCodes = regexp.MustCompile(`\x1b(?:\[[0-?]*[ -/]*[@-~]|\][^\x07\x1b]*(?:\x07|\x1b\\))`)

func toolDiagnostic(stderr io.Writer, raw []byte) {
	text := terminalCodes.ReplaceAllString(string(raw), "")
	io.WriteString(stderr, strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, text))
}
