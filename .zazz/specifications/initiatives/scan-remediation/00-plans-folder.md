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
- **When a command was stopped while it wrote,** `.audit-publish` stays. `save`, `draw` and `query plan` change nothing then, and say: delete it and run that command again. Nothing in it is needed, because `save` and `draw` make their files again and never move begun work.
  A work file with entries is replaced first and at once. Then the same `save` again finds the work file of its plan, and makes the plan and the page.
- **The work file lies in the plans folder.** `save` writes one without entries when there is none, or when nobody began an entry in the old one. So the SHA-256 of the plan stands beside it.
- **A plan without a pull request has no work file,** because there is nothing to work on. `save` removes an old one in which nobody began an entry. `query plan` and `draw` need none for such a plan, and refuse every other plan without one. A work file with entries in `earlier` stays, with the SHA-256 of the new plan (D-4).
- `audit report` still reads a work file that lies in a run folder.
- **When the work file of an older plan has an entry that is begun,** `save` carries it over (D-4).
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

Audit runs often and waits for nobody. So `save` carries the work file over to the new plan.

**"The same pull request" is decided by what it does, and not by its id** (corrected at the build, 2027-01-01: the id alone was compared first). Two are the same when they have the same kind, and steps
with the same kind, package, files and target versions, in any order. A unit for a runtime has no steps, so its runtime, the kind of its change, its target version (`target_line`) and its target publisher count, and its file (`stated_file`) when both plans say it. The tests have neither, so they are always the same.
The files count because one plan can upgrade a package to one version in two `package.json` files, each in a pull request of its own: vuln-nextjs does so with `next`. Without them, the one that is merged would stand for the other.
The change and the publisher of a runtime count because a plan can keep the line and only take another build.
An id has the place of the step in it, such as `option_b`. That place can change when other updates are merged, and an open pull request would then be called "not needed".

| State of the entry | The new plan has the same one | It has that id with other steps | It does not have it |
|---|---|---|---|
| `planned`, without a note | Stays, or is left out | Gone. Nothing was done | Gone |
| `open`, `ready` | Stays | Into `earlier`, as `replaced` | Into `earlier`, as `not_needed` |
| `merged`, `not_made` | Stays | Into `earlier`, as `done` | The same |
| `closed`, or `planned` with a note | Stays | Into `earlier`, as `replaced` | Into `earlier`, as `not_needed` |

- **What somebody wrote is never lost.** It stands in `requests` or in `earlier`, with its state, number, address, tests and note. The one exception is a pull request that stands once, below. `name` and `title` are not kept in `requests`, because the new page has its own.
- **Each entry of `earlier` is asked again at each `save`,** by the same table, so its reason is always about the plan that is there.
- **Several entries can be about one planned pull request,** such as the upgrades of two projects that share their runtime now. One that lives (`merged`, `ready`, `open`) has the place before one that is
  `closed` or `not_made`, and then an upgrade that is known to change the same file before one whose file is not known. Between equals an entry of `requests` comes before one of `earlier`, and then the order of the record decides. The others go into `earlier` with the reason `duplicate`: another
  pull request has its place. None of the older reasons was true for them.
  When none makes the same change, and several are `open` or `ready`, the first one is `replaced` and the others are `duplicate`. An entry without a pull request makes no draft a `duplicate`. So the Agent never brings two of them up to one planned pull request.
  (Decided by the lead on 2027-01-02 after review passes 1 to 3 of [03c-3](../audit-remediation-planner/03c-one-upgrade-one-request.md#built-03c-3-on-2027-01-01), not yet seen by the owner. Before, the first one always won.)
- **`read_at` stays,** because `save` reads no state from the host.
- **`earlier` is a new list of each project** in the work file, so the schema becomes `zazzles.remediation.plan-work/v3`. An entry there has the fields of a request, its `title` from the old page, a `reason`
  (`done`, `replaced`, `duplicate`, `not_needed`, `no_order`) `does`, the SHA-256 of what it does by the rule above, and `stated_file` for a runtime. The reader takes v2 too, as a file without that list. Audit writes v3.
- **A project that is clean now** (`nothing_affected`) is the last column. **A project without an order for any other reason, or one that the new plan does not have,** has all its begun entries in `earlier` with the reason `no_order`: nobody knows yet.
  The work file may therefore name a project that the plan does not have, when it has only `earlier`.
- **An entry goes back** from `earlier` when the new plan has the same one again and no entry for it. **One with the reason `done` does not, apart from the tests** (review of the build, 2027-01-02). Its work had ended, by a merge or because there was nothing to do, and a plan in between did not ask for it. So a plan that asks again needs it again:
  the merge was reverted, or an old lockfile came back. A closed one goes back, because the owner decided. It keeps that reason, also when an audit in between fails. Otherwise the page would say that all is decided, and nobody would repair it.
  Every plan with a pull request asks for the tests, so a clean plan in between says nothing about them.
- **One whose work ended and that the very next plan still asks for stays,** because Audit cannot know why: the audited commit can lack the merge, the change was lost again, or its note no longer holds. `save` names each of them with its project, apart from the tests, and the Agent looks at the commit and the note.
  **Limit:** it names them once, when it carries them over. The same `save` again does not.
- **One real pull request stands once.** An entry of `earlier` with the number and address of one in `requests` is left out, on the page at once and in the file at the next `save`. So when the Agent brings its open pull request up to the new plan and writes the
  entry again, the old one goes. Two that go into `earlier` together both stay, because neither is newer and each can have its own note. So does one with the reason `no_order`: the project can come back, and a runtime that it shares with another project stands there too. It gets the state that
  `requests` has. **Limit:** when one draft stands for two planned ones and only one of them is in the new plan, the note of the other one goes.
- **The old plan is needed for the comparison.** When work has begun and the plan in the folder cannot be read, or is not the one that the work file names, `save` of another run refuses, changes nothing, and says to put that plan back first, from Git or with the
  run that it came from. When an entry does not fit that plan, `save` refuses too, and names the entry to correct. So it does when the parts of that plan do not fit together, such as one that stands on itself. The plan is known by its SHA-256, so one that an older build with another `algorithm` made is taken. Otherwise nobody could save a plan after an update of Zazzles.
- **A work file that would be over 1 MiB** is refused, because no reader takes it.
- **A plan without a pull request** keeps a work file that has something in `earlier`. Without that there is still none.
- **`remediation-plan.next.json` is gone,** with its rules in D-2. No release had it.
- `save` says in one line how many entries stay and how many are in `earlier`. **The page** lists them below what happened so far: the title, the number with its link, the state, and the reason in words. It closes and changes nothing by itself.
  The Agent closes none of them either: it names them in its overview, and the owner decides. It brings its own open draft with the reason `replaced` up to the new steps, unless that draft is held, so that no second one is opened for the same planned pull request.
- The Agent never copies a state by hand.

*Rejected:* the page alone shows old pull requests, and the file forgets them. Then the next `draw` would not know them.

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
| 5 | The same plan again leaves the work file alone. The work file is never away for a moment, also when the work is carried over, and the same command finishes a `save` that was stopped | `TestSavePlan`, `TestSaveLeavesTheWorkInPlace`, `TestInterruptedSave`, `TestCarriedWorkIsNeverAway`, `TestWorkIsCarriedOver` |
| 6 | `query plan` answers in a clone without `runs/`, and says that it did not prove the plan. It refuses a plan that was edited, and one with pull requests and no work file. It answers for a clean project | `TestQueryFromThePlansFolder` |
| 7 | `draw` shows a state that was just written | `TestDrawAfterTheWork` |
| 8 | After `save` the next audit still says that the checkout is unchanged, and finds the same uses of the packages. With another file in the folder it says "changed". `save` with `--plans` says what the settings have to name | `TestPlansFolderIsNoChange`, `TestSaveSaysWhatTheNextAuditCounts` |
| 9 | A new installation has both settings, and Git does not ignore `.zazzles/plans/` | `TestInstalledPlansFolder` |
| 10 | One case for each cell of D-4, a project that failed, one that became clean, a runtime with another target version, a second `save` that changes nothing, and an entry that comes back. The page shows `earlier` also when it is drawn again | `TestWorkIsCarriedOver` in `internal/remediationplan` for the rule and in `audit/cli` for the command, `TestTheSamePullRequest`, `TestAnEntryComesBack`, `TestOneThatLivesHasThePlace`, `TestOneRealPullRequestStandsOnce`, `TestNothingWrittenIsLost`, `TestEarlierInTheRecord`, `TestEarlierOnThePage`, `TestEarlierWithoutAPlan`, `TestEarlierHostileText` |

## Stop and ask

- An existing test of the bundle or the installer would have to change. An older installation stops at a setting that it does not know, as [the guide](../../../../docs/agent/installing.md) says today.
- Two audits of the same lockfile give the same pull request other steps, files or target versions. Then D-4 cannot compare by them.
