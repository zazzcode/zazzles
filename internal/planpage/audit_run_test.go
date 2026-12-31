package planpage

import (
	"bytes"
	"strings"
	"testing"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// TestPageNamesTheRun: the audit run adds a line to the header and a row to the table of the sources, and nothing else.
func TestPageNamesTheRun(t *testing.T) {
	const id = "0198f2a0-5c1e-7a3b-8c4d-0123456789ab"
	hash := strings.Repeat("c4", 32)
	for state, said := range map[string]string{
		"clean":   "no uncommitted changes",
		"dirty":   "with uncommitted changes, so the revision is not all that was audited",
		"no_git":  "the folder has no Git",
		"unknown": "not known whether there were uncommitted changes",
	} {
		r := saved(t, "vuln-nextjs")
		before := drawn(t, r)
		r.Identity.AuditRun = &plan.AuditRun{ID: id, GeneratedAt: "2026-12-29T15:38:20.5Z", Worktree: state, DataSHA256: hash}
		doc := drawn(t, r)
		for _, added := range []string{
			`<p class="sub">Audit run <code>` + id + `</code> · made 2026-12-29 15:38 UTC · ` + said + "</p>\n",
			`<tr><th scope="row">Data hash</th><td><p><code>` + hash + "</code></p></td></tr>\n",
		} {
			if strings.Count(doc, added) != 1 {
				t.Errorf("%s: the page does not have once: %s", state, added)
			}
			doc = strings.Replace(doc, added, "", 1)
		}
		if shown(doc) != shown(before) {
			t.Errorf("%s: the run changed more than its line and its row", state)
		}
		made, text, err := RunText(*r.Identity.AuditRun)
		if made != "made 2026-12-29 15:38 UTC" || text != said || err != nil {
			t.Errorf("%s: another page gets %q, %q, %v", state, made, text, err)
		}
	}

	other := saved(t, "vuln-nextjs")
	other.Identity.AuditRun = &plan.AuditRun{ID: id, GeneratedAt: "2026-12-29T15:38:20Z", Worktree: "spotless", DataSHA256: hash}
	var b bytes.Buffer
	const refused = `the page has no words for the state of the checkout "spotless"`
	if err := Write(&b, other); err == nil || err.Error() != refused || b.Len() > 0 {
		t.Errorf("another state: error %v, %d bytes written", err, b.Len())
	}
	if _, _, err := RunText(*other.Identity.AuditRun); err == nil || err.Error() != refused {
		t.Errorf("another state for another page: %v", err)
	}

	r, long := hostile(t)
	attack := *r.Identity.Revision
	r.Identity.AuditRun = &plan.AuditRun{ID: attack, GeneratedAt: attack, Worktree: "clean", DataSHA256: attack}
	doc := drawn(t, r)
	inert(t, "a hostile run", strings.ReplaceAll(doc, long, "z"))
	lacks(t, "a hostile run", doc, "\u202e", "\u2066", "<img")
	lacks(t, "a hostile run", shown(doc), "<script")
	has(t, "a hostile run", doc, "Audit run <code>&#34;&#39;&gt;&lt;script&gt;alert(1)", "made &#34;&#39;&gt;&lt;script&gt;alert(1)",
		`Data hash</th><td><p><code>&#34;&#39;&gt;&lt;script&gt;alert(1)`)
}
