# Improve Code Scan and the Remediation Framework one application at a time

This guide is for the pilot lead in the Zazzles repository. Keep it out
of target applications and clean remediation contexts.

This guide owns the pilot on one application at a time and the rules for
Code Scan evidence. The [zazzles improvement loop](../../.agents/skills/zazzles-improvement-loop/SKILL.md)
owns runs over several applications on one unchanged Zazzles commit, for Audit,
Code Scan and the framework, and the discussion and building of the resulting
recommendations. Its Code Scan work uses the evidence rules here.

The long-term goal is reliable detection, repair and verification across
different languages, frameworks and application designs. Test whether a
fresh engineer can use Zazzles evidence, project rules and ordinary tests
to make a correct repair without seeing an answer key. Measure that outcome
separately for each application and each tool version.

## Repeat the pilot on each application

Finish one application and its independent repeat before starting the next.
Start a separate private record for each application. Reuse
the method and reviewed product improvements. Leave previous solutions,
evaluation material and application-specific assumptions behind.

| Stage | What to retain before moving on |
|---|---|
| Prepare the text ([step 0](../../docs/agent/running-a-remediation.md#step-0-prepare-the-projects-text)) | One text-only commit in your own copy, with the README note, made and checked by agents that do no remediation. Keep its diff away from repair agents |
| Establish the baseline | The commit and tree of step 0, before any repair, verified setup, full authorized capture, paid decisions where required and the bound work list for every reported caller |
| Iterate on a repair | One route or resolver, original work IDs, a failing behavior check, the smallest supported edit, a passing retest and a comparable focused rescan |
| Correct a tool gap | Generic failing regression, reviewed Zazzles commit and draft PR, rebuilt tools, verified framework refresh and a comparison on unchanged inputs |
| Verify the application | Independent proof per caller, all original work accounted for, protected controls retained and a full final job on the integrated revision |
| Repeat from scratch | A fresh agent on the commit of step 0 with the latest verified tools, new evidence and an independent comparison of both completed runs |

For each product gap, first reproduce it without application names,
route shortcuts or expected answers. Update the implementation contract,
run the relevant checks and have independent reviewers check the exact
commit. Open a Zazzles draft against the immediate parent. Rebuild and
compare per caller on the same input before handing off repair work.
Keep application repairs in separate application drafts. Leave merge
decisions to the owner.

If the repeat exposes a tool gap, record the failed attempt, correct the
product and establish the first run again. Report what ran, what Scan
found, what the model actually judged and what independent checks proved.
Explain differences between runs. Missing proof, unresolved required
decisions or new regressions keep the pilot open.

## Learn across languages and frameworks

Use the full baseline as the work list. After each focused check, decide
which layer needs to change before selecting the next item.

| Observation | Change and check |
|---|---|
| Scan cannot account for a caller, operation or control | Reproduce the evidence gap in a small, generic test for the relevant language or framework. Check the affected case, an existing control and an unresolved case. |
| The evidence is present but the agent cannot choose or verify a repair | Improve the shared framework instructions, strategy or verification support. Test the installed workflow with a fresh agent. Keep local libraries and conventions in project standards. |
| The tools support a specific repair | Change the application. Verify the intended behavior and all affected callers, including siblings that share the operation. |
| The result is incomplete or ambiguous | Record the missing proof and retain the original work. Resume when comparable evidence is available. |

Keep a private comparison table with one row per application, language,
framework and tool revision. Record intended and measured callers, exclusions,
unresolved checks, relevant completed judgments, independently accepted
repairs, lost protections, new regressions and repeat results. Keep the
denominator for every count. A smaller work list can reflect lost coverage.

When a shared component changes, rerun the generic regression cases retained
from earlier applications. Record which languages and frameworks those
checks exercise. Require fresh application evidence before extending a
previous result to the new tool version. Mark untested combinations as
unmeasured. A passing example supports only the behavior checked there.

## Keep evaluation separate

Freeze the raw pair, independent job record and original Go work list
before evaluation. Only a separate evaluator may check the answer key
for known misses. Send product gaps to scanner review. Keep expected
inventories, teaching material, solution history and evaluator hints out
of repair selection, design, implementation and grading. Restart with a
clean agent after exposure.

Hand off only authorized, bound repair items, their relevant source,
ordinary behavior tests, project standards and installed strategies.
Retain investigations and protected controls separately. For a shared
contract or migration, link the reviewed design in the application draft,
unless it is kept in a private place.

## Build and rehearse

The installer supplies `remediate` and `audit`. Build `scan` separately.
This offline rehearsal uses two synthetic callers, one displayed group and
no provider. It checks whether both callers reach the work list.

Use a trusted, clean Zazzles checkout with Git, Go 1.27.2, a C compiler,
`jq` and `shasum`. Run the blocks in one Bash shell from its root.
Choose a private output location outside the application and Zazzles.
Keep the binaries with the job so the next run can use the same bytes.

```bash
set -eu
umask 077
export GOTOOLCHAIN=go1.27.2
job=$(mktemp -d "${TMPDIR:-/tmp}/zazzles.XXXXXX")
echo "$job"
git rev-parse HEAD > "$job/revision"
git status --porcelain > "$job/status"
test ! -s "$job/status"
go version > "$job/toolchain"
cc --version > "$job/compiler"
go build -o "$job/scan" ./scan/cmd/scan
go build -o "$job/remediate" ./agent/cmd/remediate
shasum -a 256 "$job/scan" "$job/remediate" > "$job/tools.sha256"
```

`--list` counts supported files. `--analyze` produces findings.
Keep the complete new run directory. The fixture directory has no Git
identity of its own, so the result is for inspection only.

```bash
fixture="$PWD/scan/testdata/remediation/shared-helper"
"$job/scan" --analyze --run-manifest --repository-id example-control \
  --checks "$fixture/checks.json" --output-dir "$job" "$fixture/before"
runs=("$job"/before/run-*)
test "${#runs[@]}" -eq 1
test -d "${runs[0]}"
bundle=${runs[0]}
"$job/scan" --validate-run "$bundle" > "$job/validation.json"
jq -n --arg dir "$bundle" \
  '{schema:"zazzles.agent.scan-intake/v1",mode:"inspect",bundle_dir:$dir}' \
  > "$job/request.json"
"$job/remediate" scan-inspect --evidence "$job/request.json" > "$job/intake.json"
shasum -a 256 "$bundle/findings.json" "$bundle/scan-run.json" \
  "$job/intake.json" > "$job/evidence.sha256"
```

## Reconcile the whole report

Keep the original Go output before filtering. Check each capture separately.
This comparison joins every saved Finding ID and Use ID to its work item,
including folded callers. Stop on a mismatch.

```bash
jq -e --slurpfile report "$bundle/findings.json" '
  (.items | length) as $n |
  (($report | length) == 1 and $report[0].schema_version == 4) and
  ($n == .counts.contextual_uses) and
  ($n == .counts.representatives + .counts.folded_members) and
  ($n == .counts.repair + .counts.investigate + .counts.preserve + .counts.context) and
  ($n == ([.items[].work_id] | unique | length)) and
  (([.items[] | [.finding_id, .use_id]] | sort) ==
   ([($report[0].findings // [])[] | [.id, .use_id]] | sort))
' "$job/intake.json"
jq '{binding, counts, holds, outcomes: [.judgments[]?.outcome]}' "$job/intake.json"
```

Expect `inspection`, two items, one folded member and two `not_run`
outcomes in this rehearsal. Even a `repair` row here grants no authority
to edit. Matching totals establish report accounting only. Review practice
observations, carry-forward origins, zero-use contexts, gaps, exclusions
and protected controls separately. A narrow selection can omit callers.
An already validated report with zero uses can omit the findings array.
An empty work list alone cannot prove coverage or a repair.

## Move from evidence to a repair

1. Finish [step 0](../../docs/agent/running-a-remediation.md#step-0-prepare-the-projects-text) first.
   Its commit is the original for this run, because removed comments move line
   numbers. Start with a full baseline for the approved objective before choosing
   a route or GraphQL resolver. Record all intended callers, checks,
   policy, exclusions and model settings before the job. Retain an opaque
   repository ID, unique job ID, clean commit and tree, executable digest,
   input inventory, requested and applied scope, times, exit status and
   artifact hashes independently. Keep generated setup and private runtime
   files out of the measured source unless they are part of the pinned tree.
   Preserve local work. A clean Git status alone cannot establish binding.
2. Use the approved capture for that objective. In the trusted checkout,
   see [running scans](../../docs/scan/running-scans.md) for selection and reports,
   [decision models](../../docs/scan/decision-models.md) for authorized assessment and
   [binding requests](../../docs/agent/code-scan-evidence.md#bind-a-retained-run) for independent pins.
   Keep credentials out of arguments and evidence. Offline analysis leaves
   model questions open. When the objective requires paid judgment,
   separate completed, reused, skipped, failed and unrun uses. Check
   reuse origins, execution completeness, transport attempts and usage.
   Resolve the gate before retrying an eligible check. An absent candidate
   has no judgment to retry.
   A targeted assessment cannot replace the full baseline.
3. Validate the pair, inspect all rows, then repeat `scan-inspect --evidence`
   with the independent `bind` request. Never derive missing pins from the
   manifest. Require `binding` equal to `bound` and check relevant holds.
   Preserve the original work IDs and hashes before selecting any repair.
4. Follow the [source handoff](../../agent/assets/remediate/references/sources.md#select-work-from-scan-evidence)
   for authorization, isolation, standards and tests. Reproduce the behavior,
   make the smallest supported change and rerun the same assertions.
   Iterate on one route or resolver at a time with a comparable rescan.
   When a tool gap blocks the check, add a generic regression, fix the
   tool and rebuild both Go commands. If the framework changed, preview
   the refresh, preserve project standards and verify the installed bundle.
   Repeat the baseline on the original input under comparable settings.
   Preserve both versions of the evidence. Use
   [caller verification](../../agent/assets/remediate/references/sources.md#follow-a-caller-through-an-edit) for
   `scan-locate`, `scan-compare` and `scan-verify`. Reconcile every original
   work ID within its origin, new work and regressions. Require independent
   caller proof and a separate full final job on the integrated revision.

For a repeatability check, freeze the latest verified scanner and
framework together, including the installed skills, standards, policy
and model settings. Start from the commit of step 0 with a fresh agent,
fresh jobs and no prior solutions. A change to either tool requires a
new comparable first run before repeating.
