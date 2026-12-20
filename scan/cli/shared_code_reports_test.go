package cli

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestSharedCodeSavedReports applies the shared code rule offline to saved
// reports named, one path per line, in the file ZAZZLES_SHARED_CODE_REPORTS.
// The reports are private: the test holds no path, name or count of them and
// only logs the table per role for the person who runs it. It reads saved
// fields only, sends no request and runs no scan.
func TestSharedCodeSavedReports(t *testing.T) {
	list := os.Getenv("ZAZZLES_SHARED_CODE_REPORTS")
	if list == "" {
		t.Skip("ZAZZLES_SHARED_CODE_REPORTS is not set")
	}
	raw, err := os.ReadFile(list)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n++
		data, err := os.ReadFile(line)
		if err != nil {
			t.Fatalf("report %d: %v", n, err)
		}
		saved, err := analysis.ReadSaved(data)
		if err != nil {
			t.Fatalf("report %d: %v", n, err)
		}
		t.Logf("report %d\n%s", n, sharedCodeTable(saved, analysis.SharedCode(saved)))
	}
	if n == 0 {
		t.Fatal("no report paths in the list")
	}
}

// sharedCodeTable formats the measurement of a report: the strict count of
// operations with two or more entries with a finding, and per role the
// places, the distinct findings and Review uses over them, the largest place
// by findings, places with a protected use, and entries there without a
// finding.
func sharedCodeTable(r *analysis.AnalysisReport, s *analysis.SharedCodeReport) string {
	var b strings.Builder
	findings, operations := 0, map[string]map[string]bool{}
	strictFindings := map[string]int{}
	status := map[string]string{}
	for _, f := range r.Findings {
		status[f.UseID] = f.Status
	}
	for _, u := range r.Uses {
		if !scanmeaning.RepairStatus(status[u.ID]) {
			continue
		}
		findings++
		k := fmt.Sprintf("%s:%d:%d", u.Sink.Span.File, u.Sink.Span.StartByte, u.Sink.Span.EndByte)
		if operations[k] == nil {
			operations[k] = map[string]bool{}
		}
		operations[k][u.EntryID] = true
		strictFindings[k]++
	}
	strict, strictTotal := 0, 0
	for k, entries := range operations {
		if len(entries) >= 2 {
			strict++
			strictTotal += strictFindings[k]
		}
	}
	fmt.Fprintf(&b, "findings %d, distinct operations with a finding %d, strict operations %d holding %d findings\n",
		findings, len(operations), strict, strictTotal)
	type row struct {
		places, largest, protected, without int
		findings, review                    map[string]bool
	}
	rows := map[string]*row{}
	distinct := map[string]bool{}
	for _, p := range s.Places {
		x := rows[p.Role]
		if x == nil {
			x = &row{findings: map[string]bool{}, review: map[string]bool{}}
			rows[p.Role] = x
		}
		x.places++
		for _, e := range p.Entries {
			for _, id := range e.UseIDs {
				switch o, _, _ := scanmeaning.FinalStatus(status[id]); {
				case o.Repair():
					x.findings[id] = true
				case o == analysis.OutcomeReview:
					x.review[id] = true
				}
			}
		}
		x.largest = max(x.largest, p.Counts.Vulnerable+p.Counts.Exposed+p.Counts.PoorPractice)
		if p.Counts.Protected > 0 {
			x.protected++
		}
		x.without += p.Counts.Entries - p.Counts.EntriesToRepair
		if p.Role != analysis.SharedRoleWrapper {
			for _, e := range p.Entries {
				for _, id := range e.UseIDs {
					if scanmeaning.RepairStatus(status[id]) {
						distinct[id] = true
					}
				}
			}
		}
	}
	roles := make([]string, 0, len(rows))
	for role := range rows {
		roles = append(roles, role)
	}
	sort.Strings(roles)
	b.WriteString("role | places | findings there | review there | largest, findings | places with a protected use | entries there without a finding\n")
	for _, role := range roles {
		x := rows[role]
		fmt.Fprintf(&b, "%s | %d | %d | %d | %d | %d | %d\n", role, x.places, len(x.findings), len(x.review), x.largest, x.protected, x.without)
	}
	for _, p := range s.Places {
		if p.Role == analysis.SharedRoleWrapper {
			fmt.Fprintf(&b, "wrapper reached by %d of %d entries\n", p.Counts.Entries, len(r.Entries))
		}
	}
	fmt.Fprintf(&b, "distinct findings over use-level places %d\n", len(distinct))
	return b.String()
}
