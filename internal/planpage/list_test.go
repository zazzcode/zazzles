package planpage

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

var (
	listForm   = regexp.MustCompile(`<script type="application/json" id="pull-requests">([^<]*)</script>\n`)
	wordsForm  = regexp.MustCompile(`(?s)<template id="list-words">.*?</template>\n`)
	scriptForm = regexp.MustCompile(`(?s)<script>(.*?)</script>\n`)
	boxForm    = regexp.MustCompile(`(?s)<div class="request"(?: data-drawn="([^"]*)")?><p><strong>([^<]*)</strong>.*?<p class="order" id="([^"]*)">`)
)

// shown is a page without what no reader sees: the list of pull requests, the words of its script and the script. It
// takes each out once, so another one stays and is found.
func shown(doc string) string {
	for _, form := range []*regexp.Regexp{listForm, wordsForm, scriptForm} {
		if at := form.FindStringIndex(doc); at != nil {
			doc = doc[:at[0]] + doc[at[1]:]
		}
	}
	return doc
}

func listOf(t *testing.T, doc string) plan.List {
	t.Helper()
	l, err := ReadList([]byte(doc))
	if err != nil || l == nil {
		t.Fatalf("the page has no list: %v", err)
	}
	return *l
}

// withList gives a page with other bytes in the place of its list.
func withList(t *testing.T, doc, list string) string {
	t.Helper()
	at := listForm.FindStringSubmatchIndex(doc)
	if at == nil {
		t.Fatal("the page has no list")
	}
	return doc[:at[2]] + list + doc[at[3]:]
}

// changedList gives a page whose list somebody changed.
func changedList(t *testing.T, doc string, change func([]plan.Listed)) string {
	t.Helper()
	l := listOf(t, doc)
	change(l.PullRequests)
	data, err := l.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return withList(t, doc, "\n"+string(data)+"\n")
}

// TestListHasEveryPullRequest: the list stands before the styles and has each planned pull request once, in the order
// of the boxes, and each names its box.
func TestListHasEveryPullRequest(t *testing.T) {
	check := func(t *testing.T, name, doc string, r plan.Record) plan.List {
		l := listOf(t, doc)
		if strings.Index(doc, `id="pull-requests"`) > strings.Index(doc, "<style>") || strings.Index(doc, `id="pull-requests"`) < strings.Index(doc, "</title>") {
			t.Errorf("%s: the list does not stand between the title and the styles", name)
		}
		var planned []string // the directory of each
		for _, p := range r.Projects {
			for range p.Units {
				planned = append(planned, p.Dir)
			}
		}
		boxes := boxForm.FindAllStringSubmatch(doc, -1)
		if len(l.PullRequests) != len(planned) || len(boxes) != len(planned) {
			t.Fatalf("%s: %d entries and %d boxes for %d pull requests", name, len(l.PullRequests), len(boxes), len(planned))
		}
		for i, e := range l.PullRequests {
			if e.ID != boxes[i][3] || e.Name != html.UnescapeString(boxes[i][2]) || e.Directory != planned[i] || e.Title == "" || strings.Contains(e.Title, identifierMark) {
				t.Errorf("%s: entry %d is %+v, and its box is %q", name, i, e, boxes[i][2:])
			}
		}
		return l
	}
	for _, at := range allPages(t) {
		file, err := plan.Encode(at.record)
		if err != nil {
			t.Fatal(err)
		}
		l := check(t, at.name, at.doc, at.record)
		if err := l.Follows(file); err != nil {
			t.Errorf("%s: %v", at.name, err)
		}
		if slices.ContainsFunc(l.PullRequests, plan.Listed.Begun) || strings.Contains(at.doc, "data-drawn") {
			t.Errorf("%s: a plan has a pull request that was begun", at.name)
		}
	}
	titles := listOf(t, drawn(t, saved(t, "vuln-nextjs"))).PullRequests
	if titles[0].Title != "Tests" || titles[4].Title != "Major upgrade of mongodb-memory-server" {
		t.Errorf("the titles are %q and %q", titles[0].Title, titles[4].Title)
	}

	// After the work the list has what the record of the work says, and each box what the script compares with it.
	for _, name := range workedNames {
		r, w := worked(t, name)
		doc := drawnWork(t, r, w)
		l := check(t, name, doc, r)
		if l.PlanSHA256 != w.PlanSHA256 || !strings.Contains(l.About, "remediation-work.json") {
			t.Errorf("%s: the list is about %q: %s", name, l.PlanSHA256, l.About)
		}
		for i, box := range boxForm.FindAllStringSubmatch(doc, -1) {
			e := l.PullRequests[i]
			if want := e.Status + "\n" + e.URL + "\n" + e.Note; html.UnescapeString(box[1]) != want {
				t.Errorf("%s: %s was drawn with %q, and the list has %q", name, e.ID, box[1], want)
			}
			if e.URL != plan.NoAddress && !strings.Contains(doc, `href="`+e.URL+`"`) {
				t.Errorf("%s: no box links %s", name, e.URL)
			}
		}
	}
	r := saved(t, "vuln-nextjs")
	w := workOf(r, but(plan.WorkMerged, map[string]string{"tests": "", "common": plan.WorkNotMade}))
	w.Projects[0].Requests[1].URL = ""
	for i, want := range []plan.Listed{{Status: "planned", URL: "not created yet"}, {Status: "not_made", URL: "not created yet", Note: "The oven does not start."},
		{Status: "merged", Note: "PR #302, tests passed"}, {Status: "merged", URL: "https://git.example/bakery/pull/303", Note: "tests passed"}} {
		if got := listOf(t, drawnWork(t, r, w)).PullRequests[i]; got.Status != want.Status || got.URL != want.URL || got.Note != want.Note {
			t.Errorf("entry %d is %+v, want %+v", i, got, want)
		}
	}
}

// TestListScriptIsFixed: the policy names the hash of the embedded script, and a change of the list does not change it.
func TestListScriptIsFixed(t *testing.T) {
	doc := drawn(t, saved(t, "vuln-nextjs"))
	after := changedList(t, doc, func(l []plan.Listed) {
		l[0].Status, l[0].URL = plan.WorkMerged, "https://git.example/app/pull/1"
	})
	r, w := worked(t, "juice-shop")
	for name, page := range map[string]string{"a plan": doc, "a changed list": after, "after the work": drawnWork(t, r, w)} {
		inert(t, name, page)
		if script := scriptForm.FindStringSubmatch(page); script == nil || script[1] != listScript {
			t.Errorf("%s has another script than the embedded one", name)
		}
	}
	if found := regexp.MustCompile(`fetch|XMLHttp|WebSocket|sendBeacon|import|Storage|cookie|innerHTML|outerHTML|insertAdjacent|document\.write|eval|Function|setAttribute|[^\n -~]`).FindString(listScript); found != "" {
		t.Errorf("the script has %q", found)
	}
	// Each word that the script asks for stands in the page once, and no other one does.
	asked := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?:word|report)\('([a-z-]+)'`).FindAllStringSubmatch(listScript, -1) {
		asked[m[1]] = true
	}
	words := regexp.MustCompile(`data-word="([a-z-]+)"`).FindAllStringSubmatch(doc, -1)
	for _, m := range words {
		if !asked[m[1]] {
			t.Errorf("the script does not ask for %q, or it stands twice", m[1])
		}
		delete(asked, m[1])
	}
	if len(asked) > 0 || len(words) < 10 {
		t.Errorf("the page has %d words and lacks %v", len(words), asked)
	}
	for _, s := range listStates() {
		if s.Text == "" || !strings.Contains(listAbout, s.Status) || !strings.Contains(wordsForm.FindString(doc), `data-status="`+s.Status+`">`+s.Text+`<`) {
			t.Errorf("the page does not explain the state %+v", s)
		}
	}
	has(t, "the words", wordsForm.FindString(doc), "“"+plan.NoAddress+"”")
}

// TestListHostileText: no value ends the list or becomes a part of the page.
func TestListHostileText(t *testing.T) {
	r, _ := hostile(t)
	doc := drawn(t, r)
	if l := listOf(t, doc); !strings.HasPrefix(l.PullRequests[0].Directory, `"'><script>alert(1)</script><img`) || !strings.Contains(listForm.FindString(doc), `\u003cscript\u003e`) {
		t.Errorf("the list has the directory %.80q", l.PullRequests[0].Directory)
	}
	const attack = "</script><script>alert(1)</script><img src=x onerror=alert(1)><!--{{.}}"
	r = saved(t, "vuln-nextjs")
	old := listOf(t, drawn(t, r))
	old.About, old.PullRequests[0].Title = attack, attack
	old.PullRequests[0].Status, old.PullRequests[0].URL, old.PullRequests[0].Note = attack, attack, attack
	var b bytes.Buffer
	if err := WriteAgain(&b, r, old); err != nil {
		t.Fatal(err)
	}
	inert(t, "a hostile list", b.String())
	if e := listOf(t, b.String()).PullRequests[0]; e.Note != attack || e.URL != attack || e.Status != attack || e.Title != "Tests" {
		t.Errorf("the first entry is %+v", e)
	}
	if seen := readByScript(t, b.String()); !strings.Contains(seen.Alarm, "This status is not known") || strings.Contains(seen.Boxes[0].Elements, "img") {
		t.Errorf("the page shows %+v", seen)
	}
}

// TestListIsKept: a page that is drawn again has what its older list says, and nothing else of the page changes.
func TestListIsKept(t *testing.T) {
	r := saved(t, "juice-shop")
	doc := drawn(t, r)
	after := changedList(t, doc, func(l []plan.Listed) {
		l[1].Status, l[1].URL, l[1].Note = plan.WorkMerged, "https://git.example/shop/pull/7", "Merged on Friday."
		l[2].Status = "done" // the page says that this is wrong; it is not lost
	})
	page := after
	for range 2 {
		var b bytes.Buffer
		if err := WriteAgain(&b, r, listOf(t, page)); err != nil {
			t.Fatal(err)
		}
		if page = b.String(); page != after {
			t.Fatal("the page that is drawn again is another one")
		}
	}
	if drawn(t, r) != doc {
		t.Error("the page of a plan is another one the second time")
	}

	for name, spoil := range map[string]struct {
		change func(*plan.List)
		says   string
	}{
		"another plan":  {func(l *plan.List) { l.PlanSHA256 = strings.Repeat("1a", 32) }, "it is about another plan"},
		"an unknown ID": {func(l *plan.List) { l.PullRequests[0].ID = "p9-1" }, `the plan has no pull request "p9-1"`},
		"an ID twice":   {func(l *plan.List) { l.PullRequests[1].ID = "p1-1" }, `pull request "p1-1" is given twice`},
		"one missing":   {func(l *plan.List) { l.PullRequests = l.PullRequests[1:] }, `pull request "p1-1" is missing`},
	} {
		old := listOf(t, after)
		spoil.change(&old)
		var b bytes.Buffer
		if err := WriteAgain(&b, r, old); err == nil || err.Error() != "the list of pull requests was not kept: "+spoil.says || b.Len() > 0 {
			t.Errorf("%s: error %v, %d bytes written", name, err, b.Len())
		}
	}
	for name, data := range map[string]string{
		"no JSON": `{"about": `, "a key twice": strings.Replace(listForm.FindStringSubmatch(doc)[1], `"note": ""`, `"note": "", "note": "x"`, 1),
		"an unknown key": strings.Replace(listForm.FindStringSubmatch(doc)[1], `"note": ""`, `"note": "", "who": "x"`, 1),
		"a missing key":  strings.Replace(listForm.FindStringSubmatch(doc)[1], `"status": "planned",`, ``, 1),
		"another schema": strings.Replace(listForm.FindStringSubmatch(doc)[1], plan.ListSchema, "zazzles.remediation.pull-requests/v2", 1),
	} {
		if l, err := ReadList([]byte(withList(t, doc, data))); err == nil {
			t.Errorf("%s is read as %+v", name, l)
		}
	}
	if l, err := ReadList([]byte("<!doctype html>")); l != nil || err != nil {
		t.Errorf("a page without a list gives %v, %v", l, err)
	}
}

// ---- the script ----

// readPage is what a reader sees after the script ran.
type readPage struct {
	Alarm, Now string
	Needs      bool // the sentence for a browser without a script
	Boxes      []struct{ ID, Head, Last, Link, Tags, Elements string }
}

// readByScript runs the script of a page with node on a small document. Without node it skips on the machine of a
// developer and fails under CI, whose test jobs set node up.
func readByScript(t *testing.T, doc string) readPage {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("node is not installed, and CI must run this test")
		}
		t.Skip("node is not installed")
	}
	file := filepath.Join(t.TempDir(), "page.html")
	if err := os.WriteFile(file, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(node, filepath.Join("testdata", "page.js"), file).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	var seen readPage
	if err := json.Unmarshal(out, &seen); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return seen
}

const mergedOne = "https://git.example/app/pull/123"

// TestListScript runs the script of the page on lists as somebody could write them.
func TestListScript(t *testing.T) {
	const nothingYet = "This is a plan: nothing has been installed or tested, and no pull request exists yet."
	const fewer = "At least one pull request was closed or not made, so fewer packages can be fixed than this page says below."
	doc := drawn(t, saved(t, "vuln-nextjs"))
	seen := readByScript(t, doc)
	if seen.Now != nothingYet || seen.Needs || seen.Alarm != "" || seen.Boxes[1].Head != "Pull request 2 of 6 not created yet planned existing tests" || seen.Boxes[1].Link != "" {
		t.Errorf("a plan shows %+v", seen)
	}

	seen = readByScript(t, changedList(t, doc, func(l []plan.Listed) {
		l[0].Status, l[0].URL, l[0].Note = plan.WorkMerged, mergedOne, "Merged \u202eon <b>Friday</b>."
		l[1].Status, l[1].URL = plan.WorkOpen, "https://git.example/app/changes/new"
		l[2].Status, l[2].Note = plan.WorkNotMade, "Its tests failed."
		l[3].Status, l[3].URL = plan.WorkReady, "https://git.example/app/pull/125/"
		l[4].Status, l[4].URL = plan.WorkClosed, "https://git.example/app/pull/126"
	}))
	if want := "1 of 6 merged, 1 open, 1 ready for your decision, 1 closed, 1 not made. The states are from the list at the beginning of this file"; !strings.HasPrefix(seen.Now, want) || !strings.HasSuffix(seen.Now, fewer) || seen.Needs || seen.Alarm != "" {
		t.Errorf("a mix shows %+v", seen)
	}
	for i, want := range []struct{ head, last, link, tag string }{
		{"Pull request 1 of 6 PR #123 merged tests of the application", "Merged on <b>Friday</b>.", mergedOne, "tag b"},
		{"Pull request 2 of 6 Open the pull request open existing tests", "", "https://git.example/app/changes/new", "tag"},
		{"Pull request 3 of 6 not made new tests", "Its tests failed.", "", "tag"},
		{"Pull request 4 of 6 PR #125 ready for your decision new tests if code changes", "", "https://git.example/app/pull/125/", "tag a"},
		{"Pull request 5 of 6 PR #126 closed new tests if code changes", "", "https://git.example/app/pull/126", "tag"},
		{"Pull request 6 of 6 not created yet planned new tests", "", "", "tag planned"},
	} {
		if box := seen.Boxes[i]; box.Head != want.head || want.last != "" && box.Last != want.last || box.Link != want.link || box.Tags != want.tag+",tag tests" {
			t.Errorf("box %d is %+v, want %+v", i, box, want)
		}
	}

	// The parts below the top count every planned fix, so one that is lost has to be said, and only then.
	for status, lost := range map[string]bool{plan.WorkOpen: false, plan.WorkReady: false, plan.WorkMerged: false, plan.WorkClosed: true, plan.WorkNotMade: true} {
		seen := readByScript(t, changedList(t, doc, func(l []plan.Listed) {
			l[3].Status, l[3].URL, l[3].Note = status, mergedOne, "Why."
			if status == plan.WorkNotMade {
				l[3].URL = plan.NoAddress
			}
		}))
		if seen.Alarm != "" || strings.Contains(seen.Now, fewer) != lost {
			t.Errorf("one that is %s shows %q and %q", status, seen.Alarm, seen.Now)
		}
	}

	// One mistake and no value is used: the boxes stay as they were drawn, and the page names the entry.
	first := func(change func(*plan.Listed)) string {
		return changedList(t, doc, func(l []plan.Listed) {
			for i := range l[:2] {
				l[i].Status, l[i].URL = plan.WorkMerged, mergedOne+string(rune('0'+i))
			}
			change(&l[0])
		})
	}
	at := func(url string) string { return first(func(l *plan.Listed) { l.URL = url }) }
	block := listForm.FindStringSubmatch(first(func(*plan.Listed) {}))[1]
	entries := func(change func([]any) []any) string {
		var list map[string]any
		if err := json.Unmarshal([]byte(block), &list); err != nil {
			t.Fatal(err)
		}
		list["pull_requests"] = change(list["pull_requests"].([]any))
		data, err := json.Marshal(list)
		if err != nil {
			t.Fatal(err)
		}
		return withList(t, doc, string(data))
	}
	const address, broken, form, none = "The url has to be a plain https address", "The list is not valid JSON.", "The list needs the key pull_requests, with an entry for each planned pull request.", "With this status there is no pull request"
	for name, c := range map[string]struct{ doc, says string }{
		"a comma too many":       {withList(t, doc, strings.Replace(block, "},", "},,", 1)), broken},
		"the end of a script":    {withList(t, doc, strings.Replace(block, `"note": ""`, `"note": "</script>"`, 1)), broken},
		"nothing":                {withList(t, doc, "null"), form},
		"no list":                {withList(t, doc, `{"pull_requests": {}}`), form},
		"only the entries":       {withList(t, doc, "[]"), form},
		"an unknown status":      {first(func(l *plan.Listed) { l.Status = "Merged" }), "p1-1: Merged: This status is not known."},
		"a name of the language": {first(func(l *plan.Listed) { l.Status = "constructor" }), "p1-1: constructor: This status is not known."},
		"an unknown ID":          {first(func(l *plan.Listed) { l.ID = "p1-path" }), "p1-path: No box of this page has this ID.p1-1: This pull request is missing in the list."},
		"no entry":               {entries(func(l []any) []any { return append(l, nil) }), "undefined: No box of this page has this ID."},
		"an entry twice":         {entries(func(l []any) []any { return append(l, l[1]) }), "p1-2: This ID stands in the list twice."},
		"an entry missing":       {entries(func(l []any) []any { return l[:5] }), "p1-6: This pull request is missing in the list."},
		"one address twice":      {at(mergedOne + "1/"), "Two pull requests have this address."},
		"no address":             {at(plan.NoAddress), address},
		"an address of a plan":   {first(func(l *plan.Listed) { l.Status = plan.ListPlanned }), none},
		"an address of nothing":  {first(func(l *plan.Listed) { l.Status, l.Note = plan.WorkNotMade, "Why." }), none},
		"not made without why": {first(func(l *plan.Listed) {
			l.Status, l.URL = plan.WorkNotMade, plan.NoAddress
		}), "p1-1: The note has to be a text. With the status not_made it has to say why."},
		"a note that is no text": {withList(t, doc, strings.Replace(block, `"note": ""`, `"note": 7`, 1)), "p1-1: The note has to be a text."},
		"plain http":             {at("http://git.example/1"), address},
		"a script":               {at("javascript:alert(1)//https://git.example/1"), address},
		"a user":                 {at("https://name:word@git.example/1"), address},
		"a query":                {at("https://git.example/1?token=x"), address},
		"a fragment":             {at("https://git.example/1#x"), address},
		"a space before it":      {at(" https://git.example/1"), address},
		"no host":                {at("https:///1"), address},
		"no port":                {at("https://git.example:x/1"), address},
	} {
		seen := readByScript(t, c.doc)
		if !strings.Contains(seen.Alarm, "is not used.") || !strings.Contains(seen.Alarm, c.says) || seen.Now != "" || seen.Needs {
			t.Errorf("%s shows %q and %q, want %q", name, seen.Alarm, seen.Now, c.says)
		}
		if len(seen.Boxes) != 6 {
			t.Fatalf("%s leaves %d boxes", name, len(seen.Boxes))
		}
		for _, box := range seen.Boxes {
			if !strings.HasPrefix(box.Tags, "tag planned,") || box.Link != "" {
				t.Errorf("%s: a box was filled: %+v", name, box)
			}
		}
	}

	// After the work the page is right without the script, and the record decides.
	r, w := worked(t, "juice-shop")
	after := drawnWork(t, r, w)
	if seen := readByScript(t, after); seen.Alarm != "" || seen.Boxes[0].Link == "" {
		t.Errorf("after the work the page shows %+v", seen)
	}
	spoiled := changedList(t, after, func(l []plan.Listed) { l[0].Note += "!" })
	if seen := readByScript(t, spoiled); !strings.Contains(seen.Alarm, "p1-1: This page is drawn from remediation-work.json.") {
		t.Errorf("a changed list after the work shows %q", seen.Alarm)
	}
}

// policyOf holds that the policy allows the script of the page by its hash, and nothing else that runs.
func policyOf(t *testing.T, name, doc string) {
	t.Helper()
	policy, script := policyForm.FindStringSubmatch(doc), scriptForm.FindStringSubmatch(doc)
	if policy == nil || script == nil {
		t.Fatalf("%s has no policy or no script", name)
	}
	sum := sha256.Sum256([]byte(script[1]))
	want := "default-src 'none'; img-src data:; style-src 'unsafe-inline'; script-src 'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'; base-uri 'none'; form-action 'none'"
	if got := html.UnescapeString(policy[1]); got != want {
		t.Errorf("%s has the policy %q, want %q", name, got, want)
	}
}
