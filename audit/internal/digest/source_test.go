package digest

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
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
		if c.want != "" && !strings.Contains(text, ", "+c.want+"; copies not computed (") || c.want == "" && strings.Contains(text, ", Maven packages") {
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
	for _, want := range []string{"Project `api` (python): tool ``; copies not computed (no companion).", "Project `shop` (maven): tool ``; copies not computed (the project failed)."} {
		if !strings.Contains(text, want) {
			t.Errorf("the run conditions lack %q:\n%s", want, text)
		}
	}
	// digest.md and the saved findings give the same totals.
	parsed, err := ParseTotals([]byte(text))
	direct := Build(in).Header.Totals()
	if err != nil || parsed.NotComputed != 2 || direct.NotComputed != 2 || !slices.Equal(parsed.Limits, direct.Limits) ||
		!slices.Equal(direct.Limits, []string{"shop (maven): the project failed, so the totals leave this project out"}) {
		t.Errorf("limits %q and %q, %v", parsed.Limits, direct.Limits, err)
	}
}

// TestFailedInventoryProject checks that a project that failed is neither called resolved nor said to wait
// for a part of Audit, and that the reader learns the way out only when the run saved a sign for it.
func TestFailedInventoryProject(t *testing.T) {
	const way = "The project's own build can write an inventory of its packages as CycloneDX JSON, also of those from a private repository. Audit reads the file with " +
		"`--java-inventory api=<file>`. See \"Java inventory from the build\" in `docs/audit/guides/running.md`."
	source := &InventorySource{Level: "resolved", Manifest: "api/pom.xml", SHA256: "0123456789abcdef", Incomplete: true}
	for _, c := range []struct {
		name, ecosystem, status, reason string
		input                           ProjectInput
		found, condition                string
		way                             int
	}{
		{"packages missing", "maven", "failed", "a is missing.", ProjectInput{Inventory: source, State: &InventoryState{Status: "failed", NotHeld: true}}, "Not audited: `a is missing`. This is not a clean result. " + checkNames + way,
			"Maven packages read by Audit from `api/pom.xml`, not completely, inventory `sha256:01234567`; copies not computed (the project failed).\n", 2},
		{"a declaration not read", "maven", "failed", "x has no version", ProjectInput{Inventory: &InventorySource{Level: "resolved", Manifest: "api/pom.xml", Incomplete: true}, State: &InventoryState{Status: "failed", NotRead: true}},
			"This is not a clean result. Correct the declarations that the reason names, at the place that it gives, and run Audit again. Only when the build sets a missing value on its command line, in `settings.xml` or in `.mvn/maven.config`, " +
				"supply an inventory that the build writes as CycloneDX JSON, with `--java-inventory api=<file>`.\n", "copies not computed (the project failed).\n", 0},
		{"another failure", "maven", "failed", "canceled", ProjectInput{}, "Not audited: `canceled`. This is not a clean result.\n", "tool ``; copies not computed (the project failed).\n", 0},
		{"no inventory", "jvm", "unsupported", "unsupported ecosystem: jvm", ProjectInput{}, "Not audited: `Audit does not read Gradle build files`. This is not a clean result. " + way,
			"tool ``; copies not computed (the project was not audited).\n", 2},
		{"another ecosystem", "ruby", "unsupported", "unsupported ecosystem: ruby", ProjectInput{}, "Not audited: `unsupported ecosystem: ruby`. This is not a clean result.\n",
			"tool ``; copies not computed (no companion).\n", 0},
		{"a repository not read", "maven", "audited", "", ProjectInput{Inventory: &InventorySource{Level: "resolved", Manifest: "api/pom.xml"}, State: &InventoryState{Status: "audited", OtherRepository: true}}, "No known advisories found.",
			"copies not computed (not built yet for Maven). A package from a repository that Audit does not read can be missing. " + way, 1},
	} {
		text, _ := rendered(t, Input{Findings: model.Findings{Projects: []model.Project{project("api", c.ecosystem, c.status, c.reason)}}, Projects: []ProjectInput{c.input}})
		if !strings.Contains(text, c.found) || !strings.Contains(text, c.condition) || strings.Count(text, way) != c.way {
			t.Errorf("%s: want %q, %q and the way out %d times:\n%s", c.name, c.found, c.condition, c.way, text)
		}
	}
}

// TestStateOf reads the state of a project from what the run saved, and says where its packages are.
func TestStateOf(t *testing.T) {
	held, missing := inventory.Package{Name: "g:a", Version: "1"}, inventory.Package{Name: "g:b", Version: "1", Missing: "g:b:1"}
	saved := func(limit string, packages ...inventory.Package) *inventory.Inventory {
		i := &inventory.Inventory{Level: inventory.Resolved, Modules: []inventory.Module{{Path: ".", Packages: packages}}}
		if limit != "" {
			i.Limits = []inventory.Limit{{Kind: limit, Subjects: []string{"x"}}}
		}
		return i
	}
	const packages, failed = "; findings.json has each vulnerable package with its paths and fix target", "; the project failed, and its reason is in findings.json"
	found := []model.Library{{Name: "g:a", Version: "1"}}
	var all []NamedState
	for _, c := range []struct {
		name, ecosystem, status, reason string
		libraries                       []model.Library
		saved                           *inventory.Inventory
		want                            InventoryState
		where                           string
	}{
		{"audited", "maven", "audited", "", found, saved("", held), InventoryState{Packages: true}, packages},
		{"clean", "maven", "audited", "", nil, saved("", held), InventoryState{Packages: true, Clean: true}, "; no vulnerable package was found"},
		{"unchecked", "maven", "failed", "x", nil, saved("", held, missing), InventoryState{Packages: true, Clean: true, NotHeld: true}, failed},
		{"empty", "maven", "audited", "", nil, saved(""), InventoryState{}, ""},
		{"unreadable", "maven", "audited", "", found, nil, InventoryState{Packages: true}, packages},
		{"part", "maven", "failed", "x", found, saved("", held, missing), InventoryState{Packages: true, NotHeld: true}, packages + failed},
		{"nothing", "maven", "failed", "x", nil, saved("", missing), InventoryState{NotHeld: true}, failed},
		{"parent", "maven", "failed", "Not on Maven Central, and Audit reads no other repository: g/p/1/p-1.pom", nil, nil, InventoryState{NotHeld: true}, failed},
		{"file", "maven", "failed", "x", nil, saved(inventory.DeclarationsNotRead), InventoryState{NotRead: true}, failed},
		{"repository", "maven", "audited", "", found, saved("repositories_not_contacted", held), InventoryState{Packages: true, OtherRepository: true}, packages},
		{"gradle", "jvm", "unsupported", "x", nil, nil, InventoryState{Unread: true}, ", and the project was not audited"},
	} {
		c.want.Status = c.status
		got := StateOf(model.Project{Dir: c.name, Ecosystem: c.ecosystem, Status: c.status, Reason: c.reason, Libraries: c.libraries}, c.saved)
		if where := WhereInstead([]NamedState{{c.name, got}}); got != c.want || where != c.where {
			t.Errorf("%s: %+v, %q", c.name, got, where)
		}
		all = append(all, NamedState{c.name, got})
	}
	if got, want := WhereInstead(all), "; findings.json has each vulnerable package of audited, unreadable, part and repository with its paths and fix target; no vulnerable package was found in clean; unchecked, part, nothing, parent and file failed, and the reason is in findings.json; Audit did not read gradle"; got != want {
		t.Errorf("%q, want %q", got, want)
	}
}

// TestOptionsThatDoNothing checks that an option is named only for the projects that it does something for.
func TestOptionsThatDoNothing(t *testing.T) {
	const publishers, archives = "Audit does not ask the publishers of Maven packages yet", "Audit does not inspect the archives of Maven packages yet"
	for _, c := range []struct {
		ecosystems []string
		want       []string
		order      bool
	}{
		{[]string{"maven", "ruby"}, []string{"Publisher advisories: not checked; " + publishers + ".\n", "Vendored contents: not inspected; " + archives + ".\n",
			"Unit: advisory and package version. Audit does not count installed copies for Maven yet.\n"}, false},
		{[]string{"npm", "maven"}, []string{"not checked (`--publisher-advisories` was not used). " + publishers + ", with or without it.\n",
			"not inspected (`--inspect-artifacts` off). " + archives + ", with or without it.\n", "Unit: **affected copy**"}, true},
		{[]string{"jvm", "ruby"}, []string{"Publisher advisories: not checked; Audit does not ask the publishers of Gradle packages yet.\n",
			"Vendored contents: not inspected; Audit does not inspect the archives of Gradle packages yet.\n", "Audit does not count installed copies for Gradle yet.\n"}, false},
		{[]string{"npm", "maven", "jvm"}, []string{"Audit does not ask the publishers of Maven and Gradle packages yet, with or without it.\n"}, true},
		{[]string{"python"}, []string{"Publisher advisories: not checked (`--publisher-advisories` was not used).\n", "Vendored contents: not inspected (`--inspect-artifacts` off).\n"}, true},
	} {
		var in Input
		for _, e := range c.ecosystems {
			in.Findings.Projects = append(in.Findings.Projects, project(e, e, "audited", ""))
		}
		built := Build(in)
		data, _ := Render(built.Header, built.Records)
		text := string(data)
		for _, want := range c.want {
			if !strings.Contains(text, want) {
				t.Errorf("%v: no %q:\n%s", c.ecosystems, want, text)
			}
		}
		if order := strings.Contains(text, "Order: canonical ("); order != c.order || RenderSections(built.Header, nil, 0).Order != "" != c.order {
			t.Errorf("%v: order %v", c.ecosystems, order)
		}
	}
}

// TestFixTargetsLeaveAdvisoriesOpen counts the targets that clear only a part.
func TestFixTargetsLeaveAdvisoriesOpen(t *testing.T) {
	library := func(name string, unresolved ...string) model.Library {
		l := oneLibrary(name, "high")
		l.Fix = model.Fix{Available: true, Target: "2", Unresolved: unresolved}
		return l
	}
	for _, c := range []struct {
		libraries []model.Library
		want      string
	}{
		{[]model.Library{library("a", "X", "Y"), library("b"), library("c", "X")}, "for Maven yet. 3 packages have a fix target. For 2 of them, 3 matches of a package and an advisory are not shown to be cleared by the target. The adv"},
		{[]model.Library{library("a", "X")}, "for Maven yet. 1 package has a fix target. For it, 1 match of a package and an advisory is not shown to be cleared by the target. The adv"},
		{[]model.Library{library("a")}, "for Maven yet. 1 package has a fix target, which clears the known advisories of the installed version. The adv"},
		{[]model.Library{oneLibrary("a", "high")}, "for Maven yet. The adv"},
	} {
		if _, left := rendered(t, Input{Findings: model.Findings{Projects: []model.Project{project(".", "maven", "audited", "", c.libraries...)}}}); !strings.Contains(left, c.want) {
			t.Errorf("no %q:\n%s", c.want, left)
		}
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
