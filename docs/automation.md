# Run Audit and Code Scan in CI or on a schedule

[Documentation index](README.md) · [Audit CI and exit codes](audit/README.md#ci-and-exit-codes) ·
[Code Scan CI reports](scan/ci.md)

This page is for the people who own an application. Decide the five points below, then copy an
example. Flags and exit codes stay on the tool pages; this page links them.

## Decide these first

| Choice | What to decide | Safe starting point |
| --- | --- | --- |
| Pull requests | Which checks run on every change | Audit with a severity gate. Code Scan only if you accept its cost on every push |
| Schedule | How often a full run happens | Audit and a full Code Scan of the default branch. Weekly is common. There is no default; your team decides |
| Where reports go | Where the run folders are kept | Private storage, kept longer than the time between two runs |
| Who may read them | Reports show where the application is weak | Only people who may read the source. Never public logs, summaries or artifacts |
| What it costs, what leaves | Audit makes no model calls. Code Scan with a judge pays for model requests and sends source excerpts to that provider | Choose a provider your organization allows. Set a spending limit in the provider account |

**The tools.** Audit (`audit run`) finds vulnerable dependencies. `--fail-on LEVEL` fails the job
when an advisory reaches that level. Code Scan (`scan --analyze --judge …`) finds weak places in
the source reached from each entry (a route or handler it supports) and asks a decision model, the
judge, about each one; one such question is an assessment. It has no gate: its exit code says
whether the run finished, not what it found. Remediation is not automated: a person starts the
coding agent. The agent fixes the findings, tests the fixes and opens pull requests. Another agent
reviews them, problems are fixed and the new version is reviewed again, for at most four rounds.
Then a person decides what to merge.
[From a fix to the owner's approval](agent/running-a-remediation.md#from-a-fix-to-the-owners-approval)

When you run both, run Audit first. If dependency work follows, scan the source again on the commit
that includes it.

**What the examples need:** Go and a C toolchain to build `scan` (Audit builds without one), and
`jq`. On your own host the provider key must come from a credential store that works without a
desktop session; `secret-tool` usually needs an unlocked keyring, which cron does not have.

## When the job is red

| Step | Meaning | What to do |
| --- | --- | --- |
| Require a pinned Zazzles commit | `ZAZZLES_REF` is not a full commit ID | Set it to the 40-character commit ID of a Zazzles version you trust |
| Audit, exit 1 | An advisory reached your `--fail-on` level | The log names no package. Open `report.html` in the Audit folder. [Exit codes](audit/README.md#ci-and-exit-codes) |
| Audit, exit 3 | Some project could not be fully audited, or an operation failed. Exit 3 wins over 1, so it can hide an advisory at your level | The log names each project and why. Often a missing lockfile (the file that pins exact package versions, such as `package-lock.json`) or tool. [Install the tools](audit/install-tools.md). Exit 3 also when the [plan file](audit/reference/records.md#remediation-plan) `remediation-plan.json` could not be made: the log has `plan: not written`, and its page `remediation-plan.html` is missing too. When only the page could not be drawn, the log has `plan page: not written`. `report.html` and `digest.md` show the plan as before. A project whose steps cannot be placed (`plan: project … not placed`) does not change the exit code |
| Scan, exit 1 | The provider key is missing, the judge stopped (account failure or no answer), or the scan failed to start | The log says which. A stopped scan still kept what it judged. [Reliability](scan/decision-models.md#judged-scan-reliability) |
| Scan, exit 2 | A flag or setting such as `JUDGE_RPM` is invalid | The log names it |
| Check that Code Scan covered the application | No run folder, no entry, or no assessment completed | The log says which. Check the path, the [supported languages](README.md#code-scan), the provider account, and that `JUDGE_TPM` is not below one request's size |

The kept Scan report is `scan/<app>/run-<id>/findings.html`. Without kept reports, run the same
commands on your machine with the same Zazzles commit.

## Keep reports private

- Code Scan reports contain source excerpts. `--trace-dir` traces contain the exact source sent to
  the provider; keep them out of CI.
- Audit reports, `summary.md` and Audit's `threshold met:` lines on stderr name the vulnerable
  packages.

**In a public repository** anyone can read workflow logs, job summaries and artifacts. Upload no
report, put no `summary.md` in a summary or comment, and keep the reports in private storage or on a host
you control. The examples print only paths, counts,
status lines and Audit's own status lines (projects it could not audit and why). Whether the job passed stays
visible to everyone.

**In a private repository**, artifacts with a short retention are acceptable.

The examples upload nothing unless the repository variable `ZAZZLES_PRIVATE_ARTIFACTS` is `true`.
Nothing checks that the repository is private; set it only there.

## Keep the provider key secret

- Store the key in the CI secret store and give it only to the scan step: `GEMINI_API_KEY`,
  `OPENAI_API_KEY` for `--judge openai`, or `TYPESAFE_API_KEY` for `--judge jev`.
  [Provider setup](scan/decision-models.md#credentials-and-local-environment)
- Never put it in a file, a command argument, a log or a coding-agent session.
- Forks and Dependabot pull requests get no secrets, so the examples skip Code Scan for them and say
  so. Do not use `pull_request_target` to give them the key: it would run their code with it.
- Anyone who can push a branch to your repository can change the workflow there and read the key.
- There is no automatic fallback to another provider. A stopped scan stays stopped.

## Cost

Code Scan sets no request limit: it judges every finding that needs a judgment. Cost follows what
is scanned and how often. A larger application, more routes and more frequent runs cost more. A
scan on pull requests repeats the full cost on every push.

Requests of one full scan, measured on 2026-12-15 with `gpt-6-luna`:

| Application | Requests |
| --- | --- |
| JavaScript (Next.js) | 168 |
| PHP | 254 |
| Python (Flask) | 61 |
| JavaScript (Express) | 18 |

Yours will differ. A run with `--run-manifest` prints its own count as `transport_attempts` on stderr.

- The scanner has no money budget. Set a spending limit in the provider account.
- `--judge-rpm`, `--judge-tpm` and `--judge-concurrency` change how long a scan takes, not what it
  costs. A tokens-per-minute value below one request's size leaves that request unjudged.
  [Rate and spending](scan/decision-models.md#rate-and-spending-configuration)
- Audit makes no model calls. Lookups in NVD, the public US vulnerability database, are slow
  without a free key, not paid.
  [NVD key](audit/README.md#setup-nvd-api-key)

## Example: GitHub Actions on a schedule

Save it as `.github/workflows/security-maintenance.yml` in your application's repository. Before
the first run:

1. Set the repository variable `ZAZZLES_REF` to the full commit ID (the 40-character SHA) of a Zazzles
   version you trust. The job fails until it is set.
2. Add the secret `GEMINI_API_KEY`.
3. In a private repository only, set `ZAZZLES_PRIVATE_ARTIFACTS` to `true` to keep the reports for
   14 days. Keep that longer than the time between two runs.
4. Change the schedule to your team's. The example runs on Mondays at 03:17 UTC. GitHub turns off
   scheduled workflows in a public repository after 60 days without activity.

```yaml
name: security-maintenance
on:
  schedule:
    - cron: "17 3 * * 1"
  workflow_dispatch:
concurrency:
  group: security-maintenance
  cancel-in-progress: false
permissions:
  contents: read
jobs:
  audit-and-scan:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
        with:
          path: app
          fetch-depth: 0
          persist-credentials: false
      - name: Require a pinned Zazzles commit
        env:
          ZAZZLES_REF: ${{ vars.ZAZZLES_REF }}
        run: echo "$ZAZZLES_REF" | grep -Eqx '[0-9a-f]{40}'
      - uses: actions/checkout@v7
        with:
          repository: zazzcode/zazzles
          ref: ${{ vars.ZAZZLES_REF }}
          path: zazzles
          persist-credentials: false
      - uses: actions/setup-go@v7
        with:
          go-version-file: zazzles/go.mod
          cache-dependency-path: zazzles/go.sum
      - name: Build tools
        id: build
        working-directory: zazzles
        run: |
          go build -o "$RUNNER_TEMP/bin/scan" ./scan/cmd/scan
          CGO_ENABLED=0 go build -o "$RUNNER_TEMP/bin/audit" ./audit/cmd/audit
      - name: Audit
        run: |
          status=0
          "$RUNNER_TEMP/bin/audit" run --target app --out "$RUNNER_TEMP/audit" --no-input --fail-on high \
            > "$RUNNER_TEMP/audit.stdout" 2> "$RUNNER_TEMP/audit.stderr" || status=$?
          grep -E '^(audit|digest): |^[^ ].* \([a-z]+\): ' "$RUNNER_TEMP/audit.stderr" >&2 || true
          exit "$status"
      - name: Scan
        id: scan
        if: ${{ !cancelled() && steps.build.outcome == 'success' }}
        env:
          GEMINI_API_KEY: ${{ secrets.GEMINI_API_KEY }}
        run: |
          "$RUNNER_TEMP/bin/scan" --analyze --judge gemini --run-manifest \
            --repository-id "$GITHUB_REPOSITORY" --output-dir "$RUNNER_TEMP/scan" app
      - name: Check that Code Scan covered the application
        if: ${{ !cancelled() && steps.scan.outcome != 'skipped' }}
        run: |
          run=$(ls -d "$RUNNER_TEMP"/scan/*/run-*/ 2>/dev/null | tail -n 1) || true
          [ -n "$run" ] || { echo "::error::Code Scan wrote no run folder. The Scan step log says why."; exit 1; }
          state=$(jq -r 'if (.scope.applied.selected_entries | length) == 0 then "no-entry" else
              .judgment.uses | (map(select(.outcome == "completed" or .outcome == "reused")) | length) as $judged
              | (map(select((.outcome == "completed" or .outcome == "reused" or .outcome == "skipped"
                  and (.reason | IN("evidence_gate", "family_filter", "observation_only"))) | not)) | length) as $open
              | if $open == 0 then (if $judged > 0 then "complete" else "nothing" end)
                elif $judged == 0 then "none" else "partial" end end' "${run}scan-run.json") || state=unreadable
          case $state in
            complete) ;;
            partial) echo "::warning::Some Code Scan assessments are incomplete. findings.html gives each reason." ;;
            nothing) echo "::notice::Code Scan found nothing that needed a judgment. Check that findings.html lists your routes." ;;
            no-entry) echo "::error::Code Scan found no entry to scan. Check the path and the supported languages."; exit 1 ;;
            none) echo "::error::Code Scan judged nothing. findings.html gives each reason."; exit 1 ;;
            *) echo "::error::Code Scan wrote no readable run manifest."; exit 1 ;;
          esac
      # Nothing checks that the repository is private. Set ZAZZLES_PRIVATE_ARTIFACTS only in a private repository.
      - name: Keep reports (private repositories only)
        if: ${{ always() && vars.ZAZZLES_PRIVATE_ARTIFACTS == 'true' }}
        uses: actions/upload-artifact@v7
        with:
          name: security-${{ github.run_id }}-${{ github.run_attempt }}
          path: |
            ${{ runner.temp }}/audit/
            ${{ runner.temp }}/audit.stdout
            ${{ runner.temp }}/audit.stderr
            ${{ runner.temp }}/scan/
          if-no-files-found: warn
          retention-days: 14
      - name: Say that reports were not kept
        if: ${{ always() && vars.ZAZZLES_PRIVATE_ARTIFACTS != 'true' }}
        run: echo "::notice::Reports were not kept. Add a step that copies them to private storage."
```

- The scan runs even when Audit fails the job, and the reports are kept even when the scan stops.
- Audit needs your project's package-manager tools. The runner has Node.js and npm. For pnpm,
  Python or Composer, add their setup before Audit. [Audit in GitHub Actions](audit/install-tools.md#github-actions)
- To see what changed in your dependencies since the last run, compare two kept Audit folders:
  `audit compare --before <previous run>/audit --after <this run>/audit`.
  [Compare two saved audits](audit/query.md#compare-two-saved-audits)

## Example: GitHub Actions on pull requests

Save it as a second file, for example `.github/workflows/security-pr.yml`. It differs from the
schedule in the trigger, the concurrency (one run per pull request; a new push cancels the older
run), the Scan condition and one step that says when the scan was skipped. To run only Audit on
pull requests, delete the three Scan steps.

```yaml
name: security-pull-request
on:
  pull_request:
concurrency:
  group: security-pr-${{ github.ref }}
  cancel-in-progress: true
permissions:
  contents: read
jobs:
  audit-and-scan:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
        with:
          path: app
          fetch-depth: 0
          persist-credentials: false
      - name: Require a pinned Zazzles commit
        env:
          ZAZZLES_REF: ${{ vars.ZAZZLES_REF }}
        run: echo "$ZAZZLES_REF" | grep -Eqx '[0-9a-f]{40}'
      - uses: actions/checkout@v7
        with:
          repository: zazzcode/zazzles
          ref: ${{ vars.ZAZZLES_REF }}
          path: zazzles
          persist-credentials: false
      - uses: actions/setup-go@v7
        with:
          go-version-file: zazzles/go.mod
          cache-dependency-path: zazzles/go.sum
      - name: Build tools
        id: build
        working-directory: zazzles
        run: |
          go build -o "$RUNNER_TEMP/bin/scan" ./scan/cmd/scan
          CGO_ENABLED=0 go build -o "$RUNNER_TEMP/bin/audit" ./audit/cmd/audit
      - name: Audit
        run: |
          status=0
          "$RUNNER_TEMP/bin/audit" run --target app --out "$RUNNER_TEMP/audit" --no-input --fail-on high \
            > "$RUNNER_TEMP/audit.stdout" 2> "$RUNNER_TEMP/audit.stderr" || status=$?
          grep -E '^(audit|digest): |^[^ ].* \([a-z]+\): ' "$RUNNER_TEMP/audit.stderr" >&2 || true
          exit "$status"
      - name: Scan
        id: scan
        if: ${{ !cancelled() && steps.build.outcome == 'success' && github.event.pull_request.head.repo.full_name == github.repository && github.actor != 'dependabot[bot]' }}
        env:
          GEMINI_API_KEY: ${{ secrets.GEMINI_API_KEY }}
        run: |
          "$RUNNER_TEMP/bin/scan" --analyze --judge gemini --run-manifest \
            --repository-id "$GITHUB_REPOSITORY" --output-dir "$RUNNER_TEMP/scan" app
      - name: Say that Code Scan was skipped
        if: ${{ !cancelled() && steps.scan.outcome == 'skipped' }}
        run: echo "::warning::Code Scan did not run. Forks and Dependabot get no provider key, or the build failed. If you run the scheduled workflow, it covers this code after the merge."
      - name: Check that Code Scan covered the application
        if: ${{ !cancelled() && steps.scan.outcome != 'skipped' }}
        run: |
          run=$(ls -d "$RUNNER_TEMP"/scan/*/run-*/ 2>/dev/null | tail -n 1) || true
          [ -n "$run" ] || { echo "::error::Code Scan wrote no run folder. The Scan step log says why."; exit 1; }
          state=$(jq -r 'if (.scope.applied.selected_entries | length) == 0 then "no-entry" else
              .judgment.uses | (map(select(.outcome == "completed" or .outcome == "reused")) | length) as $judged
              | (map(select((.outcome == "completed" or .outcome == "reused" or .outcome == "skipped"
                  and (.reason | IN("evidence_gate", "family_filter", "observation_only"))) | not)) | length) as $open
              | if $open == 0 then (if $judged > 0 then "complete" else "nothing" end)
                elif $judged == 0 then "none" else "partial" end end' "${run}scan-run.json") || state=unreadable
          case $state in
            complete) ;;
            partial) echo "::warning::Some Code Scan assessments are incomplete. findings.html gives each reason." ;;
            nothing) echo "::notice::Code Scan found nothing that needed a judgment. Check that findings.html lists your routes." ;;
            no-entry) echo "::error::Code Scan found no entry to scan. Check the path and the supported languages."; exit 1 ;;
            none) echo "::error::Code Scan judged nothing. findings.html gives each reason."; exit 1 ;;
            *) echo "::error::Code Scan wrote no readable run manifest."; exit 1 ;;
          esac
      # Nothing checks that the repository is private. Set ZAZZLES_PRIVATE_ARTIFACTS only in a private repository.
      - name: Keep reports (private repositories only)
        if: ${{ always() && vars.ZAZZLES_PRIVATE_ARTIFACTS == 'true' }}
        uses: actions/upload-artifact@v7
        with:
          name: security-${{ github.run_id }}-${{ github.run_attempt }}
          path: |
            ${{ runner.temp }}/audit/
            ${{ runner.temp }}/audit.stdout
            ${{ runner.temp }}/audit.stderr
            ${{ runner.temp }}/scan/
          if-no-files-found: warn
          retention-days: 14
      - name: Say that reports were not kept
        if: ${{ always() && vars.ZAZZLES_PRIVATE_ARTIFACTS != 'true' }}
        run: echo "::notice::Reports were not kept. Add a step that copies them to private storage."
```

## Example: cron on your own host

On a host you control the reports never leave your storage. Pick your own time and interval;
`flock` keeps two runs from overlapping.

```sh
# m h dom mon dow  command
17 3 * * 1  flock -n /var/lock/app-security.lock /opt/app-security/run.sh
```

`run.sh` updates a clone of the default branch, writes each run to a new dated folder that only its
owner can read, compares Audit with the previous run, gives the provider key to the scan command
only, and keeps both exit codes. Replace the `secret-tool` line with your host's credential store
if it has another.

```sh
#!/bin/sh
# Audit and a judged Code Scan of the default branch, each run in a new private folder.
set -u
umask 077
APP=${APP:-/opt/app-security/app}          # a full clone used only by this job
BIN=${BIN:-/opt/app-security/bin}          # audit and scan built from a pinned Zazzles commit
REPORTS=${REPORTS:-/var/lib/app-security}
prev=$(ls -d "$REPORTS"/2*/audit/ 2>/dev/null | tail -n 1)
OUT=$REPORTS/$(date -u +%Y%m%dT%H%M%SZ)
mkdir -p "$OUT" && git -C "$APP" fetch --quiet origin &&
  git -C "$APP" checkout --quiet --force --detach origin/HEAD ||
  { echo "app-security: could not update $APP" >&2; exit 1; }
"$BIN/audit" run --target "$APP" --out "$OUT/audit" --no-input --fail-on high \
  > "$OUT/audit.stdout" 2> "$OUT/audit.stderr"
audit_exit=$?
[ -z "$prev" ] || "$BIN/audit" compare --before "$prev" --after "$OUT/audit" --format jsonl \
  > "$OUT/audit-compare.jsonl" 2> "$OUT/audit-compare.stderr" ||
  echo "app-security: audit compare failed; see $OUT/audit-compare.stderr" >&2
key=$(secret-tool lookup service zazzles provider gemini) ||
  echo "app-security: no provider key in the credential store" >&2
GEMINI_API_KEY=$key "$BIN/scan" --analyze --judge gemini --run-manifest --repository-id app \
  --output-dir "$OUT/scan" "$APP" > "$OUT/scan.stdout" 2> "$OUT/scan.stderr"
scan_exit=$?
m=$(ls "$OUT"/scan/*/run-*/scan-run.json 2>/dev/null | tail -n 1)
state=$(jq -r 'if (.scope.applied.selected_entries | length) == 0 then "no-entry" else
    .judgment.uses | (map(select(.outcome == "completed" or .outcome == "reused")) | length) as $judged
    | (map(select((.outcome == "completed" or .outcome == "reused" or .outcome == "skipped"
        and (.reason | IN("evidence_gate", "family_filter", "observation_only"))) | not)) | length) as $open
    | if $open == 0 then (if $judged > 0 then "complete" else "nothing" end)
      elif $judged == 0 then "none" else "partial" end end' "$m" 2>/dev/null) || state=unreadable
if [ "$scan_exit" -eq 0 ]; then
  case $state in
    complete) ;;
    partial) echo "app-security: some scan assessments are incomplete; see $OUT" >&2 ;;
    nothing) echo "app-security: the scan found nothing that needed a judgment; see $OUT" >&2 ;;
    *) scan_exit=4 ;;
  esac
fi
printf 'audit %s\nscan %s\n' "$audit_exit" "$scan_exit" > "$OUT/exit-codes"
[ "$audit_exit" -eq 0 ] && [ "$scan_exit" -eq 0 ] && exit 0
echo "app-security: audit exit $audit_exit, scan exit $scan_exit; see $OUT" >&2
exit 1
```

- Scan exit 4 is set by the script, not by the scanner: the scan finished but covered nothing. It
  wrote no run manifest, found no entry, or completed no assessment. Other codes are the tools' own.
- If the script says some assessments are incomplete, `findings.html` gives each reason. If it says
  the scan found nothing that needed a judgment, check that `findings.html` lists your routes.
- The script prints nothing when both tools succeed and the scan judged what it found. Otherwise
  it prints the lines above or its exit summary, which cron mails to the job's owner.
- The key is a shell variable, not exported; only the scan command receives it. Without a key the
  scan exits 1 and the script still records both exit codes.
- Make the clone with `git clone` (not shallow, not a worktree) and use it for nothing else: the
  script resets it to the default branch.
- Build `audit` and `scan` from a Zazzles commit you trust:
  [build the scanner](scan/getting-started.md#compile), [build Audit](audit/install-tools.md).

## What the tools cannot do today

- Code Scan has no gate and no Markdown summary like Audit's `summary.md`.
- Zazzles has no built-in scheduler and no agent runner. Nothing maps a finding to an existing draft.
- Routes the scanner does not register, such as queue consumers and scheduled jobs, are not scanned.

## For remediation leads

### Use a CI scan for remediation

A scheduled scan is a report for people. The remediation tools accept a saved scan as their
starting evidence only if it ran in a full clone at the recorded commit (not shallow, not a
worktree, not a clone that borrows objects from another) and a separate record of the job exists.
No Zazzles command writes that record today. Otherwise the person leading remediation runs a new
full scan. [Use a retained run](agent/code-scan-evidence.md#bind-a-retained-run)

### Compare scans over time

Two CI runs can be compared only by their totals (findings by status, route and kind) and by
reading the reports. Matching each finding between runs (`remediate scan-compare`) needs two bound
runs, and no command writes the record binding needs today. Even bound, a repaired JavaScript or
TypeScript handler appears as missing in one run and new in the other; behavior tests, not the
comparison, show whether a repair works. After a scanner upgrade, scan the old commit again with
the new version before comparing totals.

[Compare two saved runs](agent/code-scan-evidence.md#compare-two-saved-runs)
