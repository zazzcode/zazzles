package langjava

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestJavaRedirectBudget(t *testing.T) {
	const operations = `
 LOG.info(note);
 Files.readString(Path.of(résumé));
 desk.send("SELECT * FROM labels WHERE name = " + note);
 java.lang.Runtime.getRuntime().exec(new String[]{"fixed", note});
 `
	const response = ` } @GetMapping("/jump") public void jump(@RequestParam("token") String note,
 @RequestParam("item") String résumé, jakarta.servlet.http.HttpServletResponse out) {
 ` + operations + `
 forward(out, résumé);
 forward(out, note);
 forward(out, résumé);
 }
 private void forward(jakarta.servlet.http.HttpServletResponse result, String target) {
 result.sendRedirect(target);
 }
 @GetMapping("/later") public void later(@RequestParam("token") String note, @RequestParam("item") String résumé) {
 ` + operations
	full, left := sqlOrderSource(t, response, maxExpansion)
	// Keep the same methods and calls, but make the middle handler unsupported.
	control := strings.Replace(response, "public void jump", "protected void jump", 1)
	ordinary, ordinaryLeft := sqlOrderSource(t, control, maxExpansion)
	const log, read, sql, cmd, redirect = "log_sink_candidate", "path_traversal_candidate", "sql_query_candidate", "command_execution_candidate", "open_redirect_candidate"
	want := []string{log, log, read, sql, cmd, redirect, redirect, redirect, log, read, sql, cmd}
	var kinds []string
	for _, u := range full.Uses {
		kinds = append(kinds, u.Kind)
	}
	if !slices.Equal(kinds, want) || len(ordinary.Uses) != 5 {
		t.Fatalf("uses %v, ordinary %d, gaps %v", kinds, len(ordinary.Uses), full.Gaps)
	}
	for _, u := range full.Uses[5:8] {
		if u.Redirect == nil || u.Redirect.Paths[0].Protection != "unknown" || len(u.Completeness.Blockers) == 0 {
			t.Fatal(u)
		}
	}
	for _, i := range []int{5, 7} {
		u := full.Uses[i]
		if len(u.Gaps) != 1 || u.Gaps[0].Kind != "java_redirect_prior_call" || u.Gaps[0].At != full.Uses[2].Sink.Span {
			t.Fatalf("redirect %d lost earlier read", i)
		}
	}
	cost, priorCost := maxExpansion-left, maxExpansion-ordinaryLeft
	if priorCost <= 0 || cost <= priorCost || cost > 1000 {
		t.Fatalf("unexpected work: %d before, %d after", priorCost, cost)
	}
	// The control has the same complete result once its budget is met.
	for budget := 0; budget <= cost; budget++ {
		partial, _ := sqlOrderSource(t, response, budget)
		before := ordinary
		if budget < priorCost {
			before, _ = sqlOrderSource(t, control, budget)
		}
		if budget < cost && (len(partial.Gaps) != 1 || partial.Gaps[0].Kind != "work_limit" || partial.Gaps[0].At != partial.Files[0].Span) {
			t.Fatalf("budget %d: missing file gap %v", budget, partial.Gaps)
		}
		if budget == cost && (len(partial.Gaps) != 0 || len(partial.Uses) != len(full.Uses)) {
			t.Fatalf("incomplete at exact budget %d", budget)
		}
		pos := 0
		var existing []analysis.CandidateUse
		for _, u := range partial.Uses {
			idx := slices.IndexFunc(full.Uses[pos:], func(v analysis.CandidateUse) bool { return v.ID == u.ID })
			if idx < 0 || !reflect.DeepEqual(u, full.Uses[pos+idx]) {
				t.Fatalf("budget %d changed evidence or order of %s", budget, u.Sink.Text)
			}
			pos += idx + 1
			if u.InvocationContextID != full.Uses[1].InvocationContextID {
				existing = append(existing, u)
			}
		}
		if len(existing) != len(before.Uses) {
			t.Fatalf("budget %d: got %d ordinary uses, want %d", budget, len(existing), len(before.Uses))
		}
		for i, u := range existing {
			old := before.Uses[i]
			if u.Kind != old.Kind || u.Sink.Text != old.Sink.Text || len(u.Dependencies) != 1 || len(old.Dependencies) != 1 || u.Dependencies[0].Source.Text != old.Dependencies[0].Source.Text {
				t.Fatalf("budget %d changed ordinary use %d", budget, i)
			}
		}
	}
}
