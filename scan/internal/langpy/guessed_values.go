package langpy

import (
	"reflect"
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// The function of the last import is followed although another import can apply. This file marks
// what it hands back: that can find an operation, and proves nothing.

// opened returns the function with the gap of an uncertain import, if there is one.
func (c *pythonBoundCallable) opened(gap *analysis.Gap) *pythonBoundCallable {
	if c == nil || gap == nil {
		return c
	}
	out := *c
	out.open = gap
	return &out
}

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

// openValue marks the result of a function that is not certain, with its fields. A protection and
// a check hold for that function only, and what a function that it hands back returns is not
// certain either.
func openValue(v pythonValue, gap *analysis.Gap, call analysis.Evidence) pythonValue {
	done := map[uintptr]map[string]pythonValue{} // dictionaries can share a value: each is marked once
	var mark func(pythonValue) pythonValue
	mark = func(v pythonValue) pythonValue {
		v = pyTransfer(pyProtect(v, "unknown"), call)
		for i := range v.deps {
			v.deps[i].dep.Transforms = nil // the pattern that a check of the function matched
		}
		v.guessed, v.regex = true, nil
		v.gaps = append(slices.Clone(v.gaps), *gap)
		v.callable = v.callable.opened(gap)
		if v.templateEscape != "" {
			v.templateEscape = "unknown"
		}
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

// unprotected marks the values that a template gets when its text or its settings are not certain.
func unprotected(locals map[string]pythonValue) {
	for key, v := range locals {
		locals[key] = pyProtect(v, "unknown")
	}
}
