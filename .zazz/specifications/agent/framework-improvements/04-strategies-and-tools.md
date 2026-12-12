# Strategy selection and common tooling

## Keep the agent in charge of strategy

The existing agent found a compatible Next.js line, replaced a wrapper that pinned PyJWT,
and isolated a development watcher release that avoided an affected descendant. These
decisions required application context. The recurring verification defects involved
missing predicates, mismatched identities and ambiguous approval states. Implement those
checks once in Go.

No additional decision model is proposed. If a later evaluation warrants one, compare
route ordering on held-out projects under identical verification policy. Measure verified
fixes, regressions, calls, cost and elapsed time. A classifier cannot grant authority,
supply missing evidence or certify a fix.

## Index by observed failure

Extend the [existing strategy lookup](https://github.com/zazzcode/zazzles/blob/619517b999c53fede09567b2dc80b9807f05a809/agent/assets/skills/zazzles-dependency-remediation/guides/strategy-lookup.md).
Return a short entry containing the trigger, evidence, eligible next trial, proof and
stop condition. Load a detailed playbook when migration, testing or ambiguous evidence
requires it. Avoid forcing every routine upgrade through a large design document.

| Trigger | Lead assignment | Deciding evidence and fallback |
|---|---|---|
| A refresh leaves a nested affected copy | Trace the nearest controlling parent and preview a supported parent-led transaction. | Verify every path and selector. A direct floor can leave an old nested copy. Start design if callers must change. |
| Separate updates conflict on shared pins | Preview the smallest compatible parent and sibling set together. | Compare the actual combined graph. Split regressive groups while preserving shared constraints. |
| Latest major fails build, peers or lint | Identify the exact incompatibility and try a maintained compatible line. | Require equivalent checks, supported runtime and lifecycle disclosure. Do not hide age or peer violations. |
| An obsolete parent pins the vulnerable child | Compare upgrading, removing and replacing the parent. | The Python token wrapper required replacement. Prove token units and lifetime, not just successful creation. |
| The resolver proposes policy changes | Discard that trial and restore the unchanged parent. | Check registry, release age, scripts, overrides, lock version and permitted diff before long tests. |
| A new controller inherits the same physical copy | Compare path, version, integrity, owner edges, production reach and advisory IDs. | Preserve ambiguity. A changed controller alone cannot prove clearance or justify disregarding a new association. |
| A package appears unused | Inspect runtime, deployment, build, scripts, optional tasks and documentation callers. | Verify affected entry points. Removing a dependency that still supports a required workflow needs replacement or authorized retirement. |
| A Git or bundled origin cannot be matched | Capture immutable provenance and separate installed inventory. | Keep a distinct coverage result. Never infer registry equivalence from a name or filename. |
| Native tools differ by directory or environment | Resolve tools in the target working directory and test a compatible declared runtime. | Compare pinned fixture results and actual command status. Retain failed host attempts. |
| A review or execution fails repeatedly | Match the failure class to the [Lead recovery rule](02-lead-orchestration.md#recovery-after-a-failed-review). | Record the changed input that justifies another trial. Repeated identical attempts are not progress. |

## Two regression examples

**A lower total can conceal a failed target.** The NodeGoat body-parser refresh removed
three unrelated development copies while leaving the parser and qs unchanged. Raising
the direct floor installed a new parser but Express retained an affected nested version.
The verifier must inspect the requested advisory, package and ancestry, report collateral
separately and return the controlling dependency to the Lead.

**A larger reduction can be the worse migration.** A watcher trial moved from 172 to
150 affected copies but introduced a notifier path to an affected semver release. Its
declared range excluded a clearing release. A different, exact watcher selection left
157 affected copies yet avoided that descendant. This is evidence for checking each
target across alternative graphs. It is not a universal preference for older versions.

## Reuse first

| Existing component | Keep | Missing capability |
|---|---|---|
| [Audit queries and comparison](../../../../docs/audit/query.md) | Bundle validation, copy and advisory queries, provenance and objective comparison | Reconcile expected roots, packed revisions and scope-specific evidence before accepting a result. |
| [Go native-candidate](../../../../agent/cmd/native-candidate/main.go) | Qualified proposal, inspection, solving, batch and reviewed apply operations | Surface availability, binary pins, supported recipes and explicit reasons for unsupported paths. The solver consumes retained trials. |
| [Plan lint](../../../../agent/assets/skills/zazzles-dependency-remediation/scripts/plan-lint.sh) | Structural checks for plans and phase documents | Enforce typed preconditions and decisions independently of Markdown structure. |
| [Comparison batching](../../../../agent/assets/skills/zazzles-dependency-remediation/scripts/compare-batches.py) | Existing constrained recovery for oversized bounded comparisons | Preserve complete target results without requiring an artificial split. Retain separate strict holds. |

The installed remediation skill examined in the review had nine playbooks and 17 guides.
The guides carried more than twice the word count of the playbooks. Corpus size does not
measure actual context use. The stronger signal was repeated generation and review of
nearly identical shell code. Keep concise guidance for judgment and exceptions.

## Common operations to add

These are proposed library responsibilities. No new command is installed by this document.

1. **Preflight.** Check tool identity, runtime, trusted paths, required capabilities,
   cache containment, disk, expected projects and evidence support. Distinguish an
   unreachable service from an unsupported input before requesting access.
2. **Trial.** Allocate an isolated copy, assert the parent and approved paths, invoke
   the native resolver, retain exact lock bytes, check policy and record install outcomes.
   Support preview and exact application as distinct operations.
3. **Behavior.** Capture stable check IDs, producer status, expected assertion counts,
   fixture state, timeouts and teardown. Apply the same frozen checks to both revisions.
4. **Evidence.** Parse every response with a typed schema. Require each pass independently.
   A successful last JSON document must never mask a missing first result. Match source
   status by source ID rather than matching any success text on the same line.
5. **Publication.** Verify destination, permitted files, commit ancestry, exact reviewed
   body, workflow triggers and scrubbed content. Store intent before creating a branch.
   Use create-only semantics. On retry reconcile branch, base and PR state before any write.
   Reuse only exact matches. A failed lookup is unknown. Conflicting refs or edited bodies
   require review. Verify the returned draft, head, base, files and rendered body.
6. **Resume.** Use one append-only event stream for assignments, attempts, models, source
   identities, errors, progress and review. Derive reports from the latest valid events.
   Separate observed timestamps from approximate reconstructions.

## Access and recovery

| Observed symptom | Narrow capability to verify | Safe response |
|---|---|---|
| Resolver or advisory endpoint unavailable | Configured registry and advisory HTTPS, DNS and proxy settings | Retry an authorized request. Report incomplete detection separately from partial enrichment. |
| NVD rate limit | Configured credential availability to Audit only and service quota | Respect pacing, reuse qualified cache and record partial source coverage. No disclosure of secret values. |
| Tool missing or rejected on PATH | Trusted executable and supported version in the real working directory | Resolve an approved installation. Keep the original failure and effective path in private evidence. |
| Host dependency build fails | Declared runtime, architecture, compatible isolation and package sources | Run a matched disposable environment. Record any support change as a migration decision. |
| Local server or seed fails | Loopback or private network, disposable data, process status and teardown | Verify fixture state, fail on a masked producer and release owned resources. |
| Host identity appears invalid | Credential store, repository read and separately authorized write capability | Verify the actual account and destination. Do not assume an expired credential from a sandbox denial. |
| Unsupported input, unresolved artifact or summary overflow | Parser, provenance or output capability | Record the missing technical proof. Broader permissions cannot repair a format limitation. |

Use fixed, validated command arguments. Keep secrets, machine paths, raw detector responses
and application inventories out of shared reports. Reserve generated code for genuinely
application-specific checks that have their own review and evidence.
