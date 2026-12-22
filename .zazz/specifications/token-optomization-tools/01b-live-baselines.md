# 01B · A six-task GPT Sol baseline

**Branch** `token-tools-smoke` on `token-tools-baseline` ([PR #432](https://github.com/zazzcode/zazzles/pull/432),
pending integration). Collect an initial reference point before changing Go navigation. The
owner selected Codex CLI with `gpt-6.2-sol` at medium effort to conserve Claude and Antigravity
quota. This is a single observation per task. It cannot establish variance or savings.

Read [the offline contract](01-baseline.md), [shared checks](README.md#verification-and-handoff)
and [the usage protocol](../../proposals/agent-context-tools.md#collect-usage-without-keeping-conversations).
No client configuration, application code, gopls, QMD, skill or startup changes.

## Execution sequence

1. Pin the same clean revision, worktree, Codex CLI version, explicit model, effort, tool
   permissions and answer format for all six tasks. Confirm the local checkout with `doctor`.
   Use a fresh, ephemeral, read-only session each time. No resume, delegation, external
   retrieval, fallback models or hidden retries by the runner. Never feed the evaluator key
   to a client. Exclude proposals, tests of this helper, evaluation material and local logs
   from search. Only inspect tracked task sources and required instructions.
2. Use the [six fixed questions](../../proposals/agent-context-tools.md#controlled-comparison)
   with the private grading key in the ignored worktree log. G1 covers the two command entry
   points, G2 the verifier references, M1 saved audit replay, M2 answer meanings, X1 function
   metadata and X2 incompatible headers. Request concise path and line citations.
3. Start with G1. Check the client exit, single terminal record, normalized counts, citations
   and unchanged checkout before continuing. If this run is valid, retain it as the first
   baseline observation to avoid an extra call. Otherwise stop and diagnose. Never retry a
   billable attempt automatically. Run each remaining task at most once with identical settings.
4. Add offline `collect` to the existing CLI. It accepts one Codex JSONL stream and explicit
   task, revision, client version, model, effort, elapsed milliseconds, client exit status and
   reviewer grade. Use the existing usage parser. Never launch an agent or write a transcript
   from this command. Keep the answer in memory only as long as needed for grading.
5. Export one versioned record per attempt with a unique ID, task, condition A, fixed settings,
   grade, timing and normalized counters. Record unsuccessful producers without invented usage.
   A wrong answer retains its actual token cost. Keep only aggregate measurements and private
   structured records outside the tracked tree. Do not emit prompts, client IDs, file paths,
   credentials, arbitrary labels or raw error messages.

## Verification

- Run the shared Go gates and scoped Markdown checks. Exercise all task IDs, a correct and
  incorrect grade, nonzero producer status, unknown tasks, malformed metadata, wrong model
  or effort, invalid counters, truncated and multiple turns and sensitive free text. Ensure
  existing doctor, Claude and Codex usage behavior remains unchanged.
- Reconcile each successful turn against the original terminal counters before discarding the
  stream. Count cache reads once and report input excluding reads separately. Check the
  cited locations against the source revision. Report every failure and incomplete task.
- Record local revision, model, effort, client version, elapsed time, input, cache reads,
  non-read input, output and answer grade. Report per-task values and totals. Keep the same
  source and prompts for a later B comparison and avoid claiming savings now.
- If scope changes, usage cannot be verified or a task fails to launch, record the blocker.
  Do not use another client or run the 54-session matrix. Phase 02 remains a separate decision.

## Implementation prompt

Build the offline collector with red and green fixtures, pin a clean revision, and perform
the six bounded GPT Sol tasks. Stop before changing navigation. To roll back, discontinue the
collector and preserve the previous usage decoder.

## Decision history

2026-12-21 · Owner narrowed the three-client smoke plan to GPT Sol only, then selected
medium effort for wider coverage. Use all six questions once instead of repeated trials.
