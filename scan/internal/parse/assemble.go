package parse

import (
	"errors"
	"maps"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

var errSingleEntry = errors.New("assemble: a report without JS/TS needs exactly one other entry report")

// Assemble combines the JS/TS base with other runners in slot order. Explicit
// entries without a base supply exactly one already finalized report.
func Assemble(entry string, inputs *analysis.InputRecorder, js *analysis.AnalysisReport, others ...*analysis.AnalysisReport) (*analysis.AnalysisReport, error) {
	if js == nil {
		var out *analysis.AnalysisReport
		for _, other := range others {
			if other == nil {
				continue
			}
			if out != nil {
				return nil, errSingleEntry
			}
			out = other
		}
		if entry == "" || out == nil {
			return nil, errSingleEntry
		}
		out.BudgetRegistered()
		CensusStoredWrites(out, inputs)
		KeepStoredOriginFacts(out)
		return out, nil
	}
	out := js
	// A page can be read for a call of one language and be a source of another one. The saved
	// report lists each file once.
	listed := map[string]string{}
	for _, file := range out.Files {
		listed[file.Span.File] = file.SHA256
	}
	for _, more := range others {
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
		if more.SyntaxOnly || len(more.Entries) > 0 {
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
	CensusStoredWrites(out, inputs)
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
