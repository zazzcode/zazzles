package cli

import (
	"encoding/json"
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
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

// sectionsTitled returns the sections of doc headed exactly title, at any level. Fenced code holds
// no headings.
func sectionsTitled(page, doc, title string) []docSection {
	var out []docSection
	open, fence := -1, false
	for _, line := range strings.SplitAfter(doc, "\n") {
		text := strings.TrimRight(line, "\r\n")
		if strings.HasPrefix(strings.TrimSpace(text), "```") {
			fence = !fence
		}
		level := len(text) - len(strings.TrimLeft(text, "#"))
		if !fence && level >= 1 && level <= 6 && strings.HasPrefix(text[level:], " ") {
			if open >= 0 && level <= out[open].level {
				open = -1
			}
			if strings.TrimSpace(text[level:]) == title {
				out = append(out, docSection{page: page, level: level})
				open = len(out) - 1
				continue
			}
		}
		if open >= 0 {
			out[open].body += line
		}
	}
	return out
}

// ruleSection finds the one section headed title on the rule pages.
func ruleSection(t *testing.T, pages map[string]string, title string) (docSection, bool) {
	t.Helper()
	var found []docSection
	for _, page := range sortedPages(pages) {
		if strings.HasPrefix(page, auditRulePages) {
			found = append(found, sectionsTitled(page, pages[page], title)...)
		}
	}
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

// checkRule holds a rule to its reader-facing shape: what audit does, then what we recommend,
// then why.
func checkRule(t *testing.T, title string, rule docSection) {
	t.Helper()
	does, rest, found := strings.Cut(rule.body, "**What we recommend.**")
	described := false
	for _, line := range strings.Split(does, "\n") {
		line = strings.TrimSpace(line)
		described = described || line != "" && !strings.HasPrefix(line, "#")
	}
	if !described {
		t.Errorf("%s lacks What audit does (%s)", title, rule.page)
	}
	if !found {
		t.Errorf("%s lacks What we recommend (%s)", title, rule.page)
	}
	if !strings.Contains(rest, "**Why.**") {
		t.Errorf("%s lacks Why after What we recommend (%s)", title, rule.page)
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

// fieldReference returns the data-format pages: findings-schema.md and the reference pages it
// links for fields, which exclude the rule pages.
func fieldReference(pages map[string]string) map[string]bool {
	field := map[string]bool{"findings-schema.md": true}
	for _, link := range links("findings-schema.md", pages["findings-schema.md"]) {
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
		if !linksTo(section.page, section.body, field) {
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
