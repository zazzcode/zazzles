package report

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/docblock"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

var updateDocLists = flag.Bool("update", false, "rewrite the generated lists of the user pages")

const (
	docListsCommand   = "go test ./scan/internal/report -run TestGeneratedLists -update"
	classTableFile    = "scan/internal/report/docs_lists_test.go"
	coverageDocPage   = "../../../docs/scan/detection-capabilities.md"
	runningScansPage  = "../../../docs/scan/running-scans.md"
	resultsDocPage    = "../../../docs/scan/interpreting-results.md"
	findingsSchemaDoc = "../../../docs/scan/schema/zazzles.scan.findings.v4.schema.json"
)

type docLink struct{ label, url string }

// weaknessClass is one row of the class table of the coverage page. The code
// holds the kind, the reported CWE and the family; this table adds what it
// does not hold: the name, the page, related CWEs, OWASP references and the
// languages of a class that is read in fewer languages than its family.
type weaknessClass struct {
	name string
	page string // under docs/scan/detection-capabilities/
	// uses are records whose rule gives the class's reported CWEs. The first
	// names the family.
	uses []analysis.CandidateUse
	// cwes lists the CWEs shown. Each is reported by a use or named in the
	// description of a use's finding type.
	cwes      []string
	owasp     []docLink
	languages []lang.Language // nil: the family's languages
}

var (
	owaspInjection     = docLink{"A05:2025 Injection", "https://top10.owasp.org/2025/A05_2025-Injection/"}
	owaspAccess        = docLink{"A01:2025 Broken Access Control", "https://top10.owasp.org/2025/A01_2025-Broken_Access_Control/"}
	owaspDesign        = docLink{"A06:2025 Insecure Design", "https://top10.owasp.org/2025/A06_2025-Insecure_Design/"}
	owaspMisconfig     = docLink{"A02:2025 Security Misconfiguration", "https://top10.owasp.org/2025/A02_2025-Security_Misconfiguration/"}
	owaspAuthn         = docLink{"A07:2025 Authentication Failures", "https://top10.owasp.org/2025/A07_2025-Authentication_Failures/"}
	owaspCrypto        = docLink{"A04:2025 Cryptographic Failures", "https://top10.owasp.org/2025/A04_2025-Cryptographic_Failures/"}
	owaspLogging       = docLink{"A09:2025 Security Logging and Alerting Failures", "https://top10.owasp.org/2025/A09_2025-Security_Logging_and_Alerting_Failures/"}
	owaspAPIProperty   = docLink{"API3:2023 Broken Object Property Level Authorization", "https://api-security.owasp.org/editions/2023/en/0xa3-broken-object-property-level-authorization/"}
	owaspAPISSRF       = docLink{"API7:2023 SSRF", "https://api-security.owasp.org/editions/2023/en/0xa7-server-side-request-forgery/"}
	javaScriptOnly     = []lang.Language{lang.JavaScript, lang.TypeScript}
	phpOnly            = []lang.Language{lang.PHP}
	argumentInjection  = analysis.Assessment{FindingStatus: "confirmed_vulnerability", Answers: map[string]string{"argument_control": "unsafe"}}
	configurationCheck = func(check string) analysis.CandidateUse {
		return analysis.CandidateUse{Kind: analysis.ConfigurationKind, Configuration: &analysis.ConfigurationFacts{Check: check}}
	}
)

func kindUse(kind string) []analysis.CandidateUse { return []analysis.CandidateUse{{Kind: kind}} }

var weaknessClasses = []weaknessClass{
	{"SQL injection", "sql-injection.md", kindUse("sql_query_candidate"), []string{"CWE-89"}, []docLink{owaspInjection}, nil},
	{"NoSQL injection", "nosql-injection.md", kindUse("nosql_query_candidate"), []string{"CWE-943"}, nil, nil},
	{"Cross-site scripting", "cross-site-scripting.md", kindUse("xss_candidate"), []string{"CWE-79"}, []docLink{owaspInjection}, nil},
	{"OS command injection", "command-injection.md", kindUse("command_execution_candidate"), []string{"CWE-78"}, []docLink{owaspInjection}, nil},
	{"Argument injection", "argument-injection.md", []analysis.CandidateUse{{Kind: "command_execution_candidate", Assessment: argumentInjection}}, []string{"CWE-88"}, []docLink{owaspInjection}, nil},
	{"Path traversal", "path-traversal.md", kindUse("path_traversal_candidate"), []string{"CWE-22"}, []docLink{owaspAccess}, nil},
	{"Unrestricted file upload", "file-upload.md", kindUse("file_upload_candidate"), []string{"CWE-434"}, []docLink{owaspDesign}, nil},
	{"Server-side request forgery", "server-side-request-forgery.md", kindUse("ssrf_candidate"), []string{"CWE-918"}, []docLink{owaspAccess, owaspAPISSRF}, nil},
	{"Code injection", "code-injection.md", kindUse("code_execution_candidate"), []string{"CWE-95"}, []docLink{owaspInjection}, nil},
	{"Server-side template injection", "template-injection.md", kindUse(analysispacks.TemplateKind), []string{"CWE-1336"}, nil, nil},
	{"Unsafe deserialization", "unsafe-deserialization.md", kindUse(analysis.DeserializationKind), []string{"CWE-502"}, nil, nil},
	{"Information exposure", "information-exposure.md", kindUse(analysis.ExposureKind), []string{"CWE-200", "CWE-215"}, []docLink{owaspMisconfig}, nil},
	{"Credential response disclosure", "information-exposure.md#credential-fields-in-related-response-records",
		[]analysis.CandidateUse{{Kind: analysis.AuthorizationKind, Authorization: &analysis.AuthorizationFacts{ResponseFields: []analysis.DisclosedField{{StorageKey: "users"}}}}},
		[]string{"CWE-201"}, []docLink{owaspAPIProperty}, javaScriptOnly},
	{"Mass assignment", "mass-assignment.md", kindUse(analysis.MassAssignmentKind), []string{"CWE-915"}, []docLink{owaspAPIProperty}, nil},
	{"Missing authorization", "missing-authorization.md", []analysis.CandidateUse{
		{Kind: analysis.AuthorizationKind},
		{Kind: analysis.AuthorizationKind, Authorization: &analysis.AuthorizationFacts{Facets: []string{analysis.FacetObjectLevel}}},
		{Kind: analysis.AuthorizationKind, Authorization: &analysis.AuthorizationFacts{Guards: []analysis.AuthorizationGuard{{Kind: analysis.GuardAddress}}}},
	}, []string{"CWE-862", "CWE-639", "CWE-291"}, []docLink{owaspAccess}, nil},
	{"Account enumeration", "account-enumeration.md", kindUse(analysis.AccountEnumerationKind), []string{"CWE-204"}, []docLink{owaspAuthn}, nil},
	{"Weak password recovery", "weak-password-recovery.md", kindUse(analysis.RecoveryDeliveryKind), []string{"CWE-640", "CWE-1287"}, []docLink{owaspAuthn}, phpOnly},
	{"Weak password hashing", "weak-password-hashing.md", kindUse(analysis.PasswordHashKind), []string{"CWE-916"}, []docLink{owaspCrypto}, nil},
	{"Insecure configuration", "insecure-configuration.md", []analysis.CandidateUse{
		configurationCheck(analysis.CheckDirectoryListing), configurationCheck(analysis.CheckCSRFDisabled),
		configurationCheck(analysis.CheckSessionCookieScript), configurationCheck(analysis.CheckSessionCookieTransport),
		configurationCheck(analysis.CheckDebugEnabled), configurationCheck(analysis.CheckRemoteInclude),
		configurationCheck(analysis.CheckScheduledPrivileged),
	}, []string{"CWE-548", "CWE-352", "CWE-1004", "CWE-614", "CWE-489", "CWE-98", "CWE-732"}, []docLink{owaspMisconfig}, nil},
	{"Prototype pollution", "prototype-pollution.md", kindUse(analysis.PollutionKind), []string{"CWE-1321"}, nil, nil},
	{"Open redirect", "open-redirect.md", kindUse("open_redirect_candidate"), []string{"CWE-601"}, []docLink{owaspAccess}, nil},
	{"Sensitive data in logs", "sensitive-data-logging.md", kindUse("log_sink_candidate"), []string{"CWE-532"}, []docLink{owaspLogging}, nil},
}

// practiceFamilies have no weakness class. The coverage page lists them by
// hand under practice checks and observations; this is their cell in the
// family table.
var practiceFamilies = map[string]string{
	"input-validation": "[Standalone input validation](detection-capabilities/input-validation.md), a practice check",
	"outbound":         "[Outbound calls](analysis/ssrf.md#destination-origin), an observation without model questions",
}

// TestGeneratedLists keeps the generated lists of the user pages equal to the
// code: weakness classes, analyzer families, finding statuses and repair
// strategies. -update rewrites them.
func TestGeneratedLists(t *testing.T) {
	families := map[string]analysispacks.Family{}
	for _, family := range analysispacks.Families() {
		families[analysispacks.FamilySlugForKind(family.Kinds[0])] = family
	}
	checkWeaknessClasses(t, families)
	statuses := findingStatuses(t)
	if t.Failed() {
		return
	}
	for _, block := range []struct{ page, name, body string }{
		{coverageDocPage, "weakness-classes", renderWeaknessClasses(families)},
		{runningScansPage, "analyzer-families", renderFamilies(families)},
		{resultsDocPage, "finding-statuses", renderStatuses(statuses)},
		{resultsDocPage, "repair-strategies", renderStrategies(t)},
	} {
		if err := docblock.Sync(block.page, block.name, docListsCommand, block.body, *updateDocLists); err != nil {
			t.Errorf("%v\nNames, pages, links and the languages of a single class are in weaknessClasses in scan/internal/report/docs_lists_test.go.", err)
		}
	}
}

func classFamily(class weaknessClass) string {
	return analysispacks.FamilySlugForKind(class.uses[0].Kind)
}

// checkWeaknessClasses holds the hand-written part of the class table to the
// code: each listed CWE is reported or described for the class, each reported
// CWE is listed, a narrower language list stays inside the family's, and
// every judged kind has a class.
func checkWeaknessClasses(t *testing.T, families map[string]analysispacks.Family) {
	covered := map[string]bool{}
	for _, class := range weaknessClasses {
		family, ok := families[classFamily(class)]
		if !ok {
			t.Errorf("%s: kind %s has no registered family; fix weaknessClasses in %s, then run %s", class.name, class.uses[0].Kind, classTableFile, docListsCommand)
			continue
		}
		reported, described := map[string]bool{}, ""
		for _, use := range class.uses {
			if analysispacks.FamilySlugForKind(use.Kind) != classFamily(class) {
				t.Errorf("%s: its records belong to more than one family; fix weaknessClasses in %s", class.name, classTableFile)
			}
			covered[use.Kind] = true
			_, cwe := ruleIdentity(use)
			if cwe == "" {
				t.Errorf("%s: a record of kind %s reports no CWE; fix weaknessClasses in %s", class.name, use.Kind, classTableFile)
			}
			reported[cwe] = true
			for _, id := range findingTypeIDs(use) {
				described += findingTypesByID[id].Description
			}
		}
		for cwe := range reported {
			if !slices.Contains(class.cwes, cwe) {
				t.Errorf("%s: the report gives %s; add it to weaknessClasses in %s, then run %s", class.name, cwe, classTableFile, docListsCommand)
			}
		}
		for _, cwe := range class.cwes {
			if !reported[cwe] && !strings.Contains(described, cwe+")") && !strings.Contains(described, cwe+",") {
				t.Errorf("%s: %s is neither reported nor named by its finding type; remove it from weaknessClasses in %s, then run %s", class.name, cwe, classTableFile, docListsCommand)
			}
		}
		for _, language := range class.languages {
			if !slices.Contains(family.Languages, language) {
				t.Errorf("%s: %s is not a language of the family %s; fix weaknessClasses in %s, then run %s", class.name, language, family.Name, classTableFile, docListsCommand)
			}
		}
	}
	for name := range practiceFamilies {
		if _, ok := families[name]; !ok {
			t.Errorf("practiceFamilies names %s, which is no family; fix it in %s, then run %s", name, classTableFile, docListsCommand)
		}
	}
	for name, family := range families {
		if _, ok := practiceFamilies[name]; ok {
			continue
		}
		if family.ObservationOnly {
			t.Errorf("the observation family %s needs a cell in practiceFamilies in %s, then run %s", name, classTableFile, docListsCommand)
		}
		for _, kind := range family.Kinds {
			if !covered[kind] {
				t.Errorf("the family %s registers %s, which no weakness class names; add one to weaknessClasses in %s, then run %s", name, kind, classTableFile, docListsCommand)
			}
		}
	}
}

func languageNames(languages []lang.Language) string {
	var out []string
	switch {
	case slices.Contains(languages, lang.JavaScript) && slices.Contains(languages, lang.TypeScript):
		out = append(out, "JS/TS")
	case slices.Contains(languages, lang.JavaScript):
		out = append(out, "JavaScript")
	case slices.Contains(languages, lang.TypeScript):
		out = append(out, "TypeScript")
	}
	if slices.Contains(languages, lang.Python) {
		out = append(out, "Python")
	}
	if slices.Contains(languages, lang.PHP) {
		out = append(out, "PHP")
	}
	return strings.Join(out, ", ")
}

func classLanguages(class weaknessClass, families map[string]analysispacks.Family) []lang.Language {
	if class.languages != nil {
		return class.languages
	}
	return families[classFamily(class)].Languages
}

func cweLink(cwe string) string {
	return fmt.Sprintf("[%s](https://cwe.mitre.org/data/definitions/%s.html)", cwe, strings.TrimPrefix(cwe, "CWE-"))
}

func renderWeaknessClasses(families map[string]analysispacks.Family) string {
	var b strings.Builder
	b.WriteString("| Class and coverage | CWE | Analyzer family | Languages | OWASP risk references |\n|---|---|---|---|---|\n")
	for _, class := range weaknessClasses {
		var cwes, owasp []string
		for _, cwe := range class.cwes {
			cwes = append(cwes, cweLink(cwe))
		}
		for _, link := range class.owasp {
			owasp = append(owasp, "["+link.label+"]("+link.url+")")
		}
		if len(owasp) == 0 {
			owasp = []string{"—"}
		}
		fmt.Fprintf(&b, "| [%s](detection-capabilities/%s) | %s | `%s` | %s | %s |\n", class.name, class.page,
			strings.Join(cwes, ", "), classFamily(class), languageNames(classLanguages(class, families)), strings.Join(owasp, " · "))
	}
	return b.String()
}

func renderFamilies(families map[string]analysispacks.Family) string {
	names := make([]string, 0, len(families))
	for name := range families {
		names = append(names, name)
	}
	slices.Sort(names)
	var b strings.Builder
	b.WriteString("| `--only-family` name | Languages | Assesses |\n|---|---|---|\n")
	for _, name := range names {
		family := families[name]
		var classes []string
		for _, class := range weaknessClasses {
			if classFamily(class) == name {
				classes = append(classes, "["+class.name+"](detection-capabilities/"+class.page+")")
			}
		}
		if cell, ok := practiceFamilies[name]; ok {
			classes = append(classes, cell)
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", name, languageNames(family.Languages), strings.Join(classes, ", "))
	}
	return b.String()
}

type findingStatus struct {
	value   string
	outcome analysis.Outcome
}

// findingStatuses reads the saved values of a finding's status from the
// findings schema, in the order of the column each adds to.
func findingStatuses(t *testing.T) []findingStatus {
	data, err := os.ReadFile(findingsSchemaDoc)
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Defs struct {
			Finding struct {
				Properties struct {
					Status struct {
						Enum []string `json:"enum"`
					} `json:"status"`
				} `json:"properties"`
			} `json:"finding"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	var out []findingStatus
	for _, outcome := range scanmeaning.Outcomes() {
		for _, value := range schema.Defs.Finding.Properties.Status.Enum {
			if o, _, ok := scanmeaning.FinalStatus(value); ok && o == outcome {
				out = append(out, findingStatus{value, outcome})
			}
		}
	}
	for _, value := range schema.Defs.Finding.Properties.Status.Enum {
		if _, _, ok := scanmeaning.FinalStatus(value); !ok {
			t.Errorf("the saved status %s adds to no column; extend the list of internal/scanmeaning, then run %s", value, docListsCommand)
		}
		if displayLabel(value) == value {
			t.Errorf("the saved status %s has no label; extend displayLabel in html.go, then run %s", value, docListsCommand)
		}
	}
	if len(out) == 0 {
		t.Error("the findings schema lists no finding status")
	}
	return out
}

func renderStatuses(statuses []findingStatus) string {
	columns := map[analysis.Outcome]string{analysis.OutcomeConfirmed: "Vulnerable", analysis.OutcomeExposed: "Exposed", analysis.OutcomePoorPractice: "Poor practice",
		analysis.OutcomeReview: "Review", analysis.OutcomeProtected: "Protected", analysis.OutcomeNotApplicable: "Not applicable"}
	var b strings.Builder
	b.WriteString("| Saved value | Label | Column |\n|---|---|---|\n")
	for _, status := range statuses {
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", status.value, docblock.Cell(displayLabel(status.value)), columns[status.outcome])
	}
	return b.String()
}

// renderStrategies lists each strategy with the families whose findings can
// name it: through a selector or as their kind's default.
func renderStrategies(t *testing.T) string {
	families := map[string][]string{}
	add := func(strategy, kind string) {
		name := analysispacks.FamilySlugForKind(kind)
		if name == "" {
			t.Errorf("strategy %s is chosen for the kind %s, which no family registers; see strategies.go", strategy, kind)
			return
		}
		if !slices.Contains(families[strategy], name) {
			families[strategy] = append(families[strategy], name)
		}
	}
	for _, selector := range analysispacks.StrategySelectors() {
		add(selector.Strategy, selector.Kind)
	}
	for _, family := range analysispacks.Families() {
		for _, kind := range family.Kinds {
			if id := analysispacks.KindDefaultStrategy(kind); id != "" {
				add(id, kind)
			}
		}
	}
	var b strings.Builder
	b.WriteString("| ID | Title | Families |\n|---|---|---|\n")
	for _, strategy := range analysispacks.Strategies() {
		names := families[strategy.ID]
		if len(names) == 0 {
			t.Errorf("no family names the strategy %s; give it a selector or a kind default in scan/internal/analysispacks/strategies.go, then run %s", strategy.ID, docListsCommand)
		}
		slices.Sort(names)
		fmt.Fprintf(&b, "| `%s` | %s | `%s` |\n", strategy.ID, docblock.Cell(strategy.Title), strings.Join(names, "`, `"))
	}
	return b.String()
}
