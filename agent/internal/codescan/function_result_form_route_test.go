package codescan

import "testing"

// A record of a route known only by its form is checked like one of a function once the
// model was asked about it (analysis.FormRoute); older records were never asked.
func TestFormRouteResult(t *testing.T) {
	route := entry{Kind: "http", Gaps: []gap{{Kind: "framework_unknown"}}}
	route.HTTP = &struct {
		Method     string   `json:"method"`
		Path       string   `json:"path"`
		SourcePath string   `json:"source_path"`
		Surface    string   `json:"surface"`
		Framework  string   `json:"framework"`
		Aliases    []string `json:"aliases"`
	}{Framework: "unknown"}
	if !formRoute(route) {
		t.Error("a route known by its form")
	}
	route.HTTP.Framework = "flask"
	if formRoute(route) {
		t.Error("a route of a known framework")
	}
	var u scanUse
	if originChecked(u) {
		t.Error("checked without an answer")
	}
	u.Assessment.Resolutions = append(u.Assessment.Resolutions, savedResolution{Question: "resolve_function_origin", Answer: "operator"})
	if !originChecked(u) {
		t.Error("an answer is not seen")
	}
	var closed scanUse
	closed.Assessment.Reason = "Not reachable from outside: only code of the project sets the values of this function."
	if !originChecked(closed) {
		t.Error("a record closed without an answer is not checked")
	}
}
