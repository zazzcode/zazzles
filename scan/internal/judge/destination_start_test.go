package judge

import (
	"slices"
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

// TestDestinationStartThroughFlowGap: a change of the own path that the scanner does not follow
// is asked about with a flow question. Only both answers together give Confirmed.
func TestDestinationStartThroughFlowGap(t *testing.T) {
	u, _ := familyFixtureUse(t, map[string]string{"server.js": `const express=require('express');const app=express();app.get('*',(req,res)=>{res.redirect(req.path.toLowerCase());});`}, "open_redirect_candidate")
	gaps := flowGapBlockers(u)
	if !destinationStart(u) || len(gaps) != 1 {
		t.Fatalf("asked %v, flow gaps %v, blockers %+v", destinationStart(u), gaps, u.Completeness.Blockers)
	}
	for _, tt := range []struct{ flow, start, want string }{
		{"value_preserved", analysispacks.SenderChoosesStart, "confirmed_vulnerability"},
		{"value_preserved", analysispacks.StartFixed, "needs_evidence"},
		{"value_constrained", analysispacks.SenderChoosesStart, "needs_evidence"},
		{"cannot_tell", analysispacks.SenderChoosesStart, "needs_evidence"},
	} {
		a := analysis.Assessment{Status: "completed", QuestionVersion: analysispacks.RedirectProtocol, Answers: map[string]string{"destination_control": "path_only", "destination_restriction": "none", "protection_coverage": "incomplete"},
			Resolutions: []analysis.Resolution{{Question: startQuestion, Answer: tt.start}, {Question: "resolve_flow_1", QuestionVersion: FlowGapQuestionVersion, Answer: tt.flow, Verified: true, Blocker: &gaps[0]}}}
		if applyPolicy(u, &a); a.FindingStatus != tt.want {
			t.Errorf("%s with %s: %s, want %s (%s)", tt.flow, tt.start, a.FindingStatus, tt.want, a.Reason)
		}
		// The family can answer unknown because of the same span.
		a.FindingStatus, a.Answers = "", map[string]string{"destination_control": "unknown", "destination_restriction": "unknown", "protection_coverage": "unknown"}
		if applyPolicy(u, &a); a.FindingStatus != tt.want {
			t.Errorf("unknown, %s with %s: %s, want %s (%s)", tt.flow, tt.start, a.FindingStatus, tt.want, a.Reason)
		}
	}
}

// TestDestinationStartComputed: the scanner computes what the fixed text before a value
// settles, and reads where the destination is the address of the request itself. Both facts
// take a Confirmed away whatever the model answers, and neither gives Protected.
func TestDestinationStartComputed(t *testing.T) {
	py := func(route, body string) map[string]string {
		return map[string]string{"app.py": "from flask import Flask, redirect, request\napp = Flask(__name__)\n@app.get('" + route + "')\ndef show(page=''):\n    return " + body + "\n"}
	}
	php := func(body string) map[string]string { return map[string]string{"go.php": "<?php\n" + body + "\n"} }
	js := func(body string) map[string]string {
		return map[string]string{"server.js": `const express=require('express');const app=express();app.get('/go/*',(req,res)=>{` + body + `});`}
	}
	const confirmed, review = "confirmed_vulnerability", "needs_evidence"
	for _, tt := range []struct {
		name          string
		files         map[string]string
		literal       string
		own           bool
		want, restric string
	}{
		{"python fixed path", py("/read", `redirect("/notes/" + request.args.get("note", ""))`), "/notes/", false, review, "none"},
		{"python formatted", py("/read", `redirect(f"/notes/{request.args['note']}")`), "/notes/", false, review, "none"},
		{"python placeholder", py("/read", `redirect("/notes/%s" % request.args["note"])`), "/notes/", false, review, "none"},
		{"python slash", py("/read", `redirect("/" + request.args.get("note", ""))`), "/", false, confirmed, "none"},
		{"php fixed path", php(`header('Location: /members/' . $_GET['s'], true, 303);`), "/members/", false, review, "none"},
		{"php fixed path in a text", php(`header("Location: /members/{$_GET['s']}");`), "/members/", false, review, "none"},
		{"php host with a slash", php(`header('Location: https://shop.example/' . $_GET['s']);`), "https://shop.example/", false, review, "none"},
		{"php host without a slash", php(`header('Location: https://shop.example' . $_GET['s']);`), "https://shop.example", false, confirmed, "none"},
		{"php no text", php(`header('Location: ' . $_GET['s']);`), "", false, confirmed, "none"},
		{"own address", py("/<path:page>", `redirect(request.url)`), "", true, review, "none"},
		{"own address, changed", py("/<path:page>", `redirect(request.url.replace("_", "-"), 301)`), "", true, review, "none"},
		{"own address, text", py("/<path:page>", `redirect(str(request.base_url))`), "", true, review, "none"},
		{"own address without its start", py("/<path:page>", `redirect(request.url.replace("http://site.example", ""))`), "", false, "", "none"},
		{"own address with another host", py("/<path:page>", `redirect(request.url.replace(netloc=request.args["h"]))`), "", false, "", "none"},
		{"slash before a capture", js("res.redirect(`/${req.params[0]}`)"), "/", false, confirmed, "same_site_relative"},
		{"slash before a changed capture", js("res.redirect(`/${req.params[0].trim()}`)"), "/", false, review, "same_site_relative"},
		{"slash before a joined capture", js("res.redirect('/' + req.params[0])"), "/", false, confirmed, "same_site_relative"},
		{"slash and a question mark", js("res.redirect('/' + '?' + req.params[0])"), "/", false, review, "same_site_relative"},
		{"slash before another value", js("res.redirect('/' + base + req.params[0])"), "/", false, review, "same_site_relative"},
		{"slash before a call", js("res.redirect('/' + encodeURI(req.params[0]))"), "/", false, review, "same_site_relative"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			u, _ := familyFixtureUse(t, tt.files, "open_redirect_candidate")
			if start, _ := literalStart(u); start.Text != tt.literal || ownAddress(u) != tt.own {
				t.Fatalf("literal %q, own address %v: %+v", start.Text, ownAddress(u), u.Context)
			}
			if tt.want == "" {
				return
			}
			for _, start := range []string{analysispacks.SenderChoosesStart, analysispacks.StartFixed} {
				a := analysis.Assessment{Status: "completed", QuestionVersion: analysispacks.RedirectProtocol, Answers: map[string]string{"destination_control": "full_url", "destination_restriction": tt.restric, "protection_coverage": "incomplete"},
					Resolutions: []analysis.Resolution{{Question: startQuestion, Answer: start}}}
				for _, p := range u.CodePaths() {
					if p.Protection != "raw" {
						return // the fact is recorded; a flow question would have to follow this path first
					}
				}
				want := tt.want
				if start == analysispacks.StartFixed && destinationStart(u) {
					want = review
				}
				if applyPolicy(u, &a); a.FindingStatus != want || a.Protection == "sufficient" {
					t.Errorf("%s: %s, want %s (%s)", start, a.FindingStatus, want, a.Reason)
				}
			}
		})
	}
}

// TestDestinationStartFactsOfAnyReader: the judge reads only the two recorded kinds, so a
// record of a language that has no reader yet gets the same rules.
func TestDestinationStartFactsOfAnyReader(t *testing.T) {
	u, _ := familyFixtureUse(t, map[string]string{"server.js": `const express=require('express');const app=express();app.get('*',(req,res)=>{res.redirect(req.path);});`}, "open_redirect_candidate")
	judged := func(more ...analysis.Evidence) analysis.Assessment {
		v := u
		v.Sink.Span.File = "Main.java"
		v.Context = append(append([]analysis.Evidence{}, u.Context...), more...)
		a := analysis.Assessment{Status: "completed", QuestionVersion: analysispacks.RedirectProtocol, Answers: map[string]string{"destination_control": "path_only", "destination_restriction": "none", "protection_coverage": "incomplete"},
			Resolutions: []analysis.Resolution{{Question: startQuestion, Answer: analysispacks.SenderChoosesStart}}}
		applyPolicy(v, &a)
		return a
	}
	if a := judged(); a.FindingStatus != "confirmed_vulnerability" {
		t.Fatalf("without a fact: %s (%s)", a.FindingStatus, a.Reason)
	}
	for _, e := range []analysis.Evidence{
		{Kind: analysispacks.DestinationLiteralStart, Text: "/members/"},
		{Kind: analysispacks.DestinationOwnAddress, Text: "request.getRequestURL()"},
	} {
		if a := judged(e); a.FindingStatus != "needs_evidence" || !hasGapKind(a.BlockingGaps, startUnresolved) {
			t.Errorf("%s: %s (%s)", e.Kind, a.FindingStatus, a.Reason)
		}
	}
	// A text that keeps nothing on the site, and two texts, are no reason to take Confirmed away.
	if a := judged(analysis.Evidence{Kind: analysispacks.DestinationLiteralStart, Text: "/"}); a.FindingStatus != "confirmed_vulnerability" {
		t.Errorf("slash: %s", a.FindingStatus)
	}
	if a := judged(analysis.Evidence{Kind: analysispacks.DestinationLiteralStart, Text: "/a/"}, analysis.Evidence{Kind: analysispacks.DestinationLiteralStart, Text: "/b/"}); a.FindingStatus != "confirmed_vulnerability" {
		t.Errorf("two texts: %s", a.FindingStatus)
	}
}

// TestStartFactsStayOutOfTheRequest: the computed facts are read by the policy only. The
// request of a record with them has the bytes of the same record without them.
func TestStartFactsStayOutOfTheRequest(t *testing.T) {
	for _, files := range []map[string]string{
		{"app.py": "from flask import Flask, redirect, request\napp = Flask(__name__)\n@app.get('/read')\ndef show():\n    if request.args.get('note') == 'x':\n        return ''\n    return redirect('/notes/' + request.args.get('note', ''))\n"},
		{"app.py": "from flask import Flask, redirect, request\napp = Flask(__name__)\n@app.get('/<path:page>')\ndef show(page):\n    return redirect(request.url)\n"},
		{"go.php": "<?php\nheader('Location: /members/' . $_GET['s'], true, 303);\n"},
		{"server.js": "const express=require('express');const app=express();app.get('/go/*',(req,res)=>{res.redirect(`/${req.params[0]}`)});"},
	} {
		u, _ := familyFixtureUse(t, files, "open_redirect_candidate")
		plain := u
		plain.Context = slices.DeleteFunc(slices.Clone(u.Context), startFact)
		if len(plain.Context) == len(u.Context) {
			t.Fatalf("no fact recorded: %+v", u.Context)
		}
		// The reader records a fact before the controls that it finds later; their places move.
		facts := *u.Redirect
		facts.Paths = slices.Clone(facts.Paths)
		for i, p := range facts.Paths {
			facts.Paths[i].Controls = slices.Clone(p.Controls)
			for j, at := range p.Controls {
				facts.Paths[i].Controls[j] = slices.IndexFunc(plain.Context, func(e analysis.Evidence) bool { return e == u.Context[at] })
			}
		}
		plain.Redirect = &facts
		completeness := *u.Completeness
		completeness.Evidence = map[string][]analysis.Evidence{}
		for role, items := range u.Completeness.Evidence {
			if role != analysispacks.DestinationLiteralStart && role != analysispacks.DestinationOwnAddress {
				completeness.Evidence[role] = items
			}
		}
		plain.Completeness = &completeness
		if u.InputFacts != nil {
			input := *u.InputFacts
			input.Controls = slices.DeleteFunc(slices.Clone(input.Controls), startFact)
			plain.InputFacts = &input
		}
		c, _ := New("gemini", "", "key")
		with, err := c.payload(u)
		without, err2 := c.payload(plain)
		if err != nil || err2 != nil || string(with) != string(without) || strings.Contains(string(with), analysispacks.DestinationLiteralStart) || strings.Contains(string(with), analysispacks.DestinationOwnAddress) {
			t.Errorf("%v: requests differ or name a fact (%v %v)", files, err, err2)
		}
	}
}

// TestSlashBeforeValueAgainstNoControl: the family answers that the request controls nothing,
// and the scanner recorded a raw value directly after a slash. The start answer decides then.
func TestSlashBeforeValueAgainstNoControl(t *testing.T) {
	for body, want := range map[string]string{
		"res.redirect(`/${req.params[0]}/sailings`)": "confirmed_vulnerability",
		"res.redirect(req.params[0])":                "needs_evidence", // no text that the scanner computed
	} {
		u, _ := familyFixtureUse(t, map[string]string{"server.js": `const express=require('express');const app=express();app.get('/go/*',(req,res)=>{` + body + `});`}, "open_redirect_candidate")
		for start, status := range map[string]string{analysispacks.SenderChoosesStart: want, analysispacks.StartFixed: "needs_evidence"} {
			a := analysis.Assessment{Status: "completed", QuestionVersion: analysispacks.RedirectProtocol, Answers: map[string]string{"destination_control": "none", "destination_restriction": "none", "protection_coverage": "incomplete"},
				Resolutions: []analysis.Resolution{{Question: startQuestion, Answer: start}}}
			if applyPolicy(u, &a); a.FindingStatus != status {
				t.Errorf("%s with %s: %s, want %s (%s)", body, start, a.FindingStatus, status, a.Reason)
			}
		}
	}
}

// TestFlowGapNeedsAKnownPath: through code that is not followed, only a value that is known to
// be a path is asked about. An unknown one can be the full address of the request.
func TestFlowGapNeedsAKnownPath(t *testing.T) {
	u, _ := familyFixtureUse(t, map[string]string{"server.js": `const express=require('express');const app=express();app.get('*',(req,res)=>{res.redirect(req.path.toLowerCase());});`}, "open_redirect_candidate")
	for origin, asked := range map[string]bool{"http.url_path": true, "http.path": true, "http.url": false, "http.original_url": false, "unknown": false, "http.query": false} {
		v, facts := u, *u.InputFacts
		facts.Values = append([]analysis.InputValueFact{}, facts.Values...)
		for i := range facts.Values {
			facts.Values[i].Origin = origin
		}
		v.InputFacts = &facts
		if destinationStart(v) != asked {
			t.Errorf("%s: asked %v, want %v", origin, !asked, asked)
		}
	}
	u.InputFacts = nil
	if destinationStart(u) {
		t.Error("asked without a recorded origin")
	}
}

// TestSlashBeforeGuardedValue: the slash decides only when the scanner recorded raw values and
// nothing that it could not read. With a check on the value, the answer that names a
// restriction can mean that check, so the finding stays in Review.
func TestSlashBeforeGuardedValue(t *testing.T) {
	judged := func(u analysis.CandidateUse) analysis.Assessment {
		a := analysis.Assessment{Status: "completed", QuestionVersion: analysispacks.RedirectProtocol, Answers: map[string]string{"destination_control": "path_only", "destination_restriction": "same_site_relative", "protection_coverage": "incomplete"},
			Resolutions: []analysis.Resolution{{Question: startQuestion, Answer: analysispacks.SenderChoosesStart}}}
		applyPolicy(u, &a)
		return a
	}
	fixture := func(before string) analysis.CandidateUse {
		u, _ := familyFixtureUse(t, map[string]string{"server.js": `const express=require('express');const app=express();app.get('/go/:x',(req,res)=>{` + before + `res.redirect('/'+req.params.x);});`}, "open_redirect_candidate")
		if !slashBeforeValue(u) {
			t.Fatalf("no slash before the value: %+v", u.Context)
		}
		return u
	}
	raw := fixture("")
	if a := judged(raw); a.FindingStatus != "confirmed_vulnerability" {
		t.Fatalf("raw: %s (%s)", a.FindingStatus, a.Reason)
	}
	for _, guard := range []string{`if(!/^[a-z]+$/.test(req.params.x)) return res.sendStatus(400);`, `if(!['a','b'].includes(req.params.x)) return res.sendStatus(400);`} {
		if a := judged(fixture(guard)); a.FindingStatus != "needs_evidence" {
			t.Errorf("%s: %s (%s)", guard, a.FindingStatus, a.Reason)
		}
	}
	// A path that is raw and has a control, and a value with an unread step.
	controlled, facts := raw, *raw.Redirect
	facts.Paths = slices.Clone(facts.Paths)
	facts.Paths[0].Controls = []int{0}
	controlled.Redirect = &facts
	unread, c := raw, *raw.Completeness
	c.Blockers = append(slices.Clone(c.Blockers), analysis.Gap{Kind: "unknown_transfer", Detail: "a step was not read", At: raw.Dependencies[0].Source.Span})
	unread.Completeness = &c
	for name, u := range map[string]analysis.CandidateUse{"control": controlled, "unread step": unread} {
		if a := judged(u); a.FindingStatus != "needs_evidence" {
			t.Errorf("%s: %s (%s)", name, a.FindingStatus, a.Reason)
		}
	}
}

// TestWithoutStartFactsKeepsControls: the controls of a path point at the same evidence after
// the facts before them are gone.
func TestWithoutStartFactsKeepsControls(t *testing.T) {
	use := analysis.CandidateUse{Redirect: &analysis.RedirectFacts{Paths: []analysis.CommandPath{{Controls: []int{3, 1}}}},
		Context: []analysis.Evidence{{Kind: analysispacks.DestinationLiteralStart}, {Text: "first"}, {Kind: analysispacks.DestinationOwnAddress}, {Text: "second"}}}
	got := withoutStartFacts(use)
	if at := got.Redirect.Paths[0].Controls; len(got.Context) != 2 || got.Context[at[0]].Text != "second" || got.Context[at[1]].Text != "first" {
		t.Errorf("controls %v of %+v", at, got.Context)
	}
	if use.Redirect.Paths[0].Controls[0] != 3 {
		t.Error("the record itself changed")
	}
}
