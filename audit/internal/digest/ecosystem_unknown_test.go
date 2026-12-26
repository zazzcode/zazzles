package digest

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestUnknownEcosystemIsRefused(t *testing.T) {
	t.Run("manifest", func(t *testing.T) {
		header := newHeader(Input{Findings: model.Findings{Projects: []model.Project{{Dir: "a", Ecosystem: "zz-unknown"}, {Dir: "a", Ecosystem: "python"}, {Dir: "a", Ecosystem: "pnpm"}}}})
		want := map[string]string{"zz-unknown": "", "python": "a/requirements.txt", "pnpm": "a/package.json"}
		for _, p := range header.Projects {
			if p.Manifest != want[p.Ecosystem] {
				t.Errorf("%s: manifest %q, want %q", p.Ecosystem, p.Manifest, want[p.Ecosystem])
			}
		}
		for ecosystem, want := range map[string]string{"zz-unknown": "a", "npm": "a/package.json", "": "a/package.json", "php": "a/composer.json", "composer": "a/composer.json"} {
			if got := ManifestPath(ecosystem, "a", ""); got != want {
				t.Errorf("%q: %q, want %q", ecosystem, got, want)
			}
		}
	})
	t.Run("version policy", func(t *testing.T) {
		b := newProjectBuilder(Input{}, 0, model.Project{Ecosystem: "zz-unknown"}, nil, nil, false)
		// Text order, as for versions that cannot be read.
		if b.policy.Compare != nil || b.changeSize("1.0.0", "1.1.0") != "unknown" || b.compare("1.10.0", "1.9.0") >= 0 {
			t.Error("the versions were compared as npm's")
		}
		b = newProjectBuilder(Input{}, 0, model.Project{Ecosystem: "npm"}, nil, nil, false)
		if b.changeSize("1.0.0", "1.1.0") != "minor" || b.compare("1.10.0", "1.9.0") <= 0 {
			t.Error("npm lost its versions")
		}
	})
	t.Run("publisher check", func(t *testing.T) {
		row := func(ecosystem string) model.PublisherNotChecked {
			return model.PublisherNotChecked{Ecosystem: ecosystem, Package: "left", Reason: "no_repository"}
		}
		// The same name in two unknown ecosystems is two packages, in the count and in the list.
		unknown := &model.PublisherAdvisories{State: "partial", NotChecked: []model.PublisherNotChecked{row("zz-unknown"), row("zz-unknown"), row("zz-other")}}
		if got := publisherOpen(*unknown); got != "2 public packages not checked" {
			t.Errorf("open: %q", got)
		}
		if got := NewPublisherText(model.Findings{PublisherAdvisories: unknown}).Verdict; !strings.Contains(got, "not checked: 2 public packages not checked.") {
			t.Errorf("verdict: %q", got)
		}
		if got := publisherOpen(model.PublisherAdvisories{NotChecked: []model.PublisherNotChecked{row("npm"), row("yarn"), row("python")}}); got != "2 public packages not checked" {
			t.Errorf("open: %q", got)
		}
		if got := publisherGaps([]model.PublisherNotChecked{row("zz-unknown"), row("zz-other")}); len(got) != 1 || len(got[0].Names) != 2 {
			t.Errorf("two unknown registries are one: %+v", got)
		}
		if got := publisherGaps([]model.PublisherNotChecked{row("npm"), row("yarn")}); len(got) != 1 || len(got[0].Names) != 1 {
			t.Errorf("one npm package is two: %+v", got)
		}
	})
}
