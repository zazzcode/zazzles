package judge

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// groupedXSS is one rendering claim whose two request paths come from two
// dispatch-alternative files.
var groupedXSS = map[string]string{
	"index.php": `<?php
$html = "";
if ($_GET['level'] == 'low') {
	include 'source/low.php';
} else {
	include 'source/high.php';
}
echo $html;
`,
	"source/low.php":  "<?php\n$html .= '<p>' . $_GET['name'] . '</p>';\n",
	"source/high.php": "<?php\n$html .= '<p>' . $_POST['name'] . '</p>';\n",
}

func groupedUse(t *testing.T) analysis.CandidateUse {
	t.Helper()
	_, u := parsedXSS(t, groupedXSS)
	files := map[string]bool{}
	for _, d := range u.Dependencies {
		files[d.Source.Span.File] = true
	}
	if !files["source/low.php"] || !files["source/high.php"] {
		t.Fatalf("fixture wants sources in both alternatives: %+v", u.Dependencies)
	}
	return u
}

// TestPathGroupCombination (close-findings-gaps AC5, D-14): one Confirmed
// vulnerability group makes the record a Confirmed vulnerability; Protected needs every group Protected; anything else
// is Review.
func TestPathGroupCombination(t *testing.T) {
	g := func(status string) analysis.PathGroupResult {
		r := analysis.PathGroupResult{Status: "completed", FindingStatus: status}
		if status == "" {
			// An unjudged group, as older reports recorded past the fifth.
			r = analysis.PathGroupResult{Status: "not_run", Reason: "path_group_cap"}
		}
		return r
	}
	for _, tt := range []struct {
		name   string
		groups []analysis.PathGroupResult
		want   string
	}{
		{"one Confirmed vulnerability group is a Confirmed vulnerability", []analysis.PathGroupResult{g("needs_evidence"), g("confirmed_vulnerability")}, "confirmed_vulnerability"},
		{"every group Protected is Protected", []analysis.PathGroupResult{g("protected_for_claim"), g("protected_for_claim")}, "protected_for_claim"},
		{"Protected beside unknown is Review", []analysis.PathGroupResult{g("protected_for_claim"), g("needs_evidence")}, "needs_evidence"},
		{"Protected beside an unjudged group is Review", []analysis.PathGroupResult{g("protected_for_claim"), g("")}, "needs_evidence"},
		{"no judged group is Review", []analysis.PathGroupResult{g(""), g("")}, "needs_evidence"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			status, _ := combinePathGroups(tt.groups)
			if status != tt.want {
				t.Fatalf("combined %s, want %s", status, tt.want)
			}
		})
	}
}

// TestPathGroupReasonCountsEveryGroup: the reason counts every completed
// group, wherever the Confirmed vulnerability group sits, and leaves a failed group out.
func TestPathGroupReasonCountsEveryGroup(t *testing.T) {
	group := func(key, status, finding string) analysis.PathGroupResult {
		return analysis.PathGroupResult{Key: key, Status: status, FindingStatus: finding}
	}
	done := func(key string) analysis.PathGroupResult { return group(key, "completed", "needs_evidence") }
	hit := func(key string) analysis.PathGroupResult { return group(key, "completed", "confirmed_vulnerability") }
	failed := func(key string) analysis.PathGroupResult { return group(key, "failed", "") }
	for _, tt := range []struct {
		name   string
		groups []analysis.PathGroupResult
		key    string
		judged string
	}{
		{"first", []analysis.PathGroupResult{hit("a"), done("b"), done("c")}, "a", "3 of 3"},
		{"middle", []analysis.PathGroupResult{done("a"), hit("b"), done("c")}, "b", "3 of 3"},
		{"last", []analysis.PathGroupResult{done("a"), done("b"), hit("c")}, "c", "3 of 3"},
		{"with a failed group", []analysis.PathGroupResult{hit("a"), failed("b"), done("c")}, "a", "2 of 3"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			status, reason := combinePathGroups(tt.groups)
			if status != "confirmed_vulnerability" || !strings.Contains(reason, "Confirmed vulnerability on path group "+tt.key+":") ||
				!strings.Contains(reason, tt.judged+" groups were judged.") {
				t.Fatalf("%s: %s", status, reason)
			}
		})
	}
}

// TestPathGroupReasonNamesResult (350.11): the reason of a record without a
// vulnerable group names the result no group has in full, and the state of
// each group.
func TestPathGroupReasonNamesResult(t *testing.T) {
	_, reason := combinePathGroups([]analysis.PathGroupResult{{Key: "a", Status: "completed", FindingStatus: "protected_for_claim"}, {Key: "b", Status: "failed"}})
	if want := "The record was judged in path groups and no group is a Confirmed vulnerability; Protected needs every group judged and Protected (a: protected_for_claim; b: failed)."; reason != want {
		t.Fatalf("the reason reads %q", reason)
	}
}

// TestPathGroupRequests (AC5): an over-limit XSS record is sent as one
// ordinary request per path group, each under the limit and naming the
// withheld paths; a raw witness in one group is a Confirmed vulnerability for the record.
func TestPathGroupRequests(t *testing.T) {
	u := groupedUse(t)
	c, err := New("openai", "fixture-model", "synthetic-test-key")
	if err != nil {
		t.Fatal(err)
	}
	full, _ := unescapedBudgetForm(c, u)
	var mu sync.Mutex
	var bodies []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, string(raw))
		mu.Unlock()
		if len(raw) > requestLimit {
			t.Errorf("an over-limit request reached the transport: %d", len(raw))
		}
		w.Write(xssAnswer(u, "openai", "raw"))
	}))
	defer server.Close()
	c.UseEndpoint(server.URL, server.Client())
	// Lower the limit below the whole record but above each group.
	withRequestLimit(t, len(full)-1)
	groups, ok := c.planPathGroups(u)
	if !ok || len(groups) != 2 {
		t.Fatalf("want two path groups, got %+v %v", groups, ok)
	}
	a := c.Assess(context.Background(), u)
	if len(bodies) != 2 {
		t.Fatalf("want one request per group, got %d", len(bodies))
	}
	for _, b := range bodies {
		if !strings.Contains(b, "path_group_omitted") || !strings.Contains(b, "withheld") {
			t.Fatalf("a group request must name its omitted paths: %.300s", b)
		}
	}
	if len(a.PathGroups) != 2 || a.FindingStatus != "confirmed_vulnerability" {
		t.Fatalf("status %s groups %+v reason %q", a.FindingStatus, a.PathGroups, a.Reason)
	}
	for _, g := range a.PathGroups {
		if g.RequestBytes > requestLimit || g.RequestDigest == "" || len(g.Omitted) == 0 {
			t.Fatalf("group %+v", g)
		}
	}
	// A record under the limit is unchanged: one request, no groups.
	withRequestLimit(t, len(full)+1)
	bodies = nil
	b := c.Assess(context.Background(), u)
	if len(bodies) != 1 || len(b.PathGroups) != 0 {
		t.Fatalf("an in-limit record keeps its single request: %d requests, groups %+v", len(bodies), b.PathGroups)
	}
}

// TestPathGroupReplayAndLimit (D-15): each group request replays alone, and a
// path-group record counts one request per group against the judge limit.
func TestPathGroupReplayAndLimit(t *testing.T) {
	r, u := parsedXSS(t, groupedXSS)
	c, err := New("openai", "fixture-model", "synthetic-test-key")
	if err != nil {
		t.Fatal(err)
	}
	full, _ := unescapedBudgetForm(c, u)
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		calls++
		w.Write(xssAnswer(u, "openai", "raw"))
	}))
	defer server.Close()
	c.UseEndpoint(server.URL, server.Client())
	withRequestLimit(t, len(full)-1)
	a, trace := c.AssessTrace(context.Background(), u)
	if len(trace.Groups) != 2 || calls != 2 {
		t.Fatalf("want two group traces and requests, got %d traces %d calls", len(trace.Groups), calls)
	}
	if replay := c.Replay(u, trace); replay.FindingStatus != a.FindingStatus || len(replay.PathGroups) != 2 || replay.RequestDigest != a.RequestDigest {
		t.Fatalf("replay %+v, live %+v", replay, a)
	}
	tampered := trace
	tampered.Groups = append([]DecisionTrace{}, trace.Groups...)
	tampered.Groups[1].Request = trace.Groups[0].Request
	if replay := c.Replay(u, tampered); replay.PathGroups[1].Status == "completed" {
		t.Fatal("a group replays only against its own request")
	}
	for _, limit := range []int{1, 2} {
		calls = 0
		report := *r
		report.Uses = []analysis.CandidateUse{u}
		c.AssessScheduled(context.Background(), &report, ScheduleOptions{Limit: limit})
		got := report.Uses[0].Assessment
		switch limit {
		case 1:
			if calls != 0 || got.Reason != "judge request limit reached" {
				t.Fatalf("limit 1: a two-group record is not started (%d calls, %q)", calls, got.Reason)
			}
		case 2:
			if calls != 2 || len(got.PathGroups) != 2 {
				t.Fatalf("limit 2: %d calls, groups %+v", calls, got.PathGroups)
			}
		}
	}
}

// manyGroupXSS is one rendering claim whose request paths come from seven
// dispatch-alternative files.
func manyGroupXSS() map[string]string {
	files := map[string]string{}
	index := "<?php\n$html = \"\";\n"
	for i := 1; i <= 7; i++ {
		name := fmt.Sprintf("source/alt%d.php", i)
		files[name] = fmt.Sprintf("<?php\n$html .= '<p>' . $_GET['name%d'] . '</p>';\n", i)
		cond := "if"
		if i > 1 {
			cond = "} elseif"
		}
		index += fmt.Sprintf("%s ($_GET['level'] == '%d') {\n\tinclude '%s';\n", cond, i, name)
	}
	files["index.php"] = index + "}\necho $html;\n"
	return files
}

// TestPathGroupsBeyondFive (owner, 2026-12-15): every path group of a record
// is judged. With seven groups and only the last answered Confirmed vulnerability,
// the record is a Confirmed vulnerability, the scheduler spends one slot per group, and the
// ledger validates.
func TestPathGroupsBeyondFive(t *testing.T) {
	r, u := parsedXSS(t, manyGroupXSS())
	c, err := New("openai", "fixture-model", "synthetic-test-key")
	if err != nil {
		t.Fatal(err)
	}
	full, _ := c.payload(u)
	var groups []pathGroup
	for limit := len(full) - 1; limit > 0; limit -= 64 {
		withRequestLimit(t, limit)
		g, ok := c.planPathGroups(u)
		if ok && len(g) >= 6 && !slices.ContainsFunc(g, func(p pathGroup) bool { return !c.groupFits(u, p) }) {
			groups = g
			break
		}
	}
	if len(groups) < 6 {
		t.Fatalf("fixture wants more than five fitting path groups")
	}
	var mu sync.Mutex
	calls, confirmed := 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		raw, _ := io.ReadAll(req.Body)
		mu.Lock()
		defer mu.Unlock()
		calls++
		// The last group's request is the one that does not withhold alt7.php.
		_, withheld, _ := strings.Cut(string(raw), "withheld paths by source file:")
		withheld, _, _ = strings.Cut(withheld, `"`)
		mode := "unknown"
		if !strings.Contains(withheld, "source/alt7.php") {
			mode, confirmed = "raw", confirmed+1
		}
		w.Write(xssAnswer(u, "openai", mode))
	}))
	defer server.Close()
	c.UseEndpoint(server.URL, server.Client())
	report := *r
	report.Uses = []analysis.CandidateUse{u}
	rec := NewAccounting(c, false, 0)
	c.AssessScheduled(WithAccounting(context.Background(), rec), &report, ScheduleOptions{Limit: 1<<31 - 1})
	got := report.Uses[0].Assessment
	if calls != len(groups) || confirmed != 1 || len(got.PathGroups) != len(groups) || got.FindingStatus != "confirmed_vulnerability" {
		t.Fatalf("calls %d confirmed %d groups %d status %s reason %q", calls, confirmed, len(got.PathGroups), got.FindingStatus, got.Reason)
	}
	if want := fmt.Sprintf("%d of %d groups were judged.", len(groups), len(groups)); !strings.Contains(got.Reason, want) {
		t.Fatalf("reason %q lacks %q", got.Reason, want)
	}
	last := got.PathGroups[len(got.PathGroups)-1]
	if last.Status != "completed" || last.FindingStatus != "confirmed_vulnerability" {
		t.Fatalf("last group %+v", last)
	}
	for _, g := range got.PathGroups {
		if g.Status != "completed" || g.RequestDigest == "" || strings.Contains(g.Reason, "path_group_cap") {
			t.Fatalf("group %+v", g)
		}
	}
	j := rec.Snapshot(&report)
	if err := analysis.ValidateJudgment(&j, &report, analysispacks.FamilySlugForKind); err != nil {
		t.Fatalf("ledger of a record with %d groups: %v", len(groups), err)
	}
	if j.Counts.SplitRequests != len(groups) {
		t.Fatalf("split requests %d", j.Counts.SplitRequests)
	}
}
