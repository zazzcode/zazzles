package digest

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/publisher"
)

// Names and links are other people's text, long lists are cut with a count, and the collapsed
// section keeps the verdict.
func TestPublisherSection(t *testing.T) {
	advisory := func(id, url string) model.Advisory {
		return model.Advisory{IDs: []string{id}, Severity: "high", URL: url, Source: model.SourcePublisher, Publisher: &model.PublisherStatement{Repository: "o/r"}}
	}
	link := "https://github.com/o/r/security/advisories/GHSA-aaaa-aaaa-aaaa"
	f := model.Findings{Projects: []model.Project{{Dir: ".", Ecosystem: "npm", Status: "audited"}},
		PublisherAdvisories: &model.PublisherAdvisories{State: "partial", Packages: 40, PackagesChecked: 20, Undecided: []model.PublisherUndecided{
			{Project: ".", Ecosystem: "npm", Package: "u`x", Version: "1.0.0", ID: "GHSA-bbbb-bbbb-bbbb", Severity: "low", URL: "javascript:alert(1)"}}}}
	for i := range 12 {
		f.Projects[0].Libraries = append(f.Projects[0].Libraries, model.Library{Name: fmt.Sprintf("p%02d\n## x", i), Version: "1.0.0", Advisories: []model.Advisory{advisory("GHSA-aaaa-aaaa-aaaa", link)}})
		f.PublisherAdvisories.NotChecked = append(f.PublisherAdvisories.NotChecked, model.PublisherNotChecked{Project: ".", Ecosystem: "npm", Package: fmt.Sprintf("n%02d", i), Reason: "no_repository"})
	}
	text := NewPublisherText(f)
	var full, short strings.Builder
	text.write(&full, false)
	text.write(&short, true)
	for _, want := range []string{"](" + link + ")", "2 more package versions", "The package names no repository: `n00`", " and 2 more.", "Undecided. ", "not compared with OSV"} {
		if !strings.Contains(full.String(), want) {
			t.Errorf("no %q in:\n%s", want, full.String())
		}
	}
	if strings.Contains(full.String(), "\n## x") || strings.Contains(full.String(), "javascript:") {
		t.Errorf("another person's text is not contained:\n%s", full.String())
	}
	if !strings.Contains(short.String(), "12 public packages not checked, 1 advisory undecided") || strings.Contains(short.String(), "n00") {
		t.Errorf("collapsed:\n%s", short.String())
	}
	// One name in two registries is two packages, in the count and in the list.
	f.PublisherAdvisories.NotChecked = []model.PublisherNotChecked{{Ecosystem: "npm", Package: "same", Reason: "failed"}, {Ecosystem: "python", Package: "same", Reason: "failed"}}
	if two := NewPublisherText(f); !strings.Contains(two.Verdict, "2 public packages not checked") || len(two.NotChecked[0].Names) != 2 {
		t.Errorf("two registries: %s %+v", two.Verdict, two.NotChecked)
	}
	// One finding is worded in the singular, and an undecided advisory is not "nothing".
	f.Projects[0].Libraries = f.Projects[0].Libraries[:1]
	if one := NewPublisherText(f).Verdict; !strings.Contains(one, "1 advisory listed by the publisher and not compared with OSV") {
		t.Error(one)
	}
	f.Projects[0].Libraries = nil
	if open := NewPublisherText(f).Verdict; !strings.Contains(open, "no further advisory that is sure to affect an installed version. The check is not complete: ") {
		t.Error(open)
	}
	// More than ten undecided advisories are counted.
	for range 12 {
		f.PublisherAdvisories.Undecided = append(f.PublisherAdvisories.Undecided, f.PublisherAdvisories.Undecided[0])
	}
	if section := NewPublisherText(f).Section(); !strings.Contains(section, "- 3 more undecided in `report.html`.") {
		t.Errorf("a long list of undecided advisories:\n%s", section)
	}
	var none strings.Builder
	absent := NewPublisherText(model.Findings{})
	absent.write(&none, false)
	if none.Len() > 0 || absent.Complete || !strings.Contains(absent.Verdict, "not checked") {
		t.Errorf("without the check: %+v %s", absent, none.String())
	}
}

// No state but a complete check reads as clean: the verdict, the condition and Left open say so, also
// for a selection without an affected copy.
func TestPublisherStateTexts(t *testing.T) {
	const some = "for the packages that were checked, they list no further advisory that affects an installed version. The check is not complete: 1 public package not checked."
	const early = " This check stopped early. Do not compare the counts of this audit with the counts of another audit."
	for _, tc := range []struct {
		state, reason      string
		checked            int
		verdict, condition string
	}{
		{"rate_limited", "rate_limited", 0, "not checked: 1 public package not checked." + early, "stopped by GitHub's rate limit; 0 of 1 repository answered; 0 of 1 public package checked; 1 public package not checked."},
		{"rate_limited", "rate_limited", 1, some + early, "stopped by GitHub's rate limit; 1 of 2 repositories answered; 1 of 2 public packages checked; 1 public package not checked."},
		{"offline", "offline", 0, "not checked: 1 public package not checked." + early, "offline, saved answers only; 0 of 1 repository answered; 0 of 1 public package checked; 1 public package not checked."},
		{"offline", "offline", 1, some + early, "offline, saved answers only; 1 of 2 repositories answered; 1 of 2 public packages checked; 1 public package not checked."},
		{"partial", "failed", 1, some + early, "not complete; "},
		// The same result every time: the counts can be compared.
		{"partial", "not_on_github", 1, some, "not complete; "},
		{"partial", "no_access", 1, some, "not complete; "},
		{"failed", "not_on_github", 0, "not checked: 1 public package not checked.", "failed; "},
		{"nothing_to_ask", "not_public", 0, "not checked. There was nobody to ask, because no installed package is proven public: 1 package not proven public.", "nobody to ask; "},
		{"done", "", 1, "for the packages that were checked, they list no further advisory that affects an installed version.", "complete; 1 of 1 repository answered; 1 of 1 public package checked."},
	} {
		check := &model.PublisherAdvisories{State: tc.state, Packages: tc.checked, PackagesChecked: tc.checked, Repositories: tc.checked, RepositoriesAnswered: tc.checked}
		if tc.reason != "" {
			check.NotChecked = []model.PublisherNotChecked{{Ecosystem: "npm", Package: "x", Reason: tc.reason}}
			if tc.reason != "not_public" {
				check.Packages, check.Repositories = tc.checked+1, tc.checked+1
			}
		}
		text := NewPublisherText(model.Findings{PublisherAdvisories: check})
		if text.Verdict != "Publishers' own advisories: "+tc.verdict || !strings.HasPrefix(text.Condition, tc.condition) {
			t.Errorf("%s, %d checked: %s\n%s", tc.state, tc.checked, text.Verdict, text.Condition)
		}
		h := Header{Publisher: text, Projects: []ProjectHeader{{Dir: ".", Ecosystem: "npm", outcome: projectOutcome{status: "audited"}}}}
		if clean := outcomes(h, nil); len(clean) != 1 || (clean[0].Text() == "No known advisories found.") != (tc.state == "done") {
			t.Errorf("%s, %d checked: %+v", tc.state, tc.checked, clean)
		}
		h.Projects[0].outcome.advisories = map[string]string{"G": "high"}
		h.Projects[0].Affected = 1
		if planned := outcomes(h, []view{{header: h.Projects[0], rows: []Record{{Clears: &Cleared{Copies: 1}}}}}); len(planned) != 1 || strings.HasSuffix(planned[0].Text(), "to confirm.") != (tc.state == "done") {
			t.Errorf("%s, %d checked, planned: %+v", tc.state, tc.checked, planned)
		}
		h.Projects[0].Selection = &ProjectSelection{Counts: &MemberTotals{}}
		if selected := outcomes(h, []view{{header: h.Projects[0]}}); len(selected) != 1 || strings.HasSuffix(selected[0].Text(), "still open.") != (tc.state == "done") {
			t.Errorf("%s, %d checked, selection: %+v", tc.state, tc.checked, selected)
		}
	}
}

// A refused token is said plainly, with what to do. HTTP 401 without a token, and HTTP 403 for one
// repository, stay "no access".
func TestPublisherTokenRefused(t *testing.T) {
	const refused = "GitHub refused the token in `ZAZZLES_AUDIT_GITHUB_TOKEN` (HTTP 401), so 1 public package was not checked. " +
		"Renew the token or unset the variable, then run Audit again."
	for _, tc := range []struct {
		cause, reason string
		refused       bool
	}{
		{publisher.TokenRefused, "GitHub refused the token", true},
		{"HTTP 401", "GitHub gave no access", false},
		{"HTTP 403", "GitHub gave no access", false},
	} {
		text := NewPublisherText(model.Findings{PublisherAdvisories: &model.PublisherAdvisories{State: "failed", Packages: 1,
			NotChecked: []model.PublisherNotChecked{{Ecosystem: "npm", Package: "x", Reason: "no_access", Cause: tc.cause}}}})
		section := text.Section()
		if strings.Contains(text.Verdict, refused) != tc.refused || strings.Contains(text.Verdict, "stopped early") != tc.refused ||
			strings.Contains(text.Verdict, "refused") != tc.refused || !strings.Contains(section, "- Not checked. "+tc.reason+": `x`.") {
			t.Errorf("%s: %s\n%s", tc.cause, text.Verdict, section)
		}
	}
}

// The sentence about a refused token counts the packages.
func TestPublisherTokenRefusedCount(t *testing.T) {
	row := func(name string) model.PublisherNotChecked {
		return model.PublisherNotChecked{Ecosystem: "npm", Package: name, Reason: "no_access", Cause: publisher.TokenRefused}
	}
	got := PublisherTokenRefused(model.PublisherAdvisories{NotChecked: []model.PublisherNotChecked{row("x"), row("y"),
		{Ecosystem: "npm", Package: "z", Reason: "no_repository"}}})
	if !strings.Contains(got, "(HTTP 401), so 2 public packages were not checked.") {
		t.Error(got)
	}
}

// A failure that every run repeats does not stop a check early.
func TestPublisherLastingFailure(t *testing.T) {
	// The PyPI lookup is another writer of one of these causes.
	answer := func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("<html>"))}, nil
	}
	registry := freshness.NewRegistry(roundTrip(answer), nil, time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC), false, 0)
	if _, _, cause := registry.PyPIAddresses(t.Context(), "x"); cause != publisher.UnrecognizedResponse {
		t.Errorf("PyPI: %q", cause)
	}
	for cause, early := range map[string]bool{publisher.TooManyPages: false, publisher.UnexpectedRedirect: false, publisher.UnrecognizedResponse: false,
		"request failed": true, "time_limit": true, "HTTP 500": true} {
		text := NewPublisherText(model.Findings{PublisherAdvisories: &model.PublisherAdvisories{State: "failed", Packages: 1,
			NotChecked: []model.PublisherNotChecked{{Ecosystem: "npm", Package: "x", Reason: "failed", Cause: cause}}}})
		if strings.Contains(text.Verdict, "stopped early") != early {
			t.Errorf("%s: %s", cause, text.Verdict)
		}
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }
