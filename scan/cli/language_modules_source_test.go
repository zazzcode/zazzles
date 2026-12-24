package cli

import (
	"fmt"
	"slices"
	"strings"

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
	status := map[string]string{}
	for _, f := range r.Findings {
		status[f.UseID] = f.Status
	}
	var want, got []moduleFact
	for _, e := range r.Entries {
		if e.HTTP != nil && e.HTTP.Method != "" && !slices.ContainsFunc(c.rows, func(row moduleRow) bool { return row.entry == moduleCaller(e) }) {
			got = append(got, moduleFact{"1.invented route", moduleCaller(e)})
		}
	}
	seen := map[string]bool{}
	for _, row := range c.rows {
		key := row.entry + " " + row.call + " " + row.sink
		compare := func(kind, expected, actual string) {
			want = append(want, moduleFact{kind + " " + key, expected})
			got = append(got, moduleFact{kind + " " + key, actual})
		}
		var callers []analysis.EntryPoint
		for _, e := range r.Entries {
			if moduleCaller(e) == row.entry {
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
			var projects []string
			for _, p := range e.Function.ProjectCalls {
				projects = append(projects, moduleAt(p.Span))
			}
			for _, other := range c.rows {
				if other.relation == "reach" {
					compare("2.project "+other.call, "true", fmt.Sprint(slices.Contains(projects, other.call)))
				}
			}
			compare("2.handover", "true", fmt.Sprint(slices.ContainsFunc(e.Function.HandedOver, func(x analysis.Evidence) bool { return moduleAt(x.Span) == row.call })))
			continue
		}
		var uses []analysis.CandidateUse
		for _, u := range r.Uses {
			if u.EntryID != e.ID || moduleAt(u.Sink.Span) != row.sink || u.Kind != "sql_query_candidate" {
				continue
			}
			// Distinguish two calls in one route to the same operation.
			if strings.HasPrefix(c.name, "A1b") && !moduleCall(u, row.call) {
				continue
			}
			uses = append(uses, u)
			seen[u.ID] = true
		}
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
			compare("2.call", "true", fmt.Sprint(moduleCall(u, row.call)))
			v := invocations[u.InvocationContextID]
			compare("3.invocation", "true", fmt.Sprint(v.EntryID == e.ID && v.ID != ""))
			input, control, binding, returned := moduleFlow(u)
			compare("4.input", row.input, input)
			compare("4.parameter", "true", fmt.Sprint(binding))
			if strings.HasPrefix(c.name, "B3") {
				compare("4.return", "true", fmt.Sprint(returned))
			}
			compare("5.control", row.control, control)
			// Every primary fixture builds SQL text. This is a structural
			// finding even without a decision. A conversion cannot erase it.
			compare("6.raw", "not_run", u.Assessment.Status)
			compare("6.outcome", "poor_practice", status[u.ID])
		}
	}
	for _, u := range r.Uses {
		if u.Kind != "sql_query_candidate" || seen[u.ID] {
			continue
		}
		e := entries[u.EntryID]
		// A handover in the runtime choice also creates a function
		// entry. Its operation says nothing about the third route.
		if e.Function != nil && (strings.HasPrefix(c.name, "A3b") || strings.HasPrefix(c.name, "A4b")) && len(e.Function.HandedOver) > 0 {
			continue
		}
		got = append(got, moduleFact{"2.unexpected " + moduleCaller(e) + " " + moduleAt(u.Sink.Span), u.Kind})
	}
	return moduleDifferences(want, got)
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
	at := func(g analysis.Gap) bool { return moduleAt(g.At) == loc }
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
				if project == "" {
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
