package cli

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
)

// The Dependency Audit user documentation. These tests read every page under it, so CI runs them
// when any page changes (tools/testselect resolves this literal).
const auditDocsDir = "../../docs/audit"

// The documentation tests find each topic on the page that owns it: rules on the pages under
// reference/rules/, fields on the data-format pages that findings-schema.md links.
const auditRulePages = "reference/rules/"

// auditPages returns every Markdown page under docs/audit by its slash path relative to that folder.
func auditPages(t *testing.T) map[string]string {
	t.Helper()
	pages := map[string]string{}
	err := filepath.WalkDir(auditDocsDir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(name, ".md") {
			return err
		}
		rel, err := filepath.Rel(auditDocsDir, name)
		if err == nil {
			pages[filepath.ToSlash(rel)] = string(get(t, name))
		}
		return err
	})
	if err != nil || len(pages) == 0 {
		t.Fatalf("no Dependency Audit documentation: %v", err)
	}
	return pages
}

type docSection struct {
	page  string
	level int
	body  string // the lines after the heading, up to the next heading at the same or a higher level
}

// markdownLines calls line for each line of doc with its heading level and title; a line that is
// not a heading, or that lies in fenced code, has level 0. A fence closes only on a line of its
// opening character at least as long as the opening run.
func markdownLines(doc string, line func(text string, level int, title string)) {
	var fence string
	for _, text := range strings.SplitAfter(doc, "\n") {
		trimmed := strings.TrimSpace(text)
		if fence != "" {
			if strings.HasPrefix(trimmed, fence) && strings.Trim(trimmed, fence[:1]) == "" {
				fence = ""
			}
			line(text, 0, "")
			continue
		}
		for _, mark := range []string{"`", "~"} {
			if run := len(trimmed) - len(strings.TrimLeft(trimmed, mark)); run >= 3 {
				fence = strings.Repeat(mark, run)
			}
		}
		raw := strings.TrimRight(text, "\r\n")
		level := len(raw) - len(strings.TrimLeft(raw, "#"))
		if fence != "" || level < 1 || level > 6 || !strings.HasPrefix(raw[level:], " ") {
			line(text, 0, "")
			continue
		}
		line(text, level, strings.TrimSpace(raw[level:]))
	}
}

// sectionsTitled returns the sections of doc headed exactly title, at any level.
func sectionsTitled(page, doc, title string) []docSection {
	var out []docSection
	open := -1
	markdownLines(doc, func(text string, level int, heading string) {
		if level > 0 {
			if open >= 0 && level <= out[open].level {
				open = -1
			}
			if heading == title {
				out = append(out, docSection{page: page, level: level})
				open = len(out) - 1
				return
			}
		}
		if open >= 0 {
			out[open].body += text
		}
	})
	return out
}

// ownText is a section's text before its first subsection.
func ownText(section docSection) string {
	var own strings.Builder
	done := false
	markdownLines(section.body, func(text string, level int, _ string) {
		done = done || level > 0
		if !done {
			own.WriteString(text)
		}
	})
	return own.String()
}

// ruleSections returns the sections headed title on the rule pages at the shallowest level that
// has one: a rule is one section, and a subheading of the same name inside another rule is not a
// copy of it.
func ruleSections(pages map[string]string, title string) []docSection {
	var found []docSection
	for _, page := range sortedPages(pages) {
		if strings.HasPrefix(page, auditRulePages) {
			found = append(found, sectionsTitled(page, pages[page], title)...)
		}
	}
	if len(found) == 0 {
		return nil
	}
	top := slices.MinFunc(found, func(a, b docSection) int { return a.level - b.level }).level
	return slices.DeleteFunc(found, func(s docSection) bool { return s.level != top })
}

// ruleSection finds the one rule headed title on the rule pages.
func ruleSection(t *testing.T, pages map[string]string, title string) (docSection, bool) {
	t.Helper()
	found := ruleSections(pages, title)
	if len(found) > 1 {
		t.Errorf("rule %s has %d sections on the rule pages; one page owns it", title, len(found))
	}
	if len(found) == 0 {
		return docSection{}, false
	}
	return found[0], true
}

// subsection finds the rule titled title inside parent, one or more levels deeper.
func subsection(parent docSection, title string) (docSection, bool) {
	found := sectionsTitled(parent.page, parent.body, title)
	if len(found) != 1 || found[0].level <= parent.level {
		return docSection{}, false
	}
	return found[0], true
}

// ruleProblems holds a rule's own text, before any subsection, to its reader-facing shape: what
// audit does, then what we recommend, then why.
func ruleProblems(title string, rule docSection) []string {
	var problems []string
	does, rest, found := strings.Cut(ownText(rule), "**What we recommend.**")
	described := false
	for _, line := range strings.Split(does, "\n") {
		described = described || strings.TrimSpace(line) != ""
	}
	if !described {
		problems = append(problems, fmt.Sprintf("%s lacks What audit does (%s)", title, rule.page))
	}
	if !found {
		problems = append(problems, fmt.Sprintf("%s lacks What we recommend (%s)", title, rule.page))
	}
	if !strings.Contains(rest, "**Why.**") {
		problems = append(problems, fmt.Sprintf("%s lacks Why after What we recommend (%s)", title, rule.page))
	}
	return problems
}

func checkRule(t *testing.T, title string, rule docSection) {
	t.Helper()
	for _, problem := range ruleProblems(title, rule) {
		t.Error(problem)
	}
}

var markdownLink = regexp.MustCompile(`\]\(([^)\s]+)\)`)

// links returns the local targets that body, on page, links to, relative to docs/audit and with
// their fragment.
func links(page, body string) []string {
	var out []string
	for _, match := range markdownLink.FindAllStringSubmatch(body, -1) {
		target := match[1]
		if strings.Contains(target, "://") || strings.HasPrefix(target, "#") {
			continue
		}
		file, fragment, hasFragment := strings.Cut(target, "#")
		resolved := path.Join(path.Dir(page), file)
		if hasFragment {
			resolved += "#" + fragment
		}
		out = append(out, resolved)
	}
	return out
}

// linksTo reports whether body links to one of the pages, with any fragment.
func linksTo(page, body string, targets map[string]bool) bool {
	for _, link := range links(page, body) {
		file, _, _ := strings.Cut(link, "#")
		if targets[file] {
			return true
		}
	}
	return false
}

func hasLink(page, body, target string) bool {
	for _, link := range links(page, body) {
		if link == target {
			return true
		}
	}
	return false
}

// fieldReference returns the data-format pages: findings-schema.md and the reference pages that
// its format table, the text before its first section, lists. Rule pages are not field references.
func fieldReference(pages map[string]string) map[string]bool {
	field := map[string]bool{"findings-schema.md": true}
	table, _, _ := strings.Cut(pages["findings-schema.md"], "\n## ")
	for _, link := range links("findings-schema.md", table) {
		file, _, _ := strings.Cut(link, "#")
		if strings.HasPrefix(file, "reference/") && !strings.HasPrefix(file, auditRulePages) && pages[file] != "" {
			field[file] = true
		}
	}
	return field
}

func sortedPages[V any](pages map[string]V) []string {
	names := make([]string, 0, len(pages))
	for name := range pages {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func TestSchemaDocumented(t *testing.T) {
	t.Run("data-format pages come from the format table", func(t *testing.T) {
		got := fieldReference(map[string]string{
			"findings-schema.md": "# Formats\n\n| [Manifest](reference/manifest.md#run) | [Rule](reference/rules/a.md) |\n\n" +
				"## Findings schema\n\nSee the [terms](reference/terms.md).\n",
			"reference/manifest.md": "# Manifest\n", "reference/terms.md": "# Terms\n", "reference/rules/a.md": "# Rules\n",
		})
		if want := map[string]bool{"findings-schema.md": true, "reference/manifest.md": true}; !maps.Equal(got, want) {
			t.Errorf("data-format pages %v, want %v", got, want)
		}
	})
	pages := auditPages(t)
	var doc strings.Builder
	for _, page := range sortedPages(fieldReference(pages)) {
		doc.WriteString(pages[page])
	}
	files := []string{"golden/vuln-nextjs.findings.json", "golden/monorepo.findings.json", "golden/mixed.findings.json",
		"golden/vuln-nextjs.run.json", "golden/threatbyte.findings.json", "golden/vuln-symfony.findings.json", "enrich/vuln-nextjs.enriched.findings.json"}
	for _, file := range files {
		var data any
		if err := json.Unmarshal(get(t, filepath.Join("../testdata", file)), &data); err != nil {
			t.Fatal(err)
		}
		var walk func(any)
		walk = func(item any) {
			switch value := item.(type) {
			case map[string]any:
				for key, child := range value {
					if !strings.Contains(doc.String(), "`"+key+"`") {
						t.Errorf("%s field %s is undocumented in the data formats", file, key)
					}
					walk(child)
				}
			case []any:
				for _, child := range value {
					walk(child)
				}
			}
		}
		walk(data)
	}
}

func TestRulesDocumented(t *testing.T) {
	t.Run("rule parsing", func(t *testing.T) {
		rule := "## Severity\n\nAudit keeps the label.\n\n### Note\n\n[Fields](../../findings-schema.md)\n\n" +
			"**What we recommend.** Read it.\n\n**Why.** Labels differ.\n"
		severity := sectionsTitled("reference/rules/a.md", rule, "Severity")
		if len(severity) != 1 || len(ruleProblems("Severity", severity[0])) != 2 ||
			linksTo(severity[0].page, ownText(severity[0]), map[string]bool{"findings-schema.md": true}) {
			t.Errorf("a subsection supplied the rule's own parts: %+v", severity)
		}
		pages := map[string]string{"reference/rules/a.md": "# A\n\n## PHP\n\nRule.\n",
			"reference/rules/b.md": "# B\n\n## Runtime\n\n### PHP\n\nLines.\n"}
		if found := ruleSections(pages, "PHP"); len(found) != 1 || found[0].page != "reference/rules/a.md" {
			t.Errorf("a subheading inside another rule was taken as the rule: %+v", found)
		}
		pages["reference/rules/b.md"] += "\n## PHP\n\nCopy.\n"
		if found := ruleSections(pages, "PHP"); len(found) != 2 {
			t.Errorf("a copied rule was not reported: %+v", found)
		}
		for _, doc := range []string{"~~~\n## Limits\n~~~\n", "````md\n```\n## Limits\n```\n````\n"} {
			if found := sectionsTitled("a.md", doc, "Limits"); len(found) != 0 {
				t.Errorf("a heading in fenced code was read as a section:\n%s", doc)
			}
		}
	})
	pages := auditPages(t)
	field := fieldReference(pages)
	for _, heading := range []string{"Where findings come from", "Repository layout", "Projects and workspaces",
		"Projects and lockfiles", "Production and development", "One record per version", "Dependency paths",
		"Counting advisories", "Fix target and change size", "Severity", "Timeouts and cancellation", "Failures and exit codes",
		"Tool versions", "Pinned package manager", "What audit never does", "Run folders", "Limits"} {
		section, found := ruleSection(t, pages, heading)
		if !found {
			t.Errorf("missing rule %s", heading)
			continue
		}
		checkRule(t, heading, section)
		if !linksTo(section.page, ownText(section), field) {
			t.Errorf("%s lacks the field reference", heading)
		}
	}

	// The root guide and the audit README index the audit entry pages; the rules index links every
	// rule page.
	root := string(get(t, "../../docs/README.md"))
	index := pages["README.md"]
	for _, file := range []string{"how-it-works.md", "rules.md", "install-tools.md", "findings-schema.md"} {
		if !strings.Contains(root, "(audit/"+file+")") || !strings.Contains(index, "("+file+")") {
			t.Errorf("%s is not indexed in both places", file)
		}
	}
	for _, page := range sortedPages(pages) {
		if strings.HasPrefix(page, auditRulePages) && !linksTo("rules.md", pages["rules.md"], map[string]bool{page: true}) {
			t.Errorf("rule page %s is not linked from rules.md", page)
		}
	}

	enrichment, found := ruleSection(t, pages, "Advisory enrichment")
	if !found || !linksTo(enrichment.page, enrichment.body, field) ||
		!linksTo(enrichment.page, enrichment.body, map[string]bool{"advisory-sources.md": true}) {
		t.Error("missing documented enrichment section or guide links")
	}
	for _, heading := range []string{"Four public advisory sources", "Source provenance", "CVSS ordering and the CI gate",
		"Known exploitation and EPSS", "Missing advisory evidence", "Mechanisms, functions, and NVD links",
		"Exact fixed releases", "Offline and cached results", "NVD access and retries"} {
		section, found := subsection(enrichment, heading)
		if !found {
			t.Errorf("missing enrichment rule %s", heading)
			continue
		}
		checkRule(t, heading, section)
	}

	// One page owns the NVD API key setup; the audit README and the enrichment rules link it there.
	var setup []docSection
	for _, page := range sortedPages(pages) {
		setup = append(setup, sectionsTitled(page, pages[page], "Setup: NVD API key")...)
	}
	if len(setup) != 1 || !strings.Contains(setup[0].body, "request-an-api-key") {
		t.Fatalf("NVD API key setup must have one owning section with the request link, found %d", len(setup))
	}
	anchor := setup[0].page + "#setup-nvd-api-key"
	for _, page := range sortedPages(pages) {
		if page != setup[0].page && strings.Contains(pages[page], "request-an-api-key") {
			t.Errorf("%s repeats the NVD API key setup that %s owns", page, setup[0].page)
		}
	}
	if !hasLink("README.md", index, anchor) || !hasLink(enrichment.page, enrichment.body, anchor) {
		t.Errorf("the audit README and the enrichment rules must link the NVD API key setup at %s", anchor)
	}

	for _, language := range []struct {
		heading, fields string
		rules           []string
	}{
		{"Python", "findings-schema.md#python-inputs", []string{"Pinned requirements", "Listed packages", "Requirements scope",
			"Lockfile precedence", "Lockfile scope", "Projects without an auditable input", "Advisory lookups", "Python severity",
			"Python upgrade targets"}},
		{"PHP", "findings-schema.md#composer-inputs", []string{"Locked audits", "Production and development scope",
			"Vulnerability scope and upgrades", "Abandoned packages", "Composer severity", "Composer fix targets"}},
	} {
		section, found := ruleSection(t, pages, language.heading)
		if !found || !hasLink(section.page, section.body, language.fields) {
			t.Errorf("missing %s rules or field reference", language.heading)
			continue
		}
		for _, title := range language.rules {
			rule, found := subsection(section, title)
			if !found {
				t.Errorf("missing %s rule %s", language.heading, title)
				continue
			}
			checkRule(t, title, rule)
		}
	}

	for _, version := range []string{"2.11.4", "2.11.3", "12.2.0", "11.25.0", "12.23.0", "2.10.1", "2.7.1"} {
		if !strings.Contains(pages["install-tools.md"], version) {
			t.Errorf("install guide omitted tested version %s", version)
		}
	}
}

// TestFlagsDocumented is Audit 13.08 AC8: every flag `audit run -h` lists is named in the user
// documentation under docs/audit, and --inspect-artifacts is described with what it requires in
// the recommendations guide and in its rule.
func TestFlagsDocumented(t *testing.T) {
	result := invoke(testEnv(), "run", "-h")
	pages := auditPages(t)
	var docs strings.Builder
	for _, page := range sortedPages(pages) {
		docs.WriteString(pages[page])
	}
	flags := 0
	for _, line := range strings.Split(result.stderr+result.stdout, "\n") {
		trimmed := strings.TrimLeft(line, " ")
		if !strings.HasPrefix(trimmed, "-") || len(line) == len(trimmed) {
			continue
		}
		name, _, _ := strings.Cut(strings.TrimPrefix(trimmed, "-"), " ")
		flags++
		if !strings.Contains(docs.String(), "--"+name) {
			t.Errorf("flag --%s is not named in docs/audit", name)
		}
	}
	if flags < 10 {
		t.Fatalf("run -h listed %d flags:\n%s", flags, result.stderr)
	}
	rule, _ := ruleSection(t, pages, "Archive inspection")
	for name, text := range map[string]string{"guides/recommendations.md": pages["guides/recommendations.md"], "the Archive inspection rule": rule.body} {
		text = strings.Join(strings.Fields(text), " ")
		if !strings.Contains(text, "--inspect-artifacts") || !strings.Contains(text, "requires `--remediation-facts`") {
			t.Errorf("%s does not describe --inspect-artifacts and its requirement", name)
		}
	}
}
