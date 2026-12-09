# Phase <nn>: <name>

## Goal

<One sentence: what is true after this phase.>

## Depends on

<Phase numbers, or None.>

## Audit rows and copies

| Row or group | Copies | Class | Cleared here or open |
| --- | ---: | --- | --- |
| <digest row id> | <n> | <class> | <cleared or open> |

## Steps

### Step 1: <name>

Working directory: `<path>`

```text
<exact command, or file with its before and after text>
```

Expected result: <one line>
Evidence: <digest row or record field, or planner check with link to saved output>

## Verify

Dry run: <passed with a link to the saved output, or Not verified: reason>

| Check | Command | Expected result |
| --- | --- | --- |
| <name> | `<command>` | <result> |

Audit result after this phase: rows cleared <row numbers>; copies open <n>.

## If a step fails

<What to do for each step that can fail, or Stop and report.>

## Undo

<Exact commands that return the checkout to the previous commit.>

## Checkpoint

Branch: `<branch>`. Commit message: <message>.
The pull request or saved checkpoint description states: <what>.
