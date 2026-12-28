// Command mavenplan plans the upgrades of the Maven projects of a directory with the releases of
// Maven Central and the advisories of OSV. It is a check of the packages of this module and no
// part of Audit. It writes nothing into the directory.
//
//	mavenplan [-trials n] [-seconds n] [-documents n] [-min-age duration] [-forced] [-target lowest] [-cache directory] <directory> <output directory>
//	mavenplan -apply plan.json [-part inside|across] [-mirror directory] <directory> <output directory>
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"sync/atomic"
	"time"

	"example.test/resolver/cmd/internal/checkout"
	"example.test/resolver/inventory"
	"example.test/resolver/maven"
	"example.test/resolver/mavenplan"
	"example.test/resolver/mavenproject"
	"example.test/resolver/osvfacts"
)

const userAgent = "mavenplan-check"

func main() {
	trials := flag.Int("trials", 200, "how often a project may be resolved after a change")
	seconds := flag.Int("seconds", 120, "how long the search for changes may take in each project")
	age := flag.Duration("min-age", 24*time.Hour, "how old a release must be")
	documents := flag.Int("documents", 5000, "how many documents of Maven Central a search may read")
	forced := flag.Bool("forced", false, "also try the changes that clear a package and do not fit, as a second part of the plan")
	cache := flag.String("cache", "", "a directory that keeps the answers of Maven Central and OSV between runs")
	aims := flag.String("aims", "", "a regular expression: plan only for the vulnerable packages whose name matches it")
	target := flag.String("target", "", "the rule for the target of a value: empty for the rule of the plan, or lowest")
	apply := flag.String("apply", "", "a plan.json: make the changes of one part in a copy of the directory, resolve it and compare it with the plan")
	part := flag.String("part", "inside", "with -apply: the part of the plan, inside or across")
	mirror := flag.String("mirror", "", "with -apply: a local Maven repository into which every document that the changed project reads is written")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "usage: mavenplan [flags] <directory> <output directory>")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 2 {
		flag.Usage()
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	var transport http.RoundTripper
	var saved, read atomic.Int64
	if *cache != "" {
		if err := os.MkdirAll(*cache, 0o755); err != nil {
			fmt.Fprintln(os.Stderr, "mavenplan:", err)
			os.Exit(1)
		}
		transport = cached{*cache, http.DefaultTransport, &saved, &read}
	}
	if *target != "" && *target != mavenplan.TargetLowest {
		fmt.Fprintln(os.Stderr, "mavenplan: -target is empty or", mavenplan.TargetLowest)
		os.Exit(2)
	}
	p := connected(transport)
	p.saved, p.read = &saved, &read
	p.policy = mavenplan.Policy{Now: time.Now(), MinimumAge: *age, Forced: *forced, Target: *target}
	p.budget = mavenplan.Budget{Trials: *trials, Time: time.Duration(*seconds) * time.Second, Documents: *documents}
	p.stdout = os.Stdout
	if *aims != "" {
		only, err := regexp.Compile(*aims)
		if err != nil {
			fmt.Fprintln(os.Stderr, "mavenplan:", err)
			os.Exit(2)
		}
		p.aims = only
	}
	run := p.run
	if *mirror != "" {
		p.registry = mirroring{p.registry, *mirror}
	}
	if *apply != "" {
		run = func(ctx context.Context, dir, out string) error { return p.applied(ctx, *apply, *part, dir, out) }
	}
	if err := run(ctx, flag.Arg(0), flag.Arg(1)); err != nil {
		fmt.Fprintln(os.Stderr, "mavenplan:", err)
		os.Exit(1)
	}
}

type planning struct {
	registry maven.Registry
	facts    mavenplan.Facts
	policy   mavenplan.Policy
	budget   mavenplan.Budget
	stdout   io.Writer
	aims     *regexp.Regexp // the names of the packages to plan for, or nil for all
	// saved and read count the answers that came from the cache directory and from the network,
	// when there is a cache.
	saved, read *atomic.Int64
}

// connected reads Maven Central and OSV through a transport; nil is the network.
func connected(transport http.RoundTripper) planning {
	registry := maven.NewHTTPRegistry(userAgent, transport)
	return planning{registry: registry, facts: mavenplan.Facts{
		Releases: mavenplan.CentralFacts{Registry: registry, Dated: registry}, Advisories: osvfacts.New(userAgent, transport)}}
}

func (p planning) run(ctx context.Context, dir, out string) error {
	files, projects, err := checkout.Read(dir, out)
	if err != nil {
		return err
	}
	if len(projects) == 0 {
		return errors.New("the directory holds no pom.xml")
	}
	for n, project := range projects {
		folder := filepath.Join(out, strconv.Itoa(n+1))
		if err := os.MkdirAll(folder, 0o755); err != nil {
			return err
		}
		summary, err := p.plan(ctx, files, project, folder)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(p.stdout, "%d %s: %s\n", n+1, project.File, summary); err != nil {
			return err
		}
	}
	return nil
}

// plan writes the two files of one project. A project that cannot be planned gets a plan.md that
// says why, and the others go on. Only the end of ctx and a file that cannot be written are errors.
func (p planning) plan(ctx context.Context, files map[string][]byte, project mavenproject.Project, folder string) (string, error) {
	write := func(name string, data []byte) error { return os.WriteFile(filepath.Join(folder, name), data, 0o644) }
	// An earlier run may have left a plan that this one does not make.
	if err := os.Remove(filepath.Join(folder, "plan.json")); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	// The registry keeps what this reads, so the time of the search is for the search.
	inventory, outcome := mavenproject.Resolve(ctx, p.registry, files, project)
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if !outcome.KeepsLibraries() {
		return "no plan: " + outcome.Reason, write("plan.md", renderFailure(project.File, outcome.Reason))
	}
	policy := p.policy
	if p.aims != nil {
		policy.Aims = []mavenplan.Copy{}
		for _, module := range inventory.Modules {
			for _, held := range module.Packages {
				if c := (mavenplan.Copy{Module: module.Path, Package: held.Name}); p.aims.MatchString(held.Name) && !slices.Contains(policy.Aims, c) {
					policy.Aims = append(policy.Aims, c)
				}
			}
		}
	}
	result, err := mavenplan.Plan(ctx, p.registry, files, project, p.facts, policy, p.budget)
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		return "no plan: " + err.Error(), write("plan.md", renderFailure(project.File, err.Error()))
	}
	data, err := mavenplan.Encode(result)
	if err != nil {
		return "", err
	}
	if err := write("plan.json", data); err != nil {
		return "", err
	}
	view := view{file: project.File, gaps: outcome.Reason, modules: len(project.Members), result: result}
	if p.saved != nil {
		view.saved, view.read = int(p.saved.Load()), int(p.read.Load())
	}
	return view.summary(), write("plan.md", view.render())
}

// mavenResolve resolves a project with the registry of the command.
func mavenResolve(ctx context.Context, p planning, files map[string][]byte, project mavenproject.Project) (inventory.Inventory, mavenproject.Outcome) {
	return mavenproject.Resolve(ctx, p.registry, files, project)
}
