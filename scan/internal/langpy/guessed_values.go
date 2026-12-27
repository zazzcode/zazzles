package langpy

import (
	"reflect"
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// The function of the last import is followed although another import can apply. The entry then
// has a limit, and none of its records is Protected (analysis.ImportUncertain). This file holds
// what the limit does not do: the operations that the other function can lead to, and what the
// entry stores for another page.

// withArguments adds to the result of a function the arguments that it does not hand back: the
// function of another import can. All else of the result stays as it is.
func withArguments(v pythonValue, arguments []pythonValue) pythonValue {
	back := v.deps
	v.deps = slices.Clone(back)
	for _, a := range arguments {
		v.configuration = parse.JoinConfiguration(v.configuration, a.configuration)
		for _, d := range a.deps {
			if !slices.ContainsFunc(back, func(have pythonDep) bool { return have.dep.Source.Span == d.dep.Source.Span }) {
				v.deps = append(v.deps, d)
			}
		}
	}
	return v
}

// guessedValue marks the result of a function that is not certain, with its fields. The limit of
// the entry keeps its records from Protected. This mark keeps an operation from being left out
// because the result looks safe, as a number or a fixed text does.
func guessedValue(v pythonValue, call analysis.Evidence) pythonValue {
	return markGuessed(v, func(v pythonValue) pythonValue { return pyTransfer(pyProtect(v, "unknown"), call) })
}

// markGuessed marks a value and each of its fields, and changes each by the function.
func markGuessed(v pythonValue, change func(pythonValue) pythonValue) pythonValue {
	done := map[uintptr]map[string]pythonValue{} // dictionaries can share a value: each is marked once
	var mark func(pythonValue) pythonValue
	mark = func(v pythonValue) pythonValue {
		v = change(v)
		v.guessed = true
		if v.fields == nil {
			return v
		}
		at := reflect.ValueOf(v.fields).Pointer()
		fields, marked := done[at]
		if !marked {
			fields = make(map[string]pythonValue, len(v.fields))
			done[at] = fields
			for key, field := range v.fields {
				fields[key] = mark(field)
			}
		}
		v.fields = fields
		return v
	}
	return mark(v)
}

// doubtStored gives a page the limit of the entries that stored what it shows. A value that was
// stored raw stays raw.
func doubtStored(out *analysis.AnalysisReport) {
	limits := map[string][]analysis.Gap{}
	for _, e := range out.Entries {
		for _, g := range e.Gaps {
			if uncertainImport(g) {
				limits[e.ID] = append(limits[e.ID], g)
			}
		}
	}
	for i := range out.Uses {
		if u := &out.Uses[i]; u.XSS != nil {
			for _, entry := range u.XSS.RelatedEntries {
				u.Gaps = pythonMergeGaps(u.Gaps, limits[entry])
			}
		}
	}
}
