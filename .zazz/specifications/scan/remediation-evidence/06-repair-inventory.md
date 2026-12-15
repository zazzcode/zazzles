# 06 — Project inventory relevant to a repair

Parent: [Remediation evidence](README.md). Uses the catalog of [03a](03a-protection-catalog.md) and the saved rows of [03b](03b-protection-forms-per-finding.md) to define "match"
and the slots of [02a](02a-operand-positions-record.md) to narrow it.
Recommendation: **follow-up** — agents found and reused these things themselves, later than they should have; each part
needs a verified-import definition per finding type, and the test census stays opt-in in the packet.

## 1. Capability

Code Scan records three inventories, from source, and the packet selects the relevant entries per finding:

- **(a) Protection libraries and helpers in use.** Libraries from the 03a catalog that the project imports and calls,
  and project functions whose bodies an existing recognizer classifies (for example a key-pruning helper or an
  escaping replacement), each with where it is imported and called.
- **(b) Sensitive-field census.** Per model or table, the fields with security roles (credential, login identifier,
  role source, owner reference, name hint) the scanner already establishes, with evidence, so an allow-list written
  during a repair can leave them out.
- **(c) Tests that reach the route.** Test files that import the handler's module or request the entry's route, and
  the repository test helpers they import.

Nothing is sent to the decision model.

## 2. Required reading

- [Mass assignment, security-field census](../../../../docs/scan/analysis/mass-assignment.md#security-field-census)
  and [information exposure](../../../../docs/scan/analysis/information-exposure.md).
- [Document scope 2, section 4.3](../document-scope-2-authorization.md#43-facts-of-a-record): native collections have
  no census (not yet merged).
- Code: `scan/internal/langjs/modules.go` (`imports`), `package_manifest.go`, `package_origin.go`,
  `mass_assignment.go` (`securityFields`, `modelAttributes`), `response_disclosure_credentials.go`,
  `response_disclosure_mongoose.go`, `response_disclosure_prisma.go`, `document_operand_shapes.go`
  (`keyFilter`, `prunedEntries`), `xss_protection.go` (`replacementMode`); `scan/internal/langphp/doctrine_storage_link.go`
  (census); `scan/internal/analysis/authorization.go` (`SecurityFieldFact`), `mass_assignment.go` (roles);
  `scan/internal/walk/walk.go` (walked files).
- Standards: as in [01](01-work-item-packet.md#2-required-reading).

## 3. Invariants

1. **Verified, not named.** A library is listed only when a project module imports it and calls the imported
   binding; a helper only when a recognizer classifies its body. No entry comes from a file, function or variable
   name. Absence from the list means only that nothing was verified.
2. **Census reuse.** (b) projects the census the scanner already computes for mass assignment, disclosure and PHP; it
   adds no new role and no new name list.
3. **Locations, not content.** (c) lists test files and helper modules by path and line; no test body, assertion or
   expected value is saved or shown.
4. **Reported, not sent.** Request bytes are unchanged.

## 4. Semantics

### 4.1 (a) Protection libraries and helpers

Report-level, saved once in `findings.json` as `project_inventory.protections`:

```json
{ "catalog_id": "xss.js.escape-html", "kind": "library", "library": "escape-html",
  "imports": [{ "span": {} }], "calls": 3, "call_sites": [{ "span": {} }], "installed": "dependency" }
```

- `kind: library`: a 03a catalog row with a `Library`; the project imports that module (resolved import, not a string
  match on a call) and calls the binding at least once. `installed` is `dependency`, `dev_dependency` or `not_declared`
  from the package manifest.
- `kind: installed_not_imported`: the catalog library is declared in the package manifest and no module imports it;
  listed so the agent knows it is available, with no call sites.
- `kind: helper`: a project function whose body an existing recognizer classifies with an effect that a catalog row
  names (phase A: the key-pruning shapes `keyFilter` and `prunedEntries` accept; escaping replacements
  `replacementMode` accepts). `catalog_id` names the row whose effect matched; `definition` and up to 8 call sites.
- Bounds: 64 entries, 8 locations each.

Per finding, the packet selects entries whose `catalog_id` is in the use's 03b `protection_forms` lists (any
basis), so "match" means: same kind, language and context as the catalog row the finding lists.

### 4.2 (b) Sensitive-field census

Report-level `project_inventory.security_fields`, one record per model or table identity the scanner already keys
(`js-attribute:`, `js-sql-column:`, Sequelize, Mongoose and Prisma model IDs, `php-object:` and Doctrine keys):
`{ "model": "…", "fields": [{ "field": "…", "roles": ["credential"], "evidence": [{ "span": {} }] }], "source":
"mass_assignment_census" }`. Per use, a `census_ref` names the model when the operation's target model is known (a
model-bound write or read, a disclosure binding, or a scope-2 collection identity mapped to a model); otherwise the packet shows
`census: unavailable` with reason `target_model_unknown` or `native_collection` (native document collections have no
schema; scope 2 states the same limit).

### 4.3 (c) Tests that reach the route

Entry-level `entries[].tests`, up to 16 files and 8 helpers each:

```json
"tests": {
  "read": "walked_test_files",
  "files": [{ "path": "…", "reaches": "requests_route | imports_handler_module", "at": [{ "span": {} }],
              "helpers": [{ "path": "…" }] }],
  "files_omitted": 0
}
```

- A test file is a walked file that the project's test runner configuration matches (`jest` and `vitest`
  `testMatch` and `include` in the package manifest or a literal config object), or, when no configuration is read,
  the runner defaults (`*.test.*`, `*.spec.*`, files under `__tests__`). `read` says which rule applied.
- `requests_route`: a call in the test with a literal method and URL that `routePatternMatch` matches to the entry
  (`supertest`-style `request(app).post('/x')`, `fetch`, `axios`). `imports_handler_module`: an import that resolves
  to the module containing the entry's handler.
- `helpers`: repository modules the test file imports that are themselves test files or under a test directory.
- Files the scan excluded are not read; exclusions keep their scope records.

### 4.4 Presentation and Agent exposure

- HTML: a "Project inventory" section (libraries, helpers, census) and per entry a "Tests" line. SARIF: unchanged.
  Recommendation: for a finding with a matching `library` or `helper` entry, one action "The project already uses
  FORM at FILE:LINE; a repair can reuse it." No action for the census or tests.
- `scan-packet`: `inventory.protections` and `inventory.security_fields` selected per item. Tests only when the
  request has `"include": ["tests"]` (§12).
- Installed guidance (`sources.md`, "Choose the repair"): prefer reusing a listed library or helper that the project
  standards allow; exclude every census field with a security role from an allow-list unless the project rules say
  otherwise; when tests are included, start from them and keep their helpers. The isolation paragraph applies:
  a test that reveals expected findings or prior solutions is evaluation material; set the attempt aside.

## 5. Scope and review shape

**Allowed directories:** `scan/internal/analysis/`, `scan/internal/langjs/`, `scan/internal/langphp/`,
`scan/internal/report/`, `scan/internal/judge/` (tests only), `agent/internal/codescan/`,
`agent/assets/remediate/references/`, `agent/install/`, `docs/scan/`, `docs/agent/`. Three draft PRs to `stage`:
`scan-security-field-inventory` (b), `scan-protection-inventory` (a, after 03b), `scan-entry-tests` (c).

| File | New or modified | Reason |
| --- | --- | --- |
| `scan/internal/analysis/project_inventory.go` | new | Records, closed values, validation |
| `scan/internal/analysis/analysis.go`, `entries.go`, `saved_evidence.go` | modified | `AnalysisReport.ProjectInventory`, `CandidateUse.CensusRef`, `EntryPoint.Tests`; saved validation |
| `scan/internal/langjs/inventory_protections.go` | new | (a) |
| `scan/internal/langjs/inventory_census.go`, `scan/internal/langphp/inventory_census.go` | new | (b) projection of existing censuses |
| `scan/internal/langjs/entry_tests.go` | new | (c) |
| `scan/internal/report/inventory_guidance.go`, `html.go` | new, modified | Action and section |
| `agent/internal/codescan/wire_scan.go`, `packet.go` | modified | Decode, select per item, `include` request key |
| Tests | new | One per producer; request bytes; packet selection; isolation of test content |
| `docs/scan/schema/zazzles.scan.findings.v4.schema.json`, `docs/scan/findings-schema.md`, `docs/agent/code-scan-evidence.md`, `docs/agent/schema/zazzles.agent.scan-packet.v1.schema.json` | modified | Projection, packet field and `include` |
| `agent/assets/remediate/references/sources.md`, `agent/install/source_navigation_test.go` | modified | §4.4 guidance |

**Non-goals.** Name-based helper discovery; a census for native document collections; reading test bodies or
results; Python test discovery (later phase).

**Risks.** The census projection must not change mass-assignment or disclosure records (AC-3). The test census reads
files the walker already includes; a target whose tests contain evaluation material is the operator's to exclude, and
the packet keeps tests opt-in.

## 6. Decisions

**D-1. "Match" is defined by the 03a catalog.**
**Why.** It ties the inventory to what a rescan can record for this finding and avoids a second list of protection
libraries.

**D-2. Report-level inventory, per-item selection in the packet.**
**Why.** Libraries and the census are properties of the project; saving them once keeps reports small.

**D-3. Tests are locations only and opt-in in the packet.**
**Why.** Test bodies can hold expected outcomes; the evaluation-isolation rule keeps those out of the implementer's
context unless the operator chooses otherwise.

## 7. Agent implementation rules

Shared rules: [README](README.md#agent-implementation-rules-shared-by-every-slice). (a) and (c) need `[opus]`; (b) may
go to `[sonnet]`. Slice-specific halts: a census record changes for an existing fixture; a helper would be listed
without a recognizer classifying its body.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | (a) An imported and called `escape-html` is listed with its call sites; the same module declared but never imported is `installed_not_imported`; a local function named like an escaper with an unrecognized body is not listed; a key-pruning helper of a recognized shape is listed as `helper`; renaming every function keeps the result | `TestInventoryProtections` |
| AC-2 | Packet selection lists only inventory entries whose catalog row the use's `protection_forms` names | `TestScanPacketInventory` |
| AC-3 | (b) The census projection equals the existing mass-assignment and disclosure census for every fixture; a model-bound write gets `census_ref`; a native collection gets `census: unavailable` with `native_collection` | `TestInventoryCensus` |
| AC-4 | (c) A test with a literal `request(app).post` to the route, a test importing the handler module, a test of another route (not listed), a test file excluded by scope (not read); helpers listed; no saved or packet byte contains test source text | `TestEntryTests` |
| AC-5 | Tests appear in a packet only with `include: ["tests"]`; an unknown `include` value is rejected | `TestScanPacketIncludeTests` |
| AC-6 | Request bytes unchanged; saved round trip | `TestRequestIgnoresInventory`, `TestSavedInventory` |
| AC-7 | Guidance in both installed copies, including the isolation sentence | `TestInstallSourceNavigation` |
| AC-8 | Gates in the README pass | Run log |

## 9. Test strategy

Synthetic JS/TS and PHP fixtures with package manifests written inline. AC-3 compares against the existing census
output rather than hand-written expectations. AC-4 includes a test file containing an expected-value string and
asserts it never reaches saved or packet bytes.

## 10. TDD entry point and execution sequence

First failing test: `TestInventoryCensus`. Order: (b), then (a) after 03b lands, then (c).

## 11. Definition of done

- [ ] AC-1 to AC-8 verified per PR; scope diff matches §5; run-log section complete; independent `[opus]` review PASS.

## 12. Open questions

Resolved 2026-12-14 as a lead default under the owner's direction (the owner may revisit): test locations do not
reach the implementer by default. The scanner records them; the packet shows them only with `include: ["tests"]`,
and the installed guidance leaves the choice to the operator, because a target's tests can contain evaluation
material.

## 13. Run log protocol

`.zazz/ephemeral/remediation-evidence-run-log.md`, section "06 repair inventory".

## 14. Agent implementation prompt

```text
In the assigned worktree read AGENTS.md, README.md and 06-repair-inventory.md in
.zazz/specifications/scan/remediation-evidence/, plus 03a-protection-catalog.md and 03b-protection-forms-per-finding.md. Act as [opus] lead.
Build (b), then (a), then (c) as separate draft PRs. Start with TestInventoryCensus failing.
Never list a helper by name. Delegate (b) only, to [sonnet] with an explicit model; report an agent/role/model table.
Append evidence to .zazz/ephemeral/remediation-evidence-run-log.md.
```

## 15. Implementation and review change log

No changes recorded.
