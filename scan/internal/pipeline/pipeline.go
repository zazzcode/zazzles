// Package pipeline orchestrates one repository analysis: it walks the target
// once, selects the language runners the inventory and entry need, runs them
// concurrently, merges their reports in the fixed JS/TS, Python, PHP order and
// attaches declared checks and analysis packs. It also assembles the syntactic
// route inventory (Routes). internal/parse and internal/langphp produce the
// per-language reports; they do not orchestrate.
package pipeline

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"sync"

	"github.com/zazzcode/zazzles/internal/sensitivefields"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/langjs"
	"github.com/zazzcode/zazzles/scan/internal/langphp"
	"github.com/zazzcode/zazzles/scan/internal/langpy"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"github.com/zazzcode/zazzles/scan/internal/walk"
)

// Options controls optional acquisition discovery and runner concurrency.
type Options struct {
	Inputs         *analysis.InputRecorder
	DiscoverRoutes bool
	// Workers caps concurrently running language runners. 0 runs every
	// selected runner at once; 1 runs them one after another in the fixed order.
	Workers int
}

// Analyze resolves route and browser entries and extracts bounded security evidence.
// Entry limits registration files; dependency modules remain inside the target manifest.
func Analyze(root, entry string) (*analysis.AnalysisReport, error) {
	return AnalyzeWithChecks(root, entry, nil)
}

// AnalyzeWithChecks assembles security evidence with optional declared requirements.
func AnalyzeWithChecks(root, entry string, checks []analysis.Check) (*analysis.AnalysisReport, error) {
	return AnalyzeWithOptions(root, entry, checks, Options{})
}

// AnalyzeWithOptions runs the full pipeline with optional discovery and a runner cap.
func AnalyzeWithOptions(root, entry string, checks []analysis.Check, opts Options) (*analysis.AnalysisReport, error) {
	return productionStages().analyze(root, entry, checks, opts)
}

// Runner slots in the fixed merge order.
const (
	javascriptRunner = iota
	pythonRunner
	phpRunner
	runnerCount
)

type runFunc func(inv parse.Inventory, entry string, checks []analysis.Check, opts parse.Options) (*analysis.AnalysisReport, error)

// stages are the pipeline's seams. Production walks with walk.Walk and runs the
// parse runners; tests substitute counting or failing stages.
type stages struct {
	walk         func(root string) (parse.Inventory, error)
	walkObserved func(root string, inputs *analysis.InputRecorder) (parse.Inventory, error)
	runners      [runnerCount]runFunc
}

func productionStages() stages {
	if os.Getenv(registrationSwitch) == "1" {
		return registrationStages()
	}
	return stages{
		walk:         func(root string) (parse.Inventory, error) { return readInventory(root, nil) },
		walkObserved: readInventory,
		runners: [runnerCount]runFunc{
			javascriptRunner: langjs.Run,
			pythonRunner: func(inv parse.Inventory, entry string, checks []analysis.Check, _ parse.Options) (*analysis.AnalysisReport, error) {
				return langpy.Run(inv, entry, checks)
			},
			phpRunner: func(inv parse.Inventory, entry string, checks []analysis.Check, _ parse.Options) (*analysis.AnalysisReport, error) {
				return langphp.Run(inv, entry, checks)
			},
		},
	}
}

func readInventory(root string, inputs *analysis.InputRecorder) (parse.Inventory, error) {
	files, err := walk.Walk(root, walk.Options{Inputs: inputs})
	if err != nil {
		return parse.Inventory{}, err
	}
	inv := parse.WalkInventory(files)
	inv.Inputs = inputs
	inv.SensitiveFields = loadSensitiveFields(root, inputs)
	return inv, nil
}

func loadSensitiveFields(dir string, inputs *analysis.InputRecorder) *sensitivefields.List {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return sensitivefields.Foundation() // the target is a single file
	}
	defer root.Close()
	return sensitivefields.Load(root, func(name string, data []byte, before, after fs.FileInfo) {
		inputs.ObserveRead(name, "sensitive_fields", data, before, after)
	})
}

func (st stages) analyze(root, entry string, checks []analysis.Check, opts Options) (*analysis.AnalysisReport, error) {
	if err := analysispacks.Validate(); err != nil {
		return nil, err
	}
	entry = parse.NormalizeEntry(entry)
	acquire := st.walk
	if opts.Inputs != nil && st.walkObserved != nil {
		acquire = func(root string) (parse.Inventory, error) { return st.walkObserved(root, opts.Inputs) }
	}
	inv, err := acquire(root)
	if err != nil {
		return nil, err
	}
	selected := selectRunners(inv, entry)
	inv.Inputs = opts.Inputs
	recordRunnerScope(inv, entry, selected)
	reports, err := st.run(inv, entry, checks, opts, selected)
	if err != nil {
		return nil, err
	}
	out, err := parse.Assemble(entry, reports[javascriptRunner], reports[pythonRunner], reports[phpRunner], opts.Inputs)
	if err != nil {
		return nil, err
	}
	addFunctionMentions(out, inv)
	out.RecordCheckMatches(checks)
	fields := inv.SensitiveFields.Summary()
	out.SensitiveFields = &fields
	for i := range out.Uses {
		analysispacks.Attach(&out.Uses[i])
	}
	return out, nil
}

func recordRunnerScope(inv parse.Inventory, entry string, selected [runnerCount]bool) {
	if inv.Inputs == nil {
		return
	}
	var names []string
	for i, name := range []string{"javascript", "python", "php"} {
		if selected[i] {
			names = append(names, name)
		}
	}
	for _, file := range inv.Files {
		runner := analysis.InputRunner(file.Language)
		switch {
		case runner == "":
			inv.Inputs.RecordPathExclusion(file.Path, "runner", "runner_unsupported")
		case !slices.Contains(names, runner):
			inv.Inputs.RecordPathExclusion(file.Path, "runner", "runner_not_selected")
		}
	}
	if entry != "" {
		inv.Inputs.Limit("entry_inventory_unrecorded")
	}
	inv.Inputs.RecordRunners(names)
}

func selectRunners(inv parse.Inventory, entry string) [runnerCount]bool {
	l := inv.Runners(entry)
	return [runnerCount]bool{javascriptRunner: l.JavaScript, pythonRunner: l.Python, phpRunner: l.PHP}
}

// run executes the selected runners into fixed slots. The returned error is the
// earliest failing runner's in merge order, whatever order the runners finish in.
func (st stages) run(inv parse.Inventory, entry string, checks []analysis.Check, opts Options, selected [runnerCount]bool) ([runnerCount]*analysis.AnalysisReport, error) {
	var reports [runnerCount]*analysis.AnalysisReport
	var errs [runnerCount]error
	parseOpts := parse.Options{DiscoverRoutes: opts.DiscoverRoutes}
	if opts.Workers == 1 {
		for i := range selected {
			if selected[i] {
				if reports[i], errs[i] = st.runners[i](inv, entry, checks, parseOpts); errs[i] != nil {
					return reports, errs[i]
				}
			}
		}
		return reports, nil
	}
	var slots chan struct{}
	if opts.Workers > 1 {
		slots = make(chan struct{}, opts.Workers)
	}
	var wg sync.WaitGroup
	for i := range selected {
		if !selected[i] {
			continue
		}
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if slots != nil {
				slots <- struct{}{}
				defer func() { <-slots }()
			}
			reports[i], errs[i] = st.runners[i](inv, entry, checks, parseOpts)
		}(i)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return reports, err
		}
	}
	return reports, nil
}

// registrationSwitch is the unexported switch of step 06, registered functions
// (.zazz/specifications/report-shared-code-middleware/06-middleware.md; s13 D14). With
// ZAZZLES_DEBUG_REGISTRATIONS=1 each language runner also collects the registration rows
// and lists them on standard error, one JSON object per line, for the free measurement of
// the contract's section 7. The report is the same as without it: no saved field, no
// reader, no flag and no manifest key. The rule 4 commit, which saves the rows, removes it.
const registrationSwitch = "ZAZZLES_DEBUG_REGISTRATIONS"

// registrationStages are the production stages with runners that list the registrations.
func registrationStages() stages {
	var mu sync.Mutex
	list := func(language string, r *analysis.AnalysisReport, g parse.Registrations) {
		mu.Lock()
		defer mu.Unlock()
		for _, l := range g.Listing(language, r) {
			line, err := json.Marshal(l)
			if err == nil {
				fmt.Fprintf(os.Stderr, "registration %s\n", line)
			}
		}
	}
	return stages{
		walk:         func(root string) (parse.Inventory, error) { return readInventory(root, nil) },
		walkObserved: readInventory,
		runners: [runnerCount]runFunc{
			javascriptRunner: func(inv parse.Inventory, entry string, checks []analysis.Check, opts parse.Options) (*analysis.AnalysisReport, error) {
				r, g, err := langjs.RunWithRegistrations(inv, entry, checks, opts)
				if err == nil && r != nil {
					list("javascript", r, g)
				}
				return r, err
			},
			pythonRunner: func(inv parse.Inventory, entry string, checks []analysis.Check, _ parse.Options) (*analysis.AnalysisReport, error) {
				r, g, err := langpy.RunWithRegistrations(inv, entry, checks)
				if err == nil && r != nil {
					list("python", r, g)
				}
				return r, err
			},
			phpRunner: func(inv parse.Inventory, entry string, checks []analysis.Check, _ parse.Options) (*analysis.AnalysisReport, error) {
				r, g, err := langphp.RunWithRegistrations(inv, entry, checks)
				if err == nil && r != nil {
					list("php", r, g)
				}
				return r, err
			},
		},
	}
}
