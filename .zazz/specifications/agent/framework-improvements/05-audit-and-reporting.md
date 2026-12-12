# Audit evidence and reporting

## What a reviewer should see first

Render the same decision record in JSON, Markdown, HTML and draft summaries. A reader
should be able to identify the exact tree, coverage, residual exposure and next decision
without opening a raw detector response.

1. **Coverage.** Expected and observed roots, members, runtimes, platform, lockfiles,
   dependency groups, scope semantics and detector versions. Count audited, failed,
   excluded, unsupported and missing projects. Show enrichment separately by source.
2. **Findings.** Distinguish native entries, affected libraries, package-version records,
   installed copies, advisory associations and priority. Show production, development and
   their distinct union. Never sum overlapping scopes or incompatible units.
3. **Change.** Distinguish the original target ledger from the final inventory. Show
   verified, remaining, ambiguous, new and collateral results with controlling parents.
   Include paths that changed owner, location or production reach.
4. **Proof.** Identify live detection, frozen comparison, derived inventory, source
   attestation, artifact inspection and observed behavior. State the actual build,
   revision, input digests, review scope and exclusions for each claim.
5. **Decision.** Show local implementation, approval, live effect, strict promotion,
   artifact coverage and publication independently. List each open cause, affected
   items, evidence, owner, next action, minimum capability and retry trigger.

### Examples of honest summaries

**DVWA baseline.** One Composer project audited. Two high advisories affected one
production library. Both scopes found the same two advisories. Generic copy accounting
was unavailable. Vendored contents were outside the scan.

**GraphQL candidate.** The declared requirements scan failed on a pinned Git reference.
A separate projection found zero matches in 49 installed PyPI distributions. The Git
commit had no indexed matches in the separate query. Both projected scopes used the same
flat inventory. The result cannot establish direct detection or complete Git coverage.

**Next.js candidate.** Both live scopes reported zero affected copies. The strict
comparison lacked common frozen evidence, matching build receipts and confined enrichment.
Audit inspected zero archives. Each installed Next tree had 134 unversioned compiled
manifests out of 144. Unknown embedded versions remain visible alongside the graph result.

## Deterministic inputs and checks

| Source | Compute in Go | Require additional evidence when |
|---|---|---|
| [Project model](../../../../audit/internal/model/findings.go) | Reconcile status, reason, tool, counts, scope rules, inputs and lock digest against a predeclared inventory. Preserve successful projects in partial runs. | A root was never discovered or a member has no defined group boundary. |
| [Digest](../../../../audit/internal/digest/build.go) and [summary](../../../../audit/internal/report/summary.go) | Emit one shared coverage verdict before counts. Use unavailable for an unsupported metric. | Native findings exist without generic copy support. Show the highest supported precision. |
| Native npm, pnpm, Composer and Python results | Require expected scope receipts, tool versions, valid schema and exit semantics. Parse errors and nonzero findings exits separately. | A production-only install omits groups, a Python projection changes input identity or a resolver changes a lock. |
| [Comparison result](../../../../audit/internal/compare/wire.go) and [gate](https://github.com/zazzcode/zazzles/blob/d97bcb930d7e25e0e09e6abcad1aef9dd72d87ba/audit/internal/compare/gate.go) | Bind before, after, objective, workspace, source and build. Reconcile every selected target and whole-project regressions. | A live predicate is weaker than frozen proof, an alias maps to multiple ranges, or an association is inconclusive. |
| Install, archive and source records | Join version, origin, integrity, relative path and controller. Report requested, located and inspected artifacts separately. | An embedded package lacks version or provenance. Byte equality is evidence of identity only for those bytes. |

Reuse the native package manager in its project environment. npm and pnpm provide
all-dependency and production audit responses. Composer supports lock-based and no-dev
audits. Python can supply install reports, a resolved inventory, dependency consistency
and pip-audit results. Use immutable source revision evidence for Git dependencies.
Preserve the declared file result alongside any projection.

A local Go experiment on ten saved bundles showed that checking status and input hashes
could expose failed Python detection and the Composer library count. Its limitations
belong in production acceptance tests. A hash can bind an error response just as easily as
a valid response. Require expected roots, raw response validity, unique scope receipts,
the intended revision and any explicit equivalence proof for intake-only changes. Recheck
the actual packaged revision. No prototype or saved bundle is required to implement this.

## Resolve the summary size failure

The 16 KiB limit applies to the **serialized comparison summary**. It does not constrain
the dependency count or the objective input. The [comparison contract](../../audit/15-bundle-comparison.md#size-replay-and-disclosure)
requires bounded presentation and complete underlying evidence. The observed
[summary fitting code](../../../../audit/internal/compare/project.go) removes project lines
and shortens coverage reasons, leaving a variable-length list of target results inline.

The Next.js result still required 22,205 bytes. Across diagnostic subsets, 109 unique
target outcomes occupied 17,856 bytes as compact JSON. Removing just those entries would
leave an estimated 4,351 bytes before new fields. A NodeGoat rehearsal reached 22,870 bytes
for 105 associations. Diagnostic partitions cannot convert a separate strict hold into a pass.

Propose a versioned output change in Audit.

- Evaluate the entire objective once. Preserve input IDs, totals, outcome counts, reasons,
  coverage, stable row references and a canonical detail digest in a bounded summary.
- Move variable-length target results to keyed JSONL detail records. Verify exact target
  set equality, unique keys, scope, row references, counts and digest before accepting.
- Preserve existing small responses and explicitly negotiate support for the new format.
  Preflight existing full-stream limits. Reject overflow or truncation without emitting
  a successful subset.
- Test 16,383, 16,384 and 16,385 bytes, reordered inputs, duplicate and missing keys,
  altered outcomes and foreign references. Compare decisions across representations.
  An independent source hold MUST survive successful serialization.

## Close the remaining evidence gaps

- Qualify pnpm replay with observed build identity, common positive and negative advisory
  coverage, matched runtime and confined enrichment. Ordinary live responses cannot be
  relabeled as a frozen feed.
- For bundled npm entries and non-registry sources, bind parent distribution, integrity,
  embedded location and observed version. Group aliases without losing distinct affected
  ranges. Preserve inclusive upper bounds such as an authoritative last affected version.
- Keep installed dependencies and shipped artifacts separate. Include compiled modules,
  embedded SQLite, tracked frontend assets and inferred nested releases in their own
  inventory. Distinguish direct proof, inference, unknown identity and no indexed matches.
- Show which ordinary checks actually ran. A skipped workflow, an empty suite and a
  passing process with a failed setup command are three different outcomes.
