package cli

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/publisher"
)

// The line in the terminal names the host that stopped the check and when to run again. GitHub's
// allowance is mentioned only when GitHub stopped it.
func TestPublisherNoticeLimit(t *testing.T) {
	const later, allowance = " A later run continues from the shared cache.", " Without ZAZZLES_AUDIT_GITHUB_TOKEN GitHub answers 60 requests an hour."
	for _, tc := range []struct {
		name  string
		cause string
		keyed bool
		retry time.Duration
		want  string
	}{
		{"npm", publisher.NPMRegistry, false, 358 * time.Second, " The npm registry's rate limit was reached. Run Audit again in 6 minutes." + later},
		{"npm, one minute", publisher.NPMRegistry, false, 20 * time.Second, " The npm registry's rate limit was reached. Run Audit again in 1 minute." + later},
		{"npm without a time", publisher.NPMRegistry, false, 0, " The npm registry's rate limit was reached." + later},
		{"GitHub", "", false, 0, later + allowance},
		{"GitHub with a token", "", true, time.Hour, " Run Audit again in 60 minutes." + later},
	} {
		c := model.PublisherAdvisories{State: publisher.RateLimited, Packages: 2, PackagesChecked: 1,
			NotChecked: []model.PublisherNotChecked{{Ecosystem: "npm", Package: "a", Reason: publisher.RateLimited, Cause: tc.cause}}}
		if got := publisherNotice(c, publisher.Saved{Keyed: tc.keyed, RetryAfter: tc.retry}); got != "Publisher advisories: rate_limited, 1 of 2 public packages checked."+tc.want {
			t.Errorf("%s: %s", tc.name, got)
		}
	}
}

// npm's limit reaches the terminal, the findings and every report with npm's name, and a replay
// gives the same words.
func TestPublisherNPMLimitReported(t *testing.T) {
	parallel(t)
	p := &publishers{}
	env := p.env()
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusTooManyRequests, Header: http.Header{"Retry-After": {"358"}}, Body: http.NoBody}, nil
	})
	saved, out, got := checkPublishers(t, env, "npm/mixed", "--npm-all", "all.json", "--npm-prod", "prod.json")
	if saved.State(false) != publisher.RateLimited || p.asked("api.github.com") {
		t.Errorf("%s", saved.State(false))
	}
	if !strings.Contains(got.stderr, "The npm registry's rate limit was reached. Run Audit again in 6 minutes.") || strings.Contains(got.stderr, "GitHub") {
		t.Errorf("notice: %s", got.stderr)
	}
	again := filepath.Join(t.TempDir(), "again")
	replay := testEnv()
	replay.advisoryTransport, replay.packageTransport = failingTransport(t), failingTransport(t)
	expect(t, got.code, replay, "ingest", "--raw", out, "--out", again)
	for _, dir := range []string{out, again} {
		for _, name := range []string{"report.html", digestName, "summary.md"} {
			text := strings.ReplaceAll(string(get(t, filepath.Join(dir, name))), "&#39;", "'")
			if !strings.Contains(text, "the npm registry's rate limit") || strings.Contains(text, "GitHub's rate limit") {
				t.Errorf("%s does not name npm", name)
			}
		}
	}
	for _, n := range findings(t, out).PublisherAdvisories.NotChecked {
		if n.Reason != publisher.RateLimited || n.Cause != publisher.NPMRegistry {
			t.Errorf("%+v", n)
		}
	}
}
