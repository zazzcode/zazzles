# Code Scan remediation 00: one folder for the plans of both tools

[Initiative](index.md) · [Shared rules](implementation-plan.md#shared-rules) · **Needs:** nothing for 00a. 00b needs the work file that Audit's Agent writes ([04b-2](../audit-remediation-planner/04b-plan-and-work-files.md#slices))

[Capability](#capability) · [Decisions](#decisions) · [Scope](#scope) · [Acceptance](#acceptance) · [Stop and ask](#stop-and-ask)

## Capability

The plan of each tool and its progress lie in one known folder of the application. Every command and every Agent finds it without asking, and a setting can name another one.

The owner, 2027-01-01: "The audit remediation agent skills should read the plan JSON from the appropriate directory. The one under .zazzles is the default, and we should be able to override the location in settings.yaml."

## Decisions

### D-1: The folder and its setting

| Setting in `.zazzles/settings.yaml` | Without it |
|---|---|
| `plans.audit_folder` | `.zazzles/plans/audit` |
| `plans.scan_folder` | `.zazzles/plans/scan` |

- They stand beside `reports.audit_folder` and `reports.scan_folder`, and the same reader checks them by the same rules for a folder.
- **A folder inside the application is used as it is.** One outside, such as `~/plans`, gets a folder with the name of the application below it, so that two applications never share a plan.
- An option of a command wins over the setting, as for reports.
- The installer writes both lines into a new settings file, and does not ignore the folder in Git.

*Rejected:* one setting for both. A team may keep the Code Scan plan in a private place and the dependency plan in the repository.

### D-2: Audit puts its current plan there (00a)

- **The folder of a run stays as it is,** with its own plan, so that the run can still be proven as a whole.
- After a complete run, Audit writes the same bytes of `remediation-plan.json` into the plans folder, and draws the page there from the plan and the work file. The plan names its run.
- **The work file lies only in the plans folder.** A run folder with a work file from before is still read there.
- When a work file follows another plan, 00a leaves both files, writes the new plan as `remediation-plan.next.json`, and says so in one line. 00b replaces this.
- An audit that did not finish writes nothing there.

### D-3: The Agent asks a command

`audit query plan` and `remediate scan-plan` take the plan from the plans folder when no option names another. The text for the Agent names the command, and not a path. That one changed passage in the
card of the dependency plan (`04-card-texts.md`, "dependencies.md 7: Where the plan is", in [#933](https://github.com/zazzcode/zazzles/pull/933)) needs the owner's approval.

### D-4: Audit carries the work over (00b)

Audit runs often and waits for nobody. So a new run makes a new plan, and Go carries the work file over:

| A planned pull request of the old plan | In the new work file |
|---|---|
| The new plan has the same one: same id, same steps | The entry stays |
| The same id with other steps, such as a newer version | "Planned" again. The page names the old pull request, so that the Agent updates or closes it |
| Not in the new plan, and it was merged | Listed as done, with its link |
| Not in the new plan, and it is open | Listed as "no longer needed". The Agent closes nothing by itself |

The Agent never copies a state by hand.

## Scope

**In (00a):** `internal/projectsettings/`, where Audit writes and reads the current plan, `audit query plan` without an option, the starter settings, the guides of [Audit](../../../../docs/audit/guides/remediation-plan.md) and [the installation](../../../../docs/agent/installing.md).
**In (00b):** the carrying over in `internal/remediationplan/`, and two lists on the page.
**Out:** the form of the plan and of the work file, what Audit plans, and everything of Code Scan but its setting.

## Acceptance

All tests are new, unless the table names an existing one.

| # | What holds | Test |
|---:|---|---|
| 1 | Default, a folder in the application, one outside, an option that wins, and a path that is refused | `TestPlansFolder` |
| 2 | After a run the plan in the plans folder has the bytes of the plan in the run. The run folder has the same files as before | `TestCurrentPlanOfAnAudit`, and the existing tests of the bundle unchanged |
| 3 | An audit that stopped early leaves the folder as it was | The same |
| 4 | With a work file of another plan nothing is lost in 00a | The same |
| 5 | `audit query plan` without an option gives the plan of the folder, and says which command makes one when there is none | `TestQueryFindsThePlan` |
| 6 | A new installation has both settings, and Git does not ignore `.zazzles/plans/` | `TestInstalledPlansFolder` |
| 7 | One case for each row of D-4, and a second run that changes nothing | `TestWorkIsCarriedOver` |

## Stop and ask

- An existing test of the bundle or the installer would have to change. An older installation stops at a setting that it does not know, as [the guide](../../../../docs/agent/installing.md) says today.
