# How remediation works

[Framework overview](README.md) · [Operator walkthrough](running-a-remediation.md)

## Authority and evidence

| Actor or component | Responsibility |
|---|---|
| Coding agent (lead) | Prioritize original findings, choose and compare strategies, prepare or coordinate isolated trials, and submit exact plans. |
| Reviewer | Independently review design, tests, and the selected trial. Reject incomplete work or reopen a verified group before finalization. |
| Owner | Pin the actual actors and policies and decide on the exact artifact when approval is required. |
| Verifier | Independently observe the result, obtain fresh Audit captures and behavior measurements, and sign verification. |
| Go controller | Check evidence and transitions, serialize writes, enforce prerequisites and path grants, and replay the journal. |

The operator pins the original Git commit and tree, executable, environment,
policy, approval rules, initial capture and feed, original associations, path
grants, and four distinct Ed25519 public keys. Keep keys with their respective
actors and retain the latest accepted journal head in trusted storage outside
the checkout. Signatures identify the pinned key that attested to an action.
Keep sanitized trial and behavior inputs in the run's private,
content-addressed artifact directory. The controller checks those bytes
against their pins when accepting relevant actions and dispatching. Isolation
and genuine evidence collection remain the operator's responsibility.

## Check recommendation evidence

The [planning check](running-a-remediation.md#require-audit-recommendations)
uses the validated Audit snapshot and offline replay. Each JavaScript
coverage row and Python or Composer project reports `recommendation_evidence`.
The source scope and companion digest identify the assessment. Read the
runtime, recommendation IDs and conditional actions alongside
the full companion for selectors, impacts and exclusions. A project can have
useful recommendations even when installed copies are unsupported. A Python project
with flat requirements has a plan when Audit finds one set of versions that fits together.
Without one, its row can carry the companion's exact published fixes as `groups`.

Follow the [runtime check](../../agent/assets/remediate/references/recommendations.md#check-the-evaluated-runtime)
even when there is nothing to upgrade. A manifest minimum can differ from the release
running in production. Verify each runtime and its support promises. When
an upgrade is required, use Audit's target by default and another supported line
only for a recorded reason. Check the selected line's impact and record
the resolver result. Hold conflicting advice and its dependent actions.
Independent actions can still inform the trial.

Each row also carries Audit's lifecycle evidence. `lifecycle` holds the
project's `findings.runtimes` rows on every bundle, with or without a
companion, and the offline replay must reproduce them
(`lifecycle_replay_mismatch` otherwise). Intake reports
`runtime_evidence_missing` only when both the companion's runtime and the
lifecycle rows are absent. The saved `runtime` baseline passes through the
Audit target (`recommended`), `recommended_reason`, `upgrade` and any Python projection. `recommendation_evidence` has no
plan. For npm, pnpm and Yarn, `inspect` also shows Audit's whole assessment in `strategy[].candidates`, as `remediation.json` has it. The actions
there explain a step, and their order is not the plan. The agent takes its pull requests, their steps and their order from
[`audit query plan`](../audit/query.md#plan). It reads the plan that `audit plan save` proved and put
[into the project](../audit/guides/remediation-plan.md#keep-the-plan-in-your-project), and from which the owner's page is drawn. After each pull request the agent writes what became of it into `remediation-work.json` beside the plan, and
draws the page again. `runtime_layer` copies the baseline's
`current_basis` and measured releases (`observed`) and states whether the
layer is `required` (upgrade to the Audit target by default), `floor_only` (raise a
stale floor that a measured release with support verifies), `unverified`
(measure first) or `none`. With a companion baseline the state follows
Audit's runtime move: a `runtime-upgrade` action, or a baseline evaluated on
another line than the current one. Audit takes a measured release before every
file, unless a file names a newer version: then the state is `none`, because that version only has to be deployed. Without a move, the state is then `floor_only` when the project's own floor is `eol`.
Without a baseline it comes from the
lifecycle rows. Either way an `eol` row bound by an exact or line declaration,
in any environment, makes it `required`, so `none` never hides an end-of-life
pin. None of these fields changes qualification, coverage or
the signed objective.

A bundle from an older candidate evaluator is replayed once more with
`audit ingest --raw --reevaluate` into intake's private folder, only to verify
the detector evidence. Its projects report `candidate_evaluator_outdated:<version>`
with recovery `reevaluate_copy`: reevaluate a private copy offline into a new
folder, re-pin it and read it again. A bundle from a newer evaluator than the
installed Audit build reports `candidate_evaluator_newer:<version>` with
recovery `recapture` instead: reevaluating it would downgrade the evaluation.

Intake requires the replay to reproduce the findings and installed-copy evidence, including
workspace member attribution. Missing or different copy evidence holds the capture. Both
Inspect strategy and recommendation evidence omit candidate details while evaluator recovery
is required.

`recommendations_available` requires assessed projects without reported
recommendation or intake gaps. `recommended_below_locked_minimum` alone keeps
a row `partial` with `review_gaps`. Resolving that locked constraint is a planning
decision and can begin with the saved evidence. A diagnosis of
`no_compatible_maintained_line` holds the affected work. A missing companion, a copy-only report or
an outdated evaluator leaves a hold. A replayed
empty list is a distinct observation. Neither presence nor absence changes
the signed objective. The check reads local files and never contacts a
registry. The authorized agent owns any collection or recovery.

## Qualify the baseline

The intake adapter inventories the committed Git tree and reconciles locked
npm, pnpm and Yarn projects, workspace members, and lock digests against a combined
saved Audit bundle. A Yarn project is admitted when its committed lockfile,
pin and Yarn settings show Yarn 1 or Yarn 4, the lines whose commands Audit
confirmed, any `yarnPath` is a committed release of that major, and it has no
zero-install layout; the intake reads those files from the repository at the
pinned revision, and `propose` reads them again so that only an admitted
project's `yarn.lock` changes without a design. Any other Yarn project is bound but
its recommendations are held (`yarn_commands_unverified`, then
`yarn_line_unconfirmed` or `yarn_zero_installs`): its strategy row omits
candidate details, as during evaluator recovery, while its affected copies
stay in the signed objective. It validates bound file digests in a private snapshot and
uses the public Audit CLI to replay the detector evidence. It checks both the
all-dependency and production passes; for Yarn, whose detector has no
production mode, Audit saves one pass with scope `all` that serves both. The signed workflow additionally binds the
capture's observed, stable inputs to Git and the declared baseline, checks the
runtime and source evidence through Audit, and requires the pinned frozen feed
on both sides. A capture from a dirty project can have the same Git revision
label as a clean one, so the observed file bytes matter.

For a frozen source, each recorded detector invocation needs a distinct
request digest and a receipt for the pinned fixture. Response digests must
match the observed passes including multiplicity. Identical responses still
need separate receipts. Audit v1 supplies request digests in the declaration.
This check cannot authenticate the provider or prove the mapping between
individual requests and passes with identical responses.

An original ID tracks one advisory on one installed copy in one project. Scope
membership at package level can leave the production advisory count unknown
even when the production detector pass is qualified. An absent report, missing
project, changed inputs, unsupported source, or unknown coverage leaves a hold.
Readable strategy or coverage data can still inform investigation.

### Identify the Audit build

The read-only coverage diagnostic reports `audit_build` from the saved
manifest. A null build or modification flag means the producer did not
record that information. Check the version, source revision and local
modification state alongside independently retained executable digests.
A shared version label alone cannot establish a matched comparison.

### Diagnose Python coverage

Use [the coverage check](../../agent/assets/remediate/references/ecosystems/supervised-trials.md#check-both-scopes)
to inspect one saved Audit scope at a time. The read-only `coverage`
command inventories committed inputs and replays a bounded snapshot of
the capture. It checks the revision in both reports. A normalized detector
input can differ from the original requirements file. The command compares
the raw source digests, including captured includes, with Git instead.

Each Python pass lists captured files in `raw_sources` with a repository-relative
`path` and `sha256`. Look there for the observed bytes of an included file,
constraint or generated pin. A shared file can appear in several passes.
The field is absent when the pass has no raw source evidence. For a lock,
the snapshot itself supplies the lock bytes. For requirements,
`snapshot_sha256` identifies the normalized detector input.
The separate `inputs[].sha256` identifies the committed blob when present.
An untracked output can have an observed digest while its binding stays held.

Keep the reported bundle digests with the run. They identify the bytes
read during diagnosis. They cannot authenticate who produced them.
A bound input links a successful detector pass to source bytes. The
observations describe reported packages and advisory aliases, including
results from partially audited projects. They do not establish installed
copies, deployed groups or comparable advisory snapshots. Both `qualified`
and `complete` stay false. The command has no journal or dispatch effects.

### Diagnose Composer coverage

The same `coverage` command compares each committed Composer manifest and
lock pair to the saved raw inputs. It checks the expected native passes
for that scope and reports missing projects independently. A failed pass
keeps the pair held. Read any available advisory and abandonment results
separately. Mixed repositories can show both Python and Composer results.

A matching digest cannot establish that a lock is current for its manifest,
that PHP satisfies the platform requirements or that the retrieved archives
are authentic. The command inventories a committed Symfony recipe lock and
leaves its review open. Both qualification flags remain false.

### Diagnose Maven coverage

`coverage` is the only way in for a Maven project. The signed workflow pins a committed
lockfile, and a Maven project has none, so `inventory`, `inspect`, `init` and `check` do not
take it. Make the run on the root of a checkout or a clone of the commit:

```bash
./bin/audit run --target "$CLONE" --out "$BUNDLE"
remediate coverage "$CLONE" "$(git -C "$CLONE" rev-parse HEAD)" "$BUNDLE"
```

Audit records the revision only when `--target` is the root of a checkout or a clone whose Git
directory it can read. A subdirectory of a clone, a clone in the reftable format and a copy made
with `git archive` give a run without a revision, and `coverage` refuses it.

| The answer holds | Meaning |
|---|---|
| `inputs` | The `pom.xml` of each module, and the `osv-scanner.toml` beside the root that OSV-Scanner used or the commit holds. Then each other path in the inventory's list `files`, which has every path of the target that Audit read or looked for, whatever it was for: a local parent, or a module that only a profile lists. One where the run found nothing is an input only when the commit holds something there. Last, each committed `pom.xml` that the run does not name: it is held, `reasons` names it, and planning is held |
| `passes` | One pass with the scope `all`, also for a `prod` run. It is `audited` only when its field `sources_bound` is true: the commit holds what the run found, as the table below says, for every Maven project of the repository |
| `observations` | The packages that have advisories, with the advisory IDs. `dependencies.jsonl` is empty for Maven, so read these and `findings.json` |
| `limits` | What Audit did not read or check for this project, for example a profile that was not active |
| `recommendation_evidence` | Always `unsupported`. Audit has no recommendations for Maven yet |

| The run found | The input is `bound`, or needs no row, when |
|---|---|
| A file, and read it (`read`) | The committed file has the digest that the run saved |
| Nothing (`absent`) | The commit holds nothing at that path, and no link, file or submodule in place of one of its directories. A path that differs only in letter case or in its Unicode form counts as the same one, because it is the same on some disks. This does not find every such pair: not a letter that a disk takes for two others, such as `ß` and `ss`, nor some of the characters that have a second code point |
| A place that it could not read, for example because of a link (`unreadable`) | Never |
| A path that a run cannot save, such as one with a colon (`files_not_named`) | Never. It has no row; `reasons` gives the number |

**The Maven projects of a repository are bound together or not at all.** Each `pom.xml` can make another one its
module, and that changes its packages. So each of these sets `sources_bound` to false for every Maven project, also
for one whose own files are all bound:

- one held file, or one committed `pom.xml` that the run does not name;
- one `pom.xml` that is not committed, or that is in a submodule that is checked out;
- **one project that failed**, so that the run has no inventory for it, or one with a supplied inventory. In a repository that
  nobody changed, this is the most likely case: a broken test `pom.xml` below `src/it/`, a parent that is not on
  Maven Central, or a listed module without a file. The good projects still show their packages, but no
  pass is `audited` until that `pom.xml` is repaired or removed in the commit and Audit has run again.

The reason of each pass names the files and the projects that are the cause.

These digests, and with them `sources_bound`, protect against damage and against a mix-up of runs and commits. They do not protect against somebody
who writes a new bundle with new digests: nothing signs a bundle on this way.

An inventory that was supplied to the run (its `level` is not `resolved`) is never bound: nothing
connects it with the commit. The answer says so and still lists the packages.

**Planning is held.** `recommendations_available` is false and `--require-recommendations`
exits 2, also when the Maven project has no finding, and also for a Python or Composer project
beside it. The row of the other project still shows its own evidence. A person or a coding
agent can work on the findings by hand; the Agent does not plan, order or check that work.

Audit resolved the versions itself. The build's own resolution, its profiles and settings, and
repositories other than Maven Central are not verified.

Two kinds of committed `pom.xml` are not listed as inputs when the run does not name them: one in a directory that the
inventory skips, such as `build`, `dist` or `vendor`, and one below a directory named `target`, which is a copy that a
build wrote. Audit starts no project from them either. For one below `target`, `reasons` names the file, and
nothing is held for it. One that the run read or looked for, as a listed module or a parent, is compared as above.

The limit is 1,024 Maven files. Past it, none is listed or bound: `reasons` names the limit,
planning is held, and the projects and their packages stay in the answer.

## Choose and review a candidate

Start with patch, minor, or major upgrades that preserve callers, including
lock refreshes inside existing ranges. Use `relations` to find controlling
declarations and upgrades that may clear several children. A parent is identified
by project, ecosystem, declaring manifest, and package. Its reachable targets
come from observed paths. Its projected targets come from a full eligible
recommendation whose action list moves only that package to one release. When
several workspace members declare the package, Audit writes a recommendation per
declaring manifest, each listing the edits it needs. Each parent's
`shared_manifests` names the other manifests whose declaration of the package the
recommendation also edits. An aliased declaration, under another name, drops the
projection.
Shared children can appear under several parents. Count the association keys
once and verify every child in the actual trial.

The agent applies the steps of [the plan](../audit/query.md#plan): it runs each step's commands, and
tries a step with no command in a targeted trial or holds it, as the
[plan row card](../../agent/assets/remediate/references/dependencies.md#apply-a-plan-row)
says. It first upgrades or removes the parent where that brings in a safe version.
By default it applies the other forced versions, each in a pull request of its own, and removes a dependency that
nothing in code, scripts, configuration or CI references, without an owner
decision; trials and review still check both, and an override's trial
exercises the callers of each dependent whose range it replaces and confirms
clearance by recapture. Only the size of a refactor is a question for the
owner. The agent asks it in the pull request and does not wait for the answer.
Stricter project instructions take precedence.

If upgrading requires caller or runtime changes, open design work with a caller
and API inventory. Record coverage gaps and add tests before proposing the
migration. If no maintained clearing release works, the agent
[replaces the part that the application uses](../../agent/assets/remediate/references/substitution.md#choose-the-replacement):
first with the platform or a small module of its own, then with another maintained
package. If neither fits, the finding is reported as not fixed. Audit publication history
supports that judgment. A year without a publication warrants considering
replacement. Unknown publication dates and the age of the installed version
are distinct facts. When a fix crosses a major version, the
agent also examines and tries the higher one before it
[chooses the version for the whole stack](../../agent/assets/remediate/references/strategy.md#choose-the-major-version-before-you-build-the-stack).
It then
[compares the old and the new version](../../agent/assets/remediate/references/behavior.md#compare-the-old-and-the-new-version)
of the application and names every difference it found in the PR.

Each proposed group requires verified prerequisites outside the group.
A trial identity combines base, commit, version, resolver and runtime. A
proposal may include each identity once. Failed alternatives remain recorded
across rejection. Cite their exact records when comparing new alternatives.

For a refactor, follow the [target review process](../../agent/assets/remediate/references/migration.md).
Pin the independently reviewed design in the target index. Routine changes
can describe the change in the plan. Prepare and test authorized branch
proposals before owner approval unless stricter instructions apply. Follow
the [workflow to the owner's approval](running-a-remediation.md#from-a-fix-to-the-owners-approval) for review,
fixes and owner decisions. A PR decision cannot replace a signed action.

Every plan pins its selected trial, allowed paths, and behavior contract. A
behavior contract includes normal and error assertions for each API. Capture
setup, teardown, logs, exact executed counts, observed assertions, and negative
controls on both sides. For an intended behavior change record its rationale
and obtain approval. Review and approval bind the exact shared subject and
sorted finding IDs. A rejected subject cannot be submitted unchanged, and
repeated rejections can exhaust the review budget. Disjoint work can continue
while a design, decision, or technical blocker is pending.

## Dispatch and recover

An authorized trial prepares a candidate commit in isolation. The controller
checks that a passing trial is exactly one commit on the pinned base and that
its changed paths match the reviewed plan. The dependency-only routes restrict
changes to existing regular dependency files and permitted manifest fields.

Verification prepares its comparison outside the write lock. Under the lock,
the controller replays the signed chain and rechecks the configuration and head.
Dispatch checks the signed transition, prerequisites, and path reservations.
It records an exclusive intent before creating a private Git reference under
`refs/zazzles/` using compare-and-swap. This is the native write. The operator's
checkout, index, branches, and remote publication remain under external control.
If a response is lost, replay the journal and have the verifier inspect the
private reference before proceeding. The verifier can record an absent
transaction with evidence once the executor is stopped, or a failed candidate
with observed evidence. Retry requires a different trial.

The complete group shares one subject. The status output shows shared plan
and verification fields under the first ID. Other members point to that ID
through `Group`. If a verified dependency-only group needs to be redesigned
with other findings sharing its paths, an independent reviewer can reopen the
whole group before finalization. The reopened work requires fresh review and
verification. Reopening also invalidates dependent plans and approvals through
shared groups and prerequisite chains. Reconcile active dependents first.
A technical blocker can cite exact prior failures. After resumption,
include at least one new failed attempt before blocking again. Record an owner, a
next action, and a retry trigger. Approval waits and blocked work stay open.

## Compare and reconcile

1. Freeze both Audit bundles once and validate their manifest-bound evidence.
   Snapshot only public evidence files and referenced inputs. Each comparison
   side has a limit of 4,096 files and 1 GiB, with smaller limits by file type.
   Initialization checks the frozen fixture name, declared and observed hashes
   and Audit source coverage before creating a signed run.
   Submit the full, exact bounded objective to public Audit comparison.
2. Split only after an explicit summary overflow. At each split try project,
   workspace, connected parent, shared recommendation, installed-unit, and
   individual advisory boundaries. Shared labels join related units
   transitively. Order the resulting blocks by estimated output size and
   canonical key, then put each block in the lighter of two partitions.
   Recurse only on overflow. A singleton that exceeds the limit stays held.
3. Verify that each child binds the same immutable pair and agrees on the whole
   comparison. Validate its detail hashes, counts, target mappings, and verdicts.
   The union must contain every original target exactly once. A failed child
   prevents a partial receipt. Keep every entry in `parts` for replay.
4. Evaluate qualification separately from the observed clearances. A comparison
   can list cleared IDs and still hold for source, coverage, movement, new
   advisories, or inconclusive transitions. Keep `qualified`, `holds`, and the
   exact `cleared` set together.

For a stacked layer,
`audit compare --before BASE --after HEAD --parent PARENT --format evidence`
shows the chain of three comparisons, and `--advisory ID` or
`--library NAME` prints one original advisory's or library's tracking.
These views inform reconciliation and never replace the signed comparison.

The verifier uses `check` to qualify fresh evidence for the exact observed
candidate. Finalization repeats the comparison and behavior checks for every
original ID on a single integrated commit. The final capture must postdate
the latest signed event. The time comes from the manifest-bound comparison
context (`observed.assessed_at`). A fresh render of old detector evidence
retains its original assessment time. Bind new behavior logs to that head and the integrated
capture digest. Keep clocks synchronized. The controller compares the
integrated file set and entries with the verified trials and holds residual
findings or unreviewed changes. A successful local result allows preparation of
a draft packet. Independent packet review and a separate owner grant precede
read-only host preflight.

## CI evidence

The read-only `ci` command compares a reviewed job plan with a separate
provider observation. It matches jobs by workflow path, event and expanded
name, then checks the run, attempt, tested revision and applicable PR pins.
This prevents an earlier push from satisfying the PR obligation. A green
job with a skipped required step stays held. Test jobs require positive
passes and zero failures. A plan can also require a minimum number of
passes or cap skipped tests per job. A missing skip count cannot satisfy a cap. When profiles are selected, their actual names
must cover the selection exactly and their counts must sum to the job totals.

The operator establishes the expected matrix and verifies the origin of the
inputs. Missing host events, undisclosed retries, required artifacts and
reasons for skipping tests need separate inspection. See the
[operator procedure](running-a-remediation.md#check-hosted-execution).
The comparison cannot advance the signed journal or publish a change.

## Coverage limits

The local run supports saved Audit evidence for the qualified npm and pnpm
inventory, and Yarn projects on Yarn 1 or Yarn 4 without a zero-install
layout; any other Yarn project is qualified and held. Python, Composer and Maven sources, container images, and deployed runtime
coverage require independent qualification. Bun projects are not supported yet
([issue 398](https://github.com/zazzcode/zazzles/issues/398)). `inventory`, and every command
that reads the committed tree again, such as `inspect`, refuses the whole repository when that
tree holds a `bun.lock` or Bun's older binary `bun.lockb`, or a `package.json` outside a claimed
workspace that declares dependencies or workspaces with no npm, pnpm or Yarn lockfile beside it. It
exits 1 with an error that names the project and the lockfiles it found, for example
`project "." requires one supported lockfile; found [bun.lockb]`; a Bun lockfile beside another
lockfile is refused the same way, and a `bun` pin beside another manager's lockfile is refused as
`packageManager conflicts with ...`. A workspace member that keeps a `bun.lock` or `bun.lockb` is
refused as an independent lockfile. The content of `bun.lockb` is never read. This is a command
error, not a hold with a reason code, so no npm, pnpm or Yarn project in that repository is
inventoried either.

A local package that its owner's lockfile installs is part of the owner's project, as Audit's
[discovery](../audit/reference/rules/discovery.md) keeps it, so it needs no lockfile of its own: a
Yarn `file:` or `portal:` directory the lockfile records, and a directory an npm v2 or v3
`package-lock.json` links to and records. A Yarn `link:` package, a pnpm `file:` directory, a
directory the lockfile does not record and one that keeps its own lockfile stay projects of their
own. Two limits remain. A local package that holds only `npm-shrinkwrap.json` is claimed by Audit,
which does not count that file as a lockfile, but `inventory` counts it and refuses the repository
with `requires one supported lockfile; found [npm-shrinkwrap.json]`. A claimed local package's own
`package.json` is not a pinned input of the binding and its selectors are not reconciled with the
lockfile; only the owner's manifests and lockfile are.

The controller consumes
observations from trusted external trial and verification environments. A
lockfile result alone establishes neither the contents of a deployment nor
the behavior of a running service. Work that requires an unqualified source,
runtime, or permission stays pending.

## Code Scan handoff

In combined work, the Code Scan agent also receives the Audit report and the dependency report, because a
[required follow-up](../../agent/assets/remediate/references/behavior.md#required-follow-up)
is a change in the application's own code.

Keep each original Code Scan fingerprint, rule, source span, revision, affected
callers, analyzer coverage, and any existing reproduction evidence together.
Carry that record into a separately authorized source repair, with reviewed
behavior assertions and independent rescan evidence. A mixed remediation can
share caller tests and the final commit while retaining separate dependency
and Code Scan proof. The dependency controller retains signed workflow authority.

Use the read-only `remediate scan-inspect`, [`scan-packet`](code-scan-evidence.md#hand-one-item-to-an-implementer),
[`scan-index`](code-scan-evidence.md#plan-by-card),
[`scan-locate`](code-scan-evidence.md#find-an-entry-after-editing-its-registration),
`scan-compare` and `scan-verify` commands to preserve contextual callers,
hand selected work to an implementer, list settings and shared places in repair order, retrieve entries after edits, compare
saved evidence and check independent caller proof. Final verification uses a full execution independently
designated for the final tree. A combined handoff also requires accepted
Audit evidence pinned to that execution. The owning workflow plans and authorizes
repairs, accepts evidence and controls signed state transitions.
[Import saved Code Scan evidence](code-scan-evidence.md) ·
[Verify a rescan sequence](code-scan-evidence.md#verify-a-rescan-sequence)
