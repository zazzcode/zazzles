# What failed and what worked

## The NodeGoat failure

The Lead found viable dependency changes and gathered useful evidence. It did not consistently
turn that evidence into approved work or turn unresolved migrations into assigned specifications.
The failure ran in both directions. Some work stopped before it needed to, while other work
advanced without the required approval.

### A trial with 134 affected copies

The starting point for this trial was the third new draft with 175 affected copies.
A compatible refresh and development watcher change produced a **local rehearsal** with
134 affected copies overall and 16 in production, down from 18. The comparison confirmed
38 copy clearances, classified zero new copies and left four transitions inconclusive.
A drop of 41 is therefore not evidence of 41 verified fixes.

The proposed diff contained only the manifest and lockfile. It had install, application
and watcher checks. A separate application refactor spec was unnecessary for this particular
change. Its third plan review still found material defects in the work order.

| Failure observed | What the Lead should have done |
|---|---|
| Packaging consumed a body template before the plan produced it. | Build and verify the prerequisite graph before the first review. |
| The package step recorded comparisons without enforcing the required result. | Require typed assertions on the exact packed revision and both scopes. |
| A retry assumed the remote branch was absent even after a successful push. | Reconcile the remote state and resume only an exact reviewed match. |
| Source qualification and target selection lacked complete binding to retained evidence. | Bind the executable, sources, trial tree, runtime and release choice to the decision. |

The rehearsal correctly stayed unpublished after the review cap. These were defects in
execution and verification instructions, including safety-critical omissions. They did
not demonstrate that the dependency change itself was impossible. The trial also used a
watcher release whose affected descendant was discovered later. A corrected work order
would still require requalification. **134 was never the delivered count.**

### Approvals were conflated

The broader NodeGoat plan received an overall `revise` verdict. A material dry-run finding
in round two should have stopped that review path under the
[checkpoint rules](../../../../agent/assets/skills/zazzles-dependency-remediation/guides/checkpoints.md#plan-review-rounds).
A third overall review did not cure it. The first three drafts proceeded on narrower local
dispositions, draft authority and exact candidate reviews. Those checks established useful
technical evidence. They did not establish the required plan approval. The later Helmet and
watcher changes received separate scoped approvals.

A programmatic gate should have prevented that mistake. It should also have kept unrelated,
independently authorized work available. A new filename or a smaller subset of a rejected
objective cannot reset review history.

### The missing transition to refactoring

The run produced phase work orders, independent reviews, a private HTTP and seed harness,
and additional watcher and rendering checks. The ordinary test command succeeded with
zero unit cases. No authored API test specification, new Postman collection, replacement
design specification or separately reviewed refactor specification was found in the run.

Swig replacement, Markdown rendering changes and MongoDB driver migration were recorded
as residual work. Their next design and test decisions were left to a later session.
The process-wrapper removal and Grunt scanner replacement also proceeded with phase
documents and scoped reviews. Those records do not demonstrate the separate design
and refactor approvals described in the replacement playbook.

The [replacement workflow](../../../../agent/assets/skills/zazzles-dependency-remediation/playbooks/no-upgrade-replacement.md#design-prove-refactor)
already describes these activities. The new requirement is that **the Lead creates the
required work, assigns it and follows its evidence through review**. A list of possible
next steps cannot substitute for that transition. See the
[worked example](03-refactor-workflow.md#worked-example-replacing-a-template-engine).

## Five application results

These observations summarize the December 2026 runs and independent Astra 6.3 review.
The units differ by ecosystem. All published work was draft-only. The exercises excluded
exploit-positive teaching scenarios.

| Application | Observed result | What an automated run must preserve |
|---|---|---|
| Next.js with pnpm | 12 affected copies to zero, including eight production and four development. Both builds, lint parity, snapshots, database checks and ordinary rendering passed. | A compatible Next 15 line worked after Next 16 checks failed. Live comparison reconciled 109 advisory transitions. Frozen provenance, build evidence and enrichment held promotion. Compiled package identity remained incomplete. |
| DVWA with Composer | One production lock entry with two high advisories to zero in both scopes. A targeted YAML patch preserved the generated API schema after separating existing diagnostics. | The PHP detector worked while the generic copy metric was unavailable. Show library and advisory counts. |
| Node demo with npm | Four affected production copies and eight advisory transitions cleared in one lock-only transaction. Five HTTP cases and four frozen comparisons passed. | Three plan reviews exposed brittle shell assertions. Preserve both native scopes, frozen proof and the limits of embedded SQLite coverage. |
| GraphQL with Python | Thirteen affected records to zero in a derived inventory. The candidate had 49 PyPI distributions and a separately pinned Git dependency. | Direct detection failed on the Git line even after pinning. The live comparison left one predicate inconclusive. Separate range evidence and a source lookup supplemented it. Preserve the Python 3.10 support change and token lifetime checks. |
| NodeGoat with npm | Five new drafts reduced 189 copies to 157 overall and 52 to 14 in production. The final result included 115 high or critical copies, ten in production. | Confirmed 29 all-scope copy clears and 78 advisory clears. Seven copy transitions were inconclusive. Production had 22 definite clears and 16 inconclusive transitions. Scope movement explains part of the drop. |

NodeGoat's development count rose from 137 to 143. Native npm entries fell from 158 to 138
overall and 54 to 17 in production. The final 157 affected copies remained open. The
ordinary 16-case harness and a development restart check passed. Hosted workflows were
skipped because they included excluded teaching cases. A skipped check has no passing result.

The review identified two stale draft status statements, later corrected after independent
review and hosted readback. Generate status from the current receipts to prevent drift.

### What still needed work

Ten high or critical production copies remained under the body-parser, Express, Marked,
MongoDB and Swig controllers. The attempted direct parser update retained an affected
nested copy. One driver candidate introduced an advisory and another required pinning an
unsupported release. Those tests reject particular routes. They do not establish that
a maintained migration is impossible. A successful newer runtime smoke check also did
not prove compatibility with the entire service, driver and browser toolchain.

The legacy NodeGoat graph included 515 bundled records without canonical registry
tarball locations and a GitHub tarball. The frozen export also encountered duplicate
advisory identities. These are evidence limitations. Removing development dependencies
solely to reduce the count would have broken an existing optional workflow. The Lead
must account for its callers and retain the applicable execution restrictions.

## Limits of the evidence

These were five deliberately vulnerable applications. They demonstrate failure modes and
successful routes, not production reliability or a measured advantage for any model.
The cases below are reusable regression inputs. No fixture should depend on private package
inventories, raw logs, live advisories, or historical branch names.
