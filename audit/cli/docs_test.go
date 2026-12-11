package cli

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestSchemaDocumented(t *testing.T) {
	doc := string(get(t, "../../docs/audit/findings-schema.md"))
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
	_, enrichment, found := strings.Cut(doc, "\n## Advisory enrichment\n")
	if !found || !strings.Contains(enrichment, "findings-schema.md") || !strings.Contains(enrichment, "advisory-sources.md") {
		t.Error("missing documented enrichment section or guide links")
	}
	for _, heading := range []string{"Four public advisory sources", "Source provenance", "CVSS ordering and the CI gate",
		"Known exploitation and EPSS", "Missing advisory evidence", "Mechanisms, functions, and NVD links",
		"Exact fixed releases", "Offline and cached results", "NVD access and retries"} {
		_, section, found := strings.Cut(enrichment, "\n### "+heading+"\n")
		section, _, _ = strings.Cut(section, "\n### ")
		if !found {
			t.Errorf("missing enrichment rule %s", heading)
		}
		for _, subheading := range []string{"What audit does", "What we recommend", "Why"} {
			if !strings.Contains(section, "\n#### "+subheading+"\n") {
				t.Errorf("%s lacks %s", heading, subheading)
			}
		}
	}
	sources := string(get(t, "../../docs/audit/advisory-sources.md"))
	if !strings.Contains(index, "### Setup: NVD API key") || !strings.Contains(sources, "README.md#setup-nvd-api-key") ||
		strings.Contains(enrichment+sources, "request-an-api-key") {
		t.Error("NVD API key setup is not consolidated in the audit README")
	}
	_, python, found := strings.Cut(doc, "\n## Python\n")
	if !found || !strings.Contains(python, "findings-schema.md#python-inputs") {
		t.Fatal("missing Python rules or field reference")
	}
	for _, title := range []string{"Pinned requirements", "Listed packages", "Requirements scope", "Lockfile precedence", "Lockfile scope", "Projects without an auditable input", "Advisory lookups", "Python severity", "Python upgrade targets"} {
		_, section, found := strings.Cut(python, "\n### "+title+"\n")
		section, _, _ = strings.Cut(section, "\n### ")
		if !found {
			t.Errorf("missing Python rule %s", title)
		}
		for _, heading := range []string{"What audit does", "What we recommend", "Why"} {
			if !strings.Contains(section, "\n#### "+heading+"\n") {
				t.Errorf("%s lacks %s", title, heading)
			}
		}
	}
	_, php, found := strings.Cut(doc, "\n## PHP\n")
	if !found || !strings.Contains(php, "findings-schema.md#composer-inputs") {
		t.Fatal("missing PHP rules or field reference")
	}
	for _, title := range []string{"Locked audits", "Production and development scope", "Vulnerability scope and upgrades",
		"Abandoned packages", "Composer severity", "Composer fix targets"} {
		_, section, found := strings.Cut(php, "\n### "+title+"\n")
		section, _, _ = strings.Cut(section, "\n### ")
		if !found {
			t.Errorf("missing PHP rule %s", title)
		}
		for _, heading := range []string{"What audit does", "What we recommend", "Why"} {
			if !strings.Contains(section, "\n#### "+heading+"\n") {
				t.Errorf("%s lacks %s", title, heading)
			}
		}
	}
	for _, version := range []string{"2.11.4", "2.11.3", "12.2.0", "11.25.0", "12.23.0", "2.10.1", "2.7.1"} {
		if !strings.Contains(string(get(t, "../../docs/audit/install-tools.md")), version) {
			t.Errorf("install guide omitted tested version %s", version)
		}
	}
}

// TestFlagsDocumented is Audit 13.08 AC8: every flag `audit run -h` lists is named in the user
// documentation under docs/audit, and --inspect-artifacts is described with what it requires.
func TestFlagsDocumented(t *testing.T) {
	result := invoke(testEnv(), "run", "-h")
	var docs strings.Builder
	files, err := filepath.Glob("../../docs/audit/*.md")
	if err != nil || len(files) == 0 {
		t.Fatalf("no user documentation: %v", err)
	}
	for _, file := range files {
		docs.Write(get(t, file))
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
	for _, file := range []string{"README.md", "rules.md"} {
		doc := string(get(t, filepath.Join("../../docs/audit", file)))
		if !strings.Contains(doc, "--inspect-artifacts") || !strings.Contains(doc, "requires `--remediation-facts`") {
			t.Errorf("%s does not describe --inspect-artifacts and its requirement", file)
		}
	}
}
