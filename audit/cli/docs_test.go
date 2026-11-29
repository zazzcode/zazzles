package cli

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestSchemaDocumented(t *testing.T) {
	doc := string(get(t, "../../docs/audit/findings-schema.md"))
	for _, file := range []string{"vuln-nextjs.findings.json", "monorepo.findings.json", "mixed.findings.json", "vuln-nextjs.run.json"} {
		var data any
		if err := json.Unmarshal(get(t, filepath.Join("../testdata/golden", file)), &data); err != nil {
			t.Fatal(err)
		}
		var walk func(any)
		walk = func(item any) {
			switch value := item.(type) {
			case map[string]any:
				for key, child := range value {
					if !strings.Contains(doc, "`"+key+"`") {
						t.Errorf("%s field %s is undocumented", file, key)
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
	doc := string(get(t, "../../docs/audit/rules.md"))
	for _, heading := range []string{"Where findings come from", "Repository layout", "Projects and workspaces",
		"Projects and lockfiles", "Production and development", "One record per version", "Dependency paths",
		"Counting advisories", "Fix target and change size", "Severity", "Timeouts and cancellation", "Failures and exit codes",
		"Tool versions", "Pinned package manager", "What audit never does", "Run folders", "Limits"} {
		_, section, found := strings.Cut(doc, "\n## "+heading+"\n")
		section, _, _ = strings.Cut(section, "\n## ")
		if !found {
			t.Errorf("missing section %s", heading)
			continue
		}
		for _, subheading := range []string{"What audit does", "What we recommend", "Why"} {
			if !strings.Contains(section, "\n### "+subheading+"\n") {
				t.Errorf("%s lacks %s", heading, subheading)
			}
		}
		if !strings.Contains(section, "findings-schema.md") {
			t.Errorf("%s lacks the field reference", heading)
		}
	}
	root := string(get(t, "../../docs/README.md"))
	index := string(get(t, "../../docs/audit/README.md"))
	for _, file := range []string{"how-it-works.md", "rules.md", "install-tools.md", "findings-schema.md"} {
		if !strings.Contains(root, "(audit/"+file+")") || !strings.Contains(index, "("+file+")") {
			t.Errorf("%s is not indexed in both places", file)
		}
	}
	for _, version := range []string{"12.2.0", "11.25.0", "12.23.0"} {
		if !strings.Contains(string(get(t, "../../docs/audit/install-tools.md")), version) {
			t.Errorf("install guide omitted tested version %s", version)
		}
	}
}
