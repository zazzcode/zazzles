package judge

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

// A record of a PHP route that is known by its form, and of a call known by its name, reaches
// the model. The stub gives the first choice of every question.
func TestPHPNamedOperationsReachTheModel(t *testing.T) {
	root := t.TempDir()
	source := `<?php
$app->get('/a', function ($r, $res) {
    exec('ls ' . $r->get('d'));
    Http::get($r->get('u'));
    $res->getBody()->write('<b>' . $r->get('n') . '</b>');
    return redirect($r->get('next'));
});
`
	if err := os.WriteFile(filepath.Join(root, "a.php"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	r, err := pipeline.Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	asked := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var body struct {
			Questions []struct {
				Name    string `json:"name"`
				Options []struct {
					Value string `json:"value"`
				} `json:"options"`
			} `json:"questions"`
		}
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		asked++
		answers := []map[string]string{}
		for _, q := range body.Questions {
			choice := ""
			if len(q.Options) > 0 {
				choice = q.Options[0].Value
			}
			answers = append(answers, map[string]string{"type": "choice", "name": q.Name, "choice": choice})
		}
		json.NewEncoder(w).Encode(map[string]any{"model": "gpt-6-luna", "answers": answers})
	}))
	defer server.Close()
	c, err := New("openai", "gpt-6-luna", "test-key")
	if err != nil {
		t.Fatal(err)
	}
	c.endpoint, c.http = server.URL, server.Client()
	kinds := map[string]bool{}
	for _, u := range r.Uses {
		if u.Kind == "input_validation_candidate" {
			continue
		}
		before := asked
		a, _ := c.AssessTrace(context.Background(), u)
		if asked == before {
			t.Errorf("%s was not sent: %+v", u.Kind, a)
		}
		kinds[u.Kind] = true
	}
	for _, k := range []string{"command_execution_candidate", "ssrf_candidate", "xss_candidate", "open_redirect_candidate"} {
		if !kinds[k] {
			t.Errorf("no %s in %v", k, kinds)
		}
	}
}
