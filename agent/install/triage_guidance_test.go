package main

import (
	"path/filepath"
	"strings"
	"testing"
)

const triageHeading = "## Triage investigation items"

func normalizedGuide(text string) string {
	return strings.Join(strings.Fields(strings.ToLower(text)), " ")
}

func triageSection(t *testing.T, body string) string {
	t.Helper()
	_, section, ok := strings.Cut(body, triageHeading)
	if !ok {
		t.Fatalf("missing %q", triageHeading)
	}
	section, _, _ = strings.Cut(section, "\n## ")
	return section
}

func requirePhrases(t *testing.T, label, body string, phrases ...string) {
	t.Helper()
	for _, phrase := range phrases {
		if !strings.Contains(body, phrase) {
			t.Errorf("%s omits %q", label, phrase)
		}
	}
}

// An agent following SKILL.md to the source handoff meets triage before it selects work.
func TestInstallInvestigationTriageEligibility(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		t.Run(dir, func(t *testing.T) {
			requirePhrases(t, "SKILL.md", normalizedGuide(readFixture(t, target, dir+"/SKILL.md")),
				"investigation triage with the source handoff", "go owns repair eligibility",
				"triage eligibility follows the source handoff")
			body := readFixture(t, target, dir+"/references/sources.md")
			_, selection, _ := strings.Cut(body, "## Select work from Scan evidence")
			selection, _, _ = strings.Cut(selection, "\n## ")
			requirePhrases(t, "work selection", normalizedGuide(selection),
				"`action` set to `repair`, or an eligible investigation item that triage found needs a change",
				"before selecting work, [triage eligible investigation items](#triage-investigation-items)")
			if strings.Index(body, triageHeading) > strings.Index(body, "## Choose the repair") {
				t.Error("triage follows repair selection")
			}
			_, recheck, _ := strings.Cut(body, "## Recheck the same operation")
			requirePhrases(t, "recheck", normalizedGuide(recheck),
				"inconclusive for verification. [triage](#triage-investigation-items) records a false `execution_complete` as a limit")
			section := normalizedGuide(triageSection(t, body))
			requirePhrases(t, "eligibility", section,
				"saved scan evidence only", "run `scan-inspect --evidence`", "triage needs that row",
				"`kind` and the row's `api_model_id` match an entry in the triage operation list",
				"`binding` is `bound`", "`action` is `investigate`",
				"`needs_review`, `needs_evidence` or `supported_potential`", "`assessment_state` is `completed`",
				"`judgments` row shows `completed`, or `reused` from a completed origin",
				"did not establish protection", "false `execution_complete` means the judgment is partial",
				"record it as a limit", "cover the paths the judgment did not examine",
				"check `holds` and the item's `blockers` for its `work_id`", "`coverage_incomplete`",
				"record each with the disposition")
			requirePhrases(t, "review meaning", section,
				"a review item is not probably safe: the scan could not settle it",
				"`blockers` and `finding.use_protection` say which",
				"an item with no saved answer has `assessment_state` `not_run` or `failed`, and `finding.uncertainty` and its `judgment` row's `outcome` and `reason` say why",
				"a probability limit exists only between review and protected",
				"it never moves a finding to review and sets no limit for your own reading")
			if strings.Contains(section, "0.95") {
				t.Error("triage states the probability limit, which reads as a threshold for the agent")
			}
			requirePhrases(t, "operation scope", section,
				"only place that sets the scope", "product decisions dated 2026-12-14 limit triage to these operations",
				"extends it by adding an entry here", "the kind alone is not enough",
				"other operation contracts, such as an orm filter object or a marsdb collection. those items are not eligible",
				"an item of another kind, even when its judged review completed", "null `api_model_id`",
				"open until fresh scan evidence supports a repair")
			requirePhrases(t, "unassessed items", section,
				"did not run is not eligible by default", "`not_run`, `failed`, `evidence_gate`, `observation_only`",
				"nothing has examined it", "keep it as an investigation",
				"operator resolves the recorded reason and runs the eligible judgment", "(#recheck-the-same-operation)")
		})
	}
}

type triageOperation struct{ kind, model string }

// Read only the operation list bullets, so prose that names an excluded
// operation cannot widen or narrow the scope.
func triageOperations(t *testing.T, section string) map[triageOperation]bool {
	t.Helper()
	_, list, ok := strings.Cut(section, "Triage operation list:\n\n")
	if !ok {
		t.Fatal("missing triage operation list")
	}
	list, _, _ = strings.Cut(list, "\n\n")
	operations := map[triageOperation]bool{}
	for _, bullet := range strings.Split(list, "\n- ") {
		fields := strings.Split(strings.Join(strings.Fields(strings.TrimPrefix(bullet, "- ")), " "), "`")
		if len(fields) < 6 || fields[0] != "Kind " || fields[2] != " with " || fields[3] != "api_model_id" {
			t.Fatalf("malformed operation entry %q", bullet)
		}
		operations[triageOperation{fields[1], fields[5]}] = true
	}
	return operations
}

// The operation list names the MongoDB document operation and the Mongoose
// operation contracts. An ORM filter or MarsDB candidate with the same kind, an
// unmodeled use and judged SQL or XSS Review items keep the existing
// investigation rule.
func TestInstallInvestigationTriageKindScope(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	want := map[triageOperation]bool{
		{"nosql_query_candidate", "mongodb-document-query-v1"}:       true,
		{"nosql_query_candidate", "mongoose-model-query-v1"}:         true,
		{"nosql_query_candidate", "mongoose-model-query-v2"}:         true,
		{"nosql_query_candidate", "mongoose-path-id-objectid-v1"}:    true,
		{"nosql_query_candidate", "mongoose-find-by-id-objectid-v1"}: true,
	}
	excluded := []triageOperation{
		{"nosql_query_candidate", "prisma-filter-object-v1"},
		{"nosql_query_candidate", "marsdb-collection-v1"},
		{"nosql_query_candidate", ""},
		{"sql_query_candidate", "sql-text-v1"},
		{"sql_query_candidate", "mongoose-model-query-v1"},
		{"xss_candidate", ""},
	}
	for _, dir := range []string{skillDir, guidesDir} {
		eligible := triageOperations(t, triageSection(t, readFixture(t, target, dir+"/references/sources.md")))
		for operation := range want {
			if !eligible[operation] {
				t.Errorf("%s: triage operation list omits %v", dir, operation)
			}
		}
		for _, operation := range excluded {
			if eligible[operation] {
				t.Errorf("%s: triage operation list includes excluded %v", dir, operation)
			}
		}
		for operation := range eligible {
			if !want[operation] {
				t.Errorf("%s: triage operation list has unexpected entry %v", dir, operation)
			}
		}
	}
}

// Each disposition carries its own proof, and the scope question can force an owner decision.
func TestInstallInvestigationTriageDispositions(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		section := triageSection(t, readFixture(t, target, dir+"/references/sources.md"))
		for _, check := range []struct {
			name string
			want []string
		}{
			{"repaired", []string{"rules for repair items", "permission", "fails before and passes after",
				"smallest supported change", "(#choose-the-repair)", "(behavior.md)"}},
			{"no_change", []string{"already safe for the stated claim", "pins the protective behavior",
				"negative control", "fails when the protection is removed", "one paragraph", "citing the protective lines",
				"the reach answer is no"}},
			{"needs_owner", []string{"intended scope", "ownership", "business rules",
				"evidence and project standards do not state", "record the question", "do not guess"}},
		} {
			t.Run(dir+"/"+check.name, func(t *testing.T) {
				_, bullet, ok := strings.Cut(section, "- **`"+check.name+"`**")
				if !ok {
					t.Fatalf("missing disposition %s", check.name)
				}
				bullet, _, _ = strings.Cut(bullet, "\n- **")
				bullet, _, _ = strings.Cut(bullet, "\n\n")
				requirePhrases(t, check.name, normalizedGuide(bullet), check.want...)
			})
		}
		t.Run(dir+"/scope", func(t *testing.T) {
			requirePhrases(t, "scope question", normalizedGuide(section),
				"for each caller", "[reach question](#check-what-a-plain-value-reaches)",
				"record the answer with the disposition")
		})
	}
}

// Triage records an agent claim. It keeps scanner identity, isolation and verification intact.
func TestInstallInvestigationTriageRecord(t *testing.T) {
	target := fixtureTarget(t)
	invoke(t, filepath.Join("..", ".."), target, "install", "--detected")
	for _, dir := range []string{skillDir, guidesDir} {
		t.Run(dir, func(t *testing.T) {
			body := readFixture(t, target, dir+"/references/sources.md")
			requirePhrases(t, "triage record", normalizedGuide(triageSection(t, body)),
				"original `work_id`, `status` and `action`", "never rewrites scanner evidence",
				"never turns an investigation into a repair item", "agent's claim",
				"every triaged item stays open in the work list, with the disposition attached, until an independent disposition, independent verification and a comparable rescan accept it",
				"a scanner that still reports the item keeps it open regardless", "a missing report does not close it",
				"isolation rules above still apply", "only scan evidence, source, project standards and ordinary behavior tests",
				"protected controls remain regression controls", "a missing finding or a zero count closes nothing")
			requirePhrases(t, "isolation", normalizedGuide(body),
				"keep answer keys, expected findings, prior solutions and evaluator hints out of planning, design and implementation",
				"separate evaluator", "restart in a fresh context")
			_, review, _ := strings.Cut(body, "### `investigate`")
			review, _, _ = strings.Cut(review, "\n### ")
			requirePhrases(t, "investigation review", normalizedGuide(review),
				"triage disposition is the agent's claim", "cannot replace this independent disposition")
		})
	}
	for _, path := range []string{builderPath, builderCopy} {
		requirePhrases(t, path, normalizedGuide(readFixture(t, target, path)),
			"bound repair item", "eligible investigation item that triage found needs a change")
	}
}
