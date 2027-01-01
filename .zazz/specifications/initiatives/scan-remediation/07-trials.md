# Code Scan remediation 07: trials

[Initiative](index.md) · [Shared rules](implementation-plan.md#shared-rules) · **Needs:** A after [04](04-specification-and-two-pull-requests.md), the others after [05](05-phases-scans-and-decisions.md) and [06](06-strategy-cards-and-starter-files.md)

[Capability](#capability) · [The trials](#the-trials) · [What is recorded](#what-is-recorded) · [Acceptance](#acceptance) · [Stop and ask](#stop-and-ask)

## Capability

The whole way was done with real Agents, from the choice on the page to the second scan, and what did not work is corrected. The owner, 2027-01-01, expects to go through it several times and to refine it.

## The trials

Each runs on a copy, never on the sample itself. Each starts after the one before it passed, and after its defects are repaired with a test.

| Trial | Application | What it shows |
|---|---|---|
| **A** | nodejs-goof | One route, `POST /login`: one finding left open by the owner, one Review item answered, both pull requests, the page at each step |
| **B** | juice-shop | Shared code in phase 1, a scan, then phase 2 with what is left. Backend and frontend apart |
| **C** | vuln-nextjs | 67 items: how long choosing takes, several specifications at the same time, one protection for many routes with a yes and with a no |
| **D** | A real application of the owner's choice | How many findings a real route has, how many Review items are real, and whether two pull requests for each item are worth it |

**Before each trial the owner allows** the Agents with their models, and the scan with its cost. The specifications of D stay private, and only numbers are published.

## What is recorded

In `.zazz/evaluation/`, one page for each trial:

1. Items in each phase, and each that stood in the wrong group.
2. Review items: real, not real, asked.
3. What the second scan checked off, how many items the Agent looked at, how many of them nobody had worked on, and how often something was still there.
4. Rounds until a specification had its yes, and the owner's time for reading.
5. Whether the three files ever stopped fitting each other, and whether the split confused anybody (owner, 2027-01-01).
6. Each place where the Agent or the owner did not know what to do. This decides what is changed.

## Acceptance

| # | What holds | Seen in |
|---:|---|---|
| 1 | The plan has the same checksum at the start and at the end | Each record |
| 2 | Nobody edited the page or the JSON by hand | The commits on the pull request of the phase |
| 3 | The finding that was left open is not in the fix, and still stands on the page | A |
| 4 | At least one route is checked off because shared code was repaired | B |
| 5 | At least one Review item was real and one was not, each with its test | A to C |
| 6 | The owner read the record of D and decided what to change | The proposal, with date |

## Stop and ask

- An Agent writes code before the yes.
- A trial needs a change of a shared rule (R1 to R11).
