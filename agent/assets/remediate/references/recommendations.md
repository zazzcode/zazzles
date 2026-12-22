# Use Audit recommendation evidence

## Capture and bind

- Capture and read recommendation evidence at baseline intake, including when
  Audit reports zero findings. After a runtime change, repeat on the verified
  runtime before selecting the dependent actions. Repeat at the final
  candidate, each exact published head and the exact integrated commit when
  available. This capture is optional for exploratory trials.
- Account for all and production scopes at each required revision. Use one
  combined capture with both passes where the [signed intake contract](records.md#collect-evidence)
  requires it. Record its actual recommendation assessment scope and reconcile
  production evidence without counting the capture as two independent assessments.
  For supervised Python and PHP use the matching
  [coverage diagnostics](ecosystems.md) for the saved scopes.
- Enable `--remediation-facts` on a supported, authorized Audit run or
  external-file ingest for npm and pnpm, Yarn, Python and PHP Composer. Add
  `--package-freshness` for npm, pnpm and Yarn where authorized. Keep archive
  inspection (`--inspect-artifacts`) optional and off unless the download is
  separately authorized. A recommendation run grants no permission for new
  network access or disclosure of private data. Limit requests to authorized
  sources and eligible public package identities. For networked captures or
  recovery, set `--sources` to authorized advisory services and confirm the
  registry access is in scope. If network is unavailable or outside the grant,
  use authorized saved evidence or `--offline` capture. Audit offline mode
  controls enrichment. Isolate native detector access separately and preserve
  any resulting gaps.
- Keep `findings.json`, `remediation.json`, `digest.md` and `raw/` in private
  evidence storage. Verify the exact revision, project, scope, runtime,
  resolver, Audit build and input digests. Retain signed comparison inputs
  unchanged. When a signed capture cannot supply recommendations, keep
  separately pinned descriptive evidence with its sources and limits.

## Read the results before choosing changes

Use the strict check at each required checkpoint. For npm, pnpm and Yarn use
the request from `inventory` and pass the repository, so intake can read a
Yarn project's committed settings. For Python and Composer check each scope
separately against the same full Git revision.

```sh
"$tool" inspect --require-recommendations "$request" "$repo"
"$tool" coverage --require-recommendations "$repo" "$revision" "$bundle"
```

Exit 0 means the assessed projects returned recommendation evidence
without reported gaps, other than `recommended_below_locked_minimum`, which
is a planning decision. Exit 2 preserves the JSON and means that at least one
row is not ready. Read each row's reasons and follow its recovery within
authority. A row whose recovery is `review_gaps` can be planned once its
reasons are handled as [Recover and recheck](#recover-and-recheck) says, even
though the check still exits 2.
A held Yarn project (below) also exits 2. When the only rows that are not
ready are held Yarn rows, plan the other projects from their own rows.
A top-level `comparison binding:` reason from `inspect` holds the whole
capture, even when its coverage rows look ready: `outcome` would refuse it.
Correct what the reason names and capture again before planning. When it names
committed content, such as a manifest range that differs from the lockfile, a
new capture of the same revision gives the same reason. Do not repeat it or
change the baseline commit. Record a capability hold for `outcome`, plan from
the coverage rows that are ready and compare the results with `audit compare`.
Exit 1 means the command failed. Only use results from a validated capture.
The `recommendations_available` field answers the same question in ordinary
diagnostic output. It cannot establish runtime support, installed clearance
or signed qualification. A combined capture reports `capture_scope` as
`all` on both rows. A missing assessment has no recommendation list.
A computed list can be empty.

Read `recommendation_evidence.status`, `recommendation_evidence.reasons` and
`recommendation_evidence.recovery` in each npm, pnpm or Yarn `inspect.coverage[]`
row and each Python or Composer `coverage.projects[]` row. Distinguish
`available`, `partial`, `missing` and `unsupported`. Use available actions in
planning. Use evidence from a partial result for the paths it covers and keep
the remaining gaps open. Recover missing evidence when authorized and retain
unsupported paths as coverage gaps. Absent evidence cannot establish a zero
result. Record an empty assessed result only when replay confirms the evaluator
ran for the expected project and scope.

Read the actual plan in `digest.md` and bound `remediation.json` for the
projects not held. Trace the controller, ordered actions, target releases and
alternatives, selectors, runtime requirements, conditional and remaining
copies, advisory IDs and coverage gaps. Treat
projected coverage as a trial hypothesis. Compare Audit actions with native and
targeted proposals on the same pinned base. Record decisions to adopt, reject
or defer actions, explain divergence and verify what resolved in the actual
locks and installs. Apply the digest rows as
[Apply a plan row](dependencies.md#apply-a-plan-row) says. Follow the
[draft PR review checklist](stack.md#draft-pr-review-checklist).

A project with no controller to recommend from, such as flat Python requirements, has an
empty `recommendations` list and no plan. Its row then carries `groups` from the companion:
each names the `package`, `current` and `target` release, `change_size`, `basis` and the
`covered` and `uncovered` locations. Treat each as an independent exact pin change with unknown
directness. Composer and Python projects have no dependency records or digest decision set, so
`remediation.json` is the plan source. A package with an `unknown` assessment, such as
`inconclusive_search`, gets no group; read its `fix.target` and `fix.unresolved` in
`findings.json` and keep the unresolved advisories open. The Dependency Audit reason-code
reference says what each code means and what to check next.

### Yarn projects

Intake admits a Yarn project when its committed files show a Yarn line whose
commands real Yarn confirmed and an ordinary install layout:

- the line from `yarn.lock` and the `packageManager` pin is Yarn 1 or Yarn 4;
- any `yarnPath` in the nearest `.yarnrc.yml`, and any `yarn-path` in the
  nearest `.yarnrc`, names a committed release file of that same major inside
  the repository;
- nothing is committed where Yarn keeps install state: no `.pnp.cjs`, and
  nothing at the `cacheFolder`, `pnpDataPath`, `pnpUnpluggedFolder` or
  `virtualFolder` a `.yarnrc.yml` sets, or at their defaults (`.yarn/cache`,
  `.pnp.data.json`, `.yarn/unplugged`, `.yarn/__virtual__`); no such setting
  points outside the repository; and no `.yarnrc` or `.npmrc` sets
  `yarn-offline-mirror`.

Settings count from the project directory, its parent directories and each
workspace member's own directory: a hold from any of them holds the project.

An admitted project's evidence is read as an npm project's: its
recommendations, plan and strategy candidates are available, and a plan may
change its `yarn.lock` and `package.json` without a design. `propose` reads
the admitted projects again from the signed baseline and refuses a plan
without a design that changes any other `yarn.lock`. Follow the
[Yarn steps](dependencies.md#apply-and-verify-yarn-work) to apply and verify
its work.

Any other Yarn project is bound and held. Its evidence is `unsupported` with
recovery `review_capability`, the first reason `yarn_commands_unverified`,
then a second reason, then the assessment's own:

| Second reason | Meaning |
|---|---|
| `yarn_line_unconfirmed` | The Yarn that runs is not known or has no confirmed commands: the lockfile and pin disagree or name Yarn 2, 3 or 5 and later, a `yarnPath` or `yarn-path` names another major, no version or no committed file, a manifest or Yarn settings file cannot be read, or `inspect` ran without the repository |
| `yarn_zero_installs` | The project installs from committed archives, an offline mirror or generated Plug'n'Play code, which a plan may not change without a design |

A held project carries no recommendation and no plan, and its candidates stay
out of the strategy. Record it as a capability hold, plan the other projects
and use Audit's prose next steps in `digest.md` by hand. Changes to
`.yarnrc.yml`, `.yarnrc`, `.pnp.cjs`, `.pnp.loader.mjs` or anything under
`.yarn/` need a reviewed design.

Held or admitted, a Yarn project's affected copies stay among the original
associations. `init` needs a path grant for each of them, and `finish` is
refused while any Yarn association remains, so a run with a held, affected
Yarn project cannot reach `finish` or an `observed_zero` outcome. The outcome
lists its associations among the current ones; report them as open, never as
cleared.

### Read plan layers and runtime fields

- Keep each recommendation's `eligibility` and `runtime_option`, and the plan's
  `conflicts` and `excluded`, as Audit wrote them. Read each action's `basis`,
  `prerequisite` and `prerequisite_reason`.
- Intake adds each action's `layer`. The `runtime-upgrade` action is `runtime`
  and comes first. An action with a `prerequisite`, including a `basis: projected`
  Python action, is `dependent`: it holds until the runtime layer is verified and
  is never eligible now. Every other action is `independent` and is planned on
  the base revision. `plan_prerequisite_invalid` marks a plan intake could not
  read, so every non-runtime action is `dependent`.
- Read the baseline's `current_basis` (`exact`, `line`, `floor` or `unbound`)
  and `observed[]` through `runtime_layer`, and follow the
  [runtime layer state](runtimes.md#start-from-audits-lifecycle-evidence).
  Read `runtime.recommended`, `recommended_reason` and `fallback` as saved.
  Use the Audit target by default and the fallback only for a recorded reason.
  A Python fallback projection can show blockers. Hold dependent actions until
  the selected line is verified.
  `recommended_below_locked_minimum` means a locked package needs a newer line
  than the maintained target. The row reads `partial` with `review_gaps`, but
  the strict check does not hold on it. Resolve the runtime constraint and
  record any line choice outside Audit's advice.
- `lifecycle_replay_mismatch` means the saved lifecycle rows differ from the
  replay. Treat the capture as invalid and recapture.

### Check the evaluated runtime

- Check the runtime assessment for each project and scope even when the plan
  has no actions. Before adopting advice, compare the recorded runtime source
  and evaluated version with the independently measured release in each target
  environment, its effective runtime selectors and explicit support promises.
  Record the measured release separately from a declared compatibility floor.
  Treat an unbound runtime as an assumption of the assessment. Follow the
  [runtime verification procedure](runtimes.md#establish-which-releases-are-in-use-or-supported).
- Check the evaluated and measured releases against platform constraints and
  minimum runtime versions of locked and proposed packages. Keep a compatible,
  maintained line when it satisfies those requirements, the runtime selectors
  and the support promises. Hold conflicting runtime advice and actions that
  depend on it. Continue using independent recommendations with verified
  prerequisites.
- After a runtime change or when the assessment used a different or unbound
  runtime, capture fresh Audit evidence for all and production scopes on the
  selected, verified line before selecting dependent actions. Independent
  actions proceed on the base. Run the native resolver on that
  line. Record the conflict, why the plan diverged and the resolver outcome
  in the review evidence.

## Recover and recheck

Use the reported recovery step to select and run the authorized Audit action
automatically within the existing grant.
For `review_gaps`, read every code in the row's `reasons`; a code can carry a
detail after a colon. Better inputs can clear these, so act on them once,
before planning the affected rows:

| Reason | Do first |
|---|---|
| `metadata_missing`, `metadata_unavailable`, `metadata_timeout`, `metadata_incomplete`, `metadata_limit`, `release_age_unknown` | Follow the `enrich_copy` steps below when registry access is authorized |
| `runtime_evidence_missing` | Measure the runtime, write the record that `audit query schema runtime-evidence` describes and capture again with `--runtime-evidence` |

These hold work, and a new capture of the same revision does not clear them:

- `every_maintained_line_excluded` or `no_compatible_maintained_line`: hold the
  runtime move and the actions that require it until the constraint is resolved
  as [runtime lifecycle](runtimes.md#decide-and-carry-out-the-upgrade) says.
- `plan_prerequisite_invalid`: hold every action except the runtime move and
  read the plan again after the capture on the verified runtime. When the plan
  has no runtime move, record a capability hold.

Do not repeat the capture for any other reason, or for a reason in the table
that stays after its step or whose step is not authorized: retrying the capture
with the same inputs leaves the limitation in place. That includes
`runtime_unbound`. The committed files do not bind the runtime or extension
that a release requires, and a `--runtime-evidence` record does not bind it.
Check that requirement on the measured runtime in the trial. Record these
reasons once as gaps and plan the work that is not held. For npm,
pnpm and Yarn, take the rows of `digest.md` as
[Apply a plan row](dependencies.md#apply-a-plan-row) says. That includes rows
without a target: `remove-unused` rows and the refresh, parent and override
sets. Hold a row until the rows in its `action.requires` are verified. For
Python and Composer, plan from `remediation.json`. Copies under `Left open`
stay open. The trial, its recapture and `outcome` or `audit compare` decide
clearance. For `recommended_below_locked_minimum`, resolve the locked
package's runtime constraint and record the result.

For `review_capability`, identify an alternative
source or record a capability hold. For `recapture`, fix the missing input
or binding and rerun on the pinned revision. For Python, enrichment cannot
restore a missing requirements file or collect omitted `pyproject.toml`
declarations. If sanitized declarations still differ from the committed
bytes after a fresh capture, retain the binding hold and verify the runtime
and selectors separately. Retrying identical inputs cannot prove equality.

Use `enrich_copy` as follows.
With all original inputs present and bound, make a private disposable copy
of the saved bundle. Use the installed `audit enrich --out disposable-copy --remediation-facts`
on that copy with authorized sources only. Re-pin and replay the recovered
evidence and read the status and plan again. Preserve both evidence versions.
If required inputs or bindings are missing, make a fresh pinned capture for
the same revision and scope. Never replace the signed baseline or substitute
an enriched or separately captured bundle for a signed receipt.

Use `reevaluate_copy` for `candidate_evaluator_outdated:<version>`, a bundle
from an older candidate evaluator. Make a private copy and run
`audit ingest --raw COPY/raw --reevaluate --out NEW` into a new private
folder. It reads only saved inputs and needs no network or registry access.
Re-pin the new manifest and findings and rerun `inspect` or `coverage` on the
new folder. The original bundle stays unchanged.

`candidate_evaluator_newer:<version>` names a bundle from a newer evaluator
than the installed Audit build. Never reevaluate it, which would downgrade its
evaluation. Its recovery is `recapture`: capture again with an Audit build
whose evaluator matches, or install that build and read the bundle again.

For either evaluator mismatch, Inspect strategy and recommendation evidence withhold
the candidate assessment. Intake checks that an offline replay reproduces the findings
and installed-copy evidence before qualifying the capture.

If recovery is blocked, record the project, scope, reason and next action.
Continue independent work and hold closure for affected work. Keep the gaps
and any verified results visible in the draft for owner review.
