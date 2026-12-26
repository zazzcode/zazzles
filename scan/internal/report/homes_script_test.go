package report

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// scriptHarness is a small document for report-sort.js under node: elements
// with tag, classes, data attributes, hidden and children, and the selectors
// the script uses (tag.class[attr], lists, ":scope > ").
const scriptHarness = `
class El {
  constructor(tag, attrs = {}, children = []) {
    this.tagName = tag.toUpperCase(); this.attrs = {}; this.dataset = {}; this.children = []; this.parentElement = null;
    this.hidden = false; this.textContent = ''; this.listeners = {}; this.checked = false; this.disabled = true; this.open = false;
    for (const [k, v] of Object.entries(attrs)) this.setAttribute(k, v);
    for (const c of children) this.append(c);
    const el = this;
    this.classList = { contains: (c) => (el.attrs.class ?? '').split(' ').includes(c) };
  }
  setAttribute(k, v) {
    this.attrs[k] = String(v);
    if (k.startsWith('data-')) this.dataset[k.slice(5).replace(/-([a-z])/g, (_, c) => c.toUpperCase())] = String(v);
    if (k === 'id') this.id = String(v);
    if (k === 'hidden') this.hidden = true;
  }
  append(c) { c.parentElement = this; this.children.push(c); }
  appendChild(c) { const s = c.parentElement.children; s.splice(s.indexOf(c), 1); this.append(c); }
  get nextElementSibling() { const s = this.parentElement?.children ?? []; return s[s.indexOf(this) + 1] ?? null; }
  matches(sel) {
    return sel.split(',').some((one) => {
      one = one.trim();
      if (one === '[hidden]') return this.hidden;
      const m = one.match(/^([a-z]*)((?:\.[\w-]+)*)((?:\[[\w-]+\])*)$/);
      if (!m) throw new Error('selector ' + one);
      if (m[1] && this.tagName !== m[1].toUpperCase()) return false;
      for (const c of m[2].split('.').filter(Boolean)) if (!this.classList.contains(c)) return false;
      for (const a of (m[3].match(/[\w-]+/g) ?? [])) if (!(a in this.attrs)) return false;
      return true;
    });
  }
  querySelectorAll(sel) {
    const out = [];
    if (sel.startsWith(':scope > ')) { const s = sel.slice(9); return this.children.filter((c) => c.matches(s)); }
    const walk = (n) => { for (const c of n.children) { if (c.matches(sel)) out.push(c); walk(c); } };
    walk(this); return out;
  }
  querySelector(sel) { return this.querySelectorAll(sel)[0] ?? null; }
  closest(sel) { for (let n = this; n; n = n.parentElement) if (n.matches && n.matches(sel)) return n; return null; }
  addEventListener(type, fn) { (this.listeners[type] ??= []).push(fn); }
  focus() {} scrollIntoView() {}
}
const record = (id, type, status) => new El('article', { class: 'finding record', id, 'data-record-type': type, 'data-record-status': status });
const group = (id, records, unit = '') => new El('details', { class: 'evgroup', id, 'data-group-unit': unit }, [new El('summary', {}, [new El('span', { 'data-group-count': records.length })]), ...records]);
const problem = (id, groups) => new El('section', { class: 'problem', id }, [new El('div', { class: 'reason', id: id + '-reason' }, groups)]);
const confirmed = record('review-r1', 'finding', 'confirmed_vulnerability');
const protectedRecord = record('review-r2', 'protection', 'protected_for_claim');
const mixed = problem('review-p1', [group('review-g1', [confirmed]), group('review-g2', [protectedRecord])]);
const na = problem('review-p2', [group('review-g3', [record('review-r3', 'analysis', 'not_applicable'), record('review-r4', 'analysis', 'not_applicable')])]);
const partial = problem('review-p3', [group('review-g4', [record('review-r5', 'finding', 'poor_practice'), record('review-r6', 'protection', 'protected_for_claim')])]);
// One origin group whose records give two reasons: two lines, one group.
const split = problem('review-p4', [group('review-g5', [record('review-r7', 'protection', 'protected_for_claim')], 'g9'), group('review-g6', [record('review-r8', 'finding', 'confirmed_vulnerability')], 'g9')]);
const card = new El('div', { class: 'place', 'data-filter-row': '', 'data-vulnerable': 1, 'data-exposed': 0, 'data-poor-practice': 1, 'data-review': 0, 'data-protected': 0, 'data-not-applicable': 1, 'data-gaps': 0, 'data-elsewhere': 0 }, [mixed, na, partial, split]);
const entryItem = new El('article', { class: 'finding', id: 'review-e1', 'data-group-unit': '', 'data-record-type': 'analysis', 'data-record-status': 'needs_review' });
const hide = new El('input', { id: 'hide-protected' });
const show = new El('input', { id: 'show-not-applicable' });
const status = new El('p', { id: 'filter-status' });
const body = new El('body', {}, [hide, show, status, card, entryItem]);
const byId = (n, id) => { if (n.id === id) return n; for (const c of n.children) { const f = byId(c, id); if (f) return f; } return null; };
const listeners = {};
globalThis.document = { documentElement: { style: {} }, getElementById: (id) => byId(body, String(id)), querySelectorAll: (s) => body.querySelectorAll(s), addEventListener: (t, f) => ((listeners[t] ??= []).push(f)) };
globalThis.window = { location: { hash: '' }, addEventListener: (t, f) => ((listeners[t] ??= []).push(f)) };
globalThis.setTimeout = (f) => f();
const out = [];
const state = (label) => out.push(label + ' ' + JSON.stringify({ g1: byId(body, 'review-g1').hidden, g2: byId(body, 'review-g2').hidden, p1: mixed.hidden, p2: na.hidden, g4: byId(body, 'review-g4').hidden,
  count4: byId(body, 'review-g4').querySelector('[data-group-count]').textContent, status: status.textContent }));
`

// TestReportScriptFilters runs report-sort.js on a small document with node.
// Without node it skips on a developer machine and fails under CI (CI set),
// whose test jobs set node up. A filter that hides every record of an origin
// group line or of a problem block hides that line or block too, the line's
// count says how many of its records are shown, a problem whose every record
// is Not applicable is hidden by default, a group whose records stand on two
// lines counts once, shown while one line is, and a link to a hidden record
// turns its filter off and shows it.
func TestReportScriptFilters(t *testing.T) {
	got := runReportScript(t, sortSource+`
state('default');
hide.checked = true; for (const f of hide.listeners.change) f();
state('hide-protected');
window.location.hash = '#review-r2'; for (const f of listeners.hashchange) f();
state('reveal');
`)
	want := []string{
		`default {"g1":false,"g2":false,"p1":false,"p2":true,"g4":false,"count4":"2 records","status":"Showing 5 of 6 displayed groups. Not applicable results are hidden. Whole-report totals include hidden results."}`,
		`hide-protected {"g1":false,"g2":true,"p1":false,"p2":true,"g4":false,"count4":"1 of 2 records shown","status":"Showing 4 of 6 displayed groups. Showing open Vulnerable, Exposed, Poor practice and Review items. Protected and Not applicable results are hidden. Whole-report totals include hidden results."}`,
		`reveal {"g1":false,"g2":false,"p1":false,"p2":true,"g4":false,"count4":"2 records","status":"Showing 5 of 6 displayed groups. Not applicable results are hidden. Whole-report totals include hidden results."}`,
	}
	if !slices.Equal(got, want) {
		t.Fatalf("script states:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// runReportScript runs code under node after the small document, and returns
// the lines it puts in out.
func runReportScript(t *testing.T, code string) []string {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("node is not installed, and CI must run this test")
		}
		t.Skip("node is not installed")
	}
	path := filepath.Join(t.TempDir(), "script.js")
	if err := os.WriteFile(path, []byte(scriptHarness+code+"\nconsole.log(out.join('\\n'));\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := exec.Command(node, path).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, got)
	}
	return strings.Split(strings.TrimSpace(string(got)), "\n")
}

// sortTable is a table of the small document with the header buttons of the
// page and one row for each repair outcome and Review, each with a protected
// record, in report order.
const sortTable = `
const keys = ['vulnerable', 'exposed', 'poor-practice', 'review', 'protected', 'not-applicable'];
const row = (id, counts, more = {}) => new El('div', { id, 'data-filter-row': '', 'data-label': id, 'data-gaps': 0, 'data-elsewhere': 0, 'data-behind': 2,
  ...Object.fromEntries(keys.map((k, i) => ['data-' + k, counts[i]])), ...more });
const heads = ['label', 'vulnerable', 'exposed', 'poorPractice', 'review', 'protected', 'notApplicable', 'behind'].map((k) =>
  new El('button', { 'data-sort': k, 'aria-pressed': 'false' }, [new El('span', { class: 'sort-direction' })]));
const table = new El('div', { id: 'rows', 'data-sort-table': 'shared' }, [
  row('both', [1, 1, 0, 0, 0, 0]), row('exposed', [0, 1, 0, 0, 1, 0]), row('vulnerable', [1, 0, 0, 0, 1, 0]),
  row('poor', [0, 0, 12, 0, 1, 0]), row('review', [0, 0, 0, 3, 1, 0]), row('safe', [0, 0, 0, 0, 2, 0]),
  row('gone', [0, 0, 0, 0, 0, 1])]);
const live = new El('p', { id: 'live' });
live.textContent = 'Sorted by repair order.';
const reset = new El('button', { id: 'order', 'aria-pressed': 'true', hidden: '' });
for (const n of [new El('div', { 'data-sort-for': 'rows', 'data-sort-status': 'live', 'data-sort-reset': 'order' }, heads), live, reset, table]) body.append(n);
const shown = () => table.children.filter((r) => !r.hidden).map((r) => r.id).join(' ');
const toggle = (box, on) => { box.checked = on; for (const f of box.listeners.change) f(); };
const sortBy = (k) => { const b = heads.find((x) => x.dataset.sort === k); for (const f of b.listeners.click) f();
  return heads.filter((x) => x.attrs['aria-pressed'] === 'true').map((x) => x.dataset.sort + x.querySelector('.sort-direction').textContent).join() + ' | ' + live.textContent + ' | ' + table.children.map((r) => r.id).join(' '); };
// reportOrder presses the Report order button: its state, the pressed column
// buttons and their arrows, the live text, all rows and the rows shown.
const reportOrder = () => { for (const f of reset.listeners.click ?? []) f();
  return 'pressed=' + reset.attrs['aria-pressed'] + ' hidden=' + reset.hidden + ' | ' + heads.filter((x) => x.attrs['aria-pressed'] === 'true').map((x) => x.dataset.sort).join()
    + '|' + heads.map((x) => x.querySelector('.sort-direction').textContent.trim()).join('') + ' | ' + live.textContent + ' | ' + table.children.map((r) => r.id).join(' ') + ' | ' + shown(); };
`

// TestSortExposureVisible: under "Hide protected" a row that holds
// only an exposure, only a poor practice or only a Review result stays, also
// with a protected record beside it, and a row with Protected alone goes.
func TestSortExposureVisible(t *testing.T) {
	got := runReportScript(t, sortTable+sortSource+`
out.push(shown()); toggle(hide, true); out.push(shown()); toggle(show, true); out.push(shown()); toggle(hide, false); out.push(shown());
`)
	want := []string{"both exposed vulnerable poor review safe", "both exposed vulnerable poor review", "both exposed vulnerable poor review gone",
		"both exposed vulnerable poor review safe gone"}
	if !slices.Equal(got, want) {
		t.Fatalf("rows shown:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestExposureSortAndFilters exercises the report script. A column sorts by
// its own number alone, highest first, then lowest first on a second press;
// equal rows keep the order of the report, also after other sorts. The
// pressed state, the arrow and the live text name the column, and a filter
// before or after the sort leaves the order alone.
func TestExposureSortAndFilters(t *testing.T) {
	got := runReportScript(t, sortTable+sortSource+`
for (const k of ['exposed', 'exposed', 'vulnerable', 'poorPractice', 'review', 'label', 'exposed']) out.push(sortBy(k));
toggle(hide, true); out.push(shown()); out.push(sortBy('vulnerable')); out.push(shown());
`)
	want := []string{
		"exposed ↓ | Sorted by Exposed (highest first). Equal rows keep the order of the report. | both exposed vulnerable poor review safe gone",
		"exposed ↑ | Sorted by Exposed (lowest first). Equal rows keep the order of the report. | vulnerable poor review safe gone both exposed",
		"vulnerable ↓ | Sorted by Vulnerable (highest first). Equal rows keep the order of the report. | both vulnerable exposed poor review safe gone",
		"poorPractice ↓ | Sorted by Poor practice (highest first). Equal rows keep the order of the report. | poor both exposed vulnerable review safe gone",
		"review ↓ | Sorted by Review (highest first). Equal rows keep the order of the report. | review both exposed vulnerable poor safe gone",
		"label ↑ | Sorted by place A–Z. | both exposed gone poor review safe vulnerable",
		"exposed ↓ | Sorted by Exposed (highest first). Equal rows keep the order of the report. | both exposed vulnerable poor review safe gone",
		"both exposed vulnerable poor review",
		"vulnerable ↓ | Sorted by Vulnerable (highest first). Equal rows keep the order of the report. | both vulnerable exposed poor review safe gone",
		"both vulnerable exposed poor review",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("sorts:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestSortReportOrder: the Report order button of a table that sorts brings
// its rows back to the order of the report after any sorts. The script shows
// the button, which is hidden without it; it is pressed while the table
// stands in report order and no column is; the live text says so with the
// first sentence of the table; a filter that is on stays on, and the next
// press of a column starts with that column's first direction.
func TestSortReportOrder(t *testing.T) {
	got := runReportScript(t, sortTable+sortSource+`
out.push('pressed=' + reset.attrs['aria-pressed'] + ' hidden=' + reset.hidden);
sortBy('exposed'); sortBy('exposed'); out.push(sortBy('label'));
out.push('pressed=' + reset.attrs['aria-pressed']);
out.push(reportOrder());
out.push(sortBy('exposed'));
toggle(hide, true); sortBy('poorPractice'); out.push(reportOrder());
toggle(show, true); out.push(reportOrder());
`)
	const first = "both exposed vulnerable poor review safe gone"
	want := []string{
		"pressed=true hidden=false",
		"label ↑ | Sorted by place A–Z. | both exposed gone poor review safe vulnerable",
		"pressed=false",
		"pressed=true hidden=false | |↕↕↕↕↕↕↕↕ | Report order. Sorted by repair order. | " + first + " | both exposed vulnerable poor review safe",
		"exposed ↓ | Sorted by Exposed (highest first). Equal rows keep the order of the report. | " + first,
		"pressed=true hidden=false | |↕↕↕↕↕↕↕↕ | Report order. Sorted by repair order. | " + first + " | both exposed vulnerable poor review",
		"pressed=true hidden=false | |↕↕↕↕↕↕↕↕ | Report order. Sorted by repair order. | " + first + " | both exposed vulnerable poor review gone",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("report order:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestHTMLReportOrderButton: every table that sorts names one Report order
// button. It is a button, so the keyboard reaches it; it is hidden until the
// script shows it; it stands beside the live text of the table and outside
// it, so setting the text never removes it; the Settings part, which has no
// sort, has none.
func TestHTMLReportOrderButton(t *testing.T) {
	page := renderSharedHTML(t, homePageReport())
	heads := regexp.MustCompile(`<div class="grid-head" data-sort-for="([^"]+)" data-sort-status="([^"]+)" data-sort-reset="([^"]+)">`).FindAllStringSubmatch(page, -1)
	if len(heads) != 3 || strings.Count(page, "data-sort-for=") != 3 {
		t.Fatalf("%d headers name a Report order button, %d sort", len(heads), strings.Count(page, "data-sort-for="))
	}
	for _, head := range heads {
		line := `<p class="sub"><span id="` + head[2] + `" role="status" aria-live="polite">`
		button := `</span> <button type="button" class="sort-button report-order" id="` + head[3] + `" aria-pressed="true" hidden>Report order</button></p>`
		at := strings.Index(page, line)
		if at < 0 || strings.Count(page, button) != 1 {
			t.Fatalf("table %s: no live text %q with one button %q", head[1], line, button)
		}
		if rest := page[at+len(line):]; !strings.HasPrefix(rest[strings.Index(rest, "<"):], button) {
			t.Errorf("table %s: the button does not follow its live text", head[1])
		}
	}
	if n := strings.Count(page, `class="sort-button report-order"`); n != 3 {
		t.Errorf("%d Report order buttons", n)
	}
}
