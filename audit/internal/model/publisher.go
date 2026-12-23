package model

import (
	"path"
	"slices"
	"strings"
)

// SourcePublisher is the source of an advisory read from the package publisher's own repository.
const SourcePublisher = "publisher"

// PublisherEntry is one package entry of a publisher's advisory, as written.
type PublisherEntry struct {
	Ecosystem string `json:"ecosystem"`
	Package   string `json:"package"`
	Range     string `json:"range"`
	Patched   string `json:"patched,omitempty"`
}

// PublisherStatement says where a publisher's advisory comes from and what the publisher wrote.
type PublisherStatement struct {
	Repository string           `json:"repository"`
	Published  string           `json:"published_at,omitempty"`
	Entries    []PublisherEntry `json:"entries"`
}

// PublisherAdvisories is the state of the check with the publishers. It is nil when no check was
// asked for, which means not checked.
type PublisherAdvisories struct {
	State string `json:"state"`
	// From and To span the times at which repositories or the cache answered.
	From                 string `json:"from,omitempty"`
	To                   string `json:"to,omitempty"`
	Packages             int    `json:"packages"`
	PackagesChecked      int    `json:"packages_checked"`
	Repositories         int    `json:"repositories"`
	RepositoriesAnswered int    `json:"repositories_answered"`
	// NotChecked and Undecided are open questions; neither reads as clean.
	NotChecked []PublisherNotChecked `json:"not_checked"`
	Undecided  []PublisherUndecided  `json:"undecided"`
}

// PublisherNotChecked is a package or a project that was not checked. A package that a public
// registry serves has no project, and a project without a package has a reason of its own.
type PublisherNotChecked struct {
	Project      string   `json:"project,omitempty"`
	Ecosystem    string   `json:"ecosystem"`
	Package      string   `json:"package,omitempty"`
	Version      string   `json:"version,omitempty"`
	Repositories []string `json:"repositories,omitempty"`
	Reason       string   `json:"reason"`
	Cause        string   `json:"cause,omitempty"`
}

// PublisherUndecided is an advisory whose text does not settle whether it affects an installed
// version. EveryVersion marks a text that settles no version at all.
type PublisherUndecided struct {
	Project   string `json:"project"`
	Ecosystem string `json:"ecosystem"`
	Package   string `json:"package"`
	Version   string `json:"version"`
	ID        string `json:"id"`
	Severity  string `json:"severity"`
	URL       string `json:"url"`
	PublisherStatement
	EveryVersion bool `json:"every_version,omitempty"`
}

// PublisherID is the ID of a publisher's own advisory, which its page is named after, and empty for
// another source. IDs can lack it: they are the audit tool's when that reports the same advisory.
func (a Advisory) PublisherID() string {
	if id := path.Base(a.URL); a.Source == SourcePublisher && strings.HasPrefix(id, "GHSA-") {
		return id
	}
	return ""
}

// PublisherOnly reports whether OSV does not have a publisher's advisory. It is nil for another
// source, and when OSV was not asked or did not answer.
func (a Advisory) PublisherOnly() *bool {
	if a.Source != SourcePublisher || a.Enrichment == nil {
		return nil
	}
	switch a.Enrichment.Status.OSV {
	case "fetched", "cached", "not_found":
		return new(a.Enrichment.OSV == nil)
	}
	return nil
}

// PublisherMark is the words that mark a publisher's advisory in the text outputs, and empty for
// another source.
func (a Advisory) PublisherMark() string {
	only := a.PublisherOnly()
	switch {
	case a.Source != SourcePublisher:
		return ""
	case only == nil:
		return "from the publisher, not compared with OSV"
	case *only:
		return "publisher only"
	}
	return "from the publisher"
}

// ToolLibraries returns the libraries without the advisories that come from publishers only.
func ToolLibraries(libraries []Library) []Library {
	out := slices.Clone(libraries)
	for i := range out {
		out[i].Advisories = slices.DeleteFunc(slices.Clone(out[i].Advisories), func(a Advisory) bool { return a.Source == SourcePublisher })
	}
	return out
}
