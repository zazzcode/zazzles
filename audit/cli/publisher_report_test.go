package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

// The report, the digest and the summary mark what only the publisher lists, name what was not
// checked, and never call a run without the check clean.
func TestPublisherReport(t *testing.T) {
	parallel(t)
	const id = "GHSA-4232-7jh5-4qqf"
	texts := func(out string) map[string]string {
		got := map[string]string{}
		for _, name := range []string{"report.html", digestName, "summary.md"} {
			if data := string(get(t, filepath.Join(out, name))); data != "" {
				got[name] = data
			}
		}
		return got
	}
	want := func(name string, got map[string]string, phrases ...string) {
		t.Helper()
		for file, text := range got {
			for _, phrase := range phrases {
				if !strings.Contains(strings.ReplaceAll(text, "&#39;", "'"), phrase) {
					t.Errorf("%s, %s: no %q", name, file, phrase)
				}
			}
		}
	}

	target := filepath.Join(t.TempDir(), "target")
	npmProject(t, target, "undici", "8.12.4", "")
	p := recordedPublishers(t)
	p.releases = map[string][]string{"undici": {"8.12.4", "8.14.1"}}
	out, _ := ingestPublishers(t, p.env(), target, [][2]string{{"npm", "."}}, "--remediation-facts", "--min-release-age=0")
	got := texts(out)
	want("found", got, "Publishers' own advisories: ", " advisories listed by the publisher only, not by OSV.", "1 of 1 public package checked", "publisher only")
	for _, link := range []string{`<a href="https://github.com/npm/undici/security/advisories/` + id + `">publisher only</a>`, `<h3 id="publisher-check">`,
		`<span class="flag">publisher only</span> · <a href="https://github.com/npm/undici/security/advisories/` + id, "What this check can miss",
		"range as written <code>&gt;= 8.12.0, &lt; 8.14.1</code>", "Publisher (<code>undici</code>): affected"} {
		if !strings.Contains(got["report.html"], link) {
			t.Errorf("report.html: no %q", link)
		}
	}
	if strings.Contains(got["report.html"], "Audit tool (") {
		t.Error("report.html: a publisher's range is shown as the audit tool's")
	}
	for _, name := range []string{digestName, "summary.md"} {
		if !strings.Contains(got[name], "## Publisher advisories") || !strings.Contains(got[name], "fix `8.14.1`") {
			t.Errorf("%s: no list of the publisher's advisories", name)
		}
	}

	// The audit tool reports the advisory for project a, the publisher for project b: only b's package
	// carries the mark.
	target = filepath.Join(t.TempDir(), "target")
	npmProject(t, filepath.Join(target, "a"), "undici", "8.12.4", "")
	npmProject(t, filepath.Join(target, "b"), "undici", "8.14.0", "")
	put(t, filepath.Join(target, "a", "audit.json"), []byte(npmReport([4]string{"undici", id, ">=8.12.0 <8.14.1", "high"})))
	p = recordedPublishers(t)
	p.releases = map[string][]string{"undici": {"8.12.4", "8.14.0", "8.14.1"}}
	out, _ = ingestPublishers(t, p.env(), target, [][2]string{{"npm", "a"}, {"npm", "b"}}, "--remediation-facts", "--min-release-age=0")
	rows := strings.Split(texts(out)["report.html"], `<tr class="library-row"`)[1:]
	if len(rows) != 2 {
		t.Fatalf("%d packages with an advisory", len(rows))
	}
	for i, marked := range []bool{false, true} {
		lines := strings.Split(block(rows[i], `<ul class="advisory-list">`, "</ul>"), "<li>")
		mark := func(id string) (listed, marked bool) {
			for _, line := range lines {
				if strings.Contains(line, "#adv-"+id+`"`) {
					return true, strings.Contains(line, ">publisher only</a>")
				}
			}
			return false, false
		}
		if listed, by := mark(id); !listed || by != marked {
			t.Errorf("package %d: %s is listed: %t, with the mark: %t", i, id, listed, by)
		}
		if listed, by := mark("GHSA-8gc2-q8ww-ghwg"); !listed || !by {
			t.Errorf("package %d: the publisher's advisory is listed: %t, with the mark: %t", i, listed, by)
		}
	}

	// marked 4.0.9 has two undecided advisories and no finding.
	target = filepath.Join(t.TempDir(), "target")
	npmProject(t, target, "marked", "4.0.9", "")
	out, _ = ingestPublishers(t, recordedPublishers(t).env(), target, [][2]string{{"npm", "."}})
	want("undecided", texts(out), "The check is not complete: 2 advisories undecided", "GHSA-rrrm-qjm4-v8hf",
		"No known advisories found. The check with the packages' own publishers is not complete.")
	if text := texts(out)["report.html"]; !strings.Contains(text, "No vulnerable dependencies found in this scope. The check with the packages&#39; own publishers is not complete.") {
		t.Error("report.html: an empty scope has no note")
	}

	// A complete check without a finding needs no note.
	fixed := filepath.Join(t.TempDir(), "target")
	npmProject(t, fixed, "undici", "8.14.1", "")
	out, _ = ingestPublishers(t, recordedPublishers(t).env(), fixed, [][2]string{{"npm", "."}})
	want("clean", texts(out), "they list no further advisory that affects an installed version.", "No known advisories found.")
	for file, text := range texts(out) {
		if strings.Contains(text, "own publishers were not") || strings.Contains(text, "own publishers is not") {
			t.Errorf("clean, %s: has a note", file)
		}
	}

	// The copies of a Python project are not counted, so the findings there are named as open.
	python := filepath.Join(t.TempDir(), "target")
	uvProject(t, python, "urllib3", "2.8.0")
	out, _ = ingestPublishers(t, recordedPublishers(t).env(), python, [][2]string{{"python", "."}})
	want("not counted", texts(out), "listed by the publisher only", "still open.")
	for file, text := range texts(out) {
		if strings.Contains(text, "No known advisories found") {
			t.Errorf("not counted, %s: reads as clean", file)
		}
	}

	// Without an answer, and without the check, nothing reads as none.
	p = recordedPublishers(t)
	p.down = true
	out, _ = ingestPublishers(t, p.env(), target, [][2]string{{"npm", "."}})
	want("failed", texts(out), "Publishers' own advisories: not checked: 1 public package not checked.", "marked")
	out = filepath.Join(t.TempDir(), "out")
	input := filepath.Join(target, "audit.json")
	expect(t, 0, ownEnv(t, recordedPublishers(t).env()), "ingest", "--target", target, "--out", out, "--sources", "osv", "--npm-all", input, "--npm-prod", input)
	want("absent", texts(out), "Publishers' own advisories: not checked.", "not checked (",
		"No known advisories found. The packages' own publishers were not asked.")
	if text := texts(out)["report.html"]; !strings.Contains(text, "The packages' own publishers were not asked.") && !strings.Contains(text, "The packages&#39; own publishers were not asked.") {
		t.Error("report.html: an empty scope has no note without the check")
	}

	// A project with private packages only had nobody to ask. That is no failure.
	put(t, filepath.Join(target, ".npmrc"), []byte("registry=https://npm.example.com/\n"))
	out, private := ingestPublishers(t, recordedPublishers(t).env(), target, [][2]string{{"npm", "."}})
	if check := bundleFindings(t, out).PublisherAdvisories; check.State != "nothing_to_ask" || len(check.NotChecked) != 1 {
		t.Errorf("private packages only: %+v", check)
	}
	want("private", texts(out), "There was nobody to ask, because no installed package is proven public: 1 package not proven public.")
	if !strings.Contains(private.stderr, "nothing to ask, 1 installed not proven public") || strings.Contains(private.stderr, "failed") {
		t.Errorf("notice: %s", private.stderr)
	}
}
