// Package pipeline orchestrates one repository analysis: it walks the target
// once, selects the language runners the inventory and entry need, runs them
// concurrently, merges their reports in the fixed JS/TS, Python, PHP, Java order and
// attaches declared checks and analysis packs. It also assembles the syntactic
// route inventory (Routes). langjs, langpy, langphp and langjava produce the language
// reports that parse.Assemble combines.
package pipeline

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"sync"

	"github.com/zazzcode/zazzles/internal/sensitivefields"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/langjava"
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
	javaRunner
	runnerCount
)

var runnerNames = [runnerCount]string{
	javascriptRunner: analysis.InputRunner(lang.JavaScript),
	pythonRunner:     analysis.InputRunner(lang.Python),
	phpRunner:        analysis.InputRunner(lang.PHP),
	javaRunner:       analysis.InputRunner(lang.Java),
}

type runFunc func(inv parse.Inventory, entry string, checks []analysis.Check, opts parse.Options) (*analysis.AnalysisReport, error)

// stages are the pipeline's seams. Production walks with walk.Walk and runs the
// parse runners; tests substitute counting or failing stages.
type stages struct {
	walk         func(root string) (parse.Inventory, error)
	walkObserved func(root string, inputs *analysis.InputRecorder) (parse.Inventory, error)
	runners      [runnerCount]runFunc
}

// productionStages run each language with the collection of value uses and the
// registered functions of step 06 (06-middleware.md, section 4: every scan collects
// registrations, a scan of one entry included). The rows travel on the report
// (analysis.AnalysisReport.Registered) to its shared code; nothing else of the report
// changes.
func productionStages() stages {
	return stages{
		walk:         func(root string) (parse.Inventory, error) { return readInventory(root, nil) },
		walkObserved: readInventory,
		runners: [runnerCount]runFunc{
			javascriptRunner: func(inv parse.Inventory, entry string, checks []analysis.Check, opts parse.Options) (*analysis.AnalysisReport, error) {
				r, g, err := langjs.RunWithRegistrations(inv, entry, checks, opts)
				listRegistrations(runnerNames[javascriptRunner], r, g, err)
				return r, err
			},
			pythonRunner: func(inv parse.Inventory, entry string, checks []analysis.Check, _ parse.Options) (*analysis.AnalysisReport, error) {
				r, g, err := langpy.RunWithRegistrations(inv, entry, checks)
				listRegistrations(runnerNames[pythonRunner], r, g, err)
				return r, err
			},
			phpRunner: func(inv parse.Inventory, entry string, checks []analysis.Check, _ parse.Options) (*analysis.AnalysisReport, error) {
				r, g, err := langphp.RunWithRegistrations(inv, entry, checks)
				listRegistrations(runnerNames[phpRunner], r, g, err)
				return r, err
			},
			javaRunner: func(inv parse.Inventory, entry string, _ []analysis.Check, _ parse.Options) (*analysis.AnalysisReport, error) {
				r, g, err := langjava.RunWithRegistrations(inv, entry)
				listRegistrations(runnerNames[javaRunner], r, g, err)
				return r, err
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
	out, err := parse.Assemble(entry, opts.Inputs, reports[javascriptRunner], reports[javascriptRunner+1:]...)
	if err != nil {
		return nil, err
	}
	addFunctionMentions(out, inv)
	out.RecordCheckMatches(checks)
	fields := inv.SensitiveFields.Summary()
	out.SensitiveFields = &fields
	if inv.PackageFolders != nil {
		out.PackageFolders = slices.Clone(inv.PackageFolders)
	} else {
		out.PackageFolders = []string{}
	}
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
	for i, name := range runnerNames {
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
	return [runnerCount]bool{javascriptRunner: l.JavaScript, pythonRunner: l.Python, phpRunner: l.PHP, javaRunner: l.Java}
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

// registrationSwitch turns on the measurement listing of step 06 (06-middleware.md
// section 7): with ZAZZLES_DEBUG_REGISTRATIONS=1 each language lists the registration rows
// that its collector found, its objects and its counts on standard error, one
// "registration {json}" line each. The rows are listed after the language's budgets of a
// definition and of a file, with what the existing readers passed on, and before the
// selection and the scan's budget of untied rows. It is a debug aid for the free,
// held-out and later measurements: the report is the same with it on or off, and no flag,
// manifest key or saved field names it.
const registrationSwitch = "ZAZZLES_DEBUG_REGISTRATIONS"

// registrationListing is where the listing goes; registrationListed keeps the lines of the
// languages, which run at the same time, whole.
var (
	registrationListing io.Writer = os.Stderr
	registrationListed  sync.Mutex
)

func listRegistrations(language string, r *analysis.AnalysisReport, g parse.Registrations, err error) {
	if err != nil || r == nil || os.Getenv(registrationSwitch) != "1" {
		return
	}
	registrationListed.Lock()
	defer registrationListed.Unlock()
	for _, l := range g.Listing(language, r) {
		if line, err := json.Marshal(l); err == nil {
			fmt.Fprintf(registrationListing, "registration %s\n", line)
		}
	}
}
