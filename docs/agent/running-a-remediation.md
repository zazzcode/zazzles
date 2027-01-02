# Run a dependency remediation

[Install the tools](installing.md) · [How remediation works](how-it-works.md)

This walkthrough uses one advisory on one installed npm copy. The same run
can track many original associations, including groups that share a
controlling declaration. For a self-contained offline rehearsal from
the Zazzles checkout, run
`go test ./agent/cli -run '^TestSignedAuditJourney$' -count=1`. It drives real
Audit capture and comparison with a synthetic detector, feed, and behavior
observations. The operator steps below use your own authorized artifacts
and `jq` to pass JSON between commands.

## Step 0: prepare the project's text

Do this in any application before its first audit or scan.
[Prepare the project's texts](../remediation/shared/before-a-change.md#prepare-the-projects-texts)
explains what a separate subagent removes or rewords, and why.

This is one text-only commit, proposed as a first small draft for the owner. If you
cannot publish, it stays the local base. No audit or scan runs before it. Set `base`
in the steps below to this commit, or to the original commit when nothing was
found. If a report already exists and no repair has started, take it again from
the new commit. The
[card](../../agent/assets/remediate/references/prepare-text.md) lists what to
change and what to leave.

## Make the tests work first

Do this after step 0 and before the first runtime or package change.
[Make the tests work first](../remediation/audit/before-an-upgrade.md#make-the-tests-work-first)
explains the rule. The [tests card](../../agent/assets/remediate/references/tests.md)
has the steps.

## Check runtime support before selecting packages

Start every dependency run with the [runtime lifecycle check](../../agent/assets/remediate/references/runtimes.md).
Check Node.js, Python and PHP even with zero package findings.
Record the original runtime, lock, audit and behavior before changing them.
Begin from `audit query runtime --bundle DIR` and the `lifecycle` and
`runtime_layer` fields of `inspect` or `coverage`. In a repository that has npm, pnpm or Yarn projects beside Python or Composer
projects, the first ones have neither: there the runtime in Audit's plan and the rows of the query decide. Reread the upstream
schedules only when Audit's schedule is stale, a row is `unknown` or a newer
line exists.

| `runtime_layer.state` | Next step |
|---|---|
| `required` | Upgrade to the Audit target, in the place that the plan gives it, and include changes required to run the application on it. |
| `floor_only` | Raise the stale declared floor only, at most to the lowest measured release. That release verifies it. The plan can have no pull request for this. |
| `unverified` | Only a floor, a range, a floating image or an unrelated local tool is known. Measure the actual release, record it with `--runtime-evidence` and recapture before choosing. |
| `none` | Audit planned no runtime move and no exact or line pin is `eol`. Still act on any `eol` or `ending` row for another environment, then keep the compatible maintained release and proceed with package trials. |

A measured release comes before every file. When Audit takes it as the version of today and the plan has no upgrade of the
runtime, the target is the line of that release. Bring each `eol` pin and floor of the project to it, and no further. This does not
hold when the support of that line has ended, or ends within the [months of the setting](../audit/guides/maintenance.md#when-audit-plans-an-upgrade-of-the-runtime):
then an upgrade is needed.

When the files name a newer version than the measured one, Audit goes by the files. The new version is then merged and not deployed yet,
so the plan has no upgrade. Bring each `eol` pin and image of the project to the version that Audit goes by. Measure again after the
deployment.

Else use the Audit target by default. It is the smallest supported line with
[enough support](../audit/reference/rules/runtime.md#runtime-target) that the locked packages accept.
Take another supported line only for a recorded reason, such as the framework's
supported runtime range, unrelated platform changes or a deployment constraint.
First check the lines above the target, up to `newest`,
and take the first one that the reason does not exclude.
Read the impact of the chosen line first. Hold dependent work while resolving blockers on
the proposed line. Resolve runtime constraints before using a diagnostic target with
`no_compatible_maintained_line`. A Composer
baseline marked `platform-disabled` leaves the PHP binding unverified. Keep
affected work held while verifying the actual runtime.
Record the reason for choosing any line Audit did not name.

With `recommended_below_locked_minimum` in the reasons, a locked package needs a
newer line than the maintained target. Resolve the runtime constraint and
verify the selected line. The row stays `partial` with `review_gaps`. The strict
check allows planning with this limit alone, and recapturing with the same
inputs leaves it in place.

Audit's plan gives the order: the updates, then the runtime, then only what needs the new runtime. Each planned pull request
stands on the one that the plan names as its `parent`. The first one stands on the original base, or on the last of the drafts with the
[working tests](#make-the-tests-work-first) and the
[removals](../remediation/audit/choosing-an-upgrade.md#remove-a-package-that-nothing-uses)
when there is one. An update that turns out to need the new runtime moves onto the runtime's draft.
[What a draft stands on](../../agent/assets/remediate/references/stack.md#what-a-draft-stands-on)

For example, a current local interpreter cannot establish which runtime
a container uses. Inspect the image and run the checks under the selected
runtime. Repeat both audit scopes, package resolution and behavior checks
on the new baseline and compare the final head to the original.
For a runtime-only change, follow the [workflow to the owner's approval](#from-a-fix-to-the-owners-approval)
without inventing a package finding or starting an empty signed objective.
Keep runtime evidence separate from advisory counts and signed decisions.

## Require Audit recommendations

Read [the evidence checklist](../../agent/assets/remediate/references/recommendations.md)
at baseline intake, after a runtime change and on the final candidate,
published and integrated heads. Inspect the actual assessment even if Audit
reported no advisories. For eligible, authorized captures include
`--remediation-facts` and, for npm, pnpm and Yarn, `--package-freshness` when
permitted. Use only authorized registries and advisory sources. An
`--offline` capture can return a partial plan without registry data, which
the strict check holds.

Use `inspect --require-recommendations REQUEST REPO` for the combined npm,
pnpm and Yarn inventory. The repository lets intake read a Yarn project's
committed settings; without it every Yarn project is held. For Python and
Composer run `coverage --require-recommendations REPO REVISION BUNDLE` on each
scope. Exit 2 returns diagnostic JSON with a planning hold. Preserve this
evidence and follow each project's recovery step within the grant. A held Yarn
project also exits 2; when the only rows that are not ready are held Yarn
rows, the other projects are planned from their own rows. An offline hold can
leave affected work unresolved while independent supervised work continues.
Exit 1 reports a command error. Correct it and rerun before using the output.
Exit 0 means the assessment is available, or partial only because the
recommended runtime line is below a locked minimum. Read its plan and verify
runtime support, installed clearance and signed eligibility separately.

Audit's sources can lack an advisory that a project has published only in its own
repository. At the baseline, for each target and on the final head, also
[look up the publishers' advisories](../../agent/assets/remediate/references/publisher-advisories.md)
for every installed package. Report which sources show zero, and on which date.
With `--publisher-advisories`,
[Audit does a part of this lookup itself](../audit/reference/rules/advisories.md#publishers-own-advisories).
The lookup card linked above says what is left to do.
A [GitHub token](installing.md#optional-a-github-token-for-publisher-advisories) helps that check to
finish.

Compare the recorded actions with the native preview and targeted trial.
Record decisions and unresolved work in the draft. Preserve signed inputs.
If an authorized enrichment can fill a gap, use a private copy, re-pin
the new evidence and repeat validation. For `reevaluate_copy` (a bundle from
an older candidate evaluator), run
`audit ingest --raw COPY/raw --reevaluate --out NEW` on a private copy. It
works offline, leaves the original unchanged and needs a re-pin of `NEW`.
Recapture on the pinned revision when inputs are absent. Never infer
clearance from missing recommendations.

### Yarn projects

The intake admits a Yarn project when its committed `yarn.lock` and
`packageManager` pin show Yarn 1 or Yarn 4, the lines whose commands Audit
confirmed by running real Yarn; any `yarnPath` (or Yarn 1 `yarn-path`) names
a committed release file of that same major inside the repository; and
nothing shows a zero-install layout: no `.pnp.cjs`, nothing committed at
Yarn's cache, Plug'n'Play data, unplugged or virtual folders (their defaults
or where `.yarnrc.yml` points them), no such folder outside the repository,
and no `yarn-offline-mirror` in a `.yarnrc` or `.npmrc`. Settings count from
the project directory, its parents and each workspace member's own
directory. Its recommendations are then read as an npm project's, a plan may
change its `yarn.lock` and `package.json` (`propose` refuses a plan without a
design that changes any other `yarn.lock`), and the agent applies the work with
[the Yarn steps](../../agent/assets/remediate/references/ecosystems/yarn.md#apply-and-verify-yarn-work):
it checks `yarn --version`, with Corepack enabled, against the
`Commands: Yarn <n>` line of `digest.md`, runs the printed commands with
scripts off, commits only `package.json` and `yarn.lock`, and verifies as for
npm, unsigned on a real capture ([signed steps](#signed-steps-and-a-real-capture)).
A Yarn 1 refresh, which has no command, deletes the package's lockfile entries and runs
`yarn install --ignore-scripts --non-interactive`, the procedure Audit's
harness confirmed.

Audit saves one OSV-Scanner pass for a Yarn project, with scope `all`, and
assigns each copy's scope from the manifests and the lockfile graph
([Yarn scope](../audit/reference/rules/ecosystems.md#yarn-scope)). Intake
and the signed comparison accept that one pass for both scopes; npm and pnpm
still need both passes.

Any other Yarn project is bound and held: its recommendation evidence is
`unsupported` with recovery `review_capability`, the first reason
`yarn_commands_unverified` and a second reason, `yarn_line_unconfirmed` (the
Yarn that runs is not known or not confirmed) or `yarn_zero_installs`
(committed archives or Plug'n'Play code). It carries no recommendation and no
plan; record it as a capability hold and follow the `edits` of its steps in
`audit query plan`, without their `commands`. Changes to Yarn's settings files, Plug'n'Play files or
the `.yarn` folder need a reviewed design.

Held or admitted, a Yarn project's affected copies stay in the signed
objective. Each needs a path grant at `init`, and `finish` is refused while a
Yarn association remains, so a run with a held, affected Yarn project cannot
reach `finish` or an `observed_zero` outcome; its outcome lists the open Yarn
associations.

## Capture and inspect the baseline

Use a trusted installation. From the application repository, set `repo`
to its physical Git root, `work` to a private directory outside the project,
and `tool` and `audit` to the absolute paths of the installed launchers.
After the [runtime check](#check-runtime-support-before-selecting-packages),
set `base` to the full ID of the step 0 commit, or of the original commit when
step 0 changed nothing, and `base_checkout` to a clean
checkout of that revision. Inspect the baseline before choosing or preparing a trial.

Use a combined all-dependency and production capture at each revision. Supply an
[Audit comparison context declaration](../audit/query.md#capture-context)
as `base_context`. Set `baseline_revision` to `base`, the full commit ID;
intake rejects a tag or a short ID. Set `project_roots` to exactly
the project directories that `inventory` reports. `inventory` needs a finished
capture, so for the first one take the directories that hold a lockfile. A
workspace member without its own lockfile is not a root. This lists them, with
`.` for the repository root:

```sh
git -C "$repo" -c core.quotePath=false ls-tree -r --name-only "$base" |
  grep -E '(^|/)(package-lock\.json|npm-shrinkwrap\.json|pnpm-lock\.yaml|yarn\.lock)$' |
  sed -E 's#^[^/]+$#.#; s#/[^/]+$##' | sort -u
```

Take vendored and build folders, such as `vendor` or `dist`, out of the list.
After the capture, compare the roots you declared with the project directories in
the first `inventory` output, `baseline.json`. If they differ, correct the
declaration and capture again before you go on: `inspect` does not check this, and
`outcome` refuses such a capture at the end. Record the lineage, runtime
and resolver. The context must describe the actual capture. Run the inspection
blocks as scripts with the paths above in scope.

```sh
"$audit" run --target "$base_checkout" --out "$work/before" \
  --remediation-facts --package-freshness --no-input --comparison-context "$base_context"
"$tool" inventory "$repo" "$base" "$work/before" > "$work/baseline.json"
baseline_status=0
"$tool" inspect --require-recommendations "$work/baseline.json" "$repo" \
  > "$work/intake.json" || baseline_status=$?
case "$baseline_status" in
  0) printf 'Baseline recommendations available\n' ;;
  2) printf 'Baseline recommendation hold. Review the diagnostic before choosing a trial.\n' >&2 ;;
  *) printf 'Baseline inspection failed with exit %s\n' "$baseline_status" >&2
     exit "$baseline_status" ;;
esac
jq '{qualified, recommendations_available, reasons, coverage, keys}' "$work/intake.json"
```

Both strict inspection examples retain the exit code with `set -e` enabled.
For exit 0 or 2, read the JSON. The `coverage` rows give each project's reasons and the recovery details, and no plan. Save the
plan of the first audit [in the project](../audit/guides/remediation-plan.md#keep-the-plan-in-your-project), ask for
the planned pull requests with [`audit query plan`](../audit/query.md#plan), and apply them as
[Apply a plan row](../../agent/assets/remediate/references/dependencies.md#apply-a-plan-row) says. Resolve or record holds before selecting a trial.
For exit 1 or an unexpected code, diagnose the error and repeat the inspection
before using that capture.

### Signed steps and a real capture

The signed steps (`init`, `act` and `check`, so `verify` and `finish`) cannot
bind a real capture today. They need a frozen advisory feed: its fixture name,
file and digest, and receipts for the saved detector responses. Audit does not
produce these for a live capture; the
[local OSV database proposal](../../.zazz/proposals/local-osv-database.md)
weighs the options. On a real application, run the unsigned path that
[the skill lists](../../agent/assets/remediate/references/dependencies.md#signed-steps-and-a-real-capture)
and report the result as unsigned. Without a frozen feed, the Agent's
`compare` reports holds and never qualifies. The signed sections below need
the frozen feed, which only the offline rehearsal above supplies.

### Python and PHP projects

`inventory` exits with 1 for these projects, so `inspect`, `outcome` and `trials` have no
input. Capture each commit with `--scope all` and with `--scope prod`, read each capture
with `coverage`, and compare each scope:

```sh
"$audit" compare --before "$work/before-all" --after "$work/after-all" --format evidence |
  jq -r '.comparisons[].tracking.advisories[] | [.status, .package, .ids[0], (.reasons | join(","))] | @tsv'
```

`remediated` means that the new version is outside the affected range that the first
capture recorded. The reason `binding_not_bound` next to it is usual for an unsigned capture.
`unverified` is undecided.
[What proves a fix](../../agent/assets/remediate/references/ecosystems/supervised-trials.md#prove-a-fix)
has the full steps, also for a stack with a runtime upgrade.

## Prepare and inspect the trial

Use the assessed baseline and any evidenced native preview to choose a trial.
If a package needs the new runtime, assess that runtime
before selecting the package work on top of it. For this single-layer example,
prepare one isolated commit directly on the base and make its Git object
available in the repository. Set `trial` to that full commit ID and
`trial_checkout` to its clean checkout. Preserve resolver, runtime and test
artifacts with their SHA-256 digests in private evidence storage.

Set `trial_context` to the candidate's actual context. Bind the same original
`baseline_revision` and lineage as `base_context` (and the same frozen fixture
when there is one), and record the candidate's roots, runtime and resolver.
Capture and inspect the candidate before using its evidence.

```sh
"$audit" run --target "$trial_checkout" --out "$work/after" \
  --remediation-facts --package-freshness --no-input --comparison-context "$trial_context"
"$tool" inventory "$repo" "$trial" "$work/after" > "$work/candidate.json"
candidate_status=0
"$tool" inspect --require-recommendations "$work/candidate.json" "$repo" \
  > "$work/candidate-intake.json" || candidate_status=$?
case "$candidate_status" in
  0) printf 'Candidate recommendations available\n' ;;
  2) printf 'Candidate recommendation hold. Review the diagnostic before verification.\n' >&2 ;;
  *) printf 'Candidate inspection failed with exit %s\n' "$candidate_status" >&2
     exit "$candidate_status" ;;
esac
jq '{qualified, recommendations_available, reasons, coverage, keys}' "$work/candidate-intake.json"
```

Apply the [same exit rules](#require-audit-recommendations) to the candidate.

## Identify the original objective

After reviewing both inspections, use the side IDs to pin the original objective.

```sh
"$tool" discover "$work/before" "$work/after" > "$work/sides.json"
before_id=$(jq -er '.before_id' "$work/sides.json")
after_id=$(jq -er '.after_id' "$work/sides.json")
"$tool" objective "$work/baseline.json" "$before_id" > "$work/objective.json"
"$tool" pin "$work/objective.json" > "$work/pin.json"
```

Check both scopes and every original key. If coverage is held, use the reasons
to recover the missing evidence before initializing. Preserve all findings
and their exact IDs. The one-item example below uses
`id=$(jq -er '.keys | select(length == 1) | .[0]' "$work/intake.json")`.

You can inspect shared fixes and rehearse comparison before authorizing a
candidate. Here `feed_fixture` and `feed_sha` hold the independently agreed
fixture name and lowercase SHA-256.

```sh
jq --arg bundle "$work/before" --arg file "$work/objective.json" \
  '. + {before_bundle: $bundle, objective_file: $file}' \
  "$work/pin.json" > "$work/relations.json"
"$tool" relations "$work/relations.json"
jq --arg bundle "$work/after" --arg side "$after_id" \
  --arg feed "$feed_fixture" --arg sha "$feed_sha" \
  '. + {after_bundle: $bundle, after_id: $side,
        context: {feed_fixture: $feed, feed_fixture_sha256: $sha}}' \
  "$work/relations.json" > "$work/compare.json"
"$tool" compare "$work/compare.json" > "$work/comparison.json"
jq '{qualified, holds, cleared}' "$work/comparison.json"
```

## Open the signed run

Create `artifacts` as an absolute directory with mode `0700` in private
storage. Examine inputs for secrets before retention. `retain` copies a
sanitized file into this directory under its SHA-256 and prints the digest
as a JSON string. Use the same directory throughout the run.

Keep the run directory and `artifacts` in a local folder or in a shared folder that only your team
can open. Do not store them in a repository, and never in a public one: they name known
vulnerabilities that are not fixed yet and where they are.

```sh
artifacts="$work/artifacts"
mkdir -m 700 "$artifacts"
environment_sha=$("$tool" retain "$artifacts" "$work/environment.json" | jq -er '.')
policy_sha=$("$tool" retain "$artifacts" "$work/policy.json" | jq -er '.')
```

Each role holder runs `remediate keygen NEW_PRIVATE_FILE` independently
and shares only its public key from standard output. The command writes a
private seed to a new file. The operator verifies each actor's identity
before pinning the public key. In the configuration, use the actual digests
for environment and policy and insert the entire `baseline.json` object.
This example shows the config shape with illustrative values.

```json
{
  "Repository": "/absolute/physical/project",
  "Artifacts": "/absolute/private/artifacts",
  "Environment": "<environment SHA-256>",
  "Policy": "<policy SHA-256>",
  "Approval": "all",
  "ReviewLimit": 2,
  "Keys": {
    "lead": "<lead public key>",
    "reviewer": "<reviewer public key>",
    "owner": "<owner public key>",
    "verifier": "<verifier public key>"
  },
  "Baseline": {},
  "Feed": {
    "feed_fixture": "frozen-npm-example",
    "feed_fixture_sha256": "<fixture SHA-256>"
  },
  "Paths": {
    "copy|npm:.|<copy ID>|<advisory ID>": ["package-lock.json", "package.json"]
  }
}
```

Path grants must account for every original ID. Use sorted unique paths and
IDs. Set `Requires` if individual IDs have prerequisites. Its keys are
finding IDs and its values are sorted lists of prerequisite IDs.
Use a new run directory and keep the latest accepted `Head` externally.

```sh
run="$work/run"
"$tool" init "$run" "$work/config.json" > "$work/initial.json"
head=$(jq -er '.Head' "$work/initial.json")
"$tool" status "$run" "$head"
```

<a id="work-in-draft-prs"></a>

## From a fix to the owner's approval

An unattended run can take a fix from the first edit to a pull request that waits
for the owner, within the authorized scope:

- **Fix and test.** The agent fixes the finding, adds the tests that are missing and opens a pull request.
- **Review and fix.** Another agent reviews it. Problems are fixed, and the new version is
  reviewed again by an agent that did not make those fixes, until a review passes. After four
  rounds that still find problems, the agent stops and lists them in the pull request.
- **Approve.** The owner reads the result, marks the pull request ready and decides what to merge.

The pull request opens as a draft and stays one until the owner marks it ready.
It remains a proposal until the owner approves it and it is merged. Record
approval and merge separately.

The steps in detail:

1. Check the target rules and permissions for changes, registry access and
   publication. For refactors, write a specification, obtain independent
   design review and pin the reviewed revision in the target index. Revisit
   review when it changes. The owner reviews the pull request. Continue
   through implementation and publication within the grant unless an
   explicit target rule requires earlier approval.
   Before writing code, [plan the review units](planning-review-units.md):
   each draft's branch, parent, prerequisites, review areas, estimated
   counted files, checks and any planned exception.
2. Implement one planned unit per isolated branch. Start with
   [working tests](#make-the-tests-work-first), then the
   [removal of unused packages](../remediation/audit/choosing-an-upgrade.md#remove-a-package-that-nothing-uses),
   then the planned pull requests in the order of [Audit's plan](../dependency-remediation-flow.md#the-workflow): the updates, the
   runtime, and what needs the new runtime. Each stands on the one that the plan names. Run clean installs, behavior
   tests and both audit scopes. Compare each head with its parent and the
   original baseline. Keep failures and remaining findings visible.
   For a Code Scan item whose packet lists `shared_places`, plan the drafts
   with the installed [shared-code guide](../../agent/assets/remediate/references/shared-code.md): it says when a repair at the shared
   place comes first in its own draft and how each caller is proved.
3. With publication authority, open **draft PRs only**, including design PRs.
   For two viable, mutually exclusive fixes, branch both from the same parent.
   An option that is too large for one draft is a stack of its own; merge only one stack.
   Cross-link the drafts. Compare the pros and cons, compatibility, remaining
   findings, tests and rollback for each. Recommend one. Never combine them.
4. Verify the remote base and head. Check hosted CI and request independent
   agent review of the exact changes and evidence. Before opening a draft
   and before that review, reflect on whether any draft with 100 or more
   counted files can be sliced. Fix findings, rerun affected
   checks and obtain passing re-review on the final head. Repeat when the
   base or head changes. Report missing checks and unresolved findings.
5. **Only the owner marks a PR ready** after reviewing the implementation,
   confirming satisfaction and seeing passing agent review. Even with green
   checks, the agent leaves the PR in draft. The agent never enables
   auto-merge, merges or closes PRs.

Branch preparation grants no additional permissions. Preserve all signed
controller gates below, including dispatch and the separate publication
grant. Never substitute a PR review for a signed decision or claim controller
completion from an independently authorized draft.

## Propose, review, dispatch, and observe

The lead writes `propose.json`. Use the exact changed paths and passing
trial, with the actual reviewed expectations and artifact digests.
Retain the resolver, runtime, harness, runner, and resolver log first. The
trial's `Evidence` digest identifies a retained JSON object with the same
fields as the trial, omitting `Evidence` and adding integer `Exit` and the
retained resolver `Log` digest. Use exit zero for a passing trial and a
nonzero exit for a failed trial.

```json
{
  "Kind": "propose",
  "IDs": ["copy|npm:.|<copy ID>|<advisory ID>"],
  "Subject": "",
  "Plan": {
    "Route": "minor",
    "Spec": "Upgrade leaf to 1.1.0 and preserve lookup behavior.",
    "Paths": ["package-lock.json", "package.json"],
    "Checks": {
      "Harness": "<harness SHA-256>",
      "Runner": "<runner SHA-256>",
      "Cases": [
        {"API": "lookup", "ID": "known", "Kind": "success", "Before": "found", "After": "found"},
        {"API": "lookup", "ID": "unknown", "Kind": "error", "Before": "missing", "After": "missing"}
      ]
    },
    "Trials": [{
      "Base": "<baseline commit>",
      "Commit": "<trial commit>",
      "Version": "1.1.0",
      "Resolver": "<resolver SHA-256>",
      "Runtime": "<runtime SHA-256>",
      "Evidence": "<trial evidence SHA-256>",
      "Outcome": "pass",
      "Option": "minimum"
    }],
    "Selected": 0,
    "Comparable": false,
    "Consequential": false
  }
}
```

For each signed action, its role holder supplies their own key file on
standard input. For example, the lead submits the plan with the current
head.

```sh
"$tool" act "$run" "$head" "$work/propose.json" < "$lead_key" > "$work/proposed.json"
head=$(jq -er '.Head' "$work/proposed.json")
subject=$(jq -er --arg id "$id" '.State.Items[$id].Subject' "$work/proposed.json")
```

Use that exact subject and the complete group in every subsequent action.
The independent reviewer records their decision and reason in `review.json`.

```json
{
  "Kind": "review",
  "IDs": ["copy|npm:.|<copy ID>|<advisory ID>"],
  "Subject": "<current subject>",
  "Reason": "Reviewed the exact trial commit, path set, and paired assertions."
}
```

| Next action | Input and signer |
|---|---|
| `review` | Reviewer signs `act` with the exact subject and reason. |
| `approve` | If the returned state requires approval, the owner signs `act` with kind `approve`, the same subject, and reason. |
| `dispatch` | Lead signs `act` with kind `dispatch` and the reviewed subject. This claims the work and creates a private Git ref. |
| `observe` | Verifier signs `act` with kind `observe` and the same subject after checking the private ref. |
| `verify` | Verifier runs `check` with the qualified candidate evidence. |

Run the following for each `act` step with the corresponding action file
and the role holder's key. Advance the head only after success.

```sh
"$tool" act "$run" "$head" "$action_file" < "$role_key" > "$result_file" &&
  head=$(jq -er '.Head' "$result_file")
```

Use the newest accepted head for every step. In a multi-ID group, shared
records appear in full under the first ID. The remaining items point to it
through `Group`. A migration opens `design`, `review-design`, and `tests`
when needed before `propose`. An intended behavior change or a selected
option other than `minimum` requires approval, as do consequential plans
and applicable refactors. Read [the installed record formats](../../agent/assets/remediate/references/records.md)
for the other action payloads.

## Verify one group and then the integrated revision

Run the same reviewed harness on the baseline and candidate in an
authorized environment. Have the independent verifier preserve the
original logs and negative controls. Use the [candidate intake request](#prepare-and-inspect-the-trial)
for the exact revision. Repeat capture and strict inspection if the revision changed.
Retain each side's setup and teardown artifacts and a sanitized JSON
execution record. The digest for `Log` identifies the execution record,
which contains the same fields as the observation with `Log` omitted.
Use the actual commit, digests, counts, assertion results, and controls.

In `verify.json`, replace `Candidate` with that complete request. `BeforeID`
and `AfterID` come from `discover`. Each ID has a `Baseline` and `Candidate`
observation in `Behavior`. The block shows one observation in-place. Supply
a second object with the candidate commit and its own measurements.

```json
{
  "Kind": "verify",
  "IDs": ["copy|npm:.|<copy ID>|<advisory ID>"],
  "Subject": "<current subject>",
  "Environment": "<pinned environment SHA-256>",
  "Candidate": {},
  "BeforeID": "<baseline side ID>",
  "AfterID": "<candidate side ID>",
  "Behavior": {
    "copy|npm:.|<copy ID>|<advisory ID>": {
      "Baseline": {
        "Commit": "<baseline commit>",
        "Harness": "<reviewed harness SHA-256>",
        "Runner": "<reviewed runner SHA-256>",
        "Setup": "<setup SHA-256>",
        "Teardown": "<teardown SHA-256>",
        "Log": "<execution log SHA-256>",
        "Exit": 0,
        "Executed": 2,
        "Skipped": 0,
        "Failed": 0,
        "Actual": {"known": "found", "unknown": "missing"},
        "Control": {"known": "missing", "unknown": "found"}
      },
      "Candidate": {}
    }
  }
}
```

```sh
"$tool" check "$run" "$head" "$work/verify.json" < "$verifier_key" > "$work/verified.json"
head=$(jq -er '.Head' "$work/verified.json")
```

A verified group can still leave work open. To finish, prepare one integrated
commit with the verified changes. Capture it using the original baseline
context and frozen feed, rerun behavior checks against it, and generate its
inventory and side ID. Prepare `finish.json` with the same evidence shape,
`Kind` set to `finish`, an empty `Subject`, and `IDs` and `Behavior` covering
every original association.

Generate the integrated capture **after** the last journal event. Use
synchronized clocks. Audit preserves the original assessment time on replay.
Rendering a saved run again cannot refresh it. Rerun both baseline and integrated behavior tests.
Include `JournalHead` (the latest `Head`) and `Capture` (the integrated
inventory's `bundles[0].manifest_sha256`) in **both** runs for every ID
and in the retained JSON records used to compute their respective `Log`
digests. Changing the head invalidates that final evidence.

```sh
"$tool" check "$run" "$head" "$work/finish.json" < "$verifier_key" > "$work/final.json"
```

Check `State.Complete`, `State.Final.Commit`, and `State.Final.Cleared` in
the result. Blockers, open approvals, residual associations, and outstanding
coverage remain visible before finalization.

## Recover or prepare a draft

If a dispatch response is lost, use `status RUN` to inspect the current
chain. Compare it with the retained head and reconcile the private ref
before adopting the newer head. An independently confirmed absent effect
uses `absent` and a retained reason digest. A failed candidate uses `failed`
with a retained reason digest before another trial. Hold and retry
decisions also use retained evidence. If work shares paths with a verified
dependency-only group, a reviewer can `reopen` that whole group before
finalization so the lead can submit a regrouped candidate.

After combined verification, the lead can submit a `packet` with destination,
branch, base branch, base SHA, final head, body digest and exact changed paths.
Bind all original IDs. The reviewer signs `review-packet` and the owner signs
`grant-packet` for the returned delivery subject. An authorized host adapter
must obtain a fresh observation. An example `host.json` for known absence
of both resources has this shape.

```json
{
  "Observed": true,
  "Destination": "example/application",
  "Branch": "remediation/leaf",
  "Base": "main",
  "BaseSHA": "<baseline commit>",
  "RefStatus": "absent",
  "DraftStatus": "absent",
  "Ref": "",
  "Draft": null,
  "Error": ""
}
```

```sh
"$tool" preflight "$run" "$head" "$work/host.json"
```

The result is `hold`, `create-branch`, `create-draft`, or
`verified-readback`. Present resources must include their observed value.
Preflight reads the saved lookup. Authenticated host reads and any publication
remain external under separate authority.

## Report observed dependency changes

Use the inspected baseline and candidate inventory requests bound to the same
original baseline. For a descriptive comparison you can also use saved registry
observations. Preserve their actual source declarations and recommendation holds.

```sh
"$tool" outcome "$repo" "$work/baseline.json" "$work/candidate.json" > "$work/result.json"
jq '{state, before_copies, after_copies, original, cleared, current, packages,
     holds: .comparison.holds}' "$work/result.json"
```

A copy is one resolved package instance identified by Audit in one project.
For example, two instances with three advisories each count as two copies
and six associations. Production is a subset of all copies. The `unknown_scope` count identifies
copies without a reliable classification. Do not assume they are development
dependencies. The package rows
show distinct locked versions, including unaffected versions of the same
package. Inspect the installed tree and exercise the affected callers too.

| State | Interpretation |
|---|---|
| `unchanged_control` | The tree or lock inventory stayed the same. It demonstrates no upgrade. |
| `findings_present` | Current associations remain, or an install holds an affected copy (`installed_affected`). Review new, remaining and inconclusive transitions. |
| `inconclusive` | The evidence cannot explain every original association or affected version, or an installed copy cannot be judged (`installed_unknown`). |
| `observed_zero` | No current findings were observed and the original affected versions left the checked locks. |

Inspect `current_associations` for the exact project, copy, advisory, scope
and location of each current entry. Its transition links to a validated Audit
detail row. A renamed copy can still be affected. Treat `ambiguous`,
`unmapped` or `inconclusive` entries as open and investigate the row IDs
and reasons. The original target decisions are in `comparison.parts`.
When a package is installed several times, Audit cannot always pair its old
copies with the new ones. Such an association stays inconclusive and is not
counted as cleared. `unpaired_copies` gives the reason for each such row: the
number of copies in the row before and after, the versions read from the
changed lockfile (`versions_after`), the affected range as first reported, and
`locked_copies_affected`. The row need not hold every copy: Audit can count a
new copy outside the range as a new installation, and that copy is not in the
row. Only a row with copies on both sides, and more than one on at least one
side, has an entry.

- `none`: no version in `versions_after` is in the range shown. This is no
  proof of a repair. The list can miss installed copies, for example inside
  another package, behind a linked folder or from outside a registry. The
  advisory can have more ranges than the one shown, and another advisory can
  affect a listed version. [List an install](#list-what-an-install-contains)
  to settle it.
- `some`: a listed version is in the range, or the changed capture still reports
  this advisory for a copy of the package. When it is no longer reported, check
  whether the advisory has corrected its range since the first capture.
- `unknown`: the range or a version is missing or cannot be read, a version is
  a prerelease, or Audit could not match the advisory between the captures.

Incomplete frozen receipts produce an `invalid_frozen_evidence` hold even
when the report has no external fixture pin.

The report always returns `complete: false`. Keep source holds visible.
Start the text of each draft with
[what is fixed, and what is not and why](../../agent/assets/remediate/references/behavior.md#start-with-the-overview).
The pull request is the only way to reach the team, so everything they must know stands
there in full. Name the open
[required follow-ups](../../agent/assets/remediate/references/behavior.md#required-follow-up)
in the result line: weaknesses in how the application uses a package, which no
upgrade removes. Audit cannot see them.

Only the signed final check can complete a run. An empty lock entry alone
cannot establish runtime removal.

## List what an install contains

A lockfile need not show every copy of a package. A package can carry copies
inside its own folder, and a linked folder can hold another package than the
lockfile says. `remediate installed` lists the packages that an install put on
disk, read from their `package.json` files. It supports npm lockfiles 2 and 3
and pnpm lockfile 9.

Install a clean checkout of the commit in a throwaway container. Give it no
secrets and turn install scripts off where the project allows it. Do not leave
out development packages. For npm:

```sh
commit=$(git -C "$repo" rev-parse HEAD)
git clone --no-checkout "$repo" "$work/install"
git -C "$work/install" checkout --detach "$commit"
docker run --rm -v "$work/install:/app" -w /app node:26-bookworm-slim \
  npm ci --ignore-scripts --cache /tmp/npm
cat > "$work/install.json" <<'JSON'
{"project": "npm:.", "platform": "linux/arm64 glibc", "runtime": "node 26",
 "command": "npm ci --ignore-scripts", "scripts": "off"}
JSON
"$tool" installed "$repo" "$commit" "$work/install" "$work/install.json" > "$work/installed.json"
jq '{complete, reasons, not_installed, lock_differs}' "$work/installed.json"
```

For pnpm, install with `pnpm install --frozen-lockfile --ignore-scripts` and
keep the store's links inside the checkout, which is the default. State the
platform and runtime of the container, not of your computer: nothing can check
them. The command itself installs nothing, runs no project code and only reads
the checkout. It refuses a checkout whose manifests, lockfile, settings or
installed local folders differ from the commit.

`packages` has the name, version, path and position of each package.
`installed` is a package in its own folder; `inside` is a manifest elsewhere in
a package, such as a copy in its `dist` folder. An empty version means that no
valid version could be read. `lock_differs` lists copies that the lockfile
shows differently.

`complete` is true when the whole lockfile is on disk, except optional
packages, and no link leaves the checkout. Otherwise `reasons` says what is
wrong. An incomplete list still names real copies, but a package that is not
in it can be missing for that reason.

`not_covered` says what no such list can show: other platforms, optional
packages that were not installed, code copied without a `package.json` that
names it, copies in the application's own source, and files that install
scripts download. The list also does not show whether the application loads a
copy.

Give the list to `outcome`, one for each project:

```sh
"$tool" outcome "$repo" "$work/baseline.json" "$work/candidate.json" "$work/installed.json" > "$work/result.json"
jq '{state, cleared, original, cleared_by_installed, installed_affected, installed_unknown,
     installed_incomplete, unpaired_copies}' "$work/result.json"
```

The list must be about the changed commit and its lockfile; `outcome` refuses
any other. It then adds:

- `cleared_by_installed`: associations that Audit could not pair, and that the
  list settles. The list is complete, and no installed copy of the package is in
  a range that either capture saved. They count in `cleared`.
- `installed_affected`: installed copies in an affected range that the changed
  lockfile does not show, with their paths. They are open, also when `cleared`
  equals `original`, and `state` is `findings_present`.
- `installed_unknown`: installed copies that cannot be judged, with path and
  reason: no version, no name, or a version that the changed lockfile does not
  have from a registry, so that Audit has no answer for it. `state` is then at best
  `inconclusive`. Look up the advisories for such a copy, or report it with its
  path as open. What was cleared for other copies stays cleared.
- `installed_incomplete`: the reasons of a list that is not complete, for each
  project. A copy can be missing from it, so `state` is at best `inconclusive`.
- `installed_reason` in an `unpaired_copies` row that stays open: the first
  thing that kept the list from settling it.

Without a list, unpaired associations stay undecided.

## Compare native and targeted trials

Use the same original inventory and a separate capture for each candidate.
Each capture must declare the original baseline revision and cover all and
production dependencies. Make every exact candidate commit available in
`repo`. In this example the saved native and targeted bundles are in
`$work/native` and `$work/targeted`. Set `native_rev` and `targeted_rev` to
their full commit IDs.

```sh
"$tool" inventory "$repo" "$native_rev" "$work/native" > "$work/native.json"
"$tool" inventory "$repo" "$targeted_rev" "$work/targeted" > "$work/targeted.json"
cat > "$work/trial-plan.json" <<'JSON'
{
  "baseline": "baseline.json",
  "trials": [
    {"label": "manager-proposal", "kind": "native", "candidate": "native.json"},
    {"label": "targeted-upgrade", "kind": "targeted", "candidate": "targeted.json"}
  ]
}
JSON
"$tool" trials "$repo" "$work/trial-plan.json" > "$work/trial-report.json"
jq '{baseline, complete, trials: [.trials[] |
     {label, kind, elapsed_capture_seconds, first_draft, exclusive_clear_keys,
      outcome: (.outcome | {state, original, cleared, current, after_copies,
                            transitions: .comparison.whole_transitions,
                            holds: .comparison.holds})}]}' "$work/trial-report.json"
```

The plan accepts absolute paths or paths relative to its own directory.
Use unique labels and candidate revisions. A separate commit that kept the
same locks can serve as an unchanged control. The command refuses a missing
or mismatched capture, a repeated head, and a candidate capture that predates
the baseline.

Use `elapsed_capture_seconds` for the elapsed whole seconds between the
baseline and candidate Audit assessments. For a first-draft observation,
add an RFC3339 UTC `first_draft_utc` and the exact candidate `published_commit`
to the entry. The draft time must be at or after baseline capture and can
fall before or after candidate capture. The report labels this supplied
observation `provided` and includes its `elapsed_seconds` from baseline.

Trials appear in label order. `exclusive_clear_keys` lists exact original
associations cleared by one trial alone among the supplied candidates.
A single trial reports its outcome with an empty exclusive list. Keep the
native manager's proposal counts with its resolver output and use the
outcome for the independently re-audited copy and association counts.
Review holds, remaining and new exposures, and inconclusive transitions
before choosing a candidate. The report always returns `complete: false`.

## Check hosted execution

After each draft update, check both workflow runs and individual jobs.
Prepare the [two CI inputs](../../agent/assets/remediate/references/ci.md#input-example)
from the intended scope and a fresh host readback. Verify loaded profiles,
test totals and the actual checkout. Set optional job limits `min_passed`
and `max_skipped` from the reviewed baseline. Supply the observed `skipped`
total when applying a cap. Recheck the base after the last job.

```sh
"$tool" ci "$work/plan.json" "$work/observed.json" > "$work/ci-result.json" &&
  jq -e '.status == "match" and (.issues | length == 0)' "$work/ci-result.json"
```

For a held job, [read the step conclusion and failure counts](../../agent/assets/remediate/references/ci.md#read-a-hold)
before diagnosing a regression. Compare test identities across configurations
even when totals agree. For example, if a push ran the server tests and the PR skipped them, keep
both jobs in the plan. Inspect the PR step condition and restore execution.
A matching subset leaves the rest of the matrix open. Check startup failures,
required artifacts and the reasons for each skip separately.

## Review a stack

Follow the installed [branch management guide](../../agent/assets/remediate/references/stack.md)
for the plan format, runtime ordering and draft readback. The stack check also
reports an advisory size and depth for each layer. See
[plan review units](planning-review-units.md) for how the agent plans small
drafts before implementing, the advisory limits, exceptions and last-resort
slicing. Check each
parent before changing its children. Use the target's branch conventions and
record any necessary security exception. Review both the per-layer result
and a fresh comparison of the integrated tip to the original baseline.
