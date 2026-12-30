package langjava

import (
	"slices"
	"testing"
)

// TestDeclaredServletReceivers checks the same spelling on a request
// and a response and the ordinary fallback for a miss on a request.
func TestDeclaredServletReceivers(t *testing.T) {
	for _, tt := range []struct {
		call        string
		reads, gaps []string
	}{
		{`request.getParameter("title")`, []string{`GET request.getParameter("title"):`}, nil},
		{`response.getParameter("title")`, nil, nil},
		{`request.GetParameter("title")`, nil, []string{`java_call_unread request.GetParameter("title")`}},
		{`request.other("title")`, nil, []string{`java_call_unread request.other("title")`}},
		{`request.getAttribute("title")`, nil, []string{`java_call_unread request.getAttribute("title")`}},
		{`request.getIntHeader("title")`, nil, nil},
		{`request.removeAttribute("title")`, nil, nil},
	} {
		t.Run(tt.call, func(t *testing.T) {
			src := servletBody("$(" + tt.call + ");")
			report := loggingReport(t, src)
			got, gaps := markedReads(t, report), gapsAt(src, report.Gaps)
			if !slices.Equal(got, tt.reads) || !slices.Equal(gaps, tt.gaps) {
				t.Errorf("reads %q and gaps %q, want %q and %q", got, gaps, tt.reads, tt.gaps)
			}
		})
	}
}
