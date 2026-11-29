package report

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"flag"
	"html"
	"regexp"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// The CLI package owns the golden files. Accept its flag in the module-wide test command.
var _ = flag.Bool("update", false, "regenerate audit golden outputs")

func fixture() model.Findings {
	advisory := model.Advisory{Title: "Example advisory", IDs: []string{"example-1"}, Source: "npm", Severity: "high", URL: "https://example.org/one"}
	library := model.Library{Name: "library", Version: "1.0.0", Scope: "prod", Advisories: []model.Advisory{advisory}}
	return model.Findings{Target: "sample", GeneratedAt: "2026-11-29T12:00:00Z", Scope: "all", Layout: "monorepo",
		Projects: []model.Project{
			{Dir: "client", Name: "client", Ecosystem: "npm", Status: "audited", Tool: model.Tool{Name: "npm", Version: "12.2.0"},
				Workspaces: []string{"."}, Libraries: []model.Library{library}, Counts: model.Count([]model.Library{library})},
			{Dir: "service", Name: "service", Ecosystem: "python", Status: "unsupported", Reason: "tool unavailable"},
		}}
}

func htmlOutput(t *testing.T, f model.Findings) string {
	t.Helper()
	var b bytes.Buffer
	if err := WriteHTML(&b, f); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestReportSections(t *testing.T) {
	doc := htmlOutput(t, fixture())
	for _, s := range []string{"Repository overview", "Development-only records", "Production records", "No fix available",
		"Project status", "Scope and limits", "Reachability was not assessed", "an empty report is not a safety verdict",
		`<table data-sortable>`, `<details><summary>`, `href="#project-0-npm"`, "npm 12.2.0", "tool unavailable"} {
		if !strings.Contains(strings.ToLower(doc), strings.ToLower(s)) {
			t.Errorf("missing %q", s)
		}
	}
}

func TestReportNoExternalResources(t *testing.T) {
	doc := htmlOutput(t, fixture())
	scripts := regexp.MustCompile(`(?s)<script>(.*?)</script>`).FindAllStringSubmatch(doc, -1)
	if len(scripts) != 1 {
		t.Fatalf("scripts = %d", len(scripts))
	}
	hash := sha256.Sum256([]byte(scripts[0][1]))
	if !strings.Contains(html.UnescapeString(doc), "sha256-"+base64.StdEncoding.EncodeToString(hash[:])) ||
		!strings.Contains(doc, "default-src 'none'") ||
		regexp.MustCompile(`(?i)<(iframe|link|img)\b|\ssrc=`).MatchString(doc) {
		t.Fatal("report loads an external resource or does not pin the bundled script")
	}
}

func TestReportHostileText(t *testing.T) {
	f := fixture()
	attack := "<script>\u202e" + strings.Repeat("z", 5000)
	l := &f.Projects[0].Libraries[0]
	l.Name = attack
	l.Advisories[0].Title = attack
	l.Advisories[0].URL = "https://user:pass@example.org/one"
	var summary bytes.Buffer
	if err := WriteSummary(&summary, f); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{htmlOutput(t, f), summary.String()} {
		if strings.Contains(text, "<script>"+strings.Repeat("z", 10)) || strings.Contains(text, "\u202e") ||
			strings.Contains(text, strings.Repeat("z", 193)) || strings.Contains(text, "user:pass") {
			t.Fatal("rendered hostile input")
		}
	}
}

func TestReportOverview(t *testing.T) {
	f := fixture()
	doc := htmlOutput(t, f)
	head := strings.Index(doc, "Repository overview")
	first := strings.Index(doc, `href="#project-0-npm"`)
	second := strings.Index(doc, `href="#project-1-python"`)
	if head < 0 || head > first || first > second || second > strings.Index(doc, `id="project-0-npm"`) {
		t.Fatal("overview rows are missing, out of order or detached from project sections")
	}
}
