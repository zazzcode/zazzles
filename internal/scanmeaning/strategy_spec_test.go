package scanmeaning

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
	"testing"
)

// specRow is one row of the selector table of the strategy-index
// specification, section 4.2, copied by hand. It must not be derived from
// the Go table: a wrong table row has to fail against it.
type specRow struct {
	kind     string
	order    int
	answers  string // "question=v1|v2" or ""
	absent   string // question that has no saved answer, or ""
	code     string
	strategy string
}

var specRows = []specRow{
	{"nosql_query_candidate", 10, "request_control=operator", "", "", "build-structure-in-code"},
	{"nosql_query_candidate", 11, "request_control=expression_text", "", "", "remove-dynamic-code"},
	{"nosql_query_candidate", 12, "request_control=pattern", "", "", "escape-or-compare-patterns"},
	{"nosql_query_candidate", 13, "request_control=name", "", "", "map-names-to-a-list"},
	{"nosql_query_candidate", 14, "request_control=written_fields", "", "", "copy-named-fields"},
	{"nosql_query_candidate", 20, "", "", "interpolated_query_text", "remove-dynamic-code"},
	{"nosql_query_candidate", 30, "injection_protection=vulnerable", "request_control", "", "build-structure-in-code"},
	{"sql_query_candidate", 10, "request_control=statement_text", "", "", "bind-values"},
	{"sql_query_candidate", 11, "request_control=name", "", "", "map-names-to-a-list"},
	{"sql_query_candidate", 20, "injection_protection=vulnerable", "request_control", "", "bind-values"},
	{"sql_query_candidate", 21, "injection_protection=vulnerable", "request_control", "", "map-names-to-a-list"},
	{"code_execution_candidate", 10, "code_control=whole_program|inside_string_literal", "", "", "remove-dynamic-code"},
	{"template_injection_candidate", 10, "code_control=whole_program|inside_string_literal", "", "", "remove-dynamic-code"},
	{"command_execution_candidate", 10, "shell_syntax_protection=vulnerable", "", "", "constrain-the-process-call"},
	{"command_execution_candidate", 11, "executable_control=unsafe", "", "", "constrain-the-process-call"},
	{"command_execution_candidate", 12, "argument_control=unsafe", "", "", "constrain-the-process-call"},
	{"path_traversal_candidate", 10, "path_traversal=vulnerable", "", "", "contain-file-paths"},
	{"ssrf_candidate", 10, "destination_control=full_url|host", "", "", "restrict-destination"},
	{"open_redirect_candidate", 10, "destination_control=full_url|host|path_only", "", "", "restrict-destination"},
	{"xss_candidate", 10, "xss_exposure=vulnerable", "", "", "encode-for-the-output"},
	{"file_upload_candidate", 10, "execution_exposure=served_executable", "", "", "restrict-stored-files"},
	{"authorization_candidate", 10, "", "", "response_fields", "keep-secrets-out-of-output"},
	{"authorization_candidate", 20, "access_adequacy=inadequate", "", "", "limit-records-to-the-caller"},
	{"authorization_candidate", 30, "", "", "data_exposure", "keep-secrets-out-of-output"},
	{"deserialization_candidate", 10, "deserialization_exposure=vulnerable", "", "", "parse-plain-data"},
	{"prototype_write_candidate", 10, "prototype_key_control=vulnerable", "", "", "guard-object-keys"},
	{"mass_assignment_candidate", 10, "key_control=request_chosen", "", "", "copy-named-fields"},
	{"log_sink_candidate", 10, "log_exposure=vulnerable", "", "", "keep-secrets-out-of-output"},
	{"info_exposure_candidate", 10, "exposure_output=internal_state", "", "", "keep-secrets-out-of-output"},
	{"account_enumeration_candidate", 10, "existence_disclosure=discloses", "", "", "hide-account-existence"},
	{"recovery_delivery_candidate", 10, "recipient_control=request_controlled", "", "", "protect-account-recovery"},
	{"recovery_delivery_candidate", 11, "secret_quality=weak", "", "", "protect-account-recovery"},
	{"password_hash_candidate", 10, "hash_strength=fast_digest", "", "", "store-passwords-with-a-slow-hash"},
	{"configuration_candidate", 10, "weakness=weakens", "", "", "secure-the-setting"},
	{"input_validation_candidate", 10, "validation=insufficient", "", "", "enforce-the-field-policy"},
}

// specDefaults is the kind default of section 4.2: the default row, or the one
// strategy of a kind without a default row.
var specDefaults = map[string]string{
	"nosql_query_candidate": "build-structure-in-code", "sql_query_candidate": "bind-values",
	"code_execution_candidate": "remove-dynamic-code", "template_injection_candidate": "remove-dynamic-code",
	"command_execution_candidate": "constrain-the-process-call", "path_traversal_candidate": "contain-file-paths",
	"ssrf_candidate": "restrict-destination", "open_redirect_candidate": "restrict-destination",
	"xss_candidate": "encode-for-the-output", "file_upload_candidate": "restrict-stored-files",
	"authorization_candidate": "limit-records-to-the-caller", "deserialization_candidate": "parse-plain-data",
	"prototype_write_candidate": "guard-object-keys", "mass_assignment_candidate": "copy-named-fields",
	"log_sink_candidate": "keep-secrets-out-of-output", "info_exposure_candidate": "keep-secrets-out-of-output",
	"account_enumeration_candidate": "hide-account-existence", "recovery_delivery_candidate": "protect-account-recovery",
	"password_hash_candidate": "store-passwords-with-a-slow-hash", "configuration_candidate": "secure-the-setting",
	"input_validation_candidate": "enforce-the-field-policy",
}

func (r specRow) String() string {
	return fmt.Sprintf("%s %d [%s|absent %s|code %s] -> %s", r.kind, r.order, r.answers, r.absent, r.code, r.strategy)
}

func rowOf(s StrategySelector) specRow {
	r := specRow{kind: s.Kind, order: s.Order, absent: strings.Join(s.Absent, ","), code: s.Code, strategy: s.Strategy}
	for _, q := range slices.Sorted(maps.Keys(s.Answers)) {
		r.answers = q + "=" + strings.Join(s.Answers[q], "|")
	}
	return r
}

// specInput is the answers and codes that meet a row's condition and nothing
// else.
func specInput(r specRow) (answers map[string]string, codes []string) {
	answers = map[string]string{}
	if q, values, ok := strings.Cut(r.answers, "="); ok {
		parts := strings.Split(values, "|")
		answers[q] = parts[len(parts)-1]
	}
	if r.code != "" {
		codes = []string{r.code}
	}
	return answers, codes
}

// specMismatches compares the live selector table and selection with the
// specification's literal table.
func specMismatches() []string {
	var out []string
	got := map[string]bool{}
	for _, s := range selectors {
		got[rowOf(s).String()] = true
	}
	want := map[string]bool{}
	for _, r := range specRows {
		want[r.String()] = true
		if !got[r.String()] {
			out = append(out, "missing or changed row: "+r.String())
		}
	}
	for row := range got {
		if !want[row] {
			out = append(out, "row not in the specification: "+row)
		}
	}
	if len(selectors) != len(specRows) {
		out = append(out, fmt.Sprintf("%d rows, the specification has %d", len(selectors), len(specRows)))
	}
	for i, r := range specRows {
		answers, codes := specInput(r)
		c, ok := SelectStrategy(r.kind, answers, codes)
		earlier := slices.ContainsFunc(specRows[:i], func(e specRow) bool {
			return e.kind == r.kind && e.answers == r.answers && e.absent == r.absent && e.code == r.code
		})
		switch {
		case !ok:
			out = append(out, "no strategy for "+r.String())
		case earlier && !slices.Contains(c.Also, r.strategy):
			out = append(out, "not listed in also: "+r.String())
		case !earlier && c.Primary != r.strategy:
			out = append(out, "selected "+c.Primary+" for "+r.String())
		}
	}
	for kind, id := range specDefaults {
		c, ok := SelectStrategy(kind, nil, nil)
		if !ok || c.Primary != id || c.Basis != StrategyBasisKind || KindDefaultStrategy(kind) != id {
			out = append(out, "kind default of "+kind+" is not "+id)
		}
	}
	kinds := map[string]bool{}
	for _, s := range selectors {
		kinds[s.Kind] = true
	}
	if len(kinds) != len(specDefaults) {
		out = append(out, fmt.Sprintf("%d kinds have selectors, the specification has %d", len(kinds), len(specDefaults)))
	}
	sort.Strings(out)
	return out
}

// TestSelectorsMatchSpecification holds the selector table and the kind
// defaults to the literal table of section 4.2.
func TestSelectorsMatchSpecification(t *testing.T) {
	for _, m := range specMismatches() {
		t.Error(m)
	}
}

// TestSelectorOverlayFails proves the check above: changing one row of each
// kind, in its strategy or its condition, makes it fail.
func TestSelectorOverlayFails(t *testing.T) {
	original := selectors
	t.Cleanup(func() { selectors = original })
	ids := []string{}
	for _, r := range specRows {
		if !slices.Contains(ids, r.strategy) {
			ids = append(ids, r.strategy)
		}
	}
	done := map[string]bool{}
	for i, s := range original {
		if done[s.Kind] {
			continue
		}
		done[s.Kind] = true
		for _, change := range []struct {
			name  string
			apply func(*StrategySelector)
		}{
			{"strategy", func(x *StrategySelector) {
				x.Strategy = ids[(slices.Index(ids, x.Strategy)+1)%len(ids)]
			}},
			{"condition", func(x *StrategySelector) {
				if x.Code != "" {
					x.Code = StrategyCodeResponseFields
					if s.Code == StrategyCodeResponseFields {
						x.Code = StrategyCodeDataExposure
					}
					return
				}
				for q := range x.Answers {
					x.Answers = map[string][]string{q: {"unknown"}}
				}
			}},
		} {
			overlay := StrategySelectors()
			change.apply(&overlay[i])
			selectors = overlay
			if len(specMismatches()) == 0 {
				t.Errorf("%s order %d: changing its %s passes the check", s.Kind, s.Order, change.name)
			}
			selectors = original
		}
	}
	if len(done) != len(specDefaults) {
		t.Errorf("overlaid %d kinds, want %d", len(done), len(specDefaults))
	}
}
