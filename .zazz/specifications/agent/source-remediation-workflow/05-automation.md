# 05 — Automation, and comparing scans over time

Parent: [Source remediation workflow](README.md). Content of `docs/automation.md`. Sections 1 to 10 describe only
today's tools and form slice 1, which may ship before the design test. That part stands alone: it links no unbuilt page,
names no review log and carries its own cost figures. Section 13 belongs to slice 1 too. Section 11 ships in slice 4. Facts below were checked in code on
`scan-strategy-index` (`5966f695`); each cites its source. Slice 1 rechecked them on `stage` (`6b8e4726`) on 2026-12-15,
after the judge limit was removed ([no hard caps](../../scan/no-judge-cap.md)).

## 1. Pages it links, never repeats

Flags and exit codes stay in `docs/scan/ci.md`, `docs/scan/running-scans.md`, `docs/scan/decision-models.md`,
`docs/audit/README.md#ci-and-exit-codes` and `docs/agent/code-scan-evidence.md#exit-status-and-limits`. The page holds
policy, the combined examples, and the limits of unattended work.

## 2. Three tools, separately and together

| Tool | Makes model calls | Typical trigger | Gate today |
| --- | --- | --- | --- |
| Audit (`audit run`) | No. Advisory sources may need their own keys (NVD) | Pull request, schedule | `--fail-on LEVEL` exits 1 when an advisory meets it |
| Code Scan (`scan --analyze`) | With `--judge`; none without it | Schedule; pull requests from the same repository | None. Exit codes say whether the run completed, not what it found (`docs/scan/ci.md`) |
| Remediation (`remediate` and a coding-agent host) | The host's model, and the scans it starts | On demand | Draft review by people; never a merge |

Together: Audit first; with dependency work, the source scan runs on the integrated commit.

## 3. Exit codes, verified

| Command | 0 | 1 | 2 | 3 |
| --- | --- | --- | --- | --- |
| `scan` | Run completed, also with incomplete assessments (`scan: warning:` on stderr) | Judge stopped for an account failure or an outage, after writing the bundle; or another runtime error, possibly without a bundle | Invalid flags | — |
| `audit` | Completed, no threshold met | An advisory met `--fail-on` | Invalid command or arguments | Coverage incomplete or an operation failed; wins over 1 |
| `remediate scan-*` | Result without holds | Invalid request or limit, empty stdout | Result with holds or remaining work | — |

Sources: `scan/cli/main.go` (`exitOK`, `exitError`, `exitUsage`), `docs/scan/decision-models.md#judged-scan-reliability`;
`audit/cli/main.go` (`exitUsage`, `exitNotClean`) and `docs/audit/README.md`; `agent/cli/cli.go` (`runScanEvidence`) and
`docs/agent/code-scan-evidence.md#exit-status-and-limits`.

## 4. Privacy first

- Code Scan reports contain source excerpts. `--trace-dir` traces contain the exact source sent to the provider. Audit
  reports and `summary.md` name the project's vulnerable packages, and Audit's threshold lines on stderr name them too.
- **In a public repository** workflow logs, job summaries and artifacts are readable by others. There: no Scan or Audit
  report as an artifact, no `summary.md` in a job summary or comment, Audit's stderr to a file that is not uploaded.
  Keep reports in private storage, run in a private repository that mirrors the code, or run on a private host.
- **In a private repository** artifacts with short retention are acceptable; access follows the repository's.
- The examples of section 10 upload nothing unless the repository variable `ZAZZLES_PRIVATE_ARTIFACTS` is `true`, so
  they are safe as they stand when copied into a public repository.

## 5. Secrets

- The provider key in the CI secret store, set only in the environment of the scan command: `OPENAI_API_KEY`,
  `GEMINI_API_KEY`, or `TYPESAFE_API_KEY` for `jev` (`scan/cli/judge_config.go`). Never in a file, an argument, a log or
  a coding-agent session.
- Only the selected provider's key is given to the job.
- No automatic fallback to another provider: a stopped scan stays stopped.

## 6. Pull requests

- **Audit** with `--no-input --fail-on high` (the team's level) and `--scope prod` when only production gates.
- **Code Scan** judged only for pull requests from branches of the same repository, and not for Dependabot pull
  requests, which get no repository secrets. Forks get no secrets on `pull_request`, and `pull_request_target` would run
  untrusted code with them. For forks, an unjudged scan leaves every assessment unrun: evidence, not a result.
- One run per ref at a time: a concurrency group keyed on the ref, cancelling the older run.
- **A change check** against the last reviewed base with `remediate scan-verify` exists
  (`docs/scan/ci.md#retain-inputs-for-change-verification`). It needs retained job records and a full clone (section 9),
  so the page does not show it and leaves it to `docs/scan/ci.md`.

## 7. Scheduled full runs

- Audit and a judged full scan on the default branch's head, `--run-manifest` and `--repository-id`.
- A stopped scan still writes what it judged; the report step runs with `if: always()`.
- One scheduled run per repository at a time (`cancel-in-progress: false`), so two runs never spend twice.
- Keep reports for longer than the schedule interval, in private storage, so the next run has something to compare with.

## 8. Cost

- Requests of one full judged scan, build `38642830`, `gpt-6-luna`, 2026-12-15, from each run's judgment line
  (`transport_attempts`): 168 for a JavaScript (Next.js) application, 254 for a PHP application, 61 for a Python (Flask)
  application, 18 for a JavaScript (Express) application. Cost depends on the application.
- Scans run without a request limit, in CI, on a schedule and in remediation (owner direction, 2026-12-15). Since the
  same day the scanner ignores `JUDGE_LIMIT`, and `--judge-limit` is a hidden test and debugging parameter that only the
  contributor guide documents ([no hard caps](../../scan/no-judge-cap.md)). The examples do not use it and no page
  names it.
- `--judge-rpm`, `--judge-tpm`, `--judge-concurrency` pace requests and change wall clock, not cost.
- The scanner has no money budget. Spending limits are set in the provider account (`docs/scan/decision-models.md`).

## 9. Scans in CI and binding

A scheduled CI scan is a report for people. `remediate` binds a capture only in a self-contained full clone at the
recorded commit, never in a shallow clone, a linked worktree or a clone with object alternates
(`agent/internal/codescan/git.go`), and only with an independent job record, which no installed command writes. The
default `actions/checkout` is shallow. A CI scan meant for binding needs `fetch-depth: 0` and a job record written by the
team's own step; otherwise the remediation lead runs its own full scan.

## 10. Examples

GitHub Actions, scheduled, in the application's repository. `ZAZZLES_REF` must be set to a Zazzles release tag or commit
the team trusts; the build step fails when it is empty.

The sketches below were the starting point. The reviewed examples in `docs/automation.md` supersede them: `ZAZZLES_REF`
must be a full 40-character commit ID, a step checks that the scan covered the application, Audit keeps its exit code
while printing only its status lines, and the pull-request workflow is shown in full.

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
      - uses: actions/checkout@v4
        with:
          path: app
          fetch-depth: 0
          persist-credentials: false
      - name: Require a pinned Zazzles
        run: test -n "${{ vars.ZAZZLES_REF }}"
      - uses: actions/checkout@v4
        with:
          repository: zazzcode/zazzles
          ref: ${{ vars.ZAZZLES_REF }}
          path: zazzles
          persist-credentials: false
      - uses: actions/setup-go@v5
        with:
          go-version-file: zazzles/go.mod
      - name: Build tools
        id: build
        working-directory: zazzles
        run: |
          go build -o "$RUNNER_TEMP/bin/scan" ./scan/cmd/scan
          CGO_ENABLED=0 go build -o "$RUNNER_TEMP/bin/audit" ./audit/cmd/audit
      - name: Audit
        run: |
          "$RUNNER_TEMP/bin/audit" run --target app --out "$RUNNER_TEMP/audit" --no-input --fail-on high \
            > "$RUNNER_TEMP/audit.stdout" 2> "$RUNNER_TEMP/audit.stderr"
      - name: Scan
        if: ${{ !cancelled() && steps.build.outcome == 'success' }}
        env:
          OPENAI_API_KEY: ${{ secrets.OPENAI_API_KEY }}
        run: |
          "$RUNNER_TEMP/bin/scan" --analyze --judge openai --run-manifest \
            --repository-id "${{ github.repository }}" --output-dir "$RUNNER_TEMP/scan" app
      # Nothing checks that the repository is private. Set ZAZZLES_PRIVATE_ARTIFACTS only in a private repository.
      - name: Keep reports (private repositories only)
        if: always() && vars.ZAZZLES_PRIVATE_ARTIFACTS == 'true'
        uses: actions/upload-artifact@v7
        with:
          name: security-${{ github.run_id }}-${{ github.run_attempt }}
          path: |
            ${{ runner.temp }}/audit/
            ${{ runner.temp }}/audit.stdout
            ${{ runner.temp }}/audit.stderr
            ${{ runner.temp }}/scan/
          retention-days: 14
```

The page notes: the scan judges every finding that needs it and sets no request limit; Audit needs the package-manager tools of the project (`docs/audit/install-tools.md`); in a
public repository the reports must go to private storage by a step the team writes; retention covers at least one schedule
interval.

The pull-request variant changes the trigger, the concurrency and the scan step's condition; the other steps stay:

```yaml
on:
  pull_request:
concurrency:
  group: security-pr-${{ github.ref }}
  cancel-in-progress: true
# in the Scan step:
        if: ${{ !cancelled() && steps.build.outcome == 'success' && github.event.pull_request.head.repo.full_name == github.repository && github.actor != 'dependabot[bot]' }}
```

A neutral cron example, for any host:

```sh
# m h dom mon dow  command
17 3 * * 1  flock -n /var/lock/app-security.lock /opt/app-security/run.sh
```

`run.sh` updates a full clone of the default branch, writes each run to a new dated private directory, reads the provider
key from the host's secret store into the environment of the scan command only, and keeps the exit codes of both tools.
The page shows it in about fifteen lines.

## 11. Remediation on a schedule (slice 4)

| A schedule may do alone | Needs a person |
| --- | --- |
| Run Audit and a judged scan and keep the reports privately | Merge, mark a draft ready, close a draft |
| Run `review report` and keep `REPORT.md` with the log | Answer a question in the review log |
| Open or update an issue with totals, by a step the team writes, in a private repository | Change the team settings or scope |
| Start an unattended run in a coding-agent host when `Unattended runs` is `on` and spec 04 is installed; it restores the log before and saves it after | Approve a new dependency, a new global control or a contract change |
| Open draft pull requests from that run | Start a provider other than the configured one |

**What cannot run unattended today, and why.** Zazzles ships no agent runner. Spec 04 (attempt limit and review log) is
not built; without it an unattended agent can circle on safe code, which the pilot showed. Nothing maps a finding to an
existing draft. No installed command writes the job record that binding needs. The README's statement that built-in
scheduling and automatic draft refresh are future work stays true.

**Avoiding duplicate drafts** with today's tools: one branch per entry, named from the entry's kind, method and path, and
a check on the host for an open draft on that branch before starting.

**When a run fails**: a judged scan exit 1 ends the run after saving reports; the next scheduled run starts again with no
other provider. An agent host that stops leaves open attempts; the next lead confirms it has stopped and ends them as
failed (02 §10).

The flow page links this section; it links the flow page for the loop.

## 12. Missing abilities (separate work)

None blocks this series. Each would be its own issue of type Feature.

1. A Code Scan gate, for example a flag that exits nonzero when a confirmed finding is present.
2. A Markdown summary of a scan for private job summaries, as Audit's `summary.md`.
3. A job-record writer, so that a scan in CI or by the lead can be bound without hand-written records.
4. A guard against duplicate drafts: a command that maps an entry to an existing branch or draft.
5. An agent runner or a documented integration for one agent host, for unattended remediation.
6. Entries the scanner does not register: queue consumers, scheduled jobs.
7. Comparison identity for repaired JavaScript and TypeScript handlers (section 13; draft issue kept with the private
   run record).
8. Usage reporting for the agent's own work.

## 13. Comparing scans over time

**What `scan-compare` relates today.** A claim matches only between two bound runs of the same scanner build and the same
settings, when its Finding ID and Use ID survive and its cited files are unchanged; it is then `matched`. Other claims
relate by typed and weak rules (`docs/agent/code-scan-evidence.md#compare-two-saved-runs`). Finding IDs change when a
cited file changes, and work IDs change with every scanner build.

**After a scanner upgrade**, rescan the old commit with the new build first and compare against that, not against the
old build's report.

**What it cannot relate.** The scanner saves no name for a JavaScript callable, so a repaired JavaScript or TypeScript
operation never relates to its original: it ends `ambiguous`, or `missing` plus `new`. In the second pilot run 242 of 435
rows matched because their code was unchanged, 14 were ambiguous, and 179 were reported missing beside 173 new; no
repaired operation was related. Python relates such a repair as `moved`. PHP was not measured.

**What the docs may promise.**

- A full rescan lists every current finding with its status; totals by status, entry and kind can be compared between
  two runs.
- For unchanged code scanned by the same build and settings, a finding present in both runs is matched.
- The docs must not promise a reliable list of findings that are new since the last scan for JavaScript or TypeScript
  code that changed. They say that a repaired handler appears as missing and new, and that verification relies on
  behavior tests, not on the comparison.

**Is fixing it a prerequisite?** Not for remediation: verification is by behavior tests. It is a prerequisite for any
page that offers a "new since last week" list.
