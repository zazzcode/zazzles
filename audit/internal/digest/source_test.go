package digest

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// TestSourceLineComesFromTheEvidence gives an ecosystem that no table knows an inventory, and a Maven project none.
func TestSourceLineComesFromTheEvidence(t *testing.T) {
	const sum = "0123456789abcdef"
	for _, c := range []struct {
		ecosystem string
		source    *InventorySource
		want      string
	}{
		{"gleam", &InventorySource{Level: "resolved", Manifest: "app/gleam.toml", SHA256: sum}, "gleam packages resolved by Audit from `app/gleam.toml`, inventory `sha256:01234567`"},
		{"gleam", &InventorySource{Level: "resolved", Manifest: "gleam.toml", Modules: 1, SHA256: sum}, "gleam packages resolved by Audit from `gleam.toml` and 1 module, inventory `sha256:01234567`"},
		{"gleam", &InventorySource{Level: "built", Manifest: "gleam.toml", File: "list.json", FileSHA256: sum, SHA256: "ff"}, "gleam packages from the supplied inventory `list.json` `sha256:01234567`"},
		{"gleam", &InventorySource{Level: "locked", SHA256: sum}, "gleam packages listed in an inventory of the level `locked` `sha256:01234567`"},
		{"gleam", &InventorySource{SHA256: sum}, "gleam packages listed in the saved inventory `sha256:01234567`"},
		{"gradle", &InventorySource{Level: "resolved", Manifest: "build.gradle", SHA256: sum}, "Gradle packages resolved by Audit from `build.gradle`, inventory `sha256:01234567`"},
		{"maven", nil, ""},
	} {
		in := Input{Findings: model.Findings{Projects: []model.Project{project(".", c.ecosystem, "audited", "")}}, Projects: []ProjectInput{{Inventory: c.source}}}
		if got := Build(in).Header.Projects[0].Source; got != c.want {
			t.Errorf("%s: %q, want %q", c.ecosystem, got, c.want)
		}
		text, _ := rendered(t, in)
		if c.want != "" && !strings.Contains(text, ", "+c.want+"; copies not computed (") || c.want == "" && strings.Contains(text, "Maven packages") {
			t.Errorf("%s: the run conditions lack %q", c.ecosystem, c.want)
		}
	}
}

// TestInventoryProjectBesideOthers checks that the words for an inventory leave those of the other projects alone.
func TestInventoryProjectBesideOthers(t *testing.T) {
	long := strings.Repeat("a package that is missing, ", 20) + "and the last one."
	in := Input{Findings: model.Findings{Projects: []model.Project{
		project("api", "python", "failed", long, oneLibrary("zz-a", "high")), project("shop", "maven", "failed", long, oneLibrary("zz-b", "low"))}},
		Projects: make([]ProjectInput, 2)}
	text, left := rendered(t, in)
	for _, want := range []string{"plan for Python and Maven.", "Audit recorded no recommendation for them.",
		"`api` (python): `" + long[:maxReason] + "…`", "`shop` (maven): `" + strings.TrimSuffix(long, ".") + "`"} {
		if !strings.Contains(left, want) {
			t.Errorf("Left open lacks %q:\n%s", want, left)
		}
	}
	for _, want := range []string{"Project `api` (python): tool ``; copies not computed (no companion).", "Project `shop` (maven): tool ``; copies not computed (not built yet for Maven)."} {
		if !strings.Contains(text, want) {
			t.Errorf("the run conditions lack %q:\n%s", want, text)
		}
	}
	// digest.md and the saved findings give the same totals.
	parsed, err := ParseTotals([]byte(text))
	direct := Build(in).Header.Totals()
	if err != nil || parsed.NotComputed != 2 || direct.NotComputed != 2 || !slices.Equal(parsed.Limits, direct.Limits) || len(direct.Limits) != 1 || !strings.HasPrefix(direct.Limits[0], "shop (maven): ") {
		t.Errorf("limits %q and %q, %v", parsed.Limits, direct.Limits, err)
	}
}

func TestPublishersOfInventoryNotAsked(t *testing.T) {
	maven := []model.PublisherNotChecked{{Ecosystem: "maven", Project: "shop", Reason: "lockfile_unreadable"}, {Ecosystem: "maven", Project: "shop", Package: "g:a", Reason: "not_public"}}
	text := NewPublisherText(model.Findings{PublisherAdvisories: &model.PublisherAdvisories{State: "nothing_to_ask", NotChecked: maven}})
	if want := "not checked. Audit does not ask the publishers of Maven packages yet. "; !strings.Contains(text.Verdict, want) || len(text.NotChecked) != 1 || !slices.Equal(text.NotChecked[0].Names, []string{"shop (maven)"}) {
		t.Errorf("Maven only: %q %+v", text.Verdict, text.NotChecked)
	}
	text = NewPublisherText(model.Findings{PublisherAdvisories: &model.PublisherAdvisories{State: "partial", Packages: 2, PackagesChecked: 1, Repositories: 2, RepositoriesAnswered: 1,
		NotChecked: append([]model.PublisherNotChecked{{Ecosystem: "npm", Package: "x", Reason: "failed"}}, maven...)}})
	if want := "The check is not complete: 1 public package not checked, publishers of Maven packages not asked yet."; !strings.Contains(text.Verdict, want) || len(text.NotChecked) != 2 {
		t.Errorf("beside npm: %q %+v", text.Verdict, text.NotChecked)
	}
}
