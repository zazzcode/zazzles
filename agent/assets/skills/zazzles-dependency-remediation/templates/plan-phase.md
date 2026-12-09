# Phase <nn>: <name>

## Goal

<One sentence: what is true after this phase.>

## Depends on

<Phase numbers it needs to work, or None. A named pending step lists its owner and the evidence it produces.>

## Audit rows and copies

| Row or group | Copies | Class | Cleared here or open |
| --- | ---: | --- | --- |
| <digest row id> | <n> | <class> | <cleared or open> |

## Steps

### Step 1: Check the preconditions

Working directory: `<path>`

```text
<read-only commands: branch, clean tree, previous phase's commit, tools>
```

Expected result: <the output of each command, copied>. Expected results assume phases <list> applied.

### Step 2: <what the step does>

Working directory: `<path>`

```text
<exact command, or file with its before and after text>
```

Expected result: <what the command prints, or its exit status>
Evidence: <digest row or record field, or planner check with link to saved output>

The last step commits the phase's files.

## Verify

Dry run: <passed with a link to the saved output, or Not verified: reason>

| Check | Command | Expected result |
| --- | --- | --- |
| <name> | `<command>` | <output, or the saved output file plus the deciding line> |
| Audit of this commit | `<audit command>` | <equals the saved per-phase digest> |

Audit result after this phase: rows cleared <row numbers>; copies open <n>.

## If a step fails

<Per step: whether the checkout has changed by then, and what to do. Step 1 changes nothing: stop and report, never Undo. Verify fails: Undo, then stop and report.>

## Undo

<Check the tree's changes are the phase's own, then the commands that return the branch to its previous commit and remove the tag; expected result: the previous commit.>

## Checkpoint

Tag: `<tag>`. Pull request branch `<branch>`, base `<base>`; expectations: <serial, or the alone-run folder>. The saved description states: <what>; when granted, push and draft pull request.
