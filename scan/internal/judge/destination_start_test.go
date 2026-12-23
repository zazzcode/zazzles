package judge

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// TestDestinationStart: path_only alone does not say whether the sender chooses the start of
// a destination. The question is asked when the value can be the request's own path.
func TestDestinationStart(t *testing.T) {
	js := func(route, body string) map[string]string {
		return map[string]string{"server.js": `const express=require('express');const app=express();app.get('` + route + `',(req,res)=>{` + body + `});`}
	}
	py := func(route, body string) map[string]string {
		return map[string]string{"app.py": "from flask import Flask, redirect, request\napp = Flask(__name__)\n@app.get('" + route + "')\ndef show():\n    return " + body + "\n"}
	}
	const confirmed, review = "confirmed_vulnerability", "needs_evidence"
	for _, tt := range []struct {
		name  string
		files map[string]string
		asked bool
		want  map[string]string // by answer; "" is no answer
	}{
		{"query after a slash", js("/go", `res.redirect('/'+req.query.url)`), false, map[string]string{"": confirmed}},
		{"own path", js("/settings", `res.redirect(req.path)`), true, map[string]string{"": review, "sender_chooses_start": confirmed, "start_fixed": review, "cannot_tell": review}},
		{"own path under a wildcard", js("*", `res.redirect(req.path)`), true, map[string]string{"sender_chooses_start": confirmed}},
		{"python own path", py("/settings", "redirect(request.path)"), true, map[string]string{"": review, "sender_chooses_start": confirmed, "start_fixed": review}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			u, _ := familyFixtureUse(t, tt.files, "open_redirect_candidate")
			if destinationStart(u) != tt.asked {
				t.Fatalf("asked %v, want %v: %+v", !tt.asked, tt.asked, u.InputFacts)
			}
			c, _ := New("gemini", "", "key")
			p, err := c.payload(u)
			if err != nil || strings.Contains(string(p), startQuestion) != tt.asked || strings.Contains(string(p), "destination_start") != tt.asked {
				t.Fatalf("request: %v", err)
			}
			for answer, want := range tt.want {
				a := analysis.Assessment{Status: "completed", QuestionVersion: analysispacks.RedirectProtocol, Answers: map[string]string{"destination_control": "path_only", "destination_restriction": "none", "protection_coverage": "incomplete"}}
				if answer != "" {
					a.Resolutions = c.startResolution(u, []byte(`{}`), map[string]string{startQuestion: answer}, "m")
				}
				applyPolicy(u, &a)
				if a.FindingStatus != want || (want == review) != hasGapKind(a.BlockingGaps, startUnresolved) {
					t.Errorf("%q: %s, want %s (%s)", answer, a.FindingStatus, want, a.Reason)
				}
				// A fixed start contradicts control of the whole URL, so the same answer holds.
				a.Answers["destination_control"], a.FindingStatus, a.BlockingGaps = "full_url", "", nil
				if applyPolicy(u, &a); a.FindingStatus != want {
					t.Errorf("full_url with %q: %s, want %s", answer, a.FindingStatus, want)
				}
			}
		})
	}
}

// TestQuestionsNameNoLanguage keeps both questions the same for every language.
func TestQuestionsNameNoLanguage(t *testing.T) {
	text := analysispacks.DestinationStartInstructions + " " + analysispacks.UnreadCallsInstructions
	for _, c := range append(analysispacks.DestinationStartChoices(), analysispacks.UnreadCallsChoices()...) {
		text += " " + c["description"]
	}
	for _, word := range []string{"express", "django", "flask", "php", "python", "javascript", "java", "spring", "req.", "request."} {
		for _, field := range strings.Fields(strings.ToLower(text)) {
			if strings.HasPrefix(field, word) && field != "request." {
				t.Errorf("the question names %q", field)
			}
		}
	}
}

// TestDestinationStartOfScript: code that no line registers is a file that the server runs.
// The request says so, and does not present the path of the file as a route.
func TestDestinationStartOfScript(t *testing.T) {
	u, _ := familyFixtureUse(t, map[string]string{"tools/report.php": "<?php\nheader('Location: ' . $_SERVER['PHP_SELF'], true, 303);\n"}, "open_redirect_candidate")
	c, _ := New("gemini", "", "key")
	p, err := c.payload(u)
	if err != nil || !strings.Contains(string(p), `\"script\":{\"file\":\"/tools/report.php\"`) || strings.Contains(string(p), `\"route\":{\"method\"`) {
		t.Errorf("request %s %v", p, err)
	}
}
