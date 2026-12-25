package cli

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func moduleAt(s analysis.Span) string { return fmt.Sprintf("%s:%d", s.File, s.StartLine) }

func moduleCaller(e analysis.EntryPoint) string {
	if e.Function != nil {
		return "@" + e.Function.Name
	}
	if e.HTTP != nil {
		if e.HTTP.Framework == "php" && e.HTTP.Method == "" && e.HTTP.Path == "/"+e.HTTP.SourcePath {
			return e.Location.Span.File
		}
		return e.HTTP.Path
	}
	return e.Name
}

// The expected rows are written from the programs. Presence of a use does
// not establish the binding, control or caller that should go with it.
func moduleSource(c moduleCase, r *analysis.AnalysisReport) []string {
	entries := map[string]analysis.EntryPoint{}
	for _, e := range r.Entries {
		entries[e.ID] = e
	}
	invocations := map[string]analysis.InvocationContext{}
	for _, v := range r.InvocationContexts {
		invocations[v.ID] = v
	}
	functions := map[string]analysis.EnclosingFunction{}
	for _, f := range r.Functions {
		functions[f.ID] = f
	}
	status := moduleStatuses(r)
	want, got := moduleRelationships(c, r)
	for _, e := range r.Entries {
		if e.HTTP != nil && e.HTTP.Method != "" && !slices.ContainsFunc(c.rows, func(row moduleRow) bool { return row.entry == moduleCaller(e) }) {
			got = append(got, moduleFact{"1.invented route", moduleCaller(e)})
		}
	}
	// Classify every observed operation exactly once. Records outside
	// the expected route set still have assessment and result obligations.
	byRow := map[moduleRow][]analysis.CandidateUse{}
	want = append(want, moduleFunctionFacts(c)...)
	seen := map[string]bool{}
	for _, u := range r.Uses {
		if u.Kind != "sql_query_candidate" {
			continue
		}
		e := entries[u.EntryID]
		key := moduleCaller(e) + " " + moduleAt(u.Sink.Span)
		if seen[u.ID] || u.ID == "" {
			got = append(got, moduleFact{"2.invalid ID " + key, u.ID})
		}
		seen[u.ID] = true
		v := invocations[u.InvocationContextID]
		if v.ID == "" || v.EntryID != e.ID {
			got = append(got, moduleFact{"3.invocation " + key, "missing or wrong caller"})
		}
		// All fixtures build SQL text, which remains Poor practice
		// even without a decision and even with a numeric conversion.
		want = append(want, moduleFact{"6.raw " + key, "not_run"}, moduleFact{"6.outcome " + key, "poor_practice"})
		got = append(got, moduleFact{"6.raw " + key, u.Assessment.Status}, moduleFact{"6.outcome " + key, status[u.ID]})
		if strings.HasPrefix(c.name, "B3") {
			for _, err := range moduleBindingErrors(c, u) {
				got = append(got, moduleFact{"4.binding " + key, err})
			}
		}
		if e.Function != nil && len(e.Function.HandedOver) > 0 {
			fn := functions[u.FunctionID]
			got = append(got, moduleFact{"3.function " + key, fn.Name + "@" + moduleAt(fn.Span)})
			continue
		}
		var matches []moduleRow
		for _, row := range c.rows {
			if row.relation != "handover" && moduleCaller(e) == row.entry && moduleAt(u.Sink.Span) == row.sink && moduleCall(u, row.call) {
				matches = append(matches, row)
			}
		}
		switch len(matches) {
		case 0:
			got = append(got, moduleFact{"2.unexpected " + key, u.Kind})
		case 1:
			byRow[matches[0]] = append(byRow[matches[0]], u)
		default:
			got = append(got, moduleFact{"2.ambiguous " + key, fmt.Sprint(len(matches))})
		}
	}
	for _, row := range c.rows {
		key := row.entry + " " + row.call + " " + row.sink
		compare := func(kind, expected, actual string) {
			want = append(want, moduleFact{kind + " " + key, expected})
			got = append(got, moduleFact{kind + " " + key, actual})
		}
		var callers []analysis.EntryPoint
		for _, e := range r.Entries {
			if moduleCaller(e) == row.entry && (e.Function != nil || e.HTTP != nil) {
				callers = append(callers, e)
			}
		}
		if row.relation == "handover" && c.name == "A3b" {
			// The app owns the JS/TS routes. The Python event object and
			// receiverless PHP callback have no such recorded route tie.
			tied := strings.Contains(row.origin, ".js:") || strings.Contains(row.origin, ".ts:")
			compare("2.registration", fmt.Sprint(tied), fmt.Sprint(moduleRegistered(r, row)))
			rows := 0
			if tied {
				rows = 1
			}
			compare("2.rows", fmt.Sprint(rows), fmt.Sprint(len(r.SharedCode.Registrations)))
			compare("2.omissions", "0", fmt.Sprint(r.SharedCode.UntiedLeftOut+r.SharedCode.UntiedWithoutObject))
		}
		if len(callers) != 1 {
			compare("1.entry", "1", fmt.Sprint(len(callers)))
			continue
		}
		e := callers[0]
		compare("1.origin", row.origin, moduleAt(e.Location.Span))
		if row.relation == "handover" {
			continue
		}
		uses := byRow[row]
		if row.relation == "unresolved" {
			compare("2.dispatch", "unresolved", moduleDispatch(r, e, row.call, uses))
			continue
		}
		if row.relation == "absent" {
			compare("2.absent", "0", fmt.Sprint(len(uses)))
			continue
		}
		if len(uses) > 1 {
			compare("2.duplicate", "1", fmt.Sprint(len(uses)))
		}
		if len(uses) == 0 {
			compare("2.reach", "present", moduleDispatch(r, e, row.call, uses))
			continue
		}
		for _, u := range uses {
			f := functions[u.FunctionID]
			compare("2.definition", row.name+"@"+row.definition, f.Name+"@"+moduleAt(f.Span))
			input, control, binding, returned := moduleFlow(u)
			compare("4.input", row.input, input)
			compare("4.parameter", "true", fmt.Sprint(binding))
			if strings.HasPrefix(c.name, "B3") {
				compare("4.return", "true", fmt.Sprint(returned))
			}
			compare("5.control", row.control, control)
		}
	}
	return moduleDifferences(want, got)
}

// ProjectCalls is a function-entry view. Compare it once per recorded
// definition, independent of how many uses and operations each call created.
// A missing function entry is scored separately and has no readable list.
func moduleRelationships(c moduleCase, r *analysis.AnalysisReport) (want, got []moduleFact) {
	direct := map[string]map[string]bool{}
	handed := map[string][]string{}
	for _, row := range c.rows {
		owner := row.name + "@" + row.definition
		if row.relation == "reach" {
			if direct[owner] == nil {
				direct[owner] = map[string]bool{}
			}
			direct[owner][row.call] = true
		}
		if row.relation == "handover" {
			kind := "function_reference"
			if strings.Contains(row.call, ".php:") {
				kind = "function_handed_over"
			}
			handed[owner] = append(handed[owner], kind+" "+row.call)
		}
	}
	// These supporting imports and runtime choices are not direct
	// invocations. One array key and one callable give one handover.
	for _, site := range moduleSupportSites[c.name+" "+c.rows[0].definition] {
		owner := c.rows[0].name + "@" + c.rows[0].definition
		handed[owner] = append(handed[owner], site)
	}
	observed := map[string]bool{}
	for _, e := range r.Entries {
		if e.Function == nil {
			continue
		}
		owner := e.Function.Name + "@" + moduleAt(e.Location.Span)
		if observed[owner] {
			got = append(got, moduleFact{"1.duplicate function", owner})
		}
		observed[owner] = true
		for _, x := range e.Function.ProjectCalls {
			got = append(got, moduleFact{"2.project " + owner, x.Kind + " " + moduleAt(x.Span)})
		}
		if e.Function.CallsLeftOut != 0 {
			got = append(got, moduleFact{"2.omitted " + owner, fmt.Sprint(e.Function.CallsLeftOut)})
		}
		for _, x := range e.Function.HandedOver {
			got = append(got, moduleFact{"2.handover " + owner, x.Kind + " " + moduleAt(x.Span)})
		}
	}
	for owner := range observed {
		for call := range direct[owner] {
			want = append(want, moduleFact{"2.project " + owner, "function_call " + call})
		}
		for _, site := range handed[owner] {
			want = append(want, moduleFact{"2.handover " + owner, site})
		}
	}
	return want, got
}

// Source locations outside the invocation rows of the frozen archives.
// In A4b the function becomes a value before the unresolved third call.
var moduleSupportSites = map[string][]string{
	"A3b store.js:3":      {"package_import app.js:1"},
	"A3b store.ts:3":      {"package_import app.ts:1"},
	"A3b store.py:4":      {"package_import app.py:2"},
	"A4b store.js:3":      {"function_reference app.js:4"},
	"A4b store.ts:3":      {"function_reference app.ts:4"},
	"A4b store.py:4":      {"function_reference app.py:4"},
	"A4b store.php:3":     {"function_handed_over three.php:3"},
	"A4b-js store.js:3":   {"function_reference app.js:13"},
	"A4b-ts store.ts:3":   {"function_reference app.ts:13"},
	"A4b-py store.py:3":   {"function_reference app.py:14"},
	"A4b-php store.php:3": {"function_handed_over three.php:3"},
}

func moduleCall(u analysis.CandidateUse, loc string) bool {
	return slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool {
		return (e.Kind == "call_binding" || e.Kind == "helper_call") && moduleAt(e.Span) == loc
	})
}

func moduleDispatch(r *analysis.AnalysisReport, e analysis.EntryPoint, loc string, uses []analysis.CandidateUse) string {
	if len(uses) > 0 {
		return "followed"
	}
	at := func(g analysis.Gap) bool {
		switch g.Kind {
		case "dispatch_unresolved", "dynamic_dispatch", "python_dispatch_unresolved":
			return moduleAt(g.At) == loc
		}
		return false
	}
	for _, u := range r.Uses {
		if u.EntryID == e.ID && slices.ContainsFunc(u.Gaps, at) {
			return "unresolved"
		}
	}
	if slices.ContainsFunc(e.Gaps, at) || slices.ContainsFunc(r.Gaps, at) {
		return "unresolved"
	}
	for _, v := range r.InvocationContexts {
		if v.EntryID == e.ID && slices.ContainsFunc(v.Gaps, at) {
			return "unresolved"
		}
	}
	return "silent"
}

// Read the first request projection in each dependency, not just any
// mention of a name in an excerpt containing both inputs.
func moduleFlow(u analysis.CandidateUse) (string, string, bool, bool) {
	var inputs, controls []string
	binding, returned := len(u.Dependencies) > 0, len(u.Dependencies) > 0
	uncovered := false
	for _, d := range u.Dependencies {
		src, _, _ := strings.Cut(d.Source.Text, ":")
		var bound, ret, controlled bool
		project := ""
		for _, x := range d.Transfers {
			switch x.Kind {
			case "field_projection":
				// Only a projection around the request source can name
				// that input. Later projections can select a returned member.
				origin := d.Source.Span
				if project == "" && x.Span.File == origin.File && x.Span.StartByte <= origin.StartByte && x.Span.EndByte >= origin.EndByte {
					project = x.Text
				}
			case "call_argument_dependency":
				if !strings.HasPrefix(x.Text, "Number(") {
					continue
				}
				fallthrough
			case "numeric_conversion":
				controlled = true
				controls = append(controls, moduleAt(x.Span))
			case "argument_to_parameter", "parameter_binding":
				bound = true
			case "helper_return", "return_value":
				ret = true
			}
		}
		// An annotated input with validation evidence establishes an
		// association only. It does not prove that a validator ran.
		if strings.Contains(d.Source.Text, "Query(") && slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == "validation_type_only" }) {
			controls = append(controls, moduleAt(d.Source.Span))
			controlled = true
		}
		binding = binding && bound
		returned = returned && ret
		uncovered = uncovered || !controlled
		if project != "" {
			src = project
		}
		if i := strings.LastIndexAny(src, ".(["); i >= 0 {
			src = src[i+1:]
		}
		inputs = append(inputs, strings.Trim(src, "'\") ]$"))
	}
	if uncovered {
		for i := range controls {
			controls[i] = "?" + controls[i]
		}
	}
	if len(controls) == 0 {
		controls = append(controls, "-")
	}
	slices.Sort(inputs)
	slices.Sort(controls)
	return strings.Join(slices.Compact(inputs), ","), strings.Join(slices.Compact(controls), ","), binding, returned
}

func moduleRegistered(r *analysis.AnalysisReport, row moduleRow) bool {
	for _, reg := range r.SharedCode.Registrations {
		if moduleAt(reg.Site.Span) != row.call || moduleAt(reg.Definition.Span) != row.definition || reg.ObjectID == nil || reg.Name == nil || *reg.Name != row.name || reg.ResultHanded || reg.ObjectTie != analysis.ObjectTieNotFunctions {
			continue
		}
		for _, obj := range r.SharedCode.Objects {
			if obj.ID == *reg.ObjectID && obj.Label != nil && *obj.Label == "app" && !slices.ContainsFunc(r.Entries, func(e analysis.EntryPoint) bool { return e.HTTP != nil && !slices.Contains(obj.EntryIDs, e.ID) }) {
				return true
			}
		}
	}
	return false
}

// Preserve the function-entry operations already supported separately from
// the source question of whether each handover was recognized at all.
// The bare PHP string registration and conditional PHP variant have none.
func moduleFunctionFacts(c moduleCase) []moduleFact {
	if !strings.HasPrefix(c.name, "A3b") && !strings.HasPrefix(c.name, "A4b") {
		return nil
	}
	row := c.rows[0]
	if (c.name == "A3b" && strings.Contains(row.sink, ".php:")) || c.name == "A4b-php" {
		return nil
	}
	return []moduleFact{{"3.function @" + row.name + " " + row.sink, row.name + "@" + row.definition}}
}

// A projection of a local collection later in the trace is not a request
// field. The input can already have its full name in the source expression.
func TestLanguageModuleProjection(t *testing.T) {
	source := analysis.Evidence{Text: "$_GET['rear']", Span: analysis.Span{File: "one.php", StartByte: 5, EndByte: 18}}
	field := analysis.Evidence{Kind: "field_projection", Text: "arrange($a, $b)[$slot]", Span: analysis.Span{File: "store.php", StartByte: 0, EndByte: 25}}
	u := analysis.CandidateUse{Dependencies: []analysis.Dependency{{Source: source, Transfers: []analysis.Evidence{field}}}}
	if input, _, _, _ := moduleFlow(u); input != "rear" {
		t.Errorf("request field changed to %q", input)
	}
}

// Keep these mutations on the real reader boundary. A correctly regrouped
// card alone cannot show the disappearance of a function-entry operation.
func TestLanguageModuleHandover(t *testing.T) {
	for _, c := range readModuleCases(t, "A-py", moduleCaseNames("A")) {
		if c.name != "A3b" && c.name != "A4b" {
			continue
		}
		t.Run(c.name, func(t *testing.T) {
			r := scanModule(t, c, false)
			for _, e := range r.Entries {
				if e.Function == nil {
					continue
				}
				for i, u := range r.Uses {
					if u.EntryID != e.ID || u.Kind != "sql_query_candidate" {
						continue
					}
					for name, changed := range map[string][]analysis.CandidateUse{
						"lost": slices.Delete(slices.Clone(r.Uses), i, i+1), "extra": append(slices.Clone(r.Uses), u),
					} {
						altered := *r
						altered.Uses = changed
						if !slices.ContainsFunc(moduleSource(c, &altered), func(d string) bool { return strings.HasPrefix(d, "3.function ") }) {
							t.Errorf("missed %s function use", name)
						}
					}
					return
				}
			}
			t.Fatal("no function use")
		})
	}
}

func TestLanguageModuleDispatch(t *testing.T) {
	e := analysis.EntryPoint{ID: "third"}
	g := analysis.Gap{Kind: "input_validation_unresolved", At: analysis.Span{File: "app.py", StartLine: 9}}
	r := &analysis.AnalysisReport{Gaps: []analysis.Gap{g}}
	if got := moduleDispatch(r, e, "app.py:9", nil); got != "silent" {
		t.Errorf("unrelated gap credited: %s", got)
	}
	g.Kind = "python_dispatch_unresolved"
	r.Uses = []analysis.CandidateUse{{EntryID: e.ID, Gaps: []analysis.Gap{g}}}
	r.Gaps = nil
	if got := moduleDispatch(r, e, "app.py:9", nil); got != "unresolved" {
		t.Errorf("missed dispatch gap: %s", got)
	}
	r.Uses[0].EntryID = "another"
	if got := moduleDispatch(r, e, "app.py:9", nil); got != "silent" {
		t.Errorf("another entry's gap credited: %s", got)
	}
}
