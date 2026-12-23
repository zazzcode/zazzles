package docguard

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const remediationDocs = "../../docs/remediation"

// ruleParts are the parts of a rule for users, in their order.
var ruleParts = []string{
	"**What the agent does.**", "**Why.**", "**Example.**", "**In the pull request.**", "**Can you change it?**",
}

// ruleRow is a line of "Rules at a glance": the rule's title, page and heading.
var ruleRow = regexp.MustCompile(`(?m)^\| \[([^\]]+)\]\(((?:shared|audit|scan)/[a-z-]+\.md)#([a-z0-9-]+)\) \| \S`)

// TestRemediationRulePages holds the form of docs/remediation: every rule has the
// same parts and one line in the overview under its own title, in the order of the
// pages, and every link resolves.
func TestRemediationRulePages(t *testing.T) {
	overview := readPage(t, remediationDocs+"/README.md")
	listed := map[string][]string{} // page -> titles in the overview's order
	for _, m := range ruleRow.FindAllStringSubmatch(overview, -1) {
		listed[m[2]] = append(listed[m[2]], m[1])
		if !markdownAnchors("## " + m[1])[m[3]] {
			t.Errorf("the overview calls #%s of %s %q", m[3], m[2], m[1])
		}
	}
	checkLinks(t, remediationDocs+"/README.md")
	rules := 0
	for _, part := range []string{"shared", "audit", "scan"} {
		files, err := os.ReadDir(filepath.FromSlash(remediationDocs + "/" + part))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			name := part + "/" + file.Name()
			page := path.Join(remediationDocs, name)
			checkLinks(t, page)
			if file.Name() == "README.md" {
				continue
			}
			var titles []string
			for _, section := range strings.Split("\n"+readPage(t, page), "\n## ")[1:] {
				title, body, _ := strings.Cut(section, "\n")
				titles = append(titles, title)
				rest := body
				for _, want := range ruleParts {
					_, after, found := strings.Cut(rest, "\n"+want+" ")
					if !found || strings.HasPrefix(strings.TrimLeft(after, " "), "\n") || strings.Count(body, want) != 1 {
						t.Errorf("%s: rule %q needs %q once, with a text, in the order of the other rules", name, title, want)
						break
					}
					rest = after
				}
			}
			if got, want := strings.Join(listed[name], "\n"), strings.Join(titles, "\n"); got != want {
				t.Errorf("the overview lists these rules of %s:\n%s\nthe page has:\n%s", name, got, want)
			}
			rules += len(titles)
		}
	}
	if rules < 30 {
		t.Fatalf("found %d rules; the pages lost their rules", rules)
	}
}
