# Code Scan remediation 00: one folder for the plans of both tools

[Initiative](index.md) · [Shared rules](implementation-plan.md#shared-rules) · **Needs:** nothing for 00a. 00b needs the work file that Audit's Agent writes ([04b-2](../audit-remediation-planner/04b-plan-and-work-files.md#slices))

[Capability](#capability) · [Decisions](#decisions) · [Scope](#scope) · [Acceptance](#acceptance) · [Stop and ask](#stop-and-ask)

## Capability

The plan of each tool and its progress lie in one known folder of the application. Every command and every Agent finds it without asking, and a setting can name another one.

The owner, 2027-01-01: "The audit remediation agent skills should read the plan JSON from the appropriate directory. The one under .zazzles is the default, and we should be able to override the location in settings.yaml." And: "The plan, its updates and the JSON should be written and updated in the new folder of the target app, `.zazzles/plans/audit`."

## Decisions

### D-1: The folder and its setting

| Setting in `.zazzles/settings.yaml` | Without it |
|---|---|
| `plans.audit_folder` | `.zazzles/plans/audit` |
| `plans.scan_folder` | `.zazzles/plans/scan` |

- They stand beside `reports.audit_folder` and `reports.scan_folder`, and the same reader checks them by the same rules for a folder. An empty one is the same as none: each tool then takes its default.
- **A folder inside the application is used as it is.** One outside, such as `~/plans`, gets a folder with the name of the application below it, so that two applications with different names never share a plan. Two whose folders have the
  same name do. The plan cannot tell them apart: it has only the name of the folder, and a second worktree of one application has another name. So
  each of them needs its own setting, and the guide says so.
- **Refused:** a folder that is the application or holds it, and a path with a symbolic link. `--plans` is used as it is, also for the application itself.
- An option of a command wins over the setting, as for reports. For both tools it is `--plans DIR`, and `DIR` is used as it is.
- The installer writes both lines into a new settings file, and does not ignore the folder in Git.

*Rejected:* one setting for both. A team may keep the Code Scan plan in a private place and the dependency plan in the repository.

### D-2: A command of its own puts Audit's plan there (00a)

| Command | What it does |
|---|---|
| `audit plan save --bundle RUN --target DIR` | Proves the plan of the run as `audit query plan` does, writes the same bytes into the plans folder, and draws the page there |
| `audit plan draw --target DIR` | Draws the page again from the plan and the work file. It runs after each change of the work file, and 04b-2 uses it |

- **`audit run` stays as it is** and writes nothing into the application. An audit that only checks something, such as `audit-after-1` or one on the branch of a repair, must never replace the plan of the work. Only the Agent or the person who starts a remediation knows which run is meant, so they say it.
- **`save` refuses** a run with another scope than `all`, a run whose plan is not proven, and one in which no project has an order or is clean. It then changes nothing and exits 3. **A clean project did not fail:** its plan says `nothing_affected`. So the last audit, which finds nothing more, is saved, and the page shows that the work is done. A run in which only some projects failed is saved, and the plan names those.
- **The folder of a run keeps its own plan,** so that the run can still be proven as a whole. `save` refuses this run and every other one as the plans folder.
- **The same plan again** puts only the plan and the page back. The work file is not even moved.
- **A plan that waits** stays until it is the one that is saved, in every state of the work file. While work goes on, a newer plan takes its place.
- **When a command was stopped while it wrote,** `.audit-publish` stays. `save`, `draw` and `query plan` change nothing then, and say: delete it and run that command again. Nothing in it is needed, because `save` and `draw` make their files again and never move begun work.
- **The work file lies in the plans folder.** `save` writes one without entries when there is none, or when nobody began an entry in the old one. So the SHA-256 of the plan stands beside it.
- **A plan without a pull request has no work file,** because there is nothing to work on. `save` removes an old one in which nobody began an entry. `query plan` and `draw` need none for such a plan, and refuse every other plan without one. From 00b on, a work file with entries in `earlier` stays, with the SHA-256 of the new plan (D-4). Until then the next rule holds.
- `audit report` still reads a work file that lies in a run folder.
- **When the work file of an older plan has an entry that is begun,** 00a leaves both files, writes the new plan as `remediation-plan.next.json`, says so in one line and exits 0. 00b replaces this.
- **A saved plan is no change of the checkout and no use of a package.** Audit's look at the checkout and its usage scan leave out the files that `save` writes, and only those. Otherwise each audit after a `save` would say "changed", and a plan in a folder such as `docs/plans` would count as a use of each package that it names. Another file in that folder still counts, because a setting can name a folder with other files (corrected at the build, 2027-01-01: the whole folder was left out here).
- **Limit:** the next audit finds the folder only through the settings. With `--plans` and another folder in the application it counts the files as a change and as a use. `save` says each time that `--plans` is given what the settings have to name. It does not guess which application is meant, because the caller may stand in another folder.
- **The plan of another tool stays.** Both plans are called `remediation-plan.json`, and both settings can name one folder. So `save`, `draw` and `query plan` refuse a folder whose plan names the schema of another tool, and change nothing. A plan that names no schema, or is no JSON any more, can be an edited one of Audit, and `save` puts it back.
- **A work file that cannot be read** can be somebody's work, so `save` refuses and changes nothing.
- **The list in the page is not read here.** A page in the plans folder has a work file beside it, which decides.

*Rejected:* `audit run` decides by scope, branch and exit code whether its plan counts. Each of these is a guess, and the next case needs one more.

### D-3: The Agent reads the plan from there

`audit query plan` without `--bundle` reads the plans folder: `audit query plan [--target DIR] [--plans DIR] [--project DIR] [--unit ID]`. `--target` is the application, and without it the current folder. Each other query still asks for `--bundle`.

| | With `--bundle RUN`, as today | From the plans folder |
|---|---|---|
| What is proven | The plan is what Audit makes from the evidence of this run | Form and references are right, and the plan has the SHA-256 that the work file names. A plan without a pull request needs no work file |
| The first line says | Nothing new | `{"kind":"source","proven":false,"run":"…"}` with the id of the run |
| In a fresh clone | Refused, because the run is not in Git | Works |

- **`--bundle` with an empty value is refused,** and so are `--target` or `--plans` together with `--bundle`. A caller with an empty variable must not get another plan than the one it asked for.
- **The errors:** `plan_absent` and `plan_not_usable` exit 3, and a folder that cannot be used exits 2 with `plans_folder`.
- **Why that is enough:** `save` proved the plan before it wrote it, and Git shows each later change. A plan that somebody edited no longer fits the work file and is refused. A plan without a pull request has no work file, so there only Git shows an edit.
- The rows of a step (`audit query dep ID`) still need the run. Who does not have it runs the audit again.
- **Two passages of the approved card change** (`04-card-texts.md` in [#933](https://github.com/zazzcode/zazzles/pull/933)): where the plan is, and `audit plan save` after the first audit. The owner approves both before the build.

### D-4: Audit carries the work over (00b)

Audit runs often and waits for nobody. So `save` carries the work file over to the new plan. "The same" means the same unit id, and steps with the same package, change and target version. A unit for a runtime has no steps, so its target version (`target_line`) counts.

| State of the entry | The new plan has the same one | It has that id with other steps, or not at all |
|---|---|---|
| `planned`, not begun | Stays | Gone. Nothing was done |
| `open`, `ready` | Stays | Into `earlier`, as `replaced` or `not_needed`. The page names the pull request. The Agent updates or closes nothing by itself |
| `merged` | Stays | Into `earlier`, as `done` |
| `closed`, `not_made` | Stays | Into `earlier`, as `not_needed`, with its note |

- **`earlier` is a new list of each project** in the work file, so the schema becomes `zazzles.remediation.plan-work/v3`. An entry there has the fields of today, the reason, and the digest of its steps. The reader takes v2 too, as a file without that list.
- **A project that is clean now** (`nothing_affected`) is the second column: what was merged is `done`, and what is open is `not_needed`.
- **A project without an order for any other reason** has all its begun entries in `earlier` with the reason `no_order`, because nobody knows yet.
- An entry goes back from `earlier` when a later plan has the same one again.
- The Agent never copies a state by hand.

## Scope

**In (00a):** `internal/projectsettings/`, `audit plan save` and `draw`, `audit query plan` without a run, the look at the checkout, the starter settings, the guides of [Audit](../../../../docs/audit/guides/remediation-plan.md) and [the installation](../../../../docs/agent/installing.md).
**In (00b):** the carrying over and the list `earlier` in `internal/remediationplan/`, its schema, and the list on the page.
**Out:** what Audit plans, the form of the plan, and everything of Code Scan but its setting.

## Acceptance

All tests are new, unless the table names an existing one.

| # | What holds | Test |
|---:|---|---|
| 1 | Default, a folder in the application, one outside, an option that wins, and a path that is refused | `TestPlansFolder`, `TestPlansAuditFolder` |
| 2 | `audit run` writes nothing into the application, also after exit 0 | `TestRunLeavesTargetUnchanged`, as it is, and `TestRunWithAPlanLeavesTargetUnchanged` for exit 0 |
| 3 | `save` writes the bytes of the run's plan, a page and a work file. The run folder keeps its bytes | `TestSavePlan` |
| 4 | `save` refuses a run with `--scope prod`, a changed plan and a run in which every project failed, and leaves the folder as it was. It saves one whose only project became clean: an old work file that nobody began is gone, and the page is drawn | The same |
| 4a | With the plan of another tool in the folder, from the settings or from `--plans`, `save`, `draw` and `query plan` exit 3 and change nothing | `TestPlanOfAnotherTool` |
| 5 | With a begun entry of an older plan, 00a writes `remediation-plan.next.json` and changes no other file. The first run again puts its plan back, and the next one still waits | The same. `TestSaveLeavesTheWorkInPlace`, `TestInterruptedSave` |
| 6 | `query plan` answers in a clone without `runs/`, and says that it did not prove the plan. It refuses a plan that was edited, and one with pull requests and no work file. It answers for a clean project | `TestQueryFromThePlansFolder` |
| 7 | `draw` shows a state that was just written | `TestDrawAfterTheWork` |
| 8 | After `save` the next audit still says that the checkout is unchanged, and finds the same uses of the packages. With another file in the folder it says "changed". `save` with `--plans` says what the settings have to name | `TestPlansFolderIsNoChange`, `TestSaveSaysWhatTheNextAuditCounts` |
| 9 | A new installation has both settings, and Git does not ignore `.zazzles/plans/` | `TestInstalledPlansFolder` |
| 10 | One case for each cell of D-4, a project that failed, one that became clean, a runtime with another target version, a second `save` that changes nothing, and an entry that comes back. The page shows `earlier` also when it is drawn again | `TestWorkIsCarriedOver` |

## Stop and ask

- An existing test of the bundle or the installer would have to change. An older installation stops at a setting that it does not know, as [the guide](../../../../docs/agent/installing.md) says today.
- Two audits of the same lockfile give the same pull request another unit id. Then D-4 cannot compare by it.
