package report

import (
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestPublisherAdvisoriesValid(t *testing.T) {
	statement := model.PublisherStatement{Repository: "o/r", Entries: []model.PublisherEntry{{Ecosystem: "npm", Package: "p", Range: "<1"}}}
	check := func() *model.PublisherAdvisories {
		return &model.PublisherAdvisories{State: "partial", NotChecked: []model.PublisherNotChecked{{Ecosystem: "npm", Package: "p", Reason: "no_repository"}},
			Undecided: []model.PublisherUndecided{{Project: ".", Ecosystem: "npm", Package: "p", Version: "1.0.0", ID: "GHSA-2222-2222-2222",
				Severity: "high", URL: "https://github.com/o/r", PublisherStatement: statement}}}
	}
	for name, change := range map[string]func(*model.PublisherAdvisories){
		"":                 func(*model.PublisherAdvisories) {},
		"unknown state":    func(c *model.PublisherAdvisories) { c.State = "clean" },
		"open but done":    func(c *model.PublisherAdvisories) { c.State = "done" },
		"no entry list":    func(c *model.PublisherAdvisories) { c.Undecided[0].Entries = nil },
		"no list":          func(c *model.PublisherAdvisories) { c.NotChecked = nil },
		"path in a cause":  func(c *model.PublisherAdvisories) { c.NotChecked[0].Cause = "open /Users/a/b" },
		"absolute project": func(c *model.PublisherAdvisories) { c.Undecided[0].Project = "/a" },
		"no link":          func(c *model.PublisherAdvisories) { c.Undecided[0].URL = "javascript:alert(1)" },
		"control character": func(c *model.PublisherAdvisories) {
			c.Undecided[0].Entries = []model.PublisherEntry{{Range: "<1\x1b"}}
		},
	} {
		c := check()
		change(c)
		if got := validPublisherAdvisories(model.Findings{PublisherAdvisories: c}); got != (name == "") {
			t.Errorf("%q: valid %t", name, got)
		}
	}
	open := check()
	open.Undecided[0].Entries = []model.PublisherEntry{}
	if !validPublisherAdvisories(model.Findings{PublisherAdvisories: open}) {
		t.Error("an open advisory without entries is refused")
	}
	a := model.Advisory{IDs: []string{"GHSA-2222-2222-2222"}, Severity: "high", Source: model.SourcePublisher, Publisher: &statement}
	f := model.Findings{Projects: []model.Project{{Libraries: []model.Library{{Name: "p", Advisories: []model.Advisory{a}}}}}}
	if !safeLibrary(f.Projects[0].Libraries[0]) || validPublisherAdvisories(f) {
		t.Error("a publisher's advisory without the check is accepted")
	}
	a.Publisher = nil
	if safeLibrary(model.Library{Name: "p", Advisories: []model.Advisory{a}}) {
		t.Error("a publisher's advisory without its statement is accepted")
	}
}
