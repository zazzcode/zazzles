# Candidate OSV advisory page validation

Candidate package advisory evidence records a completed check only when all OSV query pages
have a valid response shape. A failed query leaves release metadata and installed-copy advisory
evidence available. [GitHub Bug #158](https://github.com/zazzcode/zazzles/issues/158)

## Required reading

- [Candidate evidence](08c-candidate-evidence.md#2-invariants) and [shared cache](13-agent-ready-output/01-shared-cache-and-timings.md)
- [Code structure](../../standards/code-structure.md), [testing](../../standards/testing.md), and [spec hygiene](../../standards/spec-hygiene.md)

## Scope and review

| Path | Change |
| --- | --- |
| `audit/internal/freshness/candidate_advisories.go` | Share page validation across candidate demand, cache reads and cache warming. |
| `audit/internal/freshness/candidate_advisories_test.go` | Verify successful and failed page handling with stubbed transports. |
| `docs/audit/findings-schema.md` | Document how a failed page is represented in saved evidence. |
| `.zazz/specifications/audit/candidate-advisory-page-validation.md` | Record the fix contract. |

One draft PR targets `stage`. The fix is limited to candidate package queries. Existing byte and
page caps, per-advisory enrichment, evaluator versions and saved input schemas retain their contracts.

## Behavior and verification

| Acceptance criterion | Evidence |
| --- | --- |
| An HTTP 200 body must be a JSON object. An empty object, an advisory array or a string continuation token describes a page. A valid page may carry additional metadata. An error envelope, an object without any page fields, or an incorrectly typed page field cannot complete a check. Each advisory needs an ID. A non-withdrawn advisory also needs affected entries, each with a nonblank package name and ecosystem or at least one range with a nonblank type. | `TestCandidateAdvisoryPageBodies` |
| Demand and warming write only valid pages. A malformed shared-cache entry is bypassed. A valid later response replaces it and is reusable. Warming leaves the candidate budget and captured evidence untouched. | `TestCandidateAdvisoryInvalidPageCache` |
| A malformed later page leaves `advisories_checked` unset and records `advisories_unavailable` with no accumulated advisories. Release evidence and the explicit gap survive snapshot encoding and decoding. | `TestCandidateAdvisoryInvalidLaterPage` |
| Valid pages still follow their continuation token, ignore withdrawn or unrelated advisories, and retain the configured page and byte limits. | `TestCandidateAdvisoriesPagesAndFilters`, `TestCandidateAdvisoryFailuresDoNotFailTheSearch` |

Test the response boundary through the candidate client using synthetic HTTP bodies. Verify a failing
regression on the integration baseline before implementing the shared decoder. Run focused tests,
formatting, Markdown lint, Audit tests and the Audit build to verify the patch.

## Implementation rules

Use the assigned branch and archive as directed by the lead. Record the red and green test results in
execution scratch and limit the patch to the paths above. Surface behavior or scope decisions that
would change the acceptance criteria. The lead handles draft review and branch publication.

## Definition of done

The acceptance tests and Audit gates pass, the tracked documentation describes the saved gap, and the
draft PR links Bug #158 for human review.
