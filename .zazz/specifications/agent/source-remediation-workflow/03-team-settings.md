# 03 — Team settings

Parent: [Source remediation workflow](README.md).

## 1. Three places, split by reader

| Place | Holds | Read by |
| --- | --- | --- |
| `.zazzles/standards/remediation-workflow.md` (new starter, slice 3) | How this team runs the loop: runs, drafts, people, where the review log and plans live, which file holds the schedules | The lead |
| `.zazzles/standards/project-preferences.md` (starter of the planned target-preferences slice) | How code is written here: record access, data layer, dependencies and who approves them, validation, tests, style, compatibility | Every repair agent and the lead |
| The team's CI workflow or cron file | When Audit and full scans run | The scheduler; `remediation-workflow.md` names the file |

Both standards are seeded once, tracked with the application, never overwritten once the team edited them,
and routed in `index.yaml` ([starter file updates](../starter-file-updates.md)):

```yaml
  - file: remediation-workflow.md
    applies_to:
      paths: []
      activities:
        - Planning or leading a remediation run
        - Starting scans or unattended remediation
    purpose: How this team runs the remediation loop.
```

No security answers, secrets, keys or private hostnames in either file. The review log place is named by a description
the team understands ("the team's private bucket `…`", "the operator's home directory on host `…`"), never with
credentials.

## 2. Settings in `remediation-workflow.md`

Every value starts as the default below. `Not decided` means the lead uses the default and says so in the run report. The
defaults are writer defaults, open to the owner.

| Setting | Default | Allowed | Cannot switch off |
| --- | --- | --- | --- |
| Where the review log and run plans live | Not decided: the lead asks before the first run | One durable private place outside Git | A lead that finds no log there when one existed stops and asks |
| Schedule file | Not decided | Path of the CI workflow or cron file | The full rescan after a run's drafts are merged |
| Which AI model judges the scans (provider and model) | The standing judge of the installed build | Any provider and model the scanner supports | No automatic fallback to another provider or model |
| Entry kinds in scope | All the scanner supports | A subset of `http`, `browser`, `graphql`, `grpc` | Findings outside the subset stay in the report |
| Entries the scanner does not enter | Empty list | Paths and a sentence each | Callers among them still need a check when they call a shared place |
| Paths not to change | Empty | Paths | A finding there is held as `needs_owner`, not closed |
| Who starts judged scans | The operator | operator; or the lead, through a command wrapper the operator provides that places the key only in the scan command's environment | The key never enters an agent session, file, prompt or argument |
| Batch | One entry | one entry; one entry and the other entries of its handler file | A shared place is always its own batch |
| Items per entry draft | 10 | 1 to 20 | Shared-place drafts are exempt and stay under the review-unit limits |
| Parallel repair agents | 3 | 1 or more | Disjoint files |
| Items per run | No limit | A positive number | Unstarted items are reported as not started |
| Unattended runs | Off | off; on, only once spec 04 is installed | — |
| Triage of eligible Review items | On | on, off | Off leaves them listed as not started, never closed |
| Reviewer | An independent agent | agent, person, both | Independent review |
| Verifier | An independent agent | agent, person, both | Independent verification by behavior |

Not settings: the attempt limit (three, fixed; only the owner's answer adds attempts), the order of work (shared places
first), and the rules of [02 §8](02-the-loop.md#8-rules-a-team-cannot-change). A setting that contradicts one is
recorded by the lead as a conflict and not followed, as for every standard.

## 3. Shape of the starter

Language neutral, one entry per setting, each with its default and allowed values in one line, under three headings:
**Runs and drafts**, **People**, **Where things live**. It begins with two sentences: the team owns this file; the rules
in the installed workflow guide cannot be switched off here. It names no application, sample, framework or language.

## 4. Installation

As for the other starters: seeded when missing; renewed while it still has an earlier starter text
([starter file updates](../starter-file-updates.md)); an edited file byte-identical after refresh, verify, rollback and
remove; an existing `index.yaml` kept and the operator asked to add the route. Tested in empty JavaScript, Python and PHP
applications (README slice 3).
