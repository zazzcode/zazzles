package digest

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/publisher"
)

// PublisherTerm names the check with the packages' own publishers among the run conditions.
const PublisherTerm = "Publisher advisories"

// publisherRowsShown is how many packages or names a list of the section shows.
const publisherRowsShown = 10

// PublisherText is what the text outputs say about the check with the packages' own publishers.
// Without the check it says "not checked", never "none".
type PublisherText struct {
	// Verdict is one line and Condition one run condition. Complete is set when every installed
	// package was checked and every advisory decided.
	Verdict, Condition string
	Complete, Asked    bool
	Found              []PublisherFound
	NotChecked         []PublisherGap
	Undecided          []model.PublisherUndecided
	open               string
	// notBuilt is set when the run has only projects whose publishers Audit does not ask yet.
	notBuilt string
}

// PublisherFound is a record with the advisories that its publisher lists.
type PublisherFound struct {
	Project, Name, Version, Fix string
	Advisories                  []model.Advisory
}

// PublisherGap is why packages or projects were not checked, with their names.
type PublisherGap struct {
	Reason string
	Names  []string
}

// PublisherLimits are the cases that a check without a gap can still miss.
var PublisherLimits = []string{
	"A part of a larger project can be announced in the main project's repository. Audit finds that place when the vendor is known to it, or when GitHub's database already has an advisory for the package. The first advisory can be missed.",
	"A publisher can announce some advisories in one repository and others in a second place.",
	"A Python name that mixes `-`, `_` and `.` may not be found in GitHub's database.",
	"A package that an upgrade newly brings in was not checked. Run Audit again after the upgrade.",
	"An advisory whose text settles no version at all is listed as undecided and does not hold back a target.",
}

// publisherReasons words each reason, in the order shown.
var publisherReasons = []struct{ code, text string }{
	{tokenRefused, "GitHub refused the token"},
	{publisher.RateLimited, "GitHub's rate limit was reached"},
	{publisher.NPMRegistry, "The npm registry's rate limit was reached"},
	{"offline", "Offline, and no saved answer"},
	{"failed", "The lookup failed"},
	{"no_access", "GitHub gave no access"},
	{"repository_not_found", "The repository was not found"},
	{"published_elsewhere", "Its known advisories are published in another place"},
	{"no_repository", "The package names no repository"},
	{"not_on_github", "The repository is not on GitHub"},
	{"not_public", "Not proven to come from a public registry, so nobody was asked"},
	{"project_not_audited", "The project was not audited"},
	{"inventory_incomplete", "The lockfile or the requirements hold entries that were not checked"},
}

// tokenRefused words the no_access rows of a refused token apart, as the cause publisher.NPMRegistry
// does the rate_limited rows of npm's limit. Neither is a saved reason.
const tokenRefused = "token_refused"

// stoppedEarly follows the counts of a check that another run can finish differently.
const stoppedEarly = "This check stopped early. Do not compare the counts of this audit with the counts of another audit."

func publisherReason(n model.PublisherNotChecked) string {
	if n.Reason == publisher.NoAccess && n.Cause == publisher.TokenRefused {
		return tokenRefused
	}
	if n.Reason == publisher.RateLimited && n.Cause == publisher.NPMRegistry {
		return publisher.NPMRegistry
	}
	return n.Reason
}

// PublisherLimitedBy tells whose rate limit left packages open. A row without a cause is GitHub's.
func PublisherLimitedBy(c model.PublisherAdvisories) (github, npm bool) {
	for _, n := range c.NotChecked {
		reason := publisherReason(n)
		github, npm = github || reason == publisher.RateLimited, npm || reason == publisher.NPMRegistry
	}
	return github, npm
}

func publisherLimit(c model.PublisherAdvisories) string {
	switch github, npm := PublisherLimitedBy(c); {
	case github && npm:
		return "stopped by the rate limits of GitHub and the npm registry"
	case npm:
		return "stopped by the npm registry's rate limit"
	}
	return "stopped by GitHub's rate limit"
}

// PublisherTokenRefused says that GitHub refused the token and what to do, and is empty otherwise.
func PublisherTokenRefused(c model.PublisherAdvisories) string {
	packages := 0 // A package that GitHub was asked about has one row.
	for _, n := range c.NotChecked {
		if publisherReason(n) == tokenRefused {
			packages++
		}
	}
	if packages == 0 {
		return ""
	}
	were := "were"
	if packages == 1 {
		were = "was"
	}
	return fmt.Sprintf("GitHub refused the token in `%s` (HTTP 401), so %s %s not checked. Renew the token or unset the variable, then run Audit again.",
		publisher.TokenVar, quantity(packages, "public package"), were)
}

// lastingCauses are the failures that another run repeats: Audit's own limits on an answer.
var lastingCauses = []string{publisher.TooManyPages, publisher.UnexpectedRedirect, publisher.UnrecognizedResponse}

// publisherStoppedEarly reports a package that was left open by the limit, by a failed lookup, by a
// refused token or for want of a saved answer. The other reasons and causes are the same in every run.
func publisherStoppedEarly(c model.PublisherAdvisories) bool {
	return slices.ContainsFunc(c.NotChecked, func(n model.PublisherNotChecked) bool {
		return slices.Contains([]string{publisher.RateLimited, publisher.NPMRegistry, publisher.Offline, publisher.Failed, tokenRefused}, publisherReason(n)) &&
			!slices.Contains(lastingCauses, n.Cause)
	})
}

// NewPublisherText words the check of a bundle.
func NewPublisherText(f model.Findings) PublisherText {
	const start = "Publishers' own advisories: "
	const missing = "An advisory that only a package's publisher lists would be missing here."
	c := f.PublisherAdvisories
	names, only := model.InventoryEcosystems(f.Projects)
	if c == nil {
		t := PublisherText{Verdict: start + "not checked. " + missing, Condition: "not checked (`--publisher-advisories` was not used)."}
		switch {
		case only:
			t.notBuilt = publishersNotAsked(names) + "."
			t.Verdict, t.Condition = start+"not checked. "+t.notBuilt+" "+missing, "not checked; "+t.notBuilt
		case len(names) > 0:
			t.Verdict += " " + publishersNotAsked(names) + "."
			t.Condition += " " + publishersNotAsked(names) + ", with or without it."
		}
		return t
	}
	t := PublisherText{Asked: true, Complete: c.State == "done", Undecided: c.Undecided, NotChecked: publisherGaps(c.NotChecked), Found: publisherFound(f)}
	t.open = publisherOpen(*c)
	found := publisherCounts(f)
	if found == "" && len(t.Found) > 0 {
		found = "they list more than the audit tool reports, and OSV has it too"
	} else if found == "" {
		found = "for the packages that were checked, they list no further advisory that affects an installed version"
		if len(c.Undecided) > 0 {
			found = "for the packages that were checked, they list no further advisory that is sure to affect an installed version"
		}
	}
	labels := notAskedOf(*c)
	if only {
		labels = names
	}
	onlyNotAsked := len(labels) > 0 && len(t.Found) == 0 && c.PackagesChecked == 0 &&
		!slices.ContainsFunc(c.NotChecked, func(n model.PublisherNotChecked) bool { return !ofInventory(n.Ecosystem) })
	switch {
	case onlyNotAsked:
		t.Verdict = start + "not checked. " + publishersNotAsked(labels) + ". " + missing
		t.notBuilt = publishersNotAsked(labels) + "."
	case c.State == "nothing_to_ask":
		t.Verdict = start + "not checked. There was nobody to ask, because no installed package is proven public: " + t.open + "."
	case t.Complete:
		t.Verdict = start + found + "."
	case c.PackagesChecked == 0 && len(t.Found) == 0:
		t.Verdict = start + "not checked: " + t.open + "."
	default:
		t.Verdict = start + found + ". The check is not complete: " + t.open + "."
	}
	if refused := PublisherTokenRefused(*c); refused != "" {
		t.Verdict += " " + refused
	}
	if publisherStoppedEarly(*c) {
		t.Verdict += " " + stoppedEarly
	}
	state := map[string]string{"done": "complete", "partial": "not complete", "rate_limited": publisherLimit(*c), "failed": "failed",
		"offline": "offline, saved answers only", "nothing_to_ask": "nobody to ask"}[c.State]
	t.Condition = fmt.Sprintf("%s; %d of %s answered; %d of %s checked", state, c.RepositoriesAnswered, quantity(c.Repositories, "repository"),
		c.PackagesChecked, quantity(c.Packages, "public package"))
	if onlyNotAsked {
		t.Condition = "not checked; " + publishersNotAsked(labels)
	} else if t.open != "" {
		t.Condition += "; " + t.open
	}
	if from, to := publisherTime(c.From), publisherTime(c.To); from != "" && from != to {
		t.Condition += "; answers from " + from + " to " + to
	} else if from != "" {
		t.Condition += "; answers from " + from
	}
	t.Condition += "."
	return t
}

// Note follows a sentence that would read as clean. It is empty after a complete check.
func (t PublisherText) Note() string {
	switch {
	case t.notBuilt != "":
		return t.notBuilt
	case !t.Asked:
		return "The packages' own publishers were not asked."
	case !t.Complete:
		return "The check with the packages' own publishers is not complete."
	}
	return ""
}

func publisherTime(value string) string {
	when, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return ""
	}
	return when.UTC().Format("2006-01-02 15:04 UTC")
}

// publisherCounts words the advisories that OSV does not have, by band, and those not compared.
func publisherCounts(f model.Findings) string {
	totals := f.Totals
	if totals == nil || totals.PublisherOnly == nil {
		totals = new(model.ComputeTotals(f))
	}
	var parts []string
	advisories := func(n int) string {
		if n == 1 {
			return "advisory"
		}
		return "advisories"
	}
	n := *totals.PublisherOnly
	for _, band := range []struct {
		n    int
		name string
	}{{n.Critical, "critical"}, {n.High, "high"}, {n.Moderate, "moderate"}, {n.Low, "low"}, {n.Info, "info"}, {n.Unknown, "unknown-severity"}} {
		if band.n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", band.n, band.name))
		}
	}
	text := ""
	if len(parts) > 0 {
		text = strings.Join(parts, ", ") + " " + advisories(n.Total()) + " listed by the publisher only, not by OSV"
	}
	if open := totals.PublisherNotCompared; open != nil && *open > 0 {
		if text != "" {
			text += "; "
		}
		text += quantity(*open, "advisory") + " listed by the publisher and not compared with OSV"
	}
	return text
}

// notAskedOf names the ecosystems of the rows whose packages come from an inventory. Rule: Audit asks no
// publisher of such a package, so the recorded reason, which speaks of a proof or a lockfile, is not
// the reader's answer.
func notAskedOf(c model.PublisherAdvisories) []string {
	var labels []string
	for _, n := range c.NotChecked {
		if label := ecosystemName(n.Ecosystem); ofInventory(n.Ecosystem) && !slices.Contains(labels, label) {
			labels = append(labels, label)
		}
	}
	return labels
}

func publishersNotAsked(labels []string) string {
	return "Audit does not ask the publishers of " + andList(labels) + " packages yet"
}

// publisherOpen counts what the check leaves open. A package counts once, whatever its versions.
func publisherOpen(c model.PublisherAdvisories) string {
	type name struct{ ecosystem, name string }
	packages, private, projects, undecided := map[name]bool{}, map[name]bool{}, map[name]bool{}, map[string]bool{}
	for _, n := range c.NotChecked {
		// Without a known registry the ecosystem stands for itself, so every package is counted.
		at := name{cmp.Or(model.PackageURLType(n.Ecosystem), n.Ecosystem), n.Package}
		switch {
		case ofInventory(n.Ecosystem):
		case n.Package == "":
			projects[name{n.Ecosystem, n.Project}] = true
		case n.Reason == "not_public":
			private[at] = true
		default:
			packages[at] = true
		}
	}
	for _, u := range c.Undecided {
		undecided[u.ID] = true
	}
	var parts []string
	if n := len(packages); n > 0 {
		parts = append(parts, quantity(n, "public package")+" not checked")
	}
	if n := len(private); n > 0 {
		parts = append(parts, quantity(n, "package")+" not proven public")
	}
	if n := len(projects); n > 0 {
		parts = append(parts, quantity(n, "project")+" not audited or not fully read")
	}
	if n := len(undecided); n > 0 {
		parts = append(parts, quantity(n, "advisory")+" undecided")
	}
	if labels := notAskedOf(c); len(labels) > 0 {
		parts = append(parts, "publishers of "+andList(labels)+" packages not asked yet")
	}
	return strings.Join(parts, ", ")
}

func publisherGaps(rows []model.PublisherNotChecked) []PublisherGap {
	var out []PublisherGap
	for _, reason := range publisherReasons {
		gap := PublisherGap{Reason: reason.text}
		// One name in two registries is two packages.
		ecosystems, listed := map[string]string{}, map[string]bool{}
		for _, n := range rows {
			if publisherReason(n) != reason.code || ofInventory(n.Ecosystem) {
				continue
			}
			name := n.Package
			if name == "" {
				name = n.Project + " (" + n.Ecosystem + ")"
			} else if first, seen := ecosystems[name]; !seen {
				ecosystems[name] = n.Ecosystem
			} else if first != n.Ecosystem && !model.SameRegistry(first, n.Ecosystem) {
				name += " (" + n.Ecosystem + ")"
			}
			if !listed[name] {
				listed[name] = true
				gap.Names = append(gap.Names, name)
			}
		}
		if len(gap.Names) > 0 {
			out = append(out, gap)
		}
	}
	notAsked := PublisherGap{Reason: "Audit does not ask the publishers of these packages yet"}
	for _, n := range rows {
		if name := n.Project + " (" + n.Ecosystem + ")"; ofInventory(n.Ecosystem) && !slices.Contains(notAsked.Names, name) {
			notAsked.Names = append(notAsked.Names, name)
		}
	}
	if len(notAsked.Names) > 0 {
		out = append(out, notAsked)
	}
	return out
}

func publisherFound(f model.Findings) (out []PublisherFound) {
	for _, p := range f.Projects {
		for _, l := range p.Libraries {
			row := PublisherFound{Project: p.Dir, Name: l.Name, Version: l.Version, Fix: publisherFix(l)}
			for _, a := range l.Advisories {
				if a.Source == model.SourcePublisher {
					row.Advisories = append(row.Advisories, a)
				}
			}
			if len(row.Advisories) > 0 {
				slices.SortStableFunc(row.Advisories, func(a, b model.Advisory) int {
					return cmp.Compare(model.SeverityRank(publisherBand(b)), model.SeverityRank(publisherBand(a)))
				})
				out = append(out, row)
			}
		}
	}
	slices.SortStableFunc(out, func(a, b PublisherFound) int {
		return cmp.Compare(model.SeverityRank(publisherBand(b.Advisories[0])), model.SeverityRank(publisherBand(a.Advisories[0])))
	})
	return out
}

// publisherBand is the band the counts use.
func publisherBand(a model.Advisory) string {
	if band := model.AdvisoryBand(a); band != "medium" {
		return band
	}
	return "moderate"
}

func publisherFix(l model.Library) string {
	text := "the publisher names no release that clears it"
	switch {
	case l.Fix.Target != "" && (l.Fix.Package == "" || l.Fix.Package == l.Name):
		text = "fix " + span(l.Fix.Target)
	case l.Fix.Target != "":
		text = "the audit tool upgrades " + span(l.Fix.Package) + " to " + span(l.Fix.Target)
	}
	if n := len(l.Fix.Unresolved); n > 0 && l.Fix.Target != "" {
		text += ", which leaves " + quantity(n, "advisory") + " open"
	}
	return text
}

// Section is the section of a summary without a digest.
func (t PublisherText) Section() string {
	var b strings.Builder
	t.write(&b, false)
	return b.String()
}

// write writes the section of digest.md and summary.md. Collapsed, it keeps the counts.
func (t PublisherText) write(b *strings.Builder, collapsed bool) {
	if !t.Asked {
		return
	}
	b.WriteString("## " + PublisherTerm + "\n\n")
	if collapsed {
		b.WriteString("- Collapsed. " + strings.TrimPrefix(t.Verdict, "Publishers' own advisories: ") + " Packages and reasons: `report.html`.\n\n")
		return
	}
	line := func(text string) { b.WriteString("- " + text + "\n") }
	for i, f := range t.Found {
		if i == publisherRowsShown {
			line(quantity(len(t.Found)-i, "more package version") + " in `report.html`.")
			break
		}
		var links []string
		for n, a := range f.Advisories {
			if n == 4 {
				links = append(links, fmt.Sprintf("%d more", len(f.Advisories)-n))
				break
			}
			links = append(links, publisherLink(publisherBand(a), a.ID(), a.URL)+", "+a.PublisherMark())
		}
		line(span(f.Name) + " " + span(f.Version) + " in " + span(f.Project) + ": " + f.Fix + ". " + strings.Join(links, "; ") + ".")
	}
	for _, g := range t.NotChecked {
		names, rest := capList(g.Names, publisherRowsShown)
		text := "Not checked. " + g.Reason + ": " + strings.Join(spans(names), ", ")
		if rest > 0 {
			text += fmt.Sprintf(" and %d more", rest)
		}
		line(text + ".")
	}
	for i, u := range t.Undecided {
		if i == publisherRowsShown {
			line(fmt.Sprintf("%d more undecided in", len(t.Undecided)-i) + " `report.html`.")
			break
		}
		line("Undecided. " + span(u.Package) + " " + span(u.Version) + " in " + span(u.Project) + ": the text of " + publisherLink(u.Severity, u.ID, u.URL) +
			" does not settle whether it is affected. Read the advisory.")
	}
	line("What this check can miss: \"Coverage and limits\" in `report.html`.")
	b.WriteString("\n")
}

func publisherLink(severity, id, url string) string {
	text := codeText(severity) + " "
	if model.AdvisoryURL(url) == "" || strings.ContainsAny(url, "() <>`|\\") {
		return text + span(id)
	}
	return text + "[" + strings.NewReplacer("[", "", "]", "").Replace(codeText(id)) + "](" + url + ")"
}
