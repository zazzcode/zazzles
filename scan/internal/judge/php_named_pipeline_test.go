package judge

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

// phpNamedSource is a route that is known by its form, with one call of each kind that is
// known by its name (a request, a file, HTML, a redirect, a part of SQL and a log), and one
// command, which is known.
const phpNamedSource = `<?php
$app->get('/a', function ($r, $res) {
    exec('ls ' . $r->get('d'));
    Http::get($r->get('u'));
    File::put($r->get('f'), 'x');
    $res->getBody()->write('<b>' . $r->get('n') . '</b>');
    $q->select(DB::raw('count(' . $r->get('c') . ')'));
    Log::warning('password ' . $r->get('password'));
    return redirect($r->get('next'));
});
`

// phpChoiceStub answers every question with one of its choices, in the form of the model's
// answers: the first or the last choice in order, with its probabilities.
func phpChoiceStub(t *testing.T, last bool, asked *int) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Questions map[string]struct{ Criteria map[string]string }
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		*asked++
		answers := map[string]any{}
		for name, q := range body.Questions {
			values := []string{}
			for value := range q.Criteria {
				values = append(values, value)
			}
			if len(values) == 0 {
				t.Errorf("question %s has no choices", name)
				continue
			}
			slices.Sort(values)
			choice := values[0]
			if last {
				choice = values[len(values)-1]
			}
			probabilities := map[string]float64{}
			for _, value := range values {
				probabilities[value] = .03 / float64(max(1, len(values)-1))
			}
			probabilities[choice] = .97
			answers[name] = map[string]any{"type": "choice", "choice": choice, "probabilities": probabilities}
		}
		json.NewEncoder(w).Encode(map[string]any{"answers": answers})
	}))
}

// The records of a PHP route known by its form, and of calls known by their name, reach the
// model. Whatever the model answers, a record known by its name keeps the limit
// operation_from_name and is never Protected. The part of SQL and the log have no contract of
// their own; they are known by the limit.
func TestPHPNamedOperationsReachTheModel(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.php"), []byte(phpNamedSource), 0600); err != nil {
		t.Fatal(err)
	}
	r, err := pipeline.Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	named := map[string]bool{analysispacks.PackageHTTPClientContract: true, analysispacks.NamedRedirectContract: true,
		analysispacks.NamedHTMLContract: true, analysispacks.PHPNamedFileContract: true}
	for _, last := range []bool{false, true} {
		asked := 0
		server := phpChoiceStub(t, last, &asked)
		c, err := New("gemini", "", "key")
		if err != nil {
			t.Fatal(err)
		}
		c.UseEndpoint(server.URL, server.Client())
		contracts := map[string]bool{}
		for _, u := range r.Uses {
			if u.Kind == "input_validation_candidate" {
				continue
			}
			id := ""
			if u.APIModel != nil {
				id = u.APIModel.ID
			}
			fromName := slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == "operation_from_name" })
			contracts[u.Kind+" "+id] = named[id] || fromName
			before := asked
			a, _ := c.AssessTrace(context.Background(), u)
			// A PHP log record with a request value is not asked yet: source.php-input-v1 does not
			// apply to log_sink_candidate, so its assessment fails before the request. It is
			// never Protected either way.
			if u.Kind != "log_sink_candidate" && (asked == before || a.Status != "completed") {
				t.Errorf("last %v, %s %s: asked %d times, assessment %s %s", last, u.Kind, id, asked-before, a.Status, a.Reason)
			}
			if !named[id] && !fromName {
				continue
			}
			if !fromName {
				t.Errorf("%s %s: no gap operation_from_name: %+v", u.Kind, id, u.Gaps)
			}
			if a.FindingStatus == "protected_for_claim" || a.Protection == "protected" {
				t.Errorf("last %v, %s %s: Protected (%s, %s)", last, u.Kind, id, a.FindingStatus, a.Protection)
			}
		}
		server.Close()
		for _, want := range []string{"ssrf_candidate " + analysispacks.PackageHTTPClientContract, "open_redirect_candidate " + analysispacks.NamedRedirectContract,
			"xss_candidate " + analysispacks.NamedHTMLContract, "path_traversal_candidate " + analysispacks.PHPNamedFileContract,
			"sql_query_candidate " + analysispacks.SQLTextContract, "log_sink_candidate "} {
			if !contracts[want] {
				t.Errorf("no record %s in %v", want, contracts)
			}
		}
		if !slices.ContainsFunc(r.Uses, func(u analysis.CandidateUse) bool { return u.Kind == "command_execution_candidate" }) {
			t.Error("the known command has no record")
		}
	}
}
