# 10 — Evidence for each path through a choice statement

Branch `scan-choice-evidence`, base `scan-fixed-choices`. Wave 3, last. Second part of Zazzles issue 168.
Parent: [plan](README.md) · [shared contract](contract.md)

Shorter: it depends on [05](05-branch-paths.md) and [11](11-fixed-choices.md), and it changes requests that are judged today. It improves the evidence for review and repair. It finds nothing new.

## 1. Capability

A record inside or after a choice statement says which arm it belongs to, which request field selected the arm, and which checks hold on that path. A repair of one arm leaves the others reviewable.

## 2. Behavior

1. Each arm gets one piece of path evidence: the subject, the label as written and its type. `"1"` and `1` are different labels. The default says which labels it excludes.
2. The evidence kind is the one that arms of `if` use (`langjs/conditional_flow.go:17-28`, Python `branch_precondition`, PHP `dispatch_condition`). A condition stays on its arm. After the statement it survives only when every continuing arm has it.
3. The **selector** is named apart from the **data**: the dependencies of the subject are saved as `selected_by` on the path evidence and never as sources of the operand.
4. Equal states join, so that one operation after the statement stays one record. No record for each possible input value.
5. At most 64 arms carry their own evidence; then one item says that more arms exist.
6. The meaning is the same for JavaScript, Python and PHP. Labels that are no literals are shown as source and called unresolved.

## 3. Acceptance

The criteria of issue 168 are the acceptance list, each with a row in the pull request. In addition:

| AC | Criterion |
| --- | --- |
| AC-1 | The same fixtures in JavaScript, TypeScript, Python and PHP, with the roles of selector and data swapped |
| AC-2 | Saved JSON, model evidence, HTML and SARIF checked with offline fixtures; both readers accept old and new reports |
| AC-3 | Finding IDs of unaffected records do not change |
| AC-4 | Request size of touched records at most 5% over base |

## 4. Measurement

All judged records with changed requests, before and after, and the neutral control on 30. At most 150 requests. Standard pass rule. If it fails, the evidence is saved and shown and not sent.

## 5. What stays specific, and why

Nothing.

## 6. Out of scope

Enumerating payloads; naming the arm for a value that the scanner cannot read.

## 7. Change log

- 2026-12-15 · Drafted. About 20 counted files.
