package parse

import (
	"fmt"
	"maps"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Assemble merges language reports in the fixed JS/TS, Python, PHP order and
// finalizes the merge once. A nil report is a language that did not run. A
// Python or PHP entry passes only that runner's report, which is already final
// and is returned unchanged.
func Assemble(entry string, js, py, php *analysis.AnalysisReport, recorders ...*analysis.InputRecorder) (*analysis.AnalysisReport, error) {
	if js == nil {
		if entry == "" || (py == nil) == (php == nil) {
			return nil, fmt.Errorf("assemble: a report without JS/TS needs exactly one Python or PHP entry report")
		}
		if py != nil {
			py.BudgetRegistered()
			CensusStoredWrites(py, recorders...)
			KeepStoredOriginFacts(py)
			return py, nil
		}
		php.BudgetRegistered()
		CensusStoredWrites(php, recorders...)
		KeepStoredOriginFacts(php)
		return php, nil
	}
	out := js
	// A page can be read for a call of one language and be a source of another one. The saved
	// report lists each file once.
	listed := map[string]string{}
	for _, file := range out.Files {
		listed[file.Span.File] = file.SHA256
	}
	for _, more := range []*analysis.AnalysisReport{py, php} {
		if more == nil {
			continue
		}
		out.MergeEntries(more)
		out.MergeApplications(more)
		if err := out.MergeFunctions(more.Functions); err != nil {
			return nil, err
		}
		out.Uses = append(out.Uses, more.Uses...)
		out.Gaps = append(out.Gaps, more.Gaps...)
		for _, file := range more.Files {
			if hash, ok := listed[file.Span.File]; !ok || hash != file.SHA256 {
				out.Files = append(out.Files, file)
				listed[file.Span.File] = file.SHA256
			}
		}
		if out.UnreadCalls == nil {
			out.UnreadCalls = more.UnreadCalls
		} else {
			maps.Copy(out.UnreadCalls, more.UnreadCalls) // the files of the languages differ
		}
		if len(more.Entries) > 0 {
			out.Limitations = append(out.Limitations, more.Limitations...)
			out.AnalysisGuidelines = append(out.AnalysisGuidelines, more.AnalysisGuidelines...)
		}
	}
	// The scan's budget of untied registration rows, once for the languages together.
	out.BudgetRegistered()
	// An application's members are the entries of every language under its root.
	out.AssignApplications()
	if err := FinalizeEntries(out); err != nil {
		return nil, err
	}
	blockUnlinkedStoredOrigins(out)
	CensusStoredWrites(out, recorders...)
	KeepStoredOriginFacts(out)
	linkNavigationClaims(out)
	return out, nil
}

func linkNavigationClaims(out *analysis.AnalysisReport) {
	for i := range out.Uses {
		u := &out.Uses[i]
		if u.Redirect == nil {
			continue
		}
		for _, other := range out.Uses {
			if other.XSS != nil && other.Kind == "xss_candidate" && other.Sink.Span == u.Sink.Span && other.InvocationContextID == u.InvocationContextID {
				u.Redirect.RelatedUse = other.ID
				if u.Completeness != nil {
					u.Completeness.ModelFacts = append(u.Completeness.ModelFacts, "redirect_also_xss")
				}
				break
			}
		}
	}
}
