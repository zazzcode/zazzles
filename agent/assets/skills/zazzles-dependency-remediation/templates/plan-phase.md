# Phase <nn>: <name>

## Goal

<One sentence: what is true after this phase.>

## Depends on

<Phase numbers it needs to work, or None. A named pending step lists its owner and the evidence it produces.>

## Audit rows and copies

| Row or group | Copies | Class | Cleared here or open |
| --- | ---: | --- | --- |
| <digest row id> | <n> | <class> | <cleared or open> |

## Code weaknesses in touched code

<`none`, or one row for each known code weakness in a statement this phase rewrites (`guides/phase-writing.md`).>

| Location | Weakness | Known from | Fix size | Disposition |
| --- | --- | --- | --- | --- |
| <file and the statement, quoted> | <weakness> | <alert (rule name), target or reading> | <lines, files> | <defer to code scan, or fix in this phase> |

## Steps

### Step 1: Check the preconditions

Working directory: `<path>`

```text
<`date -u +%Y-%m-%dT%H:%M:%SZ > <start.txt>` (the last step writes end.txt), then read-only commands: branch, clean tree, previous phase's commit, tools>
```

Expected result: <the output of each command, copied>. Expected results assume phases <list> applied.
Deciding line: `<the output line that decides the step, the same for every accepted tool version>`.

### Step 2: <what the step does>

Working directory: `<path>`

```text
<exact command, or file with its before and after text>
```

Expected result: <what the command prints, or its exit status>. After a command that resolves dependencies, print the lockfile hash and compare it with the dry run's (lockfile hash line).
Evidence: <digest row or record field, or planner check with link to saved output>

The last step commits the phase's files, or says "No commit: this phase changes no tracked file".

## Verify

Dry run: <passed with a link to the saved output, or Not verified: reason>

| Check | Command | Expected result |
| --- | --- | --- |
| <name> | `<command>` | <output, or the saved output file plus the deciding line> |
| Effect check | `audit compare --before BEFORE --after AFTER --gate --objective OBJECTIVE --format summary` | <exit 0 passes the resolved lockfile gate; exit 4 holds and saves the comparison, omit the objective only for a stated no-clear change> |
| Audit of this commit | `<compare command>` | <copy count, copy set matches, recommendation drift line; the saved copies.txt> |

Audit result after this phase: <comparison_id, status, verdict, cleared/remaining/new by precision, weaker basis and any hold IDs>.

## If a step fails

<Per step: whether the checkout has changed by then, and what to do. Step 1 changes nothing: stop and report, never Undo. Verify fails: Undo, then stop and report.>

## Undo

<Check the tree's changes are the phase's own, then the commands that return the branch to its previous commit and remove the tag and the pull request branch (children first); expected result: the previous commit.>

## Checkpoint

Tag: `<tag>`. Pull request branch `<branch>`, base `<base>`. After the serial commit, Verify and tag, cut the pull request branch `<branch>` (parallel from the base, stacked from its parent's branch), apply the phase's steps there, verify with that branch's expectations (<alone or stacked folder, or serial>), and return to the serial run branch with the installed dependencies restored. The saved description states: <what>. Pull request body `.zazzles/runs/<run-id>/checkpoints/<nn>-<slug>.pr.md`, ending with `attribution line of the executing session, if required`, scrub check `<grep -n -E command>` run after it, expected no match; when granted, push and draft pull request.

End state: <branch> with a clean tree: `<command>` prints <expected>.
