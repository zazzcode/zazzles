package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strconv"
	"strings"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/evidence"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/schema"
	"github.com/zazzcode/zazzles/audit/internal/sysenv"
)

// queryUsage is the command line of audit query.
const queryUsage = "usage: audit query <summary|deps|dep|copy|why|residual|advisories|release|evidence|runtime|plan|schema|validate> [arguments] --bundle <dir> [--format jsonl|table] [filters]; " +
	"audit query evidence --bundle <dir> [--project <dir>] [--section <name>] [--link <dir>]... prints JSON; " +
	"audit query runtime --bundle <dir> [--project <dir>] [--runtime node|python|php|java] [--environment <name>] [--declarations] prints JSON lines; " +
	"audit query plan [--bundle <dir> | --target <project> | --plans <dir>] [--project <dir>] [--unit <id>] prints JSON lines"

// querySubcommands lists each subcommand with its positional argument count.
var querySubcommands = map[string]int{
	"summary": 0, "deps": 0, "dep": 1, "copy": 1, "why": 1, "residual": 0,
	"advisories": 0, "release": 2, "evidence": 0, "runtime": 0, "plan": 0, "schema": 1, "validate": 0,
}

// queryFlagScope names the subcommands each filter flag applies to; a flag absent here
// applies to every subcommand.
var queryFlagScope = map[string][]string{
	"bundle":   {"summary", "deps", "dep", "copy", "why", "residual", "advisories", "release", "evidence", "runtime", "plan", "validate"},
	"format":   {"summary", "deps", "dep", "copy", "why", "residual", "advisories", "release", "evidence", "runtime", "plan", "validate"},
	"scope":    {"deps", "residual", "advisories"},
	"class":    {"deps"},
	"decision": {"deps"},
	"kind":     {"deps"},
	"id":       {"advisories"},
	"source":   {"advisories"},
	"band":     {"deps", "advisories", "residual"},
	"by":       {"residual"},
	"units":    {"summary"},
	"member":   {"summary", "deps", "dep", "why", "residual", "advisories"},
	"limit":    {"deps", "dep", "why", "residual", "advisories", "release"},
	"section":  {"evidence"},
	"link":     {"evidence"},
	// Runtime lifecycle does not depend on scope, so runtime takes no --scope.
	"runtime":      {"runtime"},
	"environment":  {"runtime"},
	"declarations": {"runtime"},
	"unit":         {"plan"},
	"target":       {"plan"},
	"plans":        {"plan"},
}

// queryOptions holds the parsed command line of one query.
type queryOptions struct {
	sub, bundle, format, project, scope, by string
	source                                  string
	section, runtime, environment, unit     string
	target, plans                           string
	declarations                            bool
	links                                   []string
	classes, kinds, ids, bands              []string
	decision, units                         bool
	limit                                   int
	args                                    []string
	member                                  string
	memberView                              *queryMember
	// build is the program that runs. Only audit query validate gives it to validate, which then
	// checks remediation-plan.json too. A comparison and a linked bundle do not read the plan.
	build *model.RunBuild
	// vars name the home directory, where a plans folder can lie.
	vars sysenv.Vars
}

// queryError is an error object written to standard error with its exit code.
type queryError struct {
	exit   int
	object object
	// lines is the answer that a note stands beside.
	lines []outLine
	// report holds validate's per-file lines, written to standard error with exit 3.
	report []outLine
}

func (e *queryError) Error() string {
	data, _ := e.object.MarshalJSON()
	return string(data)
}

func usageFailure(code, message string) *queryError {
	return &queryError{exit: exitUsage, object: object{{"error", code}, {"message", message}}}
}

func bundleFailure(code string, fields ...entry) *queryError {
	return &queryError{exit: exitNotClean, object: append(object{{"error", code}}, fields...)}
}

// queryCommand answers one narrow question about a saved bundle. It never writes a file and
// never constructs a network transport.
func queryCommand(args []string, env Env, stdout, stderr io.Writer) int {
	options, failure := parseQuery(args)
	if failure == nil {
		build := runBuild(env)
		options.build, options.vars = &build, env.vars
		var lines []outLine
		lines, failure = runQuery(options)
		if failure == nil {
			if err := writeLines(stdout, lines, options); err != nil {
				return operational(stderr, err)
			}
			return exitOK
		}
	}
	var qe *queryError
	if !errors.As(failure, &qe) {
		qe = bundleFailure("unreadable", entry{"message", failure.Error()})
	}
	if qe.report != nil {
		if err := writeLines(stderr, qe.report, options); err != nil {
			return operational(stderr, err)
		}
		return qe.exit
	}
	if len(qe.lines) > 0 {
		if err := writeLines(stdout, qe.lines, options); err != nil {
			return operational(stderr, err)
		}
	}
	fmt.Fprintln(stderr, qe.Error())
	return qe.exit
}

func parseQuery(args []string) (queryOptions, error) {
	var o queryOptions
	if len(args) == 0 {
		return o, usageFailure("usage", queryUsage)
	}
	o.sub = args[0]
	want, known := querySubcommands[o.sub]
	if !known {
		return o, &queryError{exit: exitUsage, object: object{{"error", "unknown_subcommand"}, {"subcommand", o.sub}, {"message", queryUsage}}}
	}
	fs := flag.NewFlagSet("query "+o.sub, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&o.bundle, "bundle", "", "bundle directory")
	fs.StringVar(&o.format, "format", "jsonl", "jsonl or table")
	fs.StringVar(&o.project, "project", "", "project directory")
	fs.StringVar(&o.member, "member", "", "target-relative workspace member")
	fs.StringVar(&o.scope, "scope", "", "prod or dev")
	classes := fs.String("class", "", "comma-separated action classes")
	fs.BoolVar(&o.decision, "decision", false, "the decision set")
	kinds := fs.String("kind", "dependency,runtime,set", "comma-separated record kinds")
	ids := fs.String("id", "", "comma-separated advisory IDs or aliases")
	bands := fs.String("band", "", "comma-separated bands")
	fs.StringVar(&o.by, "by", "controller", "controller, owner or reason")
	fs.StringVar(&o.source, "source", "", "advisory source, such as publisher")
	fs.BoolVar(&o.units, "units", false, "add the other counting units")
	fs.IntVar(&o.limit, "limit", 200, "most lines of a list output")
	fs.StringVar(&o.section, "section", "", "one evidence section")
	fs.StringVar(&o.runtime, "runtime", "", "node, python, php or java")
	fs.StringVar(&o.environment, "environment", "", "one runtime environment")
	fs.StringVar(&o.unit, "unit", "", "one planned pull request")
	fs.StringVar(&o.target, "target", ".", "the application whose plans folder is read")
	fs.StringVar(&o.plans, "plans", "", "the plans folder")
	fs.BoolVar(&o.declarations, "declarations", false, "each row's declarations in full")
	fs.Func("link", "a separately audited member bundle; repeatable", func(dir string) error {
		if dir == "" {
			return errors.New("--link requires a directory")
		}
		o.links = append(o.links, dir)
		return nil
	})
	rest := args[1:]
	for {
		if err := fs.Parse(rest); err != nil {
			return o, usageFailure("usage", err.Error())
		}
		rest = fs.Args()
		if len(rest) == 0 {
			break
		}
		o.args, rest = append(o.args, rest[0]), rest[1:]
	}
	var misplaced []string
	var emptyMember, emptyUnit, formatSet, bundleSet, folderSet, emptyPlans bool
	fs.Visit(func(f *flag.Flag) {
		emptyMember = emptyMember || f.Name == "member" && o.member == ""
		emptyUnit = emptyUnit || f.Name == "unit" && o.unit == ""
		formatSet = formatSet || f.Name == "format"
		bundleSet = bundleSet || f.Name == "bundle"
		folderSet = folderSet || f.Name == "target" || f.Name == "plans"
		emptyPlans = emptyPlans || f.Name == "plans" && o.plans == ""
		if allowed, scoped := queryFlagScope[f.Name]; scoped && !slices.Contains(allowed, o.sub) {
			misplaced = append(misplaced, "--"+f.Name)
		}
	})
	switch {
	case len(misplaced) > 0:
		return o, usageFailure("usage", strings.Join(misplaced, ", ")+" does not apply to "+o.sub)
	case emptyMember:
		return o, usageFailure("usage", "--member requires a directory")
	// Without this, a program with an empty variable would get the whole list as an answer.
	case emptyUnit:
		return o, usageFailure("usage", "--unit requires an ID")
	case len(o.args) != want:
		return o, usageFailure("usage", fmt.Sprintf("%s takes %d argument(s)", o.sub, want))
	case emptyPlans:
		return o, usageFailure("usage", "--plans requires a directory")
	case bundleSet && folderSet:
		return o, usageFailure("usage", "--bundle reads the plan of an audit run, --target and --plans read the one of the plans folder")
	// An empty --bundle is a mistake of the caller also for plan, which needs none.
	case o.sub != "schema" && o.bundle == "" && (o.sub != "plan" || bundleSet):
		return o, usageFailure("usage", "--bundle is required")
	case o.sub == "evidence" && formatSet && o.format != "json":
		return o, usageFailure("usage", "--format must be json for evidence")
	case o.sub == "evidence" && o.section != "" && !slices.Contains(evidenceSectionNames(), o.section):
		return o, usageFailure("usage", "--section must be one of "+strings.Join(evidenceSectionNames(), ", "))
	case (o.sub == "runtime" || o.sub == "plan") && o.format != "jsonl":
		return o, usageFailure("usage", "--format must be jsonl for "+o.sub)
	case o.runtime != "" && !slices.Contains(runtimeNames, o.runtime):
		return o, usageFailure("usage", "--runtime must be node, python, php or java")
	case o.sub != "evidence" && o.format != "jsonl" && o.format != "table":
		return o, usageFailure("usage", "--format must be jsonl or table")
	case o.scope != "" && o.scope != "prod" && o.scope != "dev":
		return o, usageFailure("usage", "--scope must be prod or dev")
	case o.by != "controller" && o.by != "owner" && o.by != "reason":
		return o, usageFailure("usage", "--by must be controller, owner or reason")
	case o.limit < 1:
		return o, usageFailure("usage", "--limit must be a positive integer")
	}
	var err error
	if o.classes, err = listFlag("class", *classes, depdigest.ClassOrder); err != nil {
		return o, err
	}
	kindNames := []string{depdigest.KindDependency, depdigest.KindRuntime, depdigest.KindSet, depdigest.KindPackage, depdigest.KindResidual}
	if o.kinds, err = listFlag("kind", *kinds, kindNames); err != nil {
		return o, err
	}
	if o.bands, err = listFlag("band", *bands, depdigest.Bands); err != nil {
		return o, err
	}
	o.ids, _ = listFlag("id", *ids, nil)
	return o, nil
}

// listFlag splits a comma-separated flag value and checks each item against the closed list,
// when one is given.
func listFlag(name, value string, allowed []string) ([]string, error) {
	if value == "" {
		return nil, nil
	}
	var out []string
	for _, item := range strings.Split(value, ",") {
		item = strings.TrimSpace(item)
		if item == "" || allowed != nil && !slices.Contains(allowed, item) {
			return nil, usageFailure("usage", fmt.Sprintf("--%s holds an unknown value %q", name, item))
		}
		out = append(out, item)
	}
	return out, nil
}

func runQuery(o queryOptions) ([]outLine, error) {
	if o.sub == "schema" {
		return querySchema(o)
	}
	if o.bundle == "" {
		return queryPlansFolder(o)
	}
	q, err := openQuery(o.bundle)
	if err != nil {
		return nil, err
	}
	defer q.close()
	if o.project != "" && !q.hasProject(o.project) {
		return nil, &queryError{exit: exitUsage, object: object{{"error", "unknown_project"}, {"project", o.project}}}
	}
	if o.member != "" {
		o.memberView, err = q.resolveMember(o.member, o.project)
		if err != nil {
			return nil, err
		}
		o.project = o.memberView.project.Dir
	}
	switch o.sub {
	case "summary":
		return q.summary(o)
	case "deps":
		return q.deps(o)
	case "dep":
		return q.dep(o)
	case "copy":
		return q.copyView(o)
	case "why":
		return q.why(o)
	case "residual":
		return q.residual(o)
	case "advisories":
		return q.advisories(o)
	case "release":
		return q.release(o)
	case "evidence":
		return q.evidenceQuery(o)
	case "runtime":
		return q.runtimeQuery(o)
	case "plan":
		return q.planQuery(o)
	}
	return q.validate(o)
}

// entry is one key and value of an output object.
type entry struct {
	key   string
	value any
}

// object is a JSON object whose keys keep the order they were added in.
type object []entry

// MarshalJSON writes the object compactly, without HTML escaping.
func (o object) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, e := range o {
		if i > 0 {
			buf.WriteByte(',')
		}
		key, _ := json.Marshal(e.key)
		buf.Write(key)
		buf.WriteByte(':')
		value, err := compactJSON(e.value)
		if err != nil {
			return nil, err
		}
		buf.Write(value)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

func compactJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

func (o object) get(key string) any {
	for _, e := range o {
		if e.key == key {
			return e.value
		}
	}
	return nil
}

// add appends a key unless its value is empty: an empty string, list or map, or nil.
func (o object) add(key string, value any) object {
	switch v := value.(type) {
	case nil:
		return o
	case string:
		if v == "" {
			return o
		}
	case []string:
		if len(v) == 0 {
			return o
		}
	case map[string]int:
		if len(v) == 0 {
			return o
		}
	case []object:
		if len(v) == 0 {
			return o
		}
	}
	return append(o, entry{key, value})
}

// outLine is one output line: stored record bytes printed as they are, or an object. table
// holds the cells the table format prints for a stored record.
type outLine struct {
	raw   []byte
	obj   object
	table object
}

func writeLines(w io.Writer, lines []outLine, o queryOptions) error {
	if o.format == "table" {
		return writeTable(w, o.sub, lines)
	}
	var buf bytes.Buffer
	for _, line := range lines {
		if line.raw != nil {
			buf.Write(line.raw)
		} else {
			data, err := line.obj.MarshalJSON()
			if err != nil {
				return err
			}
			buf.Write(data)
		}
		buf.WriteByte('\n')
	}
	_, err := w.Write(buf.Bytes())
	return err
}

// limited cuts a list output at the limit and adds the more line.
func limited(lines []outLine, limit int) []outLine {
	if len(lines) <= limit {
		return lines
	}
	return append(lines[:limit:limit], outLine{obj: object{{"more", len(lines) - limit}}})
}

// querySchema prints an embedded schema file verbatim.
func querySchema(o queryOptions) ([]outLine, error) {
	names := map[string]string{
		"findings": schema.Findings, "remediation": schema.Remediation, "run": schema.Run,
		"candidate-inputs": schema.CandidateInputs, "dependency": schema.Dependency, "usage": schema.Usage, "inventory": schema.Inventory,
		"comparison": schema.Comparison, "comparison-objective": schema.ComparisonObjective, "comparison-context": schema.ComparisonContext,
		"evidence": schema.Evidence, "comparison-evidence": schema.ComparisonEvidence, "runtime-evidence": schema.RuntimeObservation,
		"remediation-plan": schema.RemediationPlan,
	}
	name, ok := names[o.args[0]]
	if !ok {
		return nil, &queryError{exit: exitUsage, object: object{{"error", "unknown_schema"}, {"schema", o.args[0]},
			{"message", "schema is one of findings, remediation, run, candidate-inputs, dependency, usage, inventory, comparison, comparison-objective, comparison-context, evidence, comparison-evidence, runtime-evidence, remediation-plan"}}}
	}
	data, err := schema.Raw(name)
	if err != nil {
		return nil, err
	}
	return []outLine{{raw: bytes.TrimSuffix(data, []byte("\n"))}}, nil
}

// fileFailure reports a bundle file that cannot be read: missing, outside the bundle, over
// its limit, or failing its recorded digest.
func fileFailure(file string, err error) *queryError {
	if errors.Is(err, fs.ErrNotExist) {
		return bundleFailure("missing", entry{"file", file})
	}
	return bundleFailure("unreadable", entry{"file", file}, entry{"message", err.Error()})
}

// otherBuild tells what to do with a run whose files have other fields than this build writes. It is ""
// for each other error.
func otherBuild(err error) string {
	var se *schema.Error
	if !errors.As(err, &se) || !se.OtherFields() {
		return ""
	}
	return ". Another build of Audit made this run: run the audit again, or use audit ingest --raw with --reevaluate."
}

// invalidFile reports a file that breaks its schema in the bundle's validation mode.
func invalidFile(file string, line int, err error) *queryError {
	fields := []entry{{"file", file}}
	if line > 0 {
		fields = append(fields, entry{"line", line})
	}
	var se *schema.Error
	if errors.As(err, &se) {
		pointer := se.Pointer
		if pointer == "" {
			pointer = "/"
		}
		fields = append(fields, entry{"pointer", pointer}, entry{"message", se.Message + otherBuild(err)})
	} else {
		fields = append(fields, entry{"message", err.Error()})
	}
	return bundleFailure("invalid", fields...)
}

func itoa(n int) string { return strconv.Itoa(n) }

// linkedBundles validates each --link bundle as audit query validate does, apart from its plan,
// exiting 3 on a failure, and reads what linking needs: the comparison side ID, the saved
// comparison capture, and each project's lock digest, counts and lock consistency.
func linkedBundles(dirs []string) ([]evidence.LinkedBundle, error) {
	var out []evidence.LinkedBundle
	for _, dir := range dirs {
		linked, err := linkedBundle(dir)
		if err != nil {
			return nil, err
		}
		out = append(out, linked)
	}
	return out, nil
}

func linkedBundle(dir string) (evidence.LinkedBundle, error) {
	q, err := openQuery(dir)
	if err != nil {
		return evidence.LinkedBundle{}, err
	}
	defer q.close()
	if _, err := q.validate(queryOptions{}); err != nil {
		return evidence.LinkedBundle{}, err
	}
	side, err := loadSide(dir)
	if err != nil {
		return evidence.LinkedBundle{}, err
	}
	f, err := q.loadFindings()
	if err != nil {
		return evidence.LinkedBundle{}, err
	}
	b := evidence.LinkedBundle{SideID: side.ID, Target: f.Target}
	if c := side.Capture; c != nil {
		d := c.Declared
		b.Context = &evidence.InstallationContext{ProjectRoots: append([]string{}, d.ProjectRoots...), Runtime: []evidence.ContextTarget{},
			Resolver: evidence.ContextResolver{Executable: d.Resolver.Executable, Version: d.Resolver.Version, ImageDigest: d.Resolver.ImageDigest}}
		for _, r := range d.Runtime {
			b.Context.Runtime = append(b.Context.Runtime, evidence.ContextTarget{Runtime: r.Runtime, Platform: r.Platform})
		}
	}
	for i, p := range f.Projects {
		lock := ""
		switch {
		case q.hasRun && i < len(q.m.Projects) && q.m.Projects[i].Lock != nil:
			lock = q.m.Projects[i].Lock.SHA256
		case p.Lockfile != nil:
			lock = p.Lockfile.SHA256
		}
		if lock == "" {
			continue
		}
		e, err := q.evidence(p.Dir)
		if err != nil {
			return evidence.LinkedBundle{}, err
		}
		b.Projects = append(b.Projects, evidence.LinkedProject{Dir: p.Dir, Ecosystem: p.Ecosystem, LockSHA256: lock,
			Scopes: e.Exposure.Scopes, Consistency: e.Graph})
	}
	return b, nil
}
