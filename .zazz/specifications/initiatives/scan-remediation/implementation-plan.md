# Code Scan remediation: implementation plan

[Initiative](index.md) · [Proposal](../../../proposals/code-scan-remediation-plan.md) · [Mockups](mockups/README.md)

[Why](#why) · [Shared rules](#shared-rules) · [Files](#the-files) · [Where the code goes](#where-the-code-goes) · [Slices](#the-slices) · [Five questions](#the-five-questions) · [Proof](#proof-of-the-whole) · [Open](#open)

## Why

Code Scan says what is wrong, and nothing says what to do first, how much is left, or what the owner decided. In the 11 published
scans 290 findings are to be repaired. One sample, vuln-nextjs, needs 67 items. Nobody can review that at once.

**Example.** In nodejs-goof the route `POST /login` has a NoSQL injection, an open redirect, sensitive data in a log and one Review item.
The owner puts it into phase 1. The Agent writes one page about it, the owner says yes, and one pull request repairs the three and answers
the fourth. The phase is released, the next scan no longer finds them, and the page checks the route off.

## Shared rules

They come from the [owner's decisions](../../../proposals/code-scan-remediation-plan.md#owner-decision). A slice that would contradict one stops and asks.

| # | Rule |
|---:|---|
| R1 | **Each finding belongs to exactly one item,** by the [four rules of the proposal](../../../proposals/code-scan-remediation-plan.md#1-what-one-item-is). Shared code comes before routes |
| R2 | **The owner makes the phases.** Go only suggests. No kind of weakness is ranked above another |
| R3 | **The plan never changes.** A new scan does not replace it. The progress goes into the work file, until the last phase is done |
| R4 | **Two pull requests for each item:** the specification, and the fix on top of it. No code before the owner's yes |
| R5 | **Every Review item gets an answer:** real and repaired, not real and why, or a question to the owner |
| R6 | **Decisions stand on the page,** open and answered |
| R7 | **One writer.** Only the Agent that leads the work writes the work file, only through a command. Nobody edits the page or the JSON by hand |
| R8 | **The plan files travel on one pull request for each phase,** never on the pull request of an item |
| R9 | **Backend, frontend and each service are counted and released apart** |
| R10 | **Audit and Code Scan share one design:** the entry for a pull request, its reader, the words, the colors and the page parts |

## The files

All in `.zazzles/plans/scan/` of the target application, kept in Git. [A setting](00-plans-folder.md#d-1-the-folder-and-its-setting) can name another folder.

```text
findings.json (a scan, in .zazzles/runs/scan/)
      │ made once
      ▼
remediation-plan.json ────┐   Go. Never changes
remediation-phases.json ──┼──► remediation-plan.html   Go draws it again after each step
remediation-work.json ────┘
      ▲            ▲
  the page     the Agent, through a command; also what each later scan found
```

**Why three and not one:** the phases and the work file name the plan by its SHA-256. If the choice or the progress stood in the plan, each
click would change that checksum, and nobody could show that the plan is still the one that Go made.

## Where the code goes

| Place | What | New |
|---|---|---|
| `internal/scanplan/` | The plan, the phases, the work file, and how a new scan is connected with them | Yes |
| `internal/remediationplan/` | The entry for a pull request and its check. Code Scan uses them from here | Changed: what both need can be called from outside |
| `internal/planpage/` | Style sheet, header and boxes that both pages use | Changed: what both need can be called from outside |
| `internal/scanplanpage/` | The page of Code Scan | Yes |
| `agent/cli/` | `remediate scan-plan`, one family of commands. `remediate` already reads saved scans and is installed with the Agent | New commands |
| `scan/` | One more saved field: the folder of the part that an entry point belongs to | Changed |
| `agent/assets/`, `agent/install/` | The texts for the Agent and the starter files. **Each changed text needs the owner's approval** | Changed |

No part asks for a language, a library or a sample. Everything works from the typed records of the scan.

## The slices

**Two lines can run at the same time** (owner, 2027-01-01), also in two sessions:

| Line | Slices | Changes files in |
|---|---|---|
| **Audit** | 00, then the Agent reads the dependency plan (slice 04 there, [#933](https://github.com/zazzcode/zazzles/pull/933)) and writes its work file ([04b-2](../audit-remediation-planner/04b-plan-and-work-files.md#slices)) | `internal/projectsettings/`, `audit/`, `agent/` |
| **Code Scan, Go code** | 01a to 03b | `scan/`, `internal/scanplan/`, `internal/scanplanpage/`, new commands in `agent/cli/` |

`internal/remediationplan/` and `internal/planpage/` belong to both. Whoever changes one of them says so first, and the other line waits for that merge.
**Slice 04 waits for both lines,** because the first trial of Audit shows whether this form is right for an Agent.

Each slice has one branch and one draft pull request on `stage`. The numbers are estimates of the counted files.

| Slice | Branch | Needs | Est. | What a reviewer can check alone |
|---|---|---|---:|---|
| 00a The folder and its setting | `plans-00a-folder` | Nothing | 20 | Both tools find the folder, and a run of Audit puts its plan there |
| 00b Audit carries the work over | `plans-00b-carry` | 00a, Audit's 04b-2 | 15 | A second audit keeps what is done |
| 01a The folder of the part | `scan-plan-01a-part` | Nothing | 15 | The saved field on a repository with two services |
| 01b The plan | `scan-plan-01b-record` | 00a, 01a | 20 | Each finding of the 11 samples is in exactly one item |
| 02 The work file and its commands | `scan-plan-02-work` | 01b | 20 | A whole item from specification to fix, by commands alone |
| 03a The page for choosing | `scan-plan-03a-choose` | 01b | 25 | Phases are made and saved in a browser, without a network |
| 03b The page for the work | `scan-plan-03b-progress` | 02, 03a | 20 | The page after some work, compared with the mockup |
| 04 The texts for the Agent | `scan-plan-04-agent` | 03b, the trial of Audit's Agent, approved texts | 25 | The installed texts, and the documented commands run as written |
| 05 Phases, new scans and decisions | `scan-plan-05-scans` | 04, approved texts | 25 | A second scan checks items off on the same plan |
| 06 Strategy cards and starter files | `scan-plan-06-cards` | 04, approved texts | 20 | The cards, and an update that keeps a team's own text |
| 07 Trials | `scan-plan-07-trials` | 05, 06 | 10 | The record of each trial |

**What `stage` can do in between:** after 01b and 02 only tests and commands use the plan, and no guide promises more. After 03a the owner can choose, but the Agent does not read it yet, and the page says so.
After 04 one phase works from start to end. 05 makes it go on.

## The five questions

1. **Pattern:** many findings at many places need an order that a person decides and that several workers follow.
2. **Rule and cases:** each finding has one home, and homes are put into phases. juice-shop (shared code, two parts), vulnapp-python (two services), vuln-nextjs (67 items).
3. **Every language:** yes. The reading stays in the scan. `internal/scanplan` sees only typed records.
4. **Simplest version:** phases in the chat and no page. Lost: what is left, what was decided, and a choice that the Agent can check.
5. **How it fails:** a command refuses with one line and leaves all files. What cannot be connected stands on the page.

## Proof of the whole

1. **Without a model and a network, in each slice:** tests on small cases, and all 11 published scans.
2. **Across the slices:** make a plan, make phases, run an item through both pull requests, bring in a second scan, draw the page. The checksum of the plan is the same at the start and at the end.
3. **With an Agent:** the [trials](07-trials.md). A scan with a decision model costs money, so the owner allows each one.
4. **Documentation:** the slice that builds something also brings [the guides of Code Scan](../../../../docs/scan/interpreting-results.md) and [of the Agent](../../../../docs/agent/running-a-remediation.md) up to date, and only with what is built.

## Open

| # | Question | Recommended | Decided before |
|---:|---|---|---|
| 1 | Does Audit's work file get the same kind of command, so that no Agent writes JSON by hand? | Yes, in 04b-2 | 02 |
| 2 | When does "the same protection is missing" become an offer? | From three routes in one part with the same kind of weakness and repair. Counted on the samples first | 05 |
| 3 | How many specifications at the same time? | As many as the owner can read in a day. The trials give a number | 07 |
