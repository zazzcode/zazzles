package planpage

import (
	"regexp"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
	"github.com/zazzcode/zazzles/internal/reportview"
)

// TestWorkColors reads work.css: each text can be read on its ground, the gray ones too, and without :has() no list is
// hidden and no choice stands.
func TestWorkColors(t *testing.T) {
	styles := commentForm.ReplaceAllString(workStyles, "")
	basic, follows, found := strings.Cut(styles, "@supports selector(:has(*)){")
	if !found {
		t.Fatal("the rules of the choice stand without a question for :has()")
	}
	read := func(text string) map[string]string {
		out := map[string]string{}
		for _, v := range variableForm.FindAllStringSubmatch(text, -1) {
			out[v[1]] = strings.TrimSpace(v[2])
		}
		return out
	}
	colors := read(string(reportview.Styles()) + pageStyles)
	gray := read(string(reportview.Styles()) + pageStyles)
	for name, value := range read(follows) {
		gray[name] = value
	}
	property := func(rule, name string, variables map[string]string) string {
		at := regexp.MustCompile(`(?:^|;)` + name + `:([^;]+)`).FindStringSubmatch(rule)
		if at == nil {
			return ""
		}
		if variable, ok := strings.CutPrefix(at[1], "var("); ok {
			return variables[strings.TrimSuffix(variable, ")")]
		}
		return at[1]
	}
	enough := func(what, text, ground string) {
		t.Helper()
		if got := contrast(t, text, ground); got < 4.5 {
			t.Errorf("%s: %s on %s has %.2f to 1", what, text, ground, got)
		}
	}
	paper, checked := colors["--paper"], 0
	for _, rule := range ruleForm.FindAllStringSubmatch(basic, -1) {
		text, ground := property(rule[2], "color", colors), property(rule[2], "background", colors)
		if text == "" {
			continue
		}
		if ground == "" || ground == "none" {
			ground = paper // a label of a box, or in the choice
		}
		enough(rule[1], text, ground)
		checked++
	}
	if checked < 10 {
		t.Errorf("only %d rules set a text", checked)
	}
	// The option that was not chosen: its text on its two grounds, the labels of the page and of a box, and white on it.
	text, grounds := gray["--ink"], []string{}
	for _, rule := range ruleForm.FindAllStringSubmatch(follows, -1) {
		if ground := property(rule[2], "background", gray); ground != "" {
			grounds = append(grounds, ground)
		}
	}
	if len(grounds) != 2 || text == colors["--ink"] {
		t.Fatalf("the option that was not chosen has the text %s on %q", text, grounds)
	}
	for _, name := range []string{"--ink", "--muted", "--a", "--b"} {
		for _, ground := range append(grounds, gray["--a-bg"], gray["--b-bg"], gray["--plain-bg"], gray["--paper"], gray["--bg"]) {
			enough("gray, "+name, gray[name], ground)
		}
		enough("white on gray, "+name, "#fff", gray[name])
	}
	for _, ground := range append(grounds, colors["--warn-bg"]) {
		link := regexp.MustCompile(`\.choice \.left-out a,\.choice \.tag\.pr\{color:(#[0-9a-f]{6})\}`).FindStringSubmatch(follows)
		if link == nil {
			t.Fatal("the links have no color of their own")
		}
		enough("a link", link[1], ground)
	}

	var hidden []string
	for _, rule := range ruleForm.FindAllStringSubmatch(basic, -1) {
		if regexp.MustCompile(`display:\s*none|visibility:|opacity:|font-size:\s*0`).MatchString(rule[2]) {
			hidden = append(hidden, strings.TrimSpace(rule[1]))
		}
	}
	if len(hidden) != 1 || hidden[0] != ".choose,.when-a,.when-b,.path .left-out" {
		t.Errorf("without :has() the page hides %q", hidden)
	}
	r, w := worked(t, "verademo")
	if doc := drawnWork(t, r, w); !strings.Contains(doc, `<p class="dot no-choice">Choose one option. Merge its pull requests, and close those of the other.</p>`) || !strings.Contains(follows, " .no-choice{display:none}") {
		t.Error("a browser without :has() does not show the mark of the plan")
	}
	if strings.Contains(drawn(t, r), "no-choice") {
		t.Error("the page of a plan has the styles of the work")
	}
}

// TestWorkStylesFollowTheChoice: each choice shows its own parts, hides those of the other one, and grays the other side.
func TestWorkStylesFollowTheChoice(t *testing.T) {
	_, follows, _ := strings.Cut(commentForm.ReplaceAllString(workStyles, ""), "@supports selector(:has(*)){")
	form := regexp.MustCompile(`^\.choice:has\(\.pick-([ab]):checked\) \.(when|not|side)-(a|b|none)( \.\w+)?$`)
	other := map[string]string{"a": "b", "b": "a"}
	seen := map[string]int{}
	for _, rule := range ruleForm.FindAllStringSubmatch(follows, -1) {
		for _, selector := range strings.Split(rule[1], ",") {
			if !strings.Contains(selector, ".pick-") {
				continue
			}
			m := form.FindStringSubmatch(strings.TrimSpace(selector))
			if m == nil {
				t.Errorf("%s has another form", selector)
				continue
			}
			picked, kind, of, hides := m[1], m[2], m[3], strings.Contains(rule[2], "display:none")
			right := false
			switch kind {
			case "when":
				right = of == picked && strings.TrimSpace(rule[2]) == "display:revert" || of == "none" && hides
			case "not":
				right = of == picked && hides
			case "side":
				right = of == other[picked] && hides == (m[4] == " .ask")
			}
			if !right {
				t.Errorf("the choice of %s has the rule %s {%s}", picked, selector, rule[2])
			}
			if kind == "when" && of != "none" {
				of = "own"
			}
			seen[picked+" "+kind+" "+strings.Replace(of, other[picked], "other", 1)+m[4]]++
		}
	}
	for _, picked := range []string{"a", "b"} {
		for _, part := range []string{"when own", "when none", "not " + picked, "side other", "side other .ask", "side other .step", "side other .request"} {
			if seen[picked+" "+part] != 1 {
				t.Errorf("the choice of %s has %d rules for %q", picked, seen[picked+" "+part], part)
			}
		}
	}
	if !strings.Contains(workStyles, "\n.tag{white-space:nowrap}\n") {
		t.Error("a label can break inside")
	}
}

// TestWorkHostileText: a reason, an address and a time cannot become a part of the page.
func TestWorkHostileText(t *testing.T) {
	r := noLines(t)
	const attack = "\"'><script>alert(1)</script><img src=x onerror=alert(1)>{{.}}\u202e\u3164"
	doc := drawnWork(t, r, workOf(r, func(_ plan.Project, u plan.Unit) *plan.Request {
		return &plan.Request{State: plan.WorkNotMade, URL: plan.NoAddress, Tests: plan.TestsNotRun, Note: attack}
	}))
	inert(t, "a hostile reason", doc)
	has(t, "a hostile reason", doc, "Not made: &#34;&#39;&gt;&lt;script&gt;alert(1)&lt;/script&gt;")
	lacks(t, "a hostile reason", doc, "<img", "\u202e", "\u3164", "ZgotmplZ")
	lacks(t, "a hostile reason", shown(doc), "<script")

	w := workOf(r, but(plan.WorkReady, nil))
	w.Projects[0].Requests[0].URL = "https://git.example/'onfocus='alert(1)&quot;/1"
	doc = drawnWork(t, r, w)
	inert(t, "a hostile address", doc)
	has(t, "a hostile address", doc, `href="https://git.example/%27onfocus=%27alert%281%29&amp;quot;/1"`)
	lacks(t, "a hostile address", doc, "ZgotmplZ")
	lacks(t, "a hostile address", shown(doc), "<script")
	for name, spoil := range map[string]func(*plan.Work){
		"an address with markup": func(w *plan.Work) {
			w.Projects[0].Requests[0].URL = `https://git.example/"><script>alert(1)</script>`
		},
		"a script": func(w *plan.Work) { w.Projects[0].Requests[0].URL = "javascript:alert(1)" },
		"a mark": func(w *plan.Work) {
			w.Projects[0].Requests[0] = plan.Request{Unit: "tests", State: plan.WorkNotMade, URL: plan.NoAddress, Tests: plan.TestsNotRun, Note: "a\x01b"}
		},
		"a time":           func(w *plan.Work) { w.ReadAt = "<b>today</b>" },
		"an unknown unit":  func(w *plan.Work) { w.Projects[0].Requests[0].Unit = "nobody" },
		"an unknown state": func(w *plan.Work) { w.Projects[0].Requests[0].State = "done" },
	} {
		w := workOf(r, but(plan.WorkReady, nil))
		spoil(&w)
		var b strings.Builder
		if err := WriteWork(&b, r, w); err == nil || !strings.HasPrefix(err.Error(), "the record of the work does not fit the plan: ") || b.Len() > 0 {
			t.Errorf("%s: error %v, %d bytes written", name, err, b.Len())
		}
	}
}
