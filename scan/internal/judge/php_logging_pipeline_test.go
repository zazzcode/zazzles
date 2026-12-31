package judge

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
)

type phpLogStubTransport func(*http.Request) (*http.Response, error)

func (f phpLogStubTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// newPHPLogGeminiStub builds an offline Gemini decision client whose transport
// answers every requested question from preferred choices (falling back to the
// first sorted choice when not specified) and records the exact question names
// sent per call.
func newPHPLogGeminiStub(t *testing.T, preferred map[string]string, asked *int, seenQuestions *[][]string) *Client {
	t.Helper()
	c, err := New("gemini", "", "offline-test-key")
	if err != nil {
		t.Fatal(err)
	}
	c.UseEndpoint("https://test.invalid/decisions", &http.Client{
		Transport: phpLogStubTransport(func(r *http.Request) (*http.Response, error) {
			var body struct {
				Questions map[string]struct {
					Criteria map[string]string `json:"criteria"`
				} `json:"questions"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode judge request: %v", err)
			}
			*asked++
			var names []string
			answers := map[string]any{}
			for name, q := range body.Questions {
				names = append(names, name)
				var values []string
				for value := range q.Criteria {
					values = append(values, value)
				}
				if len(values) == 0 {
					t.Errorf("question %s has no choices", name)
					continue
				}
				slices.Sort(values)
				choice := values[0]
				if want, ok := preferred[name]; ok && slices.Contains(values, want) {
					choice = want
				}
				probabilities := map[string]float64{}
				for _, value := range values {
					probabilities[value] = 0.03 / float64(max(1, len(values)-1))
				}
				probabilities[choice] = 0.97
				answers[name] = map[string]any{
					"type":          "choice",
					"choice":        choice,
					"probabilities": probabilities,
				}
			}
			slices.Sort(names)
			if seenQuestions != nil {
				*seenQuestions = append(*seenQuestions, names)
			}
			raw, err := json.Marshal(map[string]any{"answers": answers})
			if err != nil {
				return nil, err
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(string(raw))),
			}, nil
		}),
	})
	return c
}

func analyzeSnippet(t *testing.T, filename, source string) *analysis.AnalysisReport {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, filename), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	report, err := pipeline.Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	return report
}

func logUses(r *analysis.AnalysisReport) []analysis.CandidateUse {
	var out []analysis.CandidateUse
	for _, u := range r.Uses {
		if u.Kind == "log_sink_candidate" {
			out = append(out, u)
		}
	}
	return out
}

func TestPHPLoggingReachesTheModel(t *testing.T) {
	vulnerableAnswers := map[string]string{
		"data_class":              "credential",
		"content_exposure":        "yes",
		"redaction":               "no",
		"log_exposure":            "vulnerable",
		"resolve_function_origin": "outside",
	}
	protectedAnswers := map[string]string{
		"data_class":              "credential",
		"content_exposure":        "no",
		"redaction":               "yes",
		"log_exposure":            "protected",
		"resolve_function_origin": "outside",
	}
	configuredVulnerableAnswers := map[string]string{
		"data_class":       "configured_secret",
		"content_exposure": "yes",
		"redaction":        "no",
		"log_exposure":     "vulnerable",
	}

	for _, tc := range []struct {
		name          string
		file          string
		source        string
		wantFramework string
		wantComponent string
		wantProtocol  string
		wantNamedGap  bool
		answers       map[string]string
		wantStatus    string
		wantNotProt   bool
	}{
		{
			name:          "plain PHP error_log with POST password reaches judge and confirms",
			file:          "index.php",
			source:        "<?php\nerror_log('password ' . $_POST['password']);\n",
			wantFramework: "php",
			wantComponent: "source.php-input-logging-v1",
			wantProtocol:  analysispacks.LoggingProtocol,
			answers:       vulnerableAnswers,
			wantStatus:    "confirmed_vulnerability",
		},
		{
			name:          "plain PHP error_log with protected answers completes as protected",
			file:          "index.php",
			source:        "<?php\nerror_log('password ' . $_POST['password']);\n",
			wantFramework: "php",
			wantComponent: "source.php-input-logging-v1",
			wantProtocol:  analysispacks.LoggingProtocol,
			answers:       protectedAnswers,
			wantStatus:    "protected_for_claim",
		},
		{
			name:          "plain PHP syslog with GET token reaches judge and confirms",
			file:          "syslog.php",
			source:        "<?php\nsyslog(LOG_INFO, 'token=' . $_GET['token']);\n",
			wantFramework: "php",
			wantComponent: "source.php-input-logging-v1",
			wantProtocol:  analysispacks.LoggingProtocol,
			answers:       vulnerableAnswers,
			wantStatus:    "confirmed_vulnerability",
		},
		{
			name:          "form-discovered route named Log::warning reaches judge and confirms",
			file:          "route.php",
			source:        "<?php\n$app->get('/a', function ($r, $res) {\n    Log::warning('password ' . $r->get('password'));\n});\n",
			wantFramework: "unknown",
			wantComponent: "source.php-input-logging-v1",
			wantProtocol:  analysispacks.LoggingProtocol,
			wantNamedGap:  true,
			answers:       vulnerableAnswers,
			wantStatus:    "confirmed_vulnerability",
		},
		{
			name:          "form-discovered route named Log::warning is never Protected",
			file:          "route.php",
			source:        "<?php\n$app->get('/a', function ($r, $res) {\n    Log::warning('password ' . $r->get('password'));\n});\n",
			wantFramework: "unknown",
			wantComponent: "source.php-input-logging-v1",
			wantProtocol:  analysispacks.LoggingProtocol,
			wantNamedGap:  true,
			answers:       protectedAnswers,
			wantStatus:    "needs_evidence",
			wantNotProt:   true,
		},
		{
			name:          "plain PHP configured secret logging reaches judge with v3 protocol",
			file:          "cfg.php",
			source:        "<?php\n$key = getenv('SIGNING_KEY');\nhash_hmac('sha256', 'payload', $key);\nerror_log($key);\n",
			wantFramework: "php",
			wantComponent: "source.php-input-logging-v1",
			wantProtocol:  analysispacks.ConfiguredLoggingProtocol,
			answers:       configuredVulnerableAnswers,
			wantStatus:    "confirmed_vulnerability",
		},
		{
			name:          "JavaScript Express cross-language control confirms with same policy",
			file:          "server.js",
			source:        "const express = require('express');\nconst app = express();\napp.post('/login', (req, res) => {\n  console.log('password ' + req.body.password);\n  res.send('ok');\n});\n",
			wantFramework: "express",
			wantComponent: "source.node-input-v2",
			wantProtocol:  analysispacks.LoggingProtocol,
			answers:       vulnerableAnswers,
			wantStatus:    "confirmed_vulnerability",
		},
		{
			name:          "Python Flask cross-language control confirms with same policy",
			file:          "app.py",
			source:        "import logging\nfrom flask import Flask, request\napp = Flask(__name__)\n@app.route('/login', methods=['POST'])\ndef login():\n    logging.warning('password %s', request.form['password'])\n    return 'ok'\n",
			wantFramework: "flask",
			wantComponent: "source.python-input-v1",
			wantProtocol:  analysispacks.LoggingProtocol,
			answers:       vulnerableAnswers,
			wantStatus:    "confirmed_vulnerability",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report := analyzeSnippet(t, tc.file, tc.source)
			uses := logUses(report)
			if len(uses) != 1 {
				t.Fatalf("got %d log_sink_candidate uses, want 1 (all uses: %+v)", len(uses), report.Uses)
			}
			u := uses[0]
			if u.InputFacts == nil || u.InputFacts.Framework != tc.wantFramework {
				t.Fatalf("input facts = %+v, want framework %q", u.InputFacts, tc.wantFramework)
			}
			if u.Components == nil || u.Components.Failure != "" {
				t.Fatalf("component selection failed: %+v", u.Components)
			}
			hasComp := slices.ContainsFunc(u.Components.Components, func(ref analysis.ComponentRef) bool {
				return ref.ID == tc.wantComponent
			})
			if !hasComp {
				t.Fatalf("selected components %+v missing %s", u.Components.Components, tc.wantComponent)
			}
			if tc.wantNamedGap && !slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == "operation_from_name" }) {
				t.Fatalf("expected operation_from_name gap, got %+v", u.Gaps)
			}

			asked := 0
			var seen [][]string
			c := newPHPLogGeminiStub(t, tc.answers, &asked, &seen)
			a, _ := c.AssessTrace(context.Background(), u)
			if asked != 1 || a.Status != "completed" {
				t.Fatalf("asked=%d status=%q reason=%q; want asked=1 completed", asked, a.Status, a.Reason)
			}
			if a.QuestionVersion != tc.wantProtocol {
				t.Fatalf("question version = %q, want %q", a.QuestionVersion, tc.wantProtocol)
			}
			if a.FindingStatus != tc.wantStatus {
				t.Fatalf("finding_status = %q (protection=%q, reason=%q), want %q", a.FindingStatus, a.Protection, a.Reason, tc.wantStatus)
			}
			if tc.wantNotProt && (a.FindingStatus == "protected_for_claim" || a.Protection == "sufficient") {
				t.Fatalf("operation_from_name log record must never be Protected: %+v", a)
			}
			for _, q := range []string{"content_exposure", "data_class", "log_exposure", "redaction"} {
				if len(seen) != 1 || !slices.Contains(seen[0], q) {
					t.Fatalf("expected logging question %q in request, got %v", q, seen)
				}
			}
		})
	}

	t.Run("non-sensitive plain PHP log stays quiet", func(t *testing.T) {
		report := analyzeSnippet(t, "quiet.php", "<?php\nerror_log('status ' . $_GET['status']);\n")
		if uses := logUses(report); len(uses) != 0 {
			t.Fatalf("expected 0 log_sink_candidate uses for non-sensitive field, got %d", len(uses))
		}
	})
}
