# Agent execution discipline

This is a working guide. The [agent execution standard](../standards/agent-execution.md)
holds the rules. Older contracts link to the sections below.

## First-Read Rule

Start at [AGENTS.md](../../AGENTS.md#start-here). On resume, open the assigned contract,
the latest run log entry and the relevant [issue checkpoints](../standards/bug-fixes.md#issue-checkpoints).

## Worktree Discipline

Run the [checkout checks](worktree-setup.md#start-or-resume-in-an-existing-worktree).
Compare the output with the [assignment](../standards/agent-execution.md#worktree-location).

## Scope Discipline

Inspect the working tree and the committed changes. For a dependent PR substitute the
pinned parent for `origin/stage`.

```bash
git status --short --branch
git diff --stat
git diff --cached --stat
git diff --stat origin/stage...HEAD
```

Compare changed paths with the contract before applying
[scope and concurrency rules](../standards/agent-execution.md#scope-and-concurrent-work).

## Integration Branch Health

For a failure in an untouched file, compare shared dependencies and the same check on the
pinned base where practical. Record the evidence under
[verification](../standards/agent-execution.md#verification).

## Concurrent Human Work

For an unexpected edit use the [concurrent work rules](../standards/agent-execution.md#scope-and-concurrent-work).
For separate assignments see [delegation](../standards/agent-execution.md#delegated-agents).

## Command Shape Discipline

See the [terminal commands](terminal-cheat-sheet.md#index) and
[contributor checks](../../docs/contributing.md#verification) for the common commands.

## Execution Records

Use the [record rules](../standards/agent-execution.md#execution-records).
A useful handoff entry might read as follows.

```text
Branch and last verified commit
Decision or change since the previous entry
Standards and acceptance criteria checked
Command, result, evidence location and remaining risk
Next check and any decision needed
```

## Verification Discipline

Pair each criterion with [evidence](../standards/testing.md#9-evidence-expected-on-a-pr).
See [verification](../standards/agent-execution.md#verification) for failures and missing checks.

## Halt Conditions

Use the [stop conditions](../standards/agent-execution.md#halt-conditions). Report what
stopped, what remains safe to do and the smallest decision needed to resume.

## Database and Environment Safety

Check [shared state](../standards/agent-execution.md#halt-conditions) before recovery and
[live permissions](../standards/agent-execution.md#credentials-and-live-model-calls) before
provider work.

## Documentation Discipline

See [writing conventions](../standards/docs-hygiene.md) and
[reference structure](../standards/docs-hygiene-reference-structure.md).

## PR and Merge Boundaries

See [drafts and human merge](../standards/pr-process.md#draft-first-human-merge)
and [review passes](../standards/pr-process.md#review-passes-run-in-series).

## Durable Knowledge Promotion

Follow the [documentation map](zazzles-agent-orientation.md#documentation-map)
and [record rules](../standards/agent-execution.md#execution-records).
