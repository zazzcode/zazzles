# Run a remediation from objective to closeout

[Remediation Framework](README.md) · [Tiers](remediation-tiers.md) ·
[Checkpoints](checkpoints.md) · [Agents and reviews](agents-and-reviews.md)

Use this guide when starting or resuming a dependency remediation run. Start with the
[worked local run](#worked-local-run-for-a-known-vulnerable-lab). Consult
[verification and closeout](#7-read-the-closeout) to interpret results and
[the program phases](remediation-program.md) when adding a code phase.

| When | Section |
| --- | --- |
| First run or operator prompts | [Worked local run](#worked-local-run-for-a-known-vulnerable-lab) |
| Audit inputs and scope | [Audit the checkout](#1-audit-the-checkout), [state the objective](#2-state-the-objective-and-confirm-the-scope) |
| Planning and execution | [Review the plan](#3-review-the-plan), [baseline](#4-capture-the-regression-baseline), [fix the items](#5-fix-the-items-one-agent-per-phase) |
| Delivery and evidence | [Drafts and stacks](#6-draft-pull-requests-and-stacks), [closeout](#7-read-the-closeout), [file locations](#where-your-files-go) |

## Worked local run for a known-vulnerable lab

This example repairs `zazzcode/vuln-nextjs-fixed` and keeps `zazzcode/vuln-nextjs` as the
reference lab. Use your own repository paths. The dependency goal is to clear all in-scope
production and development findings across the audited npm and pnpm workspaces and pass
the functional checks. Evaluate known bundled copies separately from the lockfile audit.

### Install the framework

Run these commands from the Zazzles framework checkout. Review the dry run before applying it.
Keep the installed framework in a setup commit before auditing the app.

```sh
target_repo=/path/to/vuln-nextjs-fixed
sh agent/install/install.sh --target "$target_repo" --detected --dry-run
sh agent/install/install.sh --target "$target_repo" --detected --yes
sh agent/install/install.sh --target "$target_repo" --verify
```

Open the target checkout in your coding agent and follow its generated `.zazzles/SETUP.md`.
See [installation](installing.md) for skill discovery, committing and pinning a source revision.

### Run Dependency Audit and save the findings

Give your agent this prompt, or run the equivalent audit yourself after completing the
clean-commit and ignore-rule setup in [Audit the checkout](#1-audit-the-checkout).

```text
Run a Zazzles Dependency Audit on zazzcode/vuln-nextjs-fixed, the delivery fork. Check that
.zazzles/ephemeral/ is ignored by the committed root .gitignore. Use production and development
scope across all workspaces. Capture a comparison context for the run. Save the output, audit command, input revision and lockfile digests
under .zazzles/ephemeral/. Report the findings.json path and any coverage gaps. Stop after audit.
```

Prepare the run's declaration with its actual resolver, runtime, roots and evidence origin.
Save it as comparison-context.json in the ignored run directory named below. Use the Zazzles
`audit` on your PATH. [Capture context](../audit/query.md#capture-context)

```sh
(
  audit_run=".zazzles/ephemeral/$(date +%Y-%m-%d)-1"   # the run ID; tell the agent to use it
  mkdir -p "$audit_run" || exit
  printf 'audit run --target . --scope all --package-freshness --remediation-facts --no-input --comparison-context "%s" --out "%s"\n' \
    "$audit_run/comparison-context.json" "$audit_run/audit-start" > "$audit_run/command.txt"
  audit_status=0
  audit run --target . --scope all --package-freshness --remediation-facts --no-input \
    --comparison-context "$audit_run/comparison-context.json" --out "$audit_run/audit-start" > "$audit_run/audit-start.log" 2>&1 || audit_status=$?
  printf '%s\n' "$audit_status" > "$audit_run/audit-exit.txt"
  if [ "$audit_status" -ne 0 ]; then
    printf 'Audit exited %s. Read %s\n' "$audit_status" "$audit_run/audit-start.log" >&2
    exit "$audit_status"
  fi
  printf '%s\n' "$audit_run/audit-start/findings.json"
)
```

Check the audit exit and reported coverage. Keep `findings.json`, any digest-linked remediation
companion, the raw outputs and logs together in the ignored run directory.

### Create the plan

Paste the actual findings path from the audit. A planning-only request ends with a plan
and its review status, at Plan approval.

```text
Use zazzles-dependency-remediation with <findings.json path>. Plan remediation for
zazzcode/vuln-nextjs-fixed from this checkout. The reference lab is zazzcode/vuln-nextjs.
Include all audited production and development workspaces and fix in-scope intentional
dependency vulnerabilities on the delivery fork. Keep the reference lab intact. Record
the baseline checks, any uncovered package artifacts, and a dedicated retirement item
for each affected teaching scenario. Save the plan and stop once the reviewed plan is ready.
```

### Run the remediation

There are two ways to run. Paste the plan path from the plan you created.

**Just do it** (the default). The agent plans and executes, and puts up the set of draft pull
requests if you grant it. You hear from it again at pull request review.

```text
Execute <plan.md path> on zazzcode/vuln-nextjs-fixed. Just do it: clear every in-scope
production and development dependency finding across all audited workspaces, including
intentional teaching pins. Retire their scenario expectations in reviewed items, preserve
ordinary app behavior, and keep zazzcode/vuln-nextjs as the reference lab. Verify native and
Zazzles audits with the configured advisory services, known bundled copies and functional
checks. Keep audit evidence local. Record blockers with evidence and continue independent
items. Finish with the reviewed closeout and exact final revision. You may open draft pull requests.
```

**Review the plan first.** Start from the request that created the plan without the stop. The
agent stops once after the reviewed plan, you read it and reply, and it then runs to the end.

```text
Use zazzles-dependency-remediation with <findings.json path>. Remediate zazzcode/vuln-nextjs-fixed
as in my plan request, but review the plan first: stop once the reviewed plan is ready, and after
I approve it run to the end. Use the configured advisory services and keep audit evidence local.
You may open draft pull requests.
```

Delete the last sentence of the prompt to keep everything on local branches; the run then ends
with a local closeout that tells you how to publish. You can optionally narrow scope, name
teaching scenarios to preserve, allow a specific package override or vendored patch. See
[checkpoints](checkpoints.md#letting-the-agent-decide-for-one-run).

When you later want to repair intentionally vulnerable code, name the code phase explicitly
and supply the configured Code Scan findings for the remediated revision. Use the same
delivery target and exception choices. See [Code Scan and code remediation](remediation-program.md#code-scan-and-code-remediation).

## 1. Audit the checkout

Allow the package manager and Zazzles Audit to reach the project's configured registry and
advisory services for standard remediation. A native audit such as `pnpm audit` sends the
resolved dependency inventory to the service for matching. Capture all-dependency and
production-only native results for the baseline and candidate. Keep the reports, lockfiles
and logs local. Full remediation requires a comparable audit. An environment without advisory
access needs a qualified local matcher for the same ecosystem and scope to promote a candidate.

Step zero of every run is a [Dependency Audit](../audit/README.md) of the code as it is now. The
agent finds the `audit` command, checks that it really is Zazzles Dependency Audit, and runs it
over production and development dependencies. Before the first audit it adds
`.zazzles/ephemeral/` to the repository's root `.gitignore`, commits that on a local working
branch and audits that clean commit. The output goes to a fresh folder such as
`.zazzles/ephemeral/<run-id>/audit-start/`, which Git ignores, with the exact
command saved beside it. Item and combined re-audits use the phase document's verified candidate
checkout and the same audit scope and project selection. When running a new audit, use a
fresh output directory. For example, a starting command with `--target .` must run from the
candidate checkout root for its after-audit, with the output path resolved there. The plan
can allow reuse of a reviewed item enriched audit when the combined gate verifies an exact
match and the evidence still meets its freshness requirements. See
[Candidate re-audit](../../agent/assets/skills/zazzles-dependency-remediation/templates/plan-phase.md#candidate-re-audit).
For a supplied report, give
the path to the original `findings.json` and retain its referenced companion at the same relative
path. The agent checks the current lockfile, the companion's schema and digest, and records any
missing evidence. It reuses verified audit facts and investigates gaps that affect a decision.

For an npm or pnpm planning run, enable `--remediation-facts` when gathering release
evidence. Bring the companion and raw bundle to the agent. It can use Audit’s controller,
exact child targets, selectors and remaining copies to shape the plan. Carry each named
resolution into the lockfile preview and keep linked gaps open until verified. The
[Audit report guide](../audit/README.md#read-candidate-recommendations) explains the fields.

## 2. State the objective and confirm the scope

The agent records Scope after auditing, with counts by record, path, scope, advisory and
occurrence. In remediation mode the default is to clear production and development findings
across the audited npm and pnpm workspaces, including intentionally vulnerable findings in the
requested phase. It records the target, the reference lab when applicable and any explicit
preservation exceptions in the plan and `context.md`.

The Lead uses the stated objective and [run authority](checkpoints.md#letting-the-agent-decide-for-one-run)
to proceed with the authorized work and stops only for the
[listed exceptions](checkpoints.md#when-the-agent-stops-early).

## 3. Review the plan

Open `.zazzles/runs/<run-id>/plan.md` for the summary of versions, holds, expected results
and work order. Its table of contents links each assignment to the documents used to carry it
out. The ledger below lists every vulnerable library. For each installed
copy it shows the package you control that decides its version. It also shows:

- **Baseline checks.** How your project is installed, built and tested, which services the tests
  need, and which ordinary operation exercises each dependency being changed.
- **Parent groups.** Copies that only a change to a parent can clear, with the releases an
  investigator examined, rejected and has not yet examined.
- **Coverage.** Whether the audit reported runtime, database service and container image
  results. When it did not, the plan says `coverage unknown` and lists the versions declared in
  your Compose, CI and container files. A proposed driver or runtime upgrade is checked against
  them.
- **Planned pull requests.** What each would carry and what it would be based on.
- **Test dispositions.** At Plan approval, affected assertions are marked keep, revise, replace, add, disable (comment out) or retire (delete). A test that carries
  an attack payload for an in-scope dependency flaw is commented out, never deleted, with a note
  naming the scenario and item. One proving a code-level flaw is kept (code phase) and listed in
  the carry-forward file for the code phase's test-update item.
  Preserve ordinary and unaffected assertions, including those in mixed tests. A retired SCA-001
  fixture can keep a benign App Router smoke check that expects HTTP 200 and the ordinary form
  from a loopback request. Review the affected wrappers, linked gaps and observable pass
  criteria in the phase document. See
  [Test disposition review at plan approval](../../agent/assets/skills/zazzles-dependency-remediation/guides/gate-evidence.md#test-disposition-review-at-plan-approval).

The agent plans to zero first: it decides for each controlling package whether to remove,
replace, upgrade, override or except it, and checks with a lockfile-only preview that the whole
set reaches zero findings before writing any specification. It then writes the
[plan set](remediation-program.md#the-plan-set): `plan.md` with what needs your decision, the counts
and the left-open lines, and one document per phase.
Each phase document records its dependencies, steps with exact commands, expected results and evidence,
the checks with the audit result it predicts, what to do on a failure, its undo and its checkpoint. Each phase after `00` also lists the code weaknesses it knows of in the code it rewrites (or `none`), and each is offered to you as an option in `plan.md`. A weakness stays with the code scan unless you choose to fix it in that phase. Plan approval records your decision or the Lead’s delegated one.

The plan carries forward applicable maintenance findings from Dependency Audit and records
unknown coverage where the report lacks that evidence. Review the publisher's lifecycle policy
or a dated maintainer statement for support on the candidate release line. See
[Dependency Audit maintenance rules](../audit/rules.md#dependency-maintenance) and
[package freshness reporting](../audit/README.md#runtime-and-dependency-maintenance).

### Which line a major upgrade targets

When a fix needs a breaking upgrade, the agent does not stop at the first release line that clears
the finding. Fixes are backported only to supported lines, and the cost of crossing a major is paid
either way, so a maintained application is better served by the later line. For each crossing the
agent compares two candidates in the disposable clone: `smallest`, the first line that clears, and
`latest`, the newest line that is not a prerelease, not deprecated, past the release-age floor and
not a first release (`x.0.0`). It plans `latest` when it clears at least every copy `smallest`
clears, the project's checks pass and its refactor is not large; otherwise it plans `smallest`. It
decides and records the choice; it does not ask. A person is asked only when `latest` needs a large
refactor and the run reviews the plan first. In a just-do-it run `smallest` is executed and the
later line is recorded as a `Later line not taken:` decision, which the closeout report lists.

Set `upgrades.posture` in `.zazzles/config.json` to `living` (the default; an absent key means
`living`) or `frozen`. `frozen` plans the smallest move that clears, as in earlier revisions. The
plan's Run table shows the posture and where it came from, and the `### Target line` section of the
summary shows one row per candidate with its target, copies cleared, overrides and deprecated
packages left, refactor size, end-of-support date and whether it was chosen. When no phase crosses a
major it says so. The plan lint checks the section, and the plan review checks the evidence kept
under `evidence/target-line/`.

The plan's commit on the run's branch keeps the plan as it was approved, so you can later compare what
was planned with what was done.

### Optional native planning evidence

The ordinary plan starts with the saved Audit digest. If you opt into native
candidate planning, give the agent the trusted absolute paths and SHA-256 digests
for `native-candidate` and its matching Audit binary. Provision these tools separately
from the skill installer, outside the application checkout.

The agent binds a [native request](../../agent/schema/zazzles.native.request.v1.schema.json)
to the starting revision, captured Audit bundle, objective and allowed project paths.
The paths in the request are relative to its directory. Keep the request, baseline
and result in your private run evidence. Set `native_candidate` and `trusted_audit`
to the verified executable paths, and `request_file` and `new_result_dir` to the
request and a new result directory.

```sh
ZAZZLES_AUDIT_BIN="$trusted_audit" "$native_candidate" propose \
  --request "$request_file" --out "$new_result_dir"
ZAZZLES_AUDIT_BIN="$trusted_audit" "$native_candidate" inspect \
  --result "$new_result_dir"
```

Without trial evidence, proposal prepares recipe commands and publishes held results.
A zero exit means the result was created or checked. An empty `ranked_eligible_ids` leaves the
package changes in ordinary digest-first planning. Keep the hold reason and Audit IDs
in the findings ledger. The agent still reviews the exact plan revision and verifies
the actual changes with your behavior checks and a same-scope Audit comparison.

A trusted isolation supervisor can provide a retained trial manifest and its independent
SHA-256. Set `ZAZZLES_NATIVE_TRIALS_SHA256` to that digest and append
`--trials "$trial_manifest"` to the proposal command. The helper verifies the
materialized bytes and reruns the saved comparisons. Use the same manifest digest
with `inspect --result "$new_result_dir" --candidate ID` to retrieve one eligible
patch. Review that patch and its deciding checks at its exact parent.

For the qualified single-root npm fixture, the operator can pin the provisioned
local image in `ZAZZLES_NATIVE_OCI_IMAGE_ID` and add `--materialize-target DIR`.
The helper runs the scheduled attempts in isolated trials on copies of the
sealed inputs and checks the materialized Audit evidence. Set
`ZAZZLES_NATIVE_TRIALS_SHA256` to the proposal's `trials_sha256` value before
inspection. Use the clean synthetic Git parent from the request and put the
result outside the target. The helper holds nonfixture inputs without running npm.

### Verify a sequence of retained trials

Use `solve` when a trusted operator has prepared and approved an ordered set of isolated
trials from one baseline. Each trial supplies the resolved dependency inputs, a saved Audit
capture made with the pinned binary and frozen feed, and comparable deciding-check receipts.
The command evaluates those saved trials on demand. It does not resolve packages or apply
the result to your checkout.

```sh
ZAZZLES_AUDIT_BIN="$trusted_audit" "$native_candidate" solve \
  --plan "$approved_plan" --plan-sha256 "$approved_plan_sha256" --out "$new_result_dir"
```

Use the SHA-256 from the operator's approval record. Keep the Audit binary outside the
plan and result directories. Put the inputs under the plan directory and place the result
in a new, separate directory. Keep the entire result private.

The plan schema is `zazzles.native.solve-plan/v1`. Use these fields.

| Field | Value |
| --- | --- |
| `audit_sha256`, `feed_sha256` | SHA-256 of the trusted Audit executable and the capture's observed frozen feed |
| `baseline` | Object with the Audit side `id`, relative `bundle` and `tree` directory handles, and an `inputs` object mapping each present captured path to its SHA-256 |
| `repair_objective`, `production_objective` | Objects with relative `path`, file `sha256`, and Audit `objective_id`. The repair is bounded and the threshold covers every baseline project and member with `scope` set to `prod` |
| `allowed_paths` | Exact captured paths approved to change; retain the lock or pins and every other present captured input in each tree |
| `required_checks` | Objects with `id`, `definition_sha256`, and `selects_tests`; pin the deciding script or command definition for both sides |
| `max_attempts`, `total_seconds` | Attempt limit from 1 to 3 and total time limit in seconds from 1 to 600 |
| `slots` | Ordered objects with a unique `id` and approval of `approved` or `owner_required` |

For each objective, get `objective_id` from the trusted Audit summary using the saved
baseline bundle on both sides. Record the returned ID and the file SHA-256 in the
approved plan. Each deciding gate must return the same objective ID.

```sh
"$trusted_audit" compare --before "$baseline_bundle" --after "$baseline_bundle" \
  --objective "$objective_file" --format summary
```

An approved slot also includes the original `before_id`, a `candidate` with the same
fields as `baseline`, and its `behavior` observations. Each observation names the
check `id` and `definition_sha256`, and has `baseline` and `candidate` objects.
For each side, record `inputs_sha256` as the SHA-256 of the compact, key-sorted Go
JSON serialization of its `inputs` object, plus `exit`, the individual `step_exits`, and
the `executed` count. Record the underlying steps that determine success, including
setup. For a test-selecting check, record a positive count on both sides. An
`owner_required` slot carries its ID and approval status only.

Read `result.json` for the stop reason, verified slots and residual comparison. Each
started attempt has a private directory with its deciding reports where available,
including the captured locks or pins, behavior observations, and Audit comparison rows.
The retry stays on the original baseline and stops before a slot requiring approval.
Exit 0 records both verification gates passing. Exit 4 records a held run, including
a verified bounded repair with `production_threshold_open`. Exit 3 records an
unverified input or operation. Use the existing review and exact-apply route when
proposing a verified patch for implementation.

A separately qualified exact item can be applied after review. The operator provides
the trusted isolated execution receipt digest and the exact reviewed item digest in
`ZAZZLES_NATIVE_EXECUTION_SHA256` and `ZAZZLES_NATIVE_APPROVED_ITEM_SHA256`.
Put the reviewed item at the result root to keep its private receipts resolvable.
Run `native-candidate apply --item FILE --target DIR` with the trusted helper and Audit
binary. Apply replays the evidence and verifies the Git parent and every input before
installing the saved bytes. It journals changes for interruption recovery. Continue
with the approved behavior checks and a fresh Audit comparison on the patched target.

### Run the offline npm batch loop

The batch loop consumes a [frozen npm Audit snapshot](../audit/query.md#offline-npm-comparison-profile),
an approved action list and a locally provisioned OCI image. It starts from a sealed copy of
the checkout's input inventory and uses the image's pinned driver for resolution and behavior
checks. It keeps verified batches and splits a rejected batch into smaller trials. The first
qualified route is a single npm root with a lockfile-only refresh. Parent upgrades and
overrides are held for their own approved workflow.

If the batch loop cannot handle the lockfile, workspace or change, the agent uses the ordinary
remediation workflow for that ecosystem. Before writing detailed phases, it checks whether the
required audit is supported and permitted. In a local-only run, a comparison against the saved
advisory ranges can help select a candidate while the fresh audit or artifact checks are held.
The run reports the preview delta and the evidence still needed for promotion. [Strategy lookup](../../agent/assets/skills/zazzles-dependency-remediation/guides/strategy-lookup.md)

```sh
ZAZZLES_AUDIT_BIN="$trusted_audit" ZAZZLES_BATCH_IMAGE_ID="$approved_image_id" \
  "$native_candidate" batch --plan batch-plan.json --plan-sha256 "$approved_plan_sha" \
  --out /path/to/new-private-batch-result
```

Use schema `zazzles.native.batch-plan/v1`. The pinned plan contains:

| Input | Content |
| --- | --- |
| Start state | `tree` and `start_bundle` are directories relative to the plan. `baseline_revision` is the approved revision and `baseline_id` is the local frozen replay side ID. Prepare that replay on the same sealed files in a tree with the same basename and no `.git` directory. |
| Evidence | `audit_sha256` pins the executable. `context` and `snapshot` are `{path, sha256}` receipts in the same directory. The context's snapshot path is the snapshot filename. An optional `prior_ledger` receipt pins a previous run's JSONL ledger. |
| Source files and driver | `inputs` lists each private regular input with its `path`, `kind` and `sha256`. Use `allowed_paths: ["package-lock.json"]`. Pin the local `image` by its `sha256:` ID and `driver_sha256` for `/opt/zazzles/batch-driver` inside that image. Bake in the needed packages, vetted commands and checks without host mounts. |
| Approved groups | A `groups` entry gives `id`, `route`, numeric `priority` (0 is highest), npm package-name `selectors` and exact Audit `targets`. Each target has `dir`, `ecosystem`, `unit_id` and `advisory` (the row's qualified advisory key). Keep indivisible actions in one group. |
| Release policy and budgets | Each approved `releases` entry gives its `group`, `package`, stable `version` and observed `published_at`. `minimum_release_age_hours` is at least 24. Set `budget` with `attempts`, `total_seconds`, `full_seconds` reserved for combined checks and `batch_size`. |

The image driver receives one JSON request on standard input with schema
`zazzles.native.batch-driver/v1`, `stage` and `selectors`. It resolves only the approved
names in `resolve` and exits with a structured `{"exit":0}` observation on success.
For `fast` and `full`, run the pinned commands against a disposable copy of the input,
write generated files in scratch, and report the deciding `command`, the ordered
`steps` with their `step_exits`, the outer command's `exit`, and the positive `executed`
check count. The helper pins each receipt to the full input inventory and holds masked
failures and empty selections. It checks the driver hash in each network-disabled container.

The output directory holds `baseline-checks.json`, Audit gate streams, checkpoint
receipts and exact lock postimages, `ledger.jsonl`, and `result.json`. The result names
the selected checkpoint only after combined checks pass and records the remaining
affected units with reasons. Exit 4 means no checkpoint was offered. Use the ledger only
to order compatible approved work. Route remaining decisions to ordinary planning and
review, and run the fresh independent Audit on the exact final head before closeout.

## 4. Capture the regression baseline

Before any dependency changes, a separate agent installs from your unchanged lockfile, runs your
build and tests, exercises the ordinary operations and saves the results under
`.zazzles/runs/<run-id>/evidence/run/phase-00/`. It records test names and counts, service versions and the
seed check. A suite that finds no tests or continues past a failed seed is recorded as a gap, not
as a pass. The helper scripts are frozen with checksums and reused for each approved comparison.

Review the baseline runbook at plan approval. It binds setup, readiness and fixture checks, the checks that
may run, evidence capture and teardown. When a prerequisite is missing, review the named owner,
safe substitute or blocker before the affected implementation approval. See
[W00 setup and exit](../../agent/assets/skills/zazzles-dependency-remediation/guides/gate-evidence.md#w00-setup-and-exit).
If you ship a packaged application, review how the plan checks the build inputs and packaged
dependencies. See
[Packaging inputs and artifact identity](../../agent/assets/skills/zazzles-dependency-remediation/templates/plan.md#packaging-inputs-and-artifact-identity).

If the install or a service cannot run, the agent records the exact failure and handles it as a plan change. It can continue independent authorized work while the affected item waits for a needed change.

Start with ordinary checks at
the affected boundary, such as a direct HTTP or command check. Plan per-batch checks and
broader suite triggers at plan approval. Keep required CI checks and verify combined changes at the
agreed integration gates. Add an early tests-only item for missing or unnecessarily slow
coverage. Verify the new assertions on unchanged dependencies and record how long they take.
Stack an upgrade on the test item if it needs those checks before they merge.

## How fast it goes

The agent plans in two speeds. Fixes that need no research, such as refreshes inside your
declared ranges and plain patch or minor batches, are planned and started first, right after the
baseline. Copies that are pinned, bundled or need a breaking change are researched in parallel
and added to the plan as their reports arrive. Expect the first draft pull request early and the
harder groups later. The closeout report records the time each phase and item took.

If you set the objective to everything that needs no breaking change, each major upgrade, runtime
change or database migration is planned and held with its evidence and next step, not attempted.

## What the audit does and what the agent does

Dependency Audit reports coverage, affected resolutions and paths, controlling packages,
and evidence for coordinated refreshes or upgrades. The agent verifies each proposed
resolution in a package-manager preview and re-audits the resulting lockfile. Independent artifact evidence may be needed for bundled copies absent
from the lock graph. The agent verifies a sample of those facts and then spends its effort on what only it
can do: reading how your application uses each package, checking your tests, agreeing the grouping
with you, and making and verifying each change. It researches only what the audit could not
establish.

## 5. Fix the items, one agent per phase

For each item the Lead writes a specification, has it reviewed, and records the implementation approval decision
under the run’s authority. One executor per phase then applies its phase document: it makes each change with the
package manager, repeats the approved checks, re-audits, and later applies review fixes and repairs CI for its own drafts. Items run one at a time: each
branches from the local integration branch's head and, once reviewed, the Lead fast-forwards that
branch to it. Browser and integration suites take turns. A separate reviewer checks each result.
See [tiers](remediation-tiers.md) for Tier 1 batches and parent-led upgrades.

Each change phase compares the audit of its actual parent with the audit of its commit. Read the
comparison ID, objective verdict, regressions and any holds in Verify. Final verification checks
the promised targets and the high-severity floor separately against the starting audit. The dry-run
copy list remains the reproduction check. [Audit comparison output](../audit/query.md#compare-two-saved-audits)

If an independent item advances integration while another is held, the Lead resolves the hold
and resumes from the current reviewed head. The Lead recomputes the preview and gates there
and obtains approval for any changed contract. The decision policy and phase order are in
[the planning process](../../agent/assets/skills/zazzles-dependency-remediation/process/03-plan.md).

The Lead keeps only the plan, the context file and `run-state.md` in view, rewrites the
run state after every event, and hands off to a fresh session at a wave boundary or before its
context fills. A new session can resume from those files alone.

## 6. Draft pull requests and stacks

The plan decides, for each change phase, whether its pull request is `parallel` (targets the base
branch, reviewable and mergeable in any order, allowed only when the planner dry-ran the phase alone on
the base) or `stacked on <nn>` (targets the branch of the phase it depends on, or a phase not proven
alone). Its `### Pull requests` section lists the parallel pull requests, each stack, the files parallel
phases share (a second merge that touches the lockfile means rerunning that phase's own commands on the
new base, never a hand merge) and a recommended merge order. The serial run branch stays the verified
combined result. Plan documents and evidence stay local under `.zazzles/runs/` and are not committed
unless you ask; each pull request body is self-contained and carries no machine-local path, user name
or credential-file location (the phase checks it before it is posted). Each draft body opens with a title line, **Summary**, **What was done**,
**Why (justification)** and **Incidental security effects**, before the evidence tables. See
[pull request bodies](remediation-program.md#pull-request-bodies).

When your start request grants draft publication, the agent opens each draft with the repository, base
and head named in the phase's checkpoint; a stacked draft targets its predecessor's branch while that is
unmerged, and you or the host retarget it after a merge. The `zazzles-stacked-prs` skill manages stacked
layers: it uses the GitHub CLI stack extension (`gh stack`) when installed (install it yourself with
`gh extension install github/gh-stack`; the agent never installs it) and explicit bases otherwise,
as the `pull_requests.stacking` setting selects. Without a grant or a hosted repository the topology is
still planned and the checkpoints are local branches and tags.

The agent opens drafts only. It never marks a pull request ready and never merges.

## 7. Read the closeout

Every run that changed something ends with `.zazzles/runs/<run-id>/closeout.md`. Its first page
answers three separate questions:

| Question | Answer |
| --- | --- |
| Was your objective met? | `met`, `partial` or `unmet`, measured from accepted audit evidence for the final lockfile in both production and all-dependency scope |
| Is every original finding accounted for? | Each has one of: `fixed`, `partially fixed`, `blocked with evidence`, `open`, `deferred by scope` |
| Which work items passed? | The items that met their own acceptance checks |

A run in which every approved item passed can still be `partial`. The report lists each remaining
package copy, the parent that controls it, what was tried, and the next step or the decision that
is missing. Findings that appeared during the run are listed as `newly introduced`. Counts are
labeled with what they count, because the package manager's audit and Dependency Audit count
different things.

The closeout lists held dependency items and references `carry-forward.md`. That
file records code weaknesses already addressed by the dependency phases and code
weaknesses in touched files deferred to Code Scan. The code team verifies the first
set and uses the deferred entries as starting points. For the next phase, hand over
the exact integrated revision, the reviewed closeout, the final saved Audit pair and
objective, the regression results, and the carry-forward file.

[Code Scan and code remediation](remediation-program.md#code-scan-and-code-remediation)

The report also has a "Framework feedback" list: each material plan-review finding of the run, marked
`mechanical` or `judgment`.

A separate closeout reviewer rechecks the report against your original findings and objective and
writes `closeout-review-<n>.md`. If it disagrees with the verdict, you see both positions.

## Run it again later

Keep the installed framework committed. When a later audit or scan reports new findings, start a
new run from the new `findings.json`. It gets its own run folder, baseline and closeout, and the
specifications from earlier runs stay in the repository as the history of each change.

### Test a framework update in a fresh round

Keep a pilot on its installed revision until the first approved fix has been verified and
re-audited, or until a reproducible framework blocker is documented. A new round is useful when
a reviewed and tested framework change addresses that observation. Record which result should
improve, such as audit coverage reconciled, elapsed time to the first reviewable plan and fix,
review rework, or the time spent on an investigation the audit already covered.

Start the next round from a pristine app baseline and install the exact new framework revision.
Reuse the same audit only when it still matches the lockfile and supports the same comparison.
Preserve both runs. Record timestamps and compare the same checkpoints, audit coverage,
candidate and preview scope, named test outcomes, audit delta and review rework. Identify
milestones that a round has yet to reach. Use a different app or ecosystem to test portability after the revised workflow works on
the original baseline. When the first app exposes each route, record verified examples of
a compatible upgrade, parent-led change and behavior-preserving replacement. Review the
remaining record and path dispositions before choosing the next sample.

## Where your files go

| Folder | Contents | In Git |
| --- | --- | --- |
| `.zazzles/runs/` | Plan ledger and plan set, context, run state and handoffs, baseline, investigations, prompts, logs, readable audit reports and archives, closeout, carry-forward list | Ignored |
| `.zazzles/ephemeral/` | Audit output, the recorded audit command, and your own exports and notes | Ignored, also by a root `.gitignore` rule |
| `.zazzles/specs/` | Work-item specifications, unless your repository has its own place | Tracked |
