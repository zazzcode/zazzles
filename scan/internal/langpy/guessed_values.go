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
	done := map[uintptr]map[string]pythonValue{} // dictionaries can share a value: each is marked once
	var mark func(pythonValue) pythonValue
	mark = func(v pythonValue) pythonValue {
		v = pyTransfer(pyProtect(v, "unknown"), call)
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

// doubtWrites takes the protection from what an entry with an uncertain import stored: the page
// that shows it has no limit of its own.
func (s *pythonSet) doubtWrites(entry string) {
	for _, writes := range s.writes {
		for i := range writes {
			if writes[i].entry == entry {
				writes[i].value = pyProtect(writes[i].value, "unknown")
			}
		}
	}
}
