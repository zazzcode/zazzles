# Use Audit recommendation evidence

Finish [step 0](prepare-text.md) before the first capture.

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
  [coverage diagnostics](ecosystems/supervised-trials.md) for the saved scopes.
- Take every capture with the [command for Audit](dependencies.md#run-audit), for npm and
  pnpm, Yarn, Python and PHP Composer. Keep archive
  inspection (`--inspect-artifacts`) optional and off unless the download is
  separately authorized. A recommendation run grants no permission for new
  network access or disclosure of private data. Limit requests to authorized
  sources and eligible public package identities. For networked captures or
  recovery, set `--sources` to authorized advisory services and confirm the
  registry access is in scope. If network is unavailable or outside the grant,
  use authorized saved evidence or `--offline` capture. Audit offline mode
  controls enrichment. Isolate native detector access separately and preserve
  any resulting gaps.
- Keep `findings.json`, `remediation.json`, `remediation-plan.json`, `digest.md` and `raw/` in private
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
is a planning decision. Exit 2 preserves the JSON and signals a planning
hold. Read the reasons, recover within authority and rerun the check.
A held [Yarn project](ecosystems/yarn.md#which-projects-are-admitted) also exits 2. When the only rows that are not
ready are held Yarn rows, plan the other projects from their own rows.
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

Read the plan of each project not held with [`audit query plan`](dependencies.md#apply-a-plan-row),
and the details of a step in its row or in
the bound `remediation.json`. Trace the controller, ordered actions, target releases and
alternatives, selectors, runtime requirements, conditional and remaining
copies, advisory IDs and coverage gaps. Treat
projected coverage as a trial hypothesis. Compare Audit actions with native and
targeted proposals on the same pinned base. Record decisions to adopt, reject
or defer actions, explain divergence and verify what resolved in the actual
locks and installs. Apply the plan's steps as
[Apply a plan row](dependencies.md#apply-a-plan-row) says. Follow the
[draft PR review checklist](stack.md#draft-pr-review-checklist).

A Python project with flat requirements gets a plan when Audit finds one set of versions that fits together.
When it does not, its plan has no order (`pins_without_order`). Its row then can carry `groups` from the companion:
each names the `package`, `current` and `target` release, `change_size`, `basis` and the
`covered` and `uncovered` locations. Treat each as a proposed target for one pin, not as a change
that installs alone:

1. Resolve the target with the project's installer and read its published requirements.
2. Move every pinned package that they exclude in the same unit, also when it has no advisory, and
   record why. Name each package whose own exact pin excludes the target.
3. Move only packages that block each other. Never upgrade everything at once.
4. Where a group and `fix.target` name different versions, use the group's target: it was
   checked against the advisories of the releases themselves.
5. The evidence for a unit is a trial of exactly the command and package list that it commits.

Composer and Python projects have no dependency records or digest decision set. Their plan is
in `remediation-plan.json` too. A package with an `unknown` assessment, such as
`inconclusive_search`, gets no group; read its `fix.target` and `fix.unresolved` in
`findings.json` and keep the unresolved advisories open. The Dependency Audit reason-code
reference says what each code means and what to check next.

### Read plan layers and runtime fields

- Keep each recommendation's `eligibility` and `runtime_option`, and the
  `conflicts` and `excluded` of `candidates[].plan` in `remediation.json`, as Audit wrote them.
  Read each action's `basis`, `prerequisite` and `prerequisite_reason` there. They are evidence and give no order.
- The plan has no field `layer`. A step is `dependent` when its unit stands on a unit of kind
  `runtime`, directly or through others: it holds until the runtime layer is verified and
  is never eligible now. Every other step is `independent`.
  `plan_prerequisite_invalid` marks saved evidence that intake could not
  read: then every step is `dependent`.
- A step whose `runtime.state` is `not_verified` stays in its unit. Try it on today's runtime.
  When it needs the newer one, [move it](stack.md#what-a-draft-stands-on).
- Read the baseline's `current_basis` (`exact`, `line`, `floor` or `unbound`)
  and `observed[]` through `runtime_layer`, and follow the
  [runtime layer state](runtimes.md#start-from-audits-lifecycle-evidence).
  Read `runtime.recommended`, `recommended_reason` and `newest` as saved.
  Use the Audit target by default and another supported line only for a recorded reason.
  A Python projection can show blockers. Hold dependent actions until
  the selected line is verified.
  `recommended_below_locked_minimum` means a locked package needs a newer line
  than the maintained target. The row reads `partial` with `review_gaps`, but
  the strict check does not hold on it. Resolve the runtime constraint and
  record any line choice outside Audit's advice.
- `lifecycle_replay_mismatch` means the saved lifecycle rows differ from the
  replay. Treat the capture as invalid and recapture.

### When there is no plan to follow

| What `audit query plan` says | Next step |
|---|---|
| `plan_absent` | The plan is not there. If the plans folder still has a `remediation-work.json` with entries, take `remediation-plan.json` from Git, or run `audit plan save` again with the audit that it came from. If you have neither, tell the owner. Without entries, [run Audit](dependencies.md#run-audit) and save its plan |
| `plan_not_usable` | `message` says what is wrong. If the plan was changed, take it from Git, or run `audit plan save` again with the audit that it came from: both keep the work file. If another version of Zazzles saved it, run Audit again and save the new plan: that keeps the work too. If the work file has a mistake, correct it. Never delete it |
| `plans_folder` | The folder in the settings cannot be used. Add `--plans .zazzles/plans/audit` to each `audit plan` and `audit query plan`, and tell the owner |
| `audit plan save` says "not proven" | Run `./.zazzles/bin/audit report --out DIR` once, which writes the plan again, and save again. If it still refuses, [run Audit](dependencies.md#run-audit) into a new folder and save that one |
| `audit plan save` says that no project has an order | Ask `./.zazzles/bin/audit query plan --bundle DIR`: `no_plan` of each project has the reason, and the rows below the next step |
| `missing` | The audit folder has no saved evidence. [Run Audit](dependencies.md#run-audit) into a new folder and save that plan |
| `no_plan`: `nothing_affected` | No package to upgrade |
| `unknown_project`, `unknown_unit` or `usage` | Your call is wrong. The list has the folders and the IDs |
| `no_plan`: `pins_without_order` | Use the `groups`, as above. Without them, take `fix.target` of each package in `findings.json` as the proposed target for its pin, and go on with the same five points |
| `no_plan`: `no_step_found` or `evidence_incomplete` | Packages are affected and no step repairs them. Read them as below |
| `no_plan`: `plan_not_placed` or `digest_unbalanced` | Hold the package upgrades of this project, and name it with `look` under "Not fixed, and why". Build no order from other files |
| `no_plan`: another reason | Follow `recovery` |

In every row, go on with the tests, the removal of unused packages, the runtime and the other projects.

**Affected packages without a step:** for npm, pnpm and Yarn, `audit query residual` lists them with the
reason. For Composer and Python, read `fix.target` and `fix.unresolved` in `findings.json`. For a package that no
release repairs, [choose the replacement](substitution.md#choose-the-replacement), or list it under "Not fixed, and
why" when that card says not to start.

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
  actions proceed where you planned them. Run the native resolver on that
  line. Record the conflict, why the plan diverged and the resolver outcome
  in the review evidence.

## Recover and recheck

Use the reported recovery step to select and run the authorized Audit action
automatically within the existing grant.
For `review_gaps`, inspect the provider, runtime and graph limits and retry
only with better inputs. For `recommended_below_locked_minimum`, resolve the
locked package's runtime constraint and record the result. Retrying the capture
with the same inputs leaves the limitation in place. For `review_capability`, identify an alternative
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
