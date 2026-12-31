package planpage

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

var (
	listForm   = regexp.MustCompile(`<script type="application/json" id="pull-requests">([^<]*)</script>\n`)
	wordsForm  = regexp.MustCompile(`(?s)<template id="list-words">.*?</template>\n`)
	scriptForm = regexp.MustCompile(`(?s)<script>(.*?)</script>\n`)
	placeForm  = regexp.MustCompile(`<i data-box="([^"]*)">([^<]*)</i>`)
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

func listOf(t *testing.T, doc string) plan.Work {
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

// requests are the entries of a list, in the order of the page.
func requests(l plan.Work) []plan.Request {
	var out []plan.Request
	for _, p := range l.Projects {
		out = append(out, p.Requests...)
	}
	return out
}

// changedList gives a page whose list somebody changed, in its first project.
func changedList(t *testing.T, doc string, change func([]plan.Request)) string {
	t.Helper()
	l := listOf(t, doc)
	change(l.Projects[0].Requests)
	data, err := l.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return withList(t, doc, "\n"+string(data)+"\n")
}

// TestListHasEveryPullRequest: the list stands before the styles and has each planned pull request once, in the order
// of the boxes, and each names its box.
func TestListHasEveryPullRequest(t *testing.T) {
	check := func(t *testing.T, name, doc string, r plan.Record) plan.Work {
		l := listOf(t, doc)
		if strings.Index(doc, `id="pull-requests"`) > strings.Index(doc, "<style>") || strings.Index(doc, `id="pull-requests"`) < strings.Index(doc, "</title>") {
			t.Errorf("%s: the list does not stand between the title and the styles", name)
		}
		planned := map[string]bool{} // each project and ID of the plan
		for _, p := range r.Projects {
			for _, u := range p.Units {
				planned[clean(p.Dir+"\n"+p.Ecosystem+"\n"+u.ID)] = true
			}
		}
		var keys []string
		for _, p := range l.Projects {
			for _, e := range p.Requests {
				keys = append(keys, p.Dir+"\n"+p.Ecosystem+"\n"+e.Unit)
			}
		}
		boxes, places := boxForm.FindAllStringSubmatch(doc, -1), placeForm.FindAllStringSubmatch(doc, -1)
		if len(keys) != len(planned) || len(boxes) != len(planned) || len(places) != len(planned) {
			t.Fatalf("%s: %d entries and %d boxes for %d pull requests", name, len(keys), len(boxes), len(planned))
		}
		for i, e := range requests(l) {
			if keys[i] != html.UnescapeString(places[i][2]) || places[i][1] != boxes[i][3] || !planned[keys[i]] || e.Name != html.UnescapeString(boxes[i][2]) || e.Title == "" || strings.Contains(e.Title, identifierMark) {
				t.Errorf("%s: entry %d is %+v of %q, and its box is %q", name, i, e, keys[i], boxes[i][1:])
			}
			delete(planned, keys[i])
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
		if l.Begun() || strings.Contains(at.doc, "data-drawn") {
			t.Errorf("%s: a plan has a pull request that was begun", at.name)
		}
	}
	titles := requests(listOf(t, drawn(t, saved(t, "vuln-nextjs"))))
	if titles[0].Title != "Tests" || titles[4].Title != "Major upgrade of mongodb-memory-server" {
		t.Errorf("the titles are %q and %q", titles[0].Title, titles[4].Title)
	}

	// After the work the list is a copy of the record of the work, and each box has what the script compares with it.
	for _, name := range workedNames {
		r, w := worked(t, name)
		doc := drawnWork(t, r, w)
		l := check(t, name, doc, r)
		if l.PlanSHA256 != w.PlanSHA256 || l.ReadAt != w.ReadAt || !strings.Contains(l.About, "remediation-work.json") {
			t.Errorf("%s: the list is about %q: %s", name, l.PlanSHA256, l.About)
		}
		for i, box := range boxForm.FindAllStringSubmatch(doc, -1) {
			e, number := requests(l)[i], ""
			if e.Number != 0 {
				number = strconv.Itoa(e.Number)
			}
			if want := strings.Join([]string{e.State, number, e.URL, e.Tests, e.Note}, "\n"); html.UnescapeString(box[1]) != want {
				t.Errorf("%s: %s was drawn with %q, and the list has %q", name, e.Unit, box[1], want)
			}
			if e.URL != plan.NoAddress && !strings.Contains(doc, `href="`+e.URL+`"`) {
				t.Errorf("%s: no box links %s", name, e.URL)
			}
		}
		// Somebody can save the list as the record itself, and gets the same page.
		if err := l.Check(r); err != nil {
			t.Errorf("%s: the list is no record of the work: %v", name, err)
		} else if drawnWork(t, r, l) != doc {
			t.Errorf("%s: the page of the list is another one than that of the record", name)
		}
	}
	r := saved(t, "vuln-nextjs")
	w := workOf(r, but(plan.WorkMerged, map[string]string{"tests": "", "common": plan.WorkNotMade}))
	w.Projects[0].Requests[1].URL = ""
	w.Projects[0].Requests[2].Number, w.Projects[0].Requests[2].Note = 0, "Waits for a review."
	page := drawnWork(t, r, w)
	for i, want := range []plan.Request{plan.Untouched(""), {State: "not_made", URL: plan.NoAddress, Tests: "not_run", Note: "The oven does not start."},
		{State: "merged", Number: 302, Tests: "passed"}, {State: "merged", URL: "https://git.example/bakery/pull/303", Tests: "passed", Note: "Waits for a review."}} {
		got := requests(listOf(t, page))[i]
		if got.Unit, got.Name, got.Title = "", "", ""; got != want {
			t.Errorf("entry %d is %+v, want %+v", i, got, want)
		}
	}
	has(t, "a number from the address, and a note", page, `href="https://git.example/bakery/pull/303">PR #303</a>`, "<p>Waits for a review.</p>")
}

// TestPlannedInTheWork: an entry that says "planned" is as one that is left out, but for its note.
func TestPlannedInTheWork(t *testing.T) {
	r := saved(t, "vuln-nextjs")
	without := workOf(r, but(plan.WorkMerged, map[string]string{"tests": ""}))
	with := workOf(r, but(plan.WorkMerged, map[string]string{"tests": ""}))
	entry := plan.Untouched("tests")
	with.Projects[0].Requests = append(with.Projects[0].Requests, entry)
	if drawnWork(t, r, with) != drawnWork(t, r, without) {
		t.Error("a planned entry changes the page")
	}
	entry.Note = "Begins on Monday."
	with.Projects[0].Requests[len(with.Projects[0].Requests)-1] = entry
	has(t, "a planned one with a note", shown(drawnWork(t, r, with)), "<p>Begins on Monday.</p>")
}

// TestListScriptIsFixed: the policy names the hash of the embedded script, and a change of the list does not change it.
func TestListScriptIsFixed(t *testing.T) {
	doc := drawn(t, saved(t, "vuln-nextjs"))
	after := changedList(t, doc, func(l []plan.Request) {
		l[0].State, l[0].URL = plan.WorkMerged, "https://git.example/app/pull/1"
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
		if s.Text == "" || !strings.Contains(listAbout, s.Status) || !strings.Contains(wordsForm.FindString(doc), `data-state="`+s.Status+`">`+s.Text+`<`) {
			t.Errorf("the page does not explain the state %+v", s)
		}
	}
	for _, s := range listResults() {
		if s.Text == "" || !strings.Contains(listAbout, s.Status) || !strings.Contains(wordsForm.FindString(doc), `data-tests="`+s.Status+`">`+s.Text+`<`) {
			t.Errorf("the page does not explain the result %+v", s)
		}
	}
	has(t, "the words", wordsForm.FindString(doc), "“"+plan.NoAddress+"”")
}

// TestListHostileText: no value ends the list or becomes a part of the page.
func TestListHostileText(t *testing.T) {
	r, _ := hostile(t)
	doc := drawn(t, r)
	if l := listOf(t, doc); !strings.HasPrefix(l.Projects[0].Dir, `"'><script>alert(1)</script><img`) || !strings.Contains(listForm.FindString(doc), `\u003cscript\u003e`) {
		t.Errorf("the list has the directory %.80q", l.Projects[0].Dir)
	}
	const attack = "</script><script>alert(1)</script><img src=x onerror=alert(1)><!--{{.}}"
	r = saved(t, "vuln-nextjs")
	old := listOf(t, drawn(t, r))
	old.About, old.Projects[0].Requests[0].Title, old.Projects[0].Requests[0].Note = attack, attack, attack
	var b bytes.Buffer
	if err := WriteAgain(&b, r, old); err != nil {
		t.Fatal(err)
	}
	inert(t, "a hostile list", b.String())
	if e := requests(listOf(t, b.String()))[0]; e.Note != attack || e.Title != "Tests" {
		t.Errorf("the first entry is %+v", e)
	}
	if seen := readByScript(t, b.String()); seen.Alarm != "" || seen.Boxes[0].Last != attack || strings.Contains(seen.Boxes[0].Elements, "img") {
		t.Errorf("the page shows %+v", seen)
	}
	entry := &old.Projects[0].Requests[0]
	entry.State, entry.URL, entry.Tests = attack, attack, attack
	data, err := old.Encode()
	if err != nil {
		t.Fatal(err)
	}
	spoiled := withList(t, drawn(t, r), string(data))
	inert(t, "a hostile state", spoiled)
	if seen := readByScript(t, spoiled); !strings.Contains(seen.Alarm, "This state is not known") || strings.Contains(seen.Boxes[0].Elements, "img") {
		t.Errorf("the page shows %+v", seen)
	}
}

// TestListIsKept: a page that is drawn again has what its older list says, and nothing else of the page changes.
func TestListIsKept(t *testing.T) {
	r := saved(t, "juice-shop")
	doc := drawn(t, r)
	after := changedList(t, doc, func(l []plan.Request) {
		l[1].State, l[1].URL, l[1].Tests, l[1].Note = plan.WorkMerged, "https://git.example/shop/pull/7", plan.TestsPassed, "Merged on Friday."
		l[2].State, l[2].Number, l[2].URL = plan.WorkOpen, 8, "https://git.example/shop/changes/new"
		l[3].Note = "Next week."
	})
	after = strings.Replace(after, `"read_at": ""`, `"read_at": "2026-12-29T10:59:00Z"`, 1)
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
		change func(*plan.Work)
		says   string
	}{
		"another plan":     {func(l *plan.Work) { l.PlanSHA256 = strings.Repeat("1a", 32) }, "it is about another plan"},
		"an unknown ID":    {func(l *plan.Work) { l.Projects[0].Requests[0].Unit = "nobody" }, `project "." (npm), unit "nobody": it is not in the plan`},
		"an ID twice":      {func(l *plan.Work) { l.Projects[0].Requests[1].Unit = "tests" }, `project "." (npm), unit "tests": it is given twice`},
		"one missing":      {func(l *plan.Work) { l.Projects[0].Requests = l.Projects[0].Requests[1:] }, `project "." (npm), unit "tests" is missing`},
		"no project":       {func(l *plan.Work) { l.Projects = l.Projects[1:] }, `project "." (npm), unit "tests" is missing`},
		"an unknown state": {func(l *plan.Work) { l.Projects[0].Requests[0].State = "done" }, `project "." (npm), unit "tests": state is "done"`},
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
		"a missing key":  strings.Replace(listForm.FindStringSubmatch(doc)[1], `"state": "planned",`, ``, 1),
		"another schema": strings.Replace(listForm.FindStringSubmatch(doc)[1], plan.WorkSchema, "zazzles.remediation.plan-work/v1", 1),
	} {
		if l, err := ReadList([]byte(withList(t, doc, data))); err == nil {
			t.Errorf("%s is read as %+v", name, l)
		}
	}
	// The list of an earlier build is passed over while nobody changed it. With a change it is refused, and names the file.
	const earlier = `{"about": "x", "schema": "zazzles.remediation.pull-requests/v1", "plan_sha256": "ab", "pull_requests": [{"id": "p1-1", "directory": ".", "name": "x", "title": "x", "status": "planned", "url": "not created yet", "note": ""}]}`
	if l, err := ReadList([]byte(withList(t, doc, earlier))); l != nil || err != nil {
		t.Errorf("an untouched list of an earlier build gives %v, %v", l, err)
	}
	for _, change := range [][2]string{{`"planned"`, `"merged"`}, {"not created yet", "https://git.example/1"}, {`"note": ""`, `"note": "x"`}} {
		if l, err := ReadList([]byte(withList(t, doc, strings.Replace(earlier, change[0], change[1], 1)))); l != nil || err == nil || !strings.Contains(err.Error(), "into remediation-work.json") {
			t.Errorf("a list of an earlier build with %s gives %v, %v", change[1], l, err)
		}
	}
	if l, err := ReadList([]byte("<!doctype html>")); l != nil || err != nil {
		t.Errorf("a page without a list gives %v, %v", l, err)
	}
	// A tool that writes HTML again can write the tag in another way. The list is then not read, and not passed over.
	const tag = `<script type="application/json" id="pull-requests">`
	for _, other := range []string{`<script type="application/json" id="pull-requests" >`, `<script id="pull-requests" type="application/json">`, `<SCRIPT type='application/json' id='pull-requests'>`,
		"<script\n type=application/json id=pull-requests>", ""} {
		if l, err := ReadList([]byte(strings.Replace(after, tag, other, 1))); l != nil || err == nil || !strings.Contains(err.Error(), "its list cannot be read. Write") {
			t.Errorf("a page with the tag %q gives %v, %v", other, l, err)
		}
	}
	// So it is with a page that is no longer UTF-8. In UTF-16 no tag is found, and the list would be lost.
	utf16 := func(first, second int) string {
		var b strings.Builder
		for _, r := range after {
			if r > 127 {
				continue // Its bytes alone could give the page away.
			}
			pair := [2]byte{byte(r), byte(r >> 8)}
			b.WriteByte(pair[first])
			b.WriteByte(pair[second])
		}
		return b.String()
	}
	for name, page := range map[string]string{"UTF-16 with a mark": "\xff\xfe" + utf16(0, 1), "UTF-16": utf16(0, 1), "UTF-16, large end first": utf16(1, 0), "another byte": after + "\xe4",
		"every tag in capitals": strings.ReplaceAll(after, "<script", "<SCRIPT")} {
		if l, err := ReadList([]byte(page)); l != nil || err == nil || !strings.Contains(err.Error(), "its list cannot be read. Write") {
			t.Errorf("a page as %s gives %v, %v", name, l, err)
		}
	}
	if l, err := ReadList([]byte("\ufeff" + after)); l == nil || err != nil {
		t.Errorf("a page in UTF-8 with a mark gives %v, %v", l, err)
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

	seen = readByScript(t, changedList(t, doc, func(l []plan.Request) {
		l[0].State, l[0].URL, l[0].Tests, l[0].Note = plan.WorkMerged, mergedOne, plan.TestsPassed, "Merged \u202eon <b>Friday</b>."
		l[1].State, l[1].Number, l[1].URL = plan.WorkOpen, 124, "https://git.example/app/changes/new"
		l[2].State, l[2].Note = plan.WorkNotMade, "Its tests failed."
		l[3].State, l[3].URL, l[3].Tests = plan.WorkReady, "https://git.example/app/pull/125/", plan.TestsPassed
		l[4].State, l[4].Number, l[4].URL, l[4].Tests = plan.WorkClosed, 126, "", plan.TestsFailed
	}))
	if want := "1 of 6 merged, 1 open, 1 ready for your decision, 1 closed, 1 not made. The states are from the list at the beginning of this file"; !strings.HasPrefix(seen.Now, want) || !strings.HasSuffix(seen.Now, fewer) || seen.Needs || seen.Alarm != "" {
		t.Errorf("a mix shows %+v", seen)
	}
	for i, want := range []struct{ head, last, link, tags string }{
		{"Pull request 1 of 6 PR #123 merged tests passed", "Merged on <b>Friday</b>.", mergedOne, "tag b,tag tests"},
		{"Pull request 2 of 6 PR #124 open tests not run", "", "https://git.example/app/changes/new", "tag,tag tests not_run"},
		{"Pull request 3 of 6 not made", "Its tests failed.", "", "tag"},
		{"Pull request 4 of 6 PR #125 ready for your decision tests passed", "", "https://git.example/app/pull/125/", "tag a,tag tests"},
		{"Pull request 5 of 6 PR #126 closed tests failed", "", "", "tag,tag tests failed"},
		{"Pull request 6 of 6 not created yet planned new tests", "", "", "tag planned,tag tests"},
	} {
		if box := seen.Boxes[i]; box.Head != want.head || want.last != "" && box.Last != want.last || box.Link != want.link || box.Tags != want.tags {
			t.Errorf("box %d is %+v, want %+v", i, box, want)
		}
	}

	// The parts below the top count every planned fix, so one that is lost has to be said, and only then.
	for status, lost := range map[string]bool{plan.WorkOpen: false, plan.WorkReady: false, plan.WorkMerged: false, plan.WorkClosed: true, plan.WorkNotMade: true} {
		seen := readByScript(t, changedList(t, doc, func(l []plan.Request) {
			l[3].State, l[3].URL, l[3].Tests, l[3].Note = status, mergedOne, plan.TestsPassed, "Why."
			if status == plan.WorkNotMade {
				l[3].URL, l[3].Tests = plan.NoAddress, plan.TestsNotRun
			}
		}))
		if seen.Alarm != "" || strings.Contains(seen.Now, fewer) != lost {
			t.Errorf("one that is %s shows %q and %q", status, seen.Alarm, seen.Now)
		}
	}

	// One mistake and no value is used: the boxes stay as they were drawn, and the page names the entry.
	first := func(change func(*plan.Request)) string {
		return changedList(t, doc, func(l []plan.Request) {
			for i := range l[:2] {
				l[i].State, l[i].URL = plan.WorkMerged, mergedOne+string(rune('0'+i))
			}
			change(&l[0])
		})
	}
	// An entry is named by its own words, which stand in the list.
	who := func(n int) string {
		l, err := ReadList([]byte(doc))
		if err != nil {
			t.Fatal(err)
		}
		p := l.Projects[0]
		return fmt.Sprintf(`unit "%s", dir "%s", ecosystem "%s"`, p.Requests[n-1].Unit, p.Dir, p.Ecosystem)
	}
	at := func(url string) string { return first(func(l *plan.Request) { l.URL = url }) }
	block := listForm.FindStringSubmatch(first(func(*plan.Request) {}))[1]
	entries := func(change func([]any) []any) string {
		var list map[string]any
		if err := json.Unmarshal([]byte(block), &list); err != nil {
			t.Fatal(err)
		}
		project := list["projects"].([]any)[0].(map[string]any)
		project["requests"] = change(project["requests"].([]any))
		data, err := json.Marshal(list)
		if err != nil {
			t.Fatal(err)
		}
		return withList(t, doc, string(data))
	}
	const address, broken, form, none = "The url has to be a plain https address: only ASCII characters without a space (write %20), and no user, query or fragment.", "The list is not valid JSON.", "The list needs the key projects, and each project the key requests with its planned pull requests.", "In this state there is no pull request"
	for name, c := range map[string]struct{ doc, says string }{
		"a comma too many":         {withList(t, doc, strings.Replace(block, "},", "},,", 1)), broken},
		"the list of another plan": {withList(t, doc, strings.Replace(block, `"plan_sha256": "`, `"plan_sha256": "1a`, 1)), "The list is about another plan."},
		"the end of a script":      {withList(t, doc, strings.Replace(block, `"note": ""`, `"note": "</script>"`, 1)), broken},
		"nothing":                  {withList(t, doc, "null"), form},
		"no list":                  {withList(t, doc, `{"projects": {}}`), form},
		"no entries":               {withList(t, doc, `{"projects": [{"dir": "."}]}`), form},
		"only the entries":         {withList(t, doc, "[]"), form},
		"an unknown state":         {first(func(l *plan.Request) { l.State = "Merged" }), who(1) + ": Merged: This state is not known."},
		"a name of the language":   {first(func(l *plan.Request) { l.State = "constructor" }), who(1) + ": constructor: This state is not known."},
		"an unknown result":        {first(func(l *plan.Request) { l.Tests = "green" }), who(1) + ": green: This result is not known."},
		"an unknown ID":            {first(func(l *plan.Request) { l.Unit = "nobody" }), `unit "nobody", dir ".", ecosystem "pnpm": This page has no pull request with this dir, ecosystem and unit.` + who(1) + ": This pull request is missing in the list."},
		"an ID with a line break":  {first(func(l *plan.Request) { l.Unit += "\nboom" }), `boom", dir ".", ecosystem "pnpm": This page has no pull request with this dir, ecosystem and unit.` + who(1) + ": This pull request is missing in the list."},
		"no entry":                 {entries(func(l []any) []any { return append(l, nil) }), "This page has no pull request with this dir, ecosystem and unit."},
		"an entry twice":           {entries(func(l []any) []any { return append(l, l[1]) }), who(2) + ": This pull request stands in the list twice."},
		"an entry missing":         {entries(func(l []any) []any { return l[:5] }), who(6) + ": This pull request is missing in the list."},
		"ready and not tested":     {first(func(l *plan.Request) { l.State = plan.WorkReady }), who(1) + ": It can only be ready when its tests passed."},
		"ready and failed":         {first(func(l *plan.Request) { l.State, l.Tests = plan.WorkReady, plan.TestsFailed }), who(1) + ": It can only be ready when its tests passed."},
		"an address alone":         {at("https://git.example/app/changes/new"), "The url does not end with the number of the pull request, so the entry needs the key number, a whole number"},
		"no number at all":         {at(""), "so the entry needs the key number, a whole number from 1 to 999999999."},
		"a number below one":       {first(func(l *plan.Request) { l.Number = -4 }), "so the entry needs the key number, a whole number"},
		"one number twice":         {first(func(l *plan.Request) { l.Number = 1231 }), who(2) + ": 1231: Two pull requests have this number."},
		"a number of a plan":       {first(func(l *plan.Request) { l.State, l.URL, l.Number = plan.WorkPlanned, plan.NoAddress, 5 }), none},
		"tests of a plan":          {first(func(l *plan.Request) { l.State, l.URL, l.Tests = plan.WorkPlanned, plan.NoAddress, plan.TestsPassed }), none},
		"a note of two lines":      {first(func(l *plan.Request) { l.Note = "One.\nTwo." }), who(1) + ": The note has to be one line"},
		"a note that is long":      {first(func(l *plan.Request) { l.Note = strings.Repeat("ö", plan.NoteLimit+1) }), who(1) + ": The note has to be one line"},
		"one address twice":        {at(mergedOne + "1/"), "Two pull requests have this address."},
		"no address":               {at(plan.NoAddress), address},
		"an address of a plan":     {first(func(l *plan.Request) { l.State = plan.WorkPlanned }), none},
		"an address of nothing":    {first(func(l *plan.Request) { l.State, l.Note = plan.WorkNotMade, "Why." }), none},
		"not made without why": {first(func(l *plan.Request) {
			l.State, l.URL = plan.WorkNotMade, plan.NoAddress
		}), who(1) + ": The note has to be one line of at most 500 characters. In the state not_made it has to say why."},
		"a note that is no text": {withList(t, doc, strings.Replace(block, `"note": ""`, `"note": 7`, 1)), who(1) + ": The note has to be one line"},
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
	spoiled := changedList(t, after, func(l []plan.Request) { l[0].Note += "!" })
	if seen := readByScript(t, spoiled); !strings.Contains(seen.Alarm, `unit "tests", dir ".", ecosystem "npm": This page is drawn from remediation-work.json.`) {
		t.Errorf("a changed list after the work shows %q", seen.Alarm)
	}
}

// TestListHasOneRule gives one table of lists to Go, as audit report reads them, and to the script of the page. Both take
// a list or both refuse it. The script leaves the last cases to Go, because the browser's JSON reader does not show them or
// they change no box.
func TestListHasOneRule(t *testing.T) {
	r := saved(t, "vuln-nextjs")
	doc := drawn(t, r)
	block := listForm.FindStringSubmatch(doc)[1]
	const first = `"state": "planned",
          "url": "not created yet",
          "tests": "not_run",
          "note": ""`
	merged := func(url, more string) string {
		return `"state": "merged",` + more + `"url": "` + url + `","tests": "passed","note": ""`
	}
	notMade := func(note string) string {
		return `"state": "not_made","url": "not created yet","tests": "not_run","note": "` + note + `"`
	}
	const at = "https://git.example"
	type list struct {
		entry, second     string // in the place of the first two entries
		taken, onlyScript bool
	}
	cases := map[string]list{
		"plain":                     {entry: merged(at+"/app/pull/7", ""), taken: true},
		"a port and an end":         {entry: merged(at+":8443/app/pull/7/", ""), taken: true},
		"a name with @":             {entry: merged(at+"/@team/app/pull/7", ""), taken: true},
		"a coded character":         {entry: merged(at+"/my%20app/pull/7", ""), taken: true},
		"no address and a number":   {entry: merged("", `"number": 7,`), taken: true},
		"the largest number":        {entry: merged("", `"number": 999999999,`), taken: true},
		"a number wins":             {entry: merged(at+"/app/pull/7", `"number": 9,`), taken: true},
		"HTTPS in capitals":         {entry: merged("HTTPS://git.example/pull/7", "")},
		"a space":                   {entry: merged(at+"/my app/pull/7", "")},
		"a backslash":               {entry: merged(at+`/my\\app/pull/7`, "")},
		"a letter outside of ASCII": {entry: merged(at+"/bäckerei/pull/7", "")},
		"a wrong code":              {entry: merged(at+"/my%zzapp/pull/7", "")},
		"a port of six digits":      {entry: merged(at+":999999/app/pull/7", "")},
		"a user":                    {entry: merged("https://a:b@git.example/pull/7", "")},
		"a query":                   {entry: merged(at+"/pull/7?a=1", "")},
		"a fragment":                {entry: merged(at+"/pull/7#a", "")},
		"one address, one slash":    {entry: merged(at+"/x", `"number": 7,`), second: merged(at+"/x/", `"number": 8,`)},
		"one address, a capital":    {entry: merged(at+"/x", `"number": 7,`), second: merged("https://Git.example/x", `"number": 8,`)},
		"two addresses":             {entry: merged(at+"/x", `"number": 7,`), second: merged(at+"/y", `"number": 8,`), taken: true},
		"null as a number":          {entry: merged(at+"/app/pull/7", `"number": null,`)},
		"nought as a number":        {entry: merged(at+"/app/pull/7", `"number": 0,`)},
		"a number as a text":        {entry: merged(at+"/app/pull/7", `"number": "7",`)},
		"a part of a number":        {entry: merged(at+"/app/pull/7", `"number": 7.5,`)},
		"a number that is too big":  {entry: merged(at+"/app/pull/7", `"number": 1000000000,`)},
		"not made":                  {entry: notMade("It broke."), taken: true},
		"not made, no print":        {entry: notMade(`\ufeff`)},
		"not made, a wide space":    {entry: notMade(`\u3000`)},
		"not made, no width":        {entry: notMade(`\u200b\ufe0f\u115f`)},
		"no note":                   {entry: `"state": "planned","url": "not created yet","tests": "not_run"`},

		"7.0 as a number": {entry: merged(at+"/app/pull/7", `"number": 7.0,`), onlyScript: true},
		"1e2 as a number": {entry: merged(at+"/app/pull/7", `"number": 1e2,`), onlyScript: true},
		"an unknown key":  {entry: merged(at+"/app/pull/7", `"who": "nobody",`), onlyScript: true},
		"a key twice":     {entry: merged(at+"/app/pull/7", `"state": "merged",`), onlyScript: true},
	}
	texts := map[string]string{}
	for name, c := range cases {
		texts[name] = strings.Replace(block, first, c.entry, 1)
		if c.second != "" {
			texts[name] = strings.Replace(texts[name], first, c.second, 1)
		}
		if texts[name] == block {
			t.Fatalf("%s changes nothing", name)
		}
	}
	for name, change := range map[string][2]string{
		"another schema":          {plan.WorkSchema, "zazzles.remediation.plan-work/v1"},
		"no read_at":              {`"read_at": "",`, ""},
		"read_at as a number":     {`"read_at": ""`, `"read_at": 7`},
		"a title that is no text": {`"title": "Tests"`, `"title": 7`},
		"a project in two parts": {`]
    }
  ]`, `]
    },
    {"dir": ".", "ecosystem": "pnpm", "requests": []}
  ]`},
		"a project without a plan": {`"projects": [`, `"projects": [{"dir": "nowhere", "ecosystem": "npm", "requests": []},`},
	} {
		cases[name], texts[name] = list{onlyScript: true}, strings.Replace(block, change[0], change[1], 1)
		if texts[name] == block {
			t.Fatalf("%s changes nothing", name)
		}
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			page := withList(t, doc, texts[name])
			l, err := ReadList([]byte(page))
			if err == nil {
				err = WriteAgain(&bytes.Buffer{}, r, *l)
			}
			if (err == nil) != c.taken {
				t.Errorf("audit report says %v, want taken %t", err, c.taken)
			}
			if seen := readByScript(t, page); (seen.Alarm == "") != (c.taken || c.onlyScript) {
				t.Errorf("the page says %q, want taken %t", seen.Alarm, c.taken || c.onlyScript)
			}
		})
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
