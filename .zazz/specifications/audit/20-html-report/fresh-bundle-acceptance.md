# Audit 20 — Fresh bundle acceptance

**Implementation contract · 2026-12-20.** Branch `audit-fresh-bundles`, stacked on
`audit-rows-default`. Part of [Audit 20](README.md).

## Goal

Fresh, complete Dependency Audit bundles with remediation recommendations for the seven example
applications: Juice Shop, Vulnerable Next.js, VulnerableSymfony, ThreatByte, Capital, DVWA and
Damn Vulnerable GraphQL Application. Each bundle is captured by one verified Audit build at a
pinned target revision. It must meet the reporting and remediation data requirements, and the
remediation agent must be able to plan from its machine data without reading the HTML.
Archived results, replayed HTML and synthetic fixtures do not count as fresh evidence.

## Scope

Fix the defects the fresh runs expose, at the layer where the data goes missing:

| ID | Layer | Requirement |
| --- | --- | --- |
| FB1 | Rendering | Phase 0 shows one runtime badge per project, runtime and status, worst first, with the number of places checked (one lifecycle row: a project, environment and context, whose declarations may be several or none). Runtime reason codes carry plain wording. It lists every declaration that is not supported, with where it was found, its lines and its reasons. Supported declarations are only counted. A runtime image or any measured environment (`observed:<environment>`) counts as a deployment, as lifecycle's `deployment_unobserved` does, not only production. |
| FB2 | Rendering | Counts agree in number: `1 advisory`, `1 path`, `1 more project`, `1 locked release`, every capped `N more` summary and the like. |
| FB3 | Rendering | The provenance link names recommendation evidence. It does not say installed copies, because Composer and Python have none. |
| FB4 | Evaluation | A pip-audit advisory that lists fixed versions without an interval is decided for any other release by that advisory's own captured OSV interval. Python OSV commit ranges are dropped only beside a version range; commit ranges with only a version list stay undecided, for captured and published records. The audit tool's exact fix settles its own advisory (matched by ID or alias) unless that advisory's own interval covers it. An advisory without a decidable interval stays unknown. |
| FB4a | Rendering | A package Audit could not decide shows the audit tool's own fix and the advisories that fix leaves open, or the advisories it lists no fixed release for. An enrichment fix or another package's fix is not shown as the tool's. |
| FB5 | Agent intake | When a project has no controller to recommend from, as with flat Python requirements, the coverage row carries the companion's `groups`. |
| FB6 | Agent intake | A capture without a comparison context omits `assessed_at` instead of writing the zero time. |
| FB7 | Query | `audit query release` on a bundle with no npm or pnpm project exits 3 with `copies_not_computed` and says what to read instead. |
| FB8 | Documentation | Every emitted reason code has a meaning and a next step in [reason codes](../../../../docs/audit/reference/rules/reasons.md). The docs also say which projects have no dependency records, where a package-level plan lives, and when a `replace` step appears. |

Out of scope, filed as extensions: resolving GitHub Actions `${{ env.NAME }}` runtime selectors,
and auditing the pinned lines of a requirements file that also holds an unpinned VCS line.

## Decisions

- **Evaluator version stays 11.** FB4 only turns some Python results from unknown into decided.
  It adds no saved field. Older reports have no compatibility promise, so a reader asks for a
  rescan. A version bump would rewrite 24 fixture files and push the pull request past the
  50-file cap.
- **Sample HTML.** The gallery test renders the seven committed examples from their saved JSON.
  Their `report.html` files follow template changes in this pull request. Fresh sample data is
  published in a separate pull request.
- **DVGA projection.** Upstream `requirements.txt` has one unpinned Git line, which fails the
  whole pip-audit input. The fresh DVGA bundle audits a local projection commit that removes only
  that line. Its report says that 46 PyPI pins were audited and the Git dependency was excluded.
- **Capital.** The Yarn frontend is unsupported. The bundle covers the Python backend and exits 3
  for incomplete project coverage.

## Acceptance evidence

Evidence lives outside the repository in a private evidence directory; it is not committed. Each
application row records:

- Fresh capture: build, target revision, generation time and comparison context.
- Bundle completeness: every expected artifact, `audit query validate`, manifest digests,
  companion binding and a byte-identical offline render.
- Raw replay agreement.
- CycloneDX 1.7 schema validation.
- Recommendation coverage and left reasons.
- Agent intake: `inspect` for npm and pnpm, `coverage` for both scopes otherwise.
- HTML checks: list counts, navigation, totals, workflow, decision explanations, terminology,
  accessibility, keyboard use, layouts, the no-script page, responsive widths and print.
- Paid judge results with `gemini-decision-1`, recorded as answers, confidences and input tokens.

Checks: `go test ./audit/... ./agent/...`, `go vet`, `gofmt`, `CGO_ENABLED=0 go build`,
`go test ./tools/docguard`, Markdown lint and `git diff --check`.
