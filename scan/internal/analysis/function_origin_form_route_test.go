package analysis

import "testing"

// A route of no known framework, found by its form, gets the question about the origin of
// its values; its limit is framework_unknown.
func TestFormRoute(t *testing.T) {
	limit := Gap{Kind: "framework_unknown", Detail: "shape"}
	route := &EntryPoint{Kind: "http", HTTP: &HTTPEntryMetadata{Framework: "unknown"}, Gaps: []Gap{limit}}
	if !FormRoute(route) || OriginLimit(route) != limit {
		t.Errorf("route %+v", route)
	}
	for name, e := range map[string]*EntryPoint{
		"no entry":             nil,
		"a known framework":    {Kind: "http", HTTP: &HTTPEntryMetadata{Framework: "flask"}, Gaps: []Gap{limit}},
		"without the gap":      {Kind: "http", HTTP: &HTTPEntryMetadata{Framework: "unknown"}},
		"a function":           {Kind: FunctionEntryKind, Function: &FunctionEntryMetadata{Name: "f"}},
		"a route without data": {Kind: "http"},
	} {
		if FormRoute(e) {
			t.Errorf("%s: a route known by its form", name)
		}
	}
	f := NewFunctionEntry("entry:1", "app", "f", Evidence{Span: Span{File: "a.py", StartLine: 1, EndLine: 1}}, nil, nil)
	if OriginLimit(&f).Kind != FunctionOriginGap {
		t.Error("the limit of a function")
	}
}
