package judge

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
	"github.com/zazzcode/zazzles/scan/internal/report"
)

// kindBasisConfirmations lists, by kind, protocol and status, the confirmations
// whose policy does not read the answer that selects a strategy. They get the
// kind's default strategy. Each needs a reason, and an entry no combination
// reaches fails the test.
var kindBasisConfirmations = map[string]string{
	"code_execution_candidate " + analysispacks.CodeProtocol + " poor_practice":    "a sandbox library with a source-established bypass advisory is poor practice whatever the code_control answer",
	"open_redirect_candidate " + analysispacks.RedirectProtocol + " poor_practice": "an unparsed destination prefix is poor practice whatever the destination_control answer",
}

// expectedStrategyBuckets lists every kind and protocol pair the test must
// reach with a confirming combination. A pair not reached, or reached but not
// listed, fails the test.
var expectedStrategyBuckets = []string{
	"account_enumeration_candidate " + analysispacks.AccountProtocol,
	"authorization_candidate " + analysispacks.AuthorizationProtocol,
	"authorization_candidate " + analysispacks.ParticipationAuthorizationProtocol,
	"authorization_candidate " + analysispacks.ResponseDisclosureProtocol,
	"code_execution_candidate " + analysispacks.CodeProtocol,
	"command_execution_candidate " + analysispacks.CommandProtocol,
	"configuration_candidate " + analysispacks.ConfigurationProtocol,
	"configuration_candidate " + analysispacks.DirectoryDisclosureProtocol,
	"deserialization_candidate " + analysispacks.DeserializationProtocol,
	"file_upload_candidate " + analysispacks.UploadProtocol,
	"info_exposure_candidate " + analysispacks.ExposureProtocol,
	"info_exposure_candidate " + analysispacks.RenderedDocumentProtocol,
	"input_validation_candidate " + analysispacks.ValidationProtocol,
	"log_sink_candidate " + analysispacks.LoggingProtocol,
	"log_sink_candidate " + analysispacks.ConfiguredLoggingProtocol,
	"mass_assignment_candidate " + analysispacks.MassAssignmentProtocol,
	"mass_assignment_candidate " + analysispacks.MassAssignmentProtocolV2,
	"nosql_query_candidate " + analysispacks.DocumentOperationProtocol,
	"nosql_query_candidate " + analysispacks.NoSQLProtocol,
	"open_redirect_candidate " + analysispacks.RedirectProtocol,
	"password_hash_candidate " + analysispacks.AccountProtocol,
	"path_traversal_candidate " + analysispacks.PathProtocol,
	"prototype_write_candidate " + analysispacks.PollutionProtocol,
	"recovery_delivery_candidate " + analysispacks.AccountProtocol,
	"sql_query_candidate " + analysispacks.SQLProtocol,
	"sql_query_candidate " + analysispacks.SQLTextOperationProtocol,
	"ssrf_candidate " + analysispacks.SSRFProtocol,
	"template_injection_candidate " + analysispacks.CodeProtocol,
	"xss_candidate " + analysispacks.XSSProtocol,
}

// strategyFixtureRoots lists every fixture repository of the language and
// pipeline trees, one level below a group directory.
func strategyFixtureRoots(t *testing.T) []string {
	t.Helper()
	groups := map[string]bool{"javascript": true, "typescript": true, "pollution": true, "deserialization": true, "symfony": true, "mixed": true}
	var roots []string
	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			path := filepath.Join(dir, e.Name())
			if groups[e.Name()] && depth == 0 {
				walk(path, depth+1)
				continue
			}
			roots = append(roots, path)
		}
	}
	for _, tree := range []string{"../langjs/testdata", "../langpy/testdata", "../langphp/testdata", "../pipeline/testdata"} {
		walk(tree, 0)
	}
	sort.Strings(roots)
	return roots
}

// strategyHelperUses are records built in code for protocols chosen per
// record that the fixture repositories do not reach with complete evidence.
func strategyHelperUses(t *testing.T) []analysis.CandidateUse {
	obj, data := []string{analysis.FacetObjectLevel}, []string{analysis.FacetDataExposure}
	response := authzPolicyUse(analysis.SubjectEnumerated, 0, analysis.AccessRequired, data, false)
	response.Authorization.ResponseFields = []analysis.DisclosedField{{StorageKey: "php-sql:item.secret", Path: []string{"secret"}}}
	response.Authorization.SecurityFields = []analysis.SecurityFieldFact{{StorageKey: "php-sql:item.secret", Roles: []string{analysis.RoleCredential}, Evidence: []analysis.Evidence{policyEvidence(analysis.RoleCredential, 6)}}}
	participation := authzPolicyUse(analysis.SubjectRequestSelected, 0, analysis.AccessRequired, obj, true)
	participation.Completeness.Evidence[analysis.ParticipationCheck] = []analysis.Evidence{policyEvidence(analysis.ParticipationCheck, 3)}
	participation.Completeness.Evidence[analysis.ParticipationWrite] = []analysis.Evidence{policyEvidence(analysis.ParticipationWrite, 5)}
	rendered := analysis.CandidateUse{Kind: analysis.ExposureKind, Sink: policyEvidence("diagnostic_operation", 5), APIModel: analysispacks.ExposureContract(analysispacks.NodeDiagnosticOutput),
		Exposure:     &analysis.ExposureFacts{Operation: "verified renderer", Subject: analysis.ExposureRenderedDocument, EntryServed: "yes"},
		Completeness: &analysis.Completeness{ClaimKind: "exposure", Required: []string{analysis.DocumentContentEvidence}, Evidence: map[string][]analysis.Evidence{}}}
	for _, role := range append(analysispacks.ExposureRoles(), analysis.DocumentContentEvidence, analysis.DocumentSensitiveEvidence) {
		rendered.Completeness.Evidence[role] = []analysis.Evidence{policyEvidence(role, 5)}
	}
	setting := policyEvidence("setting", 4)
	configuration := func(check string, extra ...string) analysis.CandidateUse {
		u := analysis.CandidateUse{Kind: analysis.ConfigurationKind, Sink: setting,
			Configuration: &analysis.ConfigurationFacts{Check: check, Setting: setting, Value: "false", Scope: "app"},
			Completeness:  &analysis.Completeness{ClaimKind: "configuration", Required: analysispacks.ConfigurationRoles(), Evidence: map[string][]analysis.Evidence{}}}
		for _, role := range append(analysispacks.ConfigurationRoles(), extra...) {
			u.Completeness.Evidence[role] = []analysis.Evidence{policyEvidence(role, 4)}
		}
		return u
	}
	sandbox, _ := familyFixtureUse(t, map[string]string{"server.js": `const express=require('express');const app=express();const safeEval=require('notevil');app.post('/x',(req,res)=>{safeEval(req.body.code);res.end()});`}, "code_execution_candidate")
	return []analysis.CandidateUse{
		accountPolicyUse(analysis.AccountEnumerationKind), accountPolicyUse(analysis.RecoveryDeliveryKind), accountPolicyUse(analysis.PasswordHashKind),
		authzPolicyUse(analysis.SubjectRequestSelected, 0, analysis.AccessRequired, obj, true),
		authzPolicyUse(analysis.SubjectRequestSelected, 1, analysis.AccessRequired, obj, true),
		authzPolicyUse(analysis.SubjectEnumerated, 0, analysis.AccessRequired, data, false),
		response, participation, exposurePolicyUse(0, "yes"), rendered, massPolicyUse(1),
		configuration(analysis.CheckCSRFDisabled),
		configuration(analysis.CheckDirectoryListing, analysis.DirectoryInventoryEvidence, analysis.DirectorySensitiveEvidence),
		configuredLogClaim(analysis.ConfiguredAuthorization, analysis.ConfiguredContent),
		logClaim("log_sensitive_field_hint"), documentUse(), sqlTextUse(false), xssClaim("raw"),
		selectedValidationUse(t), sandbox,
	}
}

type strategyBucket struct {
	uses, combinations, confirming int
	statuses                       map[string]bool
}

// TestEveryConfirmedAnswerHasOneStrategy is AC-1 of the strategy index: every
// combination of registered choices that a policy turns into a confirmed
// vulnerability or poor practice gets a primary strategy, and one that rests
// only on the kind default is listed with its reason.
func TestEveryConfirmedAnswerHasOneStrategy(t *testing.T) {
	var uses []analysis.CandidateUse
	for _, root := range strategyFixtureRoots(t) {
		r, err := pipeline.Analyze(root, "")
		if err != nil {
			t.Fatalf("%s: %v", root, err)
		}
		uses = append(uses, r.Uses...)
	}
	uses = append(uses, strategyHelperUses(t)...)
	buckets := map[string]*strategyBucket{}
	usedExceptions := map[string]bool{}
	for _, u := range uses {
		if f := analysispacks.FamFamily(u.Kind); f == nil || f.ObservationOnly {
			continue
		}
		protocol := protocolVersion(u)
		key := u.Kind + " " + protocol
		b := buckets[key]
		if b == nil {
			b = &strategyBucket{statuses: map[string]bool{}}
			buckets[key] = b
		}
		b.uses++
		questions := questionsFor(u)
		choices := make([][]string, len(questions))
		for i, q := range questions {
			for _, c := range questionChoices(q) {
				choices[i] = append(choices[i], c["value"])
			}
		}
		forEachCombination(choices, func(pick []int) {
			b.combinations++
			a := analysis.Assessment{Status: "completed", QuestionVersion: protocol, Answers: map[string]string{}}
			for i, q := range questions {
				a.Answers[q.name] = choices[i][pick[i]]
			}
			applyPolicy(u, &a)
			if a.FindingStatus != "confirmed_vulnerability" && a.FindingStatus != "poor_practice" {
				return
			}
			b.confirming++
			b.statuses[a.FindingStatus] = true
			judged := u
			judged.Assessment = a
			got := report.StrategyFor(judged, a.FindingStatus)
			if got.Primary == nil {
				t.Fatalf("%s: %v gives no strategy: %+v", key, a.Answers, got)
			}
			if *got.Basis == analysis.StrategyBasisKind {
				exception := key + " " + a.FindingStatus
				if _, ok := kindBasisConfirmations[exception]; !ok {
					t.Fatalf("%s: %v confirms %s on the kind default %s without a listed reason", key, a.Answers, a.FindingStatus, *got.Primary)
				}
				usedExceptions[exception] = true
			}
		})
	}
	for _, f := range analysispacks.Families() {
		if f.ObservationOnly {
			continue
		}
		for _, kind := range f.Kinds {
			found := false
			for key, b := range buckets {
				found = found || strings.HasPrefix(key, kind+" ") && b.confirming > 0
			}
			if !found {
				t.Errorf("registered kind %s has no confirming combination in any fixture", kind)
			}
		}
	}
	keys := make([]string, 0, len(buckets))
	for key := range buckets {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		b := buckets[key]
		statuses := make([]string, 0, len(b.statuses))
		for s := range b.statuses {
			statuses = append(statuses, s)
		}
		slices.Sort(statuses)
		t.Logf("%s: %d records, %d combinations, %d confirming %v", key, b.uses, b.combinations, b.confirming, statuses)
		if b.confirming == 0 {
			t.Errorf("%s has no confirming combination", key)
		}
	}
	for _, key := range expectedStrategyBuckets {
		if b := buckets[key]; b == nil || b.confirming == 0 {
			t.Errorf("expected pair %s is not reached with a confirming combination", key)
		}
	}
	for _, key := range keys {
		if !slices.Contains(expectedStrategyBuckets, key) {
			t.Errorf("pair %s is reached but not listed as expected", key)
		}
	}
	for exception := range kindBasisConfirmations {
		if !usedExceptions[exception] {
			t.Errorf("listed kind-basis confirmation %q is not reached", exception)
		}
	}
}

// forEachCombination calls visit with every index vector over choices.
func forEachCombination(choices [][]string, visit func([]int)) {
	pick := make([]int, len(choices))
	for {
		visit(pick)
		i := len(pick) - 1
		for ; i >= 0; i-- {
			pick[i]++
			if pick[i] < len(choices[i]) {
				break
			}
			pick[i] = 0
		}
		if i < 0 {
			return
		}
	}
}
