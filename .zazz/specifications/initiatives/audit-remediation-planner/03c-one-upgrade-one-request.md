# Audit remediation planner 03c — One upgrade, one pull request

**Worktree / branch:** `audit-remediation-planner` · two branches, see [the slices](#files-and-size) · **Base:** the branch before
**Feature:** [Audit remediation planner](index.md) · **Integration branch:** `stage`, merged by a person
**Drafted:** 2026-12-29 (model: Claude Opus 5.6) · **State:** 03c-1 is built on `planner-one-upgrade` and not reviewed. [The table](#existing-tests-and-saved-outputs-that-change) waits for the owner's word. 03c-3 is built on `shared-runtime-request` and repaired after review pass 1. [What the build decided](#built-03c-3-on-2027-01-01)
**Follows:** [03b](03b-page-form.md), [09a](09a-page-after-the-work.md), and [03f-0, 03f-1 and 03f-4](03f-runtime-sources.md#the-slices). [03f-5](03f-runtime-sources.md#the-slices) comes after
**Mockup:** [maple-shop](mockups/runtime-near-eol-maple-shop.html)

[Decisions](#decisions) · [Words of the page](#d-4--the-words-of-the-page) · [Counts](#d-6--counts) · [Before and after](#pull-requests-before-and-after) ·
[Tests that change](#existing-tests-and-saved-outputs-that-change) · [Slices](#files-and-size) · [For the owner](#for-the-owner)

## Capability

- Each major upgrade of a library has a planned pull request of its own. Upgrades that are linked, because one needs the other, share one. The owner:
  "if there are interdependencies then the same PR".
- Directories that take a runtime from the same file share one pull request for it.
- Each box says "Independent" or "Stacked on pull request N", and the page says why and what that means.
- A runtime upgrade stands early: right after the updates.

Today all major upgrades of a directory stand in one planned pull request. To refuse one, the owner must refuse all.

## Scope

| In | Not in |
|---|---|
| Which steps share a planned pull request, and on what each one stands | Which steps Audit recommends, and their versions |
| Labels, their reasons and their words, before and after the work | Making branches or pull requests. The Agent follows the plan in a later slice |
| One runtime pull request for several directories | Which file states a runtime, when a runtime upgrade is in the plan, and its target: [03f](03f-runtime-sources.md#a-runtime-near-its-end-of-life) |
| The guides that explain it | "Recommended" and the dates of support in the step of the runtime: 03f-5 |

## Decisions

### D-1 — When upgrades share a pull request

**Rule.** Take the ordinary steps of one place (`common`, `option_a`, `option_b`). Steps of which one needs the other, directly or through others,
are one group. A group with a step that leaves its major version is a major upgrade and has its own unit. All other
ordinary steps stay together, as today. A step whose line is not known counts as leaving, in a project that states lines.

"Needs" comes from saved facts only. The adapter `plansteps` writes each of them as `needs`, so the planner has one rule:

| Fact | Saved where |
|---|---|
| Audit joined them in one recommendation | The rows, as today. New: two Composer actions of one joint recommendation. They get no `needs` today |
| Both write the same value: same file, same key | The edits of the steps |
| The planned release of A has a peer B, also an optional one, because it refuses another version of B that is installed. The version of B today does not satisfy it, and the planned one does | `peer_dependencies` in `raw/remediation-inputs.json.gz` |
| The release of B today or of A today excludes the other's planned version in the same way | The same |

**A forced version** needs the step that writes the project's own declaration of the same package, when today's text covers a copy that is forced or cannot be read (`edits` and `moves` of the steps). A project cannot declare
one range and force the copies in it to a release outside it: npm refuses with `EOVERRIDE`. So the forced version stands on that upgrade, and with a major upgrade it is in Phase 2. The rule names no package manager. Where one accepts both,
the forced version only comes later than it could.

**When no step of the plan writes that declaration,** the forced version writes it too, in its own form. Both edits are in one step and one pull request. The page shows both and says why.

- **The project's own copy is another one:** the declaration begins at the version that the project has.
- **It is one of the forced copies,** because a library shares it: the declaration begins at the forced version. The step is then also an upgrade of the project's own dependency. The decision says so, with both versions and
  "across a version line" when it leaves its major version: "This also upgrades your own dependency: `zz-x 1.1.2` to `2.0.0`, across a version line." `own` of the move has the fact.
- **Two steps of one package:** only a step with a copy that the declaration covers has to do with it. When it covers copies of two steps, the one with the project's own copy writes it, and the other needs that step.
- **Its place stays that of a forced version.** It has a pull request of its own in any case, and with a major version it is in Phase 2 when the plan has one.

- **Where the rule stands:** `audit/internal/digest/override_declared.go`, where the command is made. `plansteps` copies the edit from the row (`action.declaration`).
- **Why it asks for npm:** npm alone refuses such an entry, seen in real runs on 2026-12-30. pnpm and Yarn accept it, so raising the declaration there would be an edit without need. The condition stands beside the command, which is one of npm already.
- **Which line npm follows** when a manifest has a package in two sections: the npm reader says it (`Followed` of the copy graph), because only npm's order decides it: dev, optional, peer, prod. The edges of the graph stay as they are: scopes, sections and commands of other rows read them.
- **What it cannot raise** gets no command, with the reason `declaration_covers_override`. The forms and the evidence are in [the rules](../../../../docs/audit/reference/rules/planning.md#override-commands).
- **Rejected:** the reference `$name` (npm reports success and leaves the old copy while a lockfile is there), the exact version (it pins the project's own dependency), and an entry below each library (one for each of them, and new ones for each new library).

**After a version forced with npm stands a check.** npm can leave an old copy and report success. Audit prints the simplest commands, and then one that lists every copy of the package at a version that Audit does not know to be good.
The rule, the check and what to do with a listed copy are in [the rules](../../../../docs/audit/reference/rules/planning.md#override-commands). The code is `audit/internal/digest/override_check.go`.

- **No command only where npm refuses it** (`declaration_covers_override`), or where `npm pkg set` would write a peer range over another range of the project (`template_unverified`).
- **The page does not say "fixed" as a certainty.** The count stays, the step says that it holds only when no old copy is left, and the decision points to the next audit. No new field: the doubt stands in `clears.unconfirmed` of the row
  (`forced_copy_can_stay`) and as `clears_unconfirmed` in the plan's record.
- **Why it is only for npm:** the check is a command of npm. The condition stands beside the command. The reason in the record names no package manager.
- **Rejected: predicting npm's result.** Three reviews each found one more form in which npm left an old copy: below a workspace member, with two old versions in one range, and with a package that has dependencies of its own.
  The result depends on the whole tree, so Audit looks at it afterwards.
- **Rejected: `npm ls` as the check.** It goes by the ranges, and passes when a new release of a library asks for another affected version.

**When Audit does not know** (the release is not in the saved inputs, or a range cannot be read), the two are not joined. The later one is
stacked on the earlier one as a precaution. On the samples this happens **0 times**: each major upgrade has its saved releases.

- *Why not joined:* one unknown fact would again make one large pull request that the owner can only take whole.
- *Rejected:* a rule by name, such as `@types/x` with `x`. It is true for one ecosystem only. So `sanitize-html` and
  `@types/sanitize-html` get two pull requests when no saved fact links them.
- *Rejected:* one pull request for each ordinary update too. They have little risk, and juice-shop would get many more boxes.

### D-2 — The order, and on what each one stands

| Order | Planned pull request | Stands on |
|---:|---|---|
| 1 | Tests | Nothing |
| 2 | Removals | Tests |
| 3 | Updates that stay in their major version, together | Removals, else tests |
| 4 | The runtime upgrade, when the plan has one | The updates |
| 5 | Major upgrades, one each. Last the ones that need the new runtime | The updates. Those that need the new runtime: the runtime |
| 6 | Forced versions, one each | The updates, or the one that they need |

The **trunk** is 1 to 3. When one of them is missing, the next stands on what is below.

**The runtime comes early** (owner, 2026-12-29: "I think as a rule we want to bump the runtime earlier and verify all tests still pass"). Problems of the new version then show
first, before other changes hide them. Its place is the same whether a step needs it or not. Its pull request is ready to merge only when all tests of the application pass on the
new version. When the plan has a Phase 2, the runtime is its first step, except when an update of Phase 1 needs it. Then it stands in Phase 1.

**Only what needs the runtime stands on it.** All others stand on the updates and do not wait. One exception: a pull request has one base branch. When a waiting change also needs another
major upgrade or forced version of its phase, that one stands on the runtime too. The alternative is no plan at all, as today.

**In a fork,** major upgrades that both options have are part of the trunk, in one line, because an option has only one start. The runtime then stands on them. The same holds
whenever Option A was worked out on its own, also when the result is one plan. So the line of a common step decides its place, and both plans must state the same one.

The numbers of the page follow this order, so they are always a valid order to merge.

**One lockfile.** The requests of a directory all write it. After one is merged, each other open one is brought up to date with the main branch,
its lockfile is written again and its tests run again. After one is closed, only those stacked on it are built again, or closed when they need it.

**A tree on one trunk, and not one line.** Compared on records of the samples of 2026-12-29, before 03f. The counts come from the shape of the plan. On the base of 03c-1 juice-shop has no runtime
upgrade, so nothing is stacked above its trunk: closing one there means building none again, and in one line up to 17:

| Directory | Tree: brought up to date again until all are merged | One line: built again when the lowest one above the trunk is closed | Tree: the same |
|---|---:|---:|---:|
| juice-shop `.` | 17 | 18 | 1 at most |
| juice-shop `frontend` | 4 | 5 | 1 at most |
| capital `frontend` | 23 | 23 | 0 |
| vuln-nextjs | 3 | 3 | 0 |

To bring one up to date is routine. To build 18 again because one forced version was refused is not.

- *Rejected:* one line for everything, for that reason.
- *Rejected:* everything on the tests, without a trunk. Each branch would lack the updates it is merged with, and its tests would run without them.
- *Rejected:* two short stacks at the runtime, "Upgrade" and "Stay". The owner chose one plan, and to close the runtime is to stay.

### D-3 — Two labels

A planned pull request is **Independent** when it stands on no other one, also not on the tests. Else it is **Stacked on pull request N**, and N is the one
directly below it. Both are literally true, and there is no third label. The label follows from `parent` alone.

| Case | Label | Reason that the page gives |
|---|---|---|
| Tests | Independent | — |
| Removals and updates | Stacked | None in the step. The head says that they come first |
| The runtime | Stacked | It comes early |
| A major upgrade or a forced version, no need known | Stacked | A choice of the plan |
| On what it needs | Stacked | A need |
| On another upgrade, not known | Stacked | A precaution |

A need follows from `needs` and the runtime of the step, a precaution from the new field `order_unknown`.

**What the owner will see:** before the work only the tests are independent. So 19 of 20 are stacked in juice-shop `.`, 6 of 7 in its `frontend`, 25 of 26 in capital, 5 of 6 in vuln-nextjs, 2 of 3 in
vuln-symfony, 3 of 4 in each Yarn sample, 1 of 2 in DVWA. None is a precaution. When the trunk is merged, all 18 others in juice-shop `.` are independent, and 19 of the 24 in capital. The other 5 need another forced version.

### D-4 — The words of the page

The words are those of [the mockup](mockups/runtime-near-eol-maple-shop.html). All stand in `words.go`. The label is a line of its own, `<p class="order">`, under the name and the tags of the box. N is a link to the
label of that box. The ID stands on the label line and not on the box, so that test helpers which look for the box still find it.

| Place | Words |
|---|---|
| Box | "Independent" |
| Box | "Stacked on pull request 2", without "of 21". In a fork the name of the option: "Stacked on Option A, 1 of 3". In another directory: "Stacked on pull request 3 of `frontend`" |
| Step, a choice | "Stacked by choice of the plan: each is tested together with the updates below it." For one: "it is tested …". Without updates: "Stacked by choice of the plan: the tests of the application come first." |
| Step, a need | "`sanitize-html` is stacked on the Node upgrade, because it needs the new version." On another change: "`hook` is stacked on `nail`, because it needs that one." |
| Step, the same package on both sides: an upgrade and a forced version, or two directories | "`minimist` is stacked on the other change of `minimist`, because it needs that one." The same in the words of a choice and of a precaution: no package is stacked on itself |
| Step, upgrades that share a pull request | "`ws` and `ethers` are linked, so they share one pull request." It is also true when only one needs the other. Then on what it stands. Only for two or more upgrades |
| Step, both | The needs first, then "The others are stacked on the updates by choice of the plan." |
| Step, a precaution | "`a` is stacked on `b` as a precaution: Audit does not know whether it needs that one." |
| Step, stacked on another one that it does not need | "`a` is stacked on `b` by choice of the plan, so that a later pull request can stand on both." |
| Step, nothing above | "Nothing is stacked on them, so you can close each one alone." For one: "… on it, so you can close it alone." |
| Step, something above | "Pull request 13 is stacked on it." |
| Step of the runtime | "It comes early, so problems with the new version show first." Then what is above |
| Decision, runtime | "Your builds and servers then run on Node 24.x. All tests of the application run on it first. No merge if they fail." |
| Merge, runtime | "Node 24.x gets security fixes until 2028-04-30." Without a date: "the application runs on Node 24.x." |
| Close, runtime | "you stay on Node 22.x, without security fixes after 2027-04-30. Close pull request 13 too: `sanitize-html` needs the new version. 2 of the plan's 53 fixes are missing." Without a date only "you stay on Node 22.x." One that is stacked there without a need is not closed: "What is stacked on a closed one must be built again without it, before you merge it." |
| Close, a forced version | "With pull request 3 of 6, close pull request 4 of 6 too." Without a need: "Without pull request 3 of 6, build pull request 4 of 6 again." |
| Head of a part | "**These are stacked branches and stacked pull requests.** Merge pull requests 1 and 2 first, in this order. Then merge the others in any order, each after the one that it names." |
| Head, a trunk of one | "Merge pull request 1 first." in place of the second sentence |
| Head, one other or none | "Then merge the other one." in place of the last. With the trunk alone: "Merge pull requests 1 and 2, in this order." |
| Head, one was closed, and others stand on it, directly or through others, also when they are not begun | "Pull request 2 was closed. What is stacked on a closed one must be built again without it, before you merge it. Then merge the others …". When some need it: "Pull request 6 was closed. Close pull request 12 too: it needs that one. What is stacked on a closed one must be built again without it, before you merge it." One that was not made is not named here (since [04b-2](04b-plan-and-work-files.md)). When a part of the trunk is still open: "… Merge pull request 1 first. Then …" |
| Head, a trunk that is merged | "Now merge the others in any order, each after the one that it names." |
| Head, a fork | "Then merge those of the option you choose, each after the one that it names." in place of the last |

Title of the majors: "7 major upgrades, one pull request each". An update whose line is not known counts apart: "1 major upgrade and 1 update, one pull request each". All stand in one step, also those that need the runtime. In the table of details each has its own title: "Major upgrade of `pdfkit`".
"Stands on step 2.", "You can take or leave it", "You can take or leave each one", "No later step needs them.", "The next step needs it." and "Optional" go.

The words of support in the card and in the step ("because support of Node 22.x ends on …", "in 4 months", the tag "recommended") came with [03f-5](03f-runtime-sources.md#built-03f-5-on-2027-01-01). A record that does not say why the runtime changes keeps the sentence about the end of support where nothing is stacked on it, because it is the only reason to take it. The card then names both reasons: the end of support, and what needs the upgrade.

**One explanation, once on the page,** folded under the head of the first part, titled "What stacked means":

> **Independent:** it stands on no other pull request, so you can merge it at any time.
> **Stacked on pull request 2:** its branch starts from the branch of pull request 2. So it shows only its own change, and you merge it after that one.
> **After you merge the lower one,** point the next one at the main branch, if your host did not do it.
> **When you close the lower one,** the next one must be built again without it, or closed too when it needs that one.
> **One lockfile:** all pull requests of a directory change it. After each merge, bring the next one up to date and run its tests again.

**One word differs from the mockup.** It says "and it is merged after that one". `TestWordsThatThePageNeverUses` forbids "is merged" on a page before the work, and that rule is good. So the page says "you merge it".
The table of details in the mockup still has the old numbers: there Node is 20, on the path it is 6. The product draws both from one list.

The page names no host and no tool, and needs no stack feature of a host.

**After the work** ([09a](09a-page-after-the-work.md)) an open or ready pull request takes its label from the nearest one below it that is not merged. The mockup does not show these words:

| Below it | Label and words |
|---|---|
| Open or ready | "Stacked on pull request 2" |
| Some merged, then an open one | "Stacked on pull request 1. Pull request 2 below it is merged. Point this one at the main branch and bring it up to date, if your host did not do it." Only possible when somebody merged out of order |
| All merged | "Independent. Pull request 2 below it is merged. Point this one at the main branch and bring it up to date, if your host did not do it." |
| One closed that it needs, or because of which one that it needs has to be closed | "Stacked on pull request 6. That one was closed. Close this one too: it needs that one." When that one is further down, its number: "Pull request 3 was closed. …" |
| One closed that it does not need, directly below or further down | "Stacked on pull request 6. That one was closed. Merge this one only after it was built again without that one." |
| Several closed below it, or one that has to be closed | "Stacked on pull request 4. That one has to be closed. Pull request 3 was closed. Merge this one only after it was built again without those." |
| One not made | It is passed over, as a merged one is: "Stacked on pull request 1. Pull request 2 below it was not made." When the plan says that this one needs it: "… The plan says that this one needs it, so read there why." (since [04b-2](04b-plan-and-work-files.md)) |

**One rule for the head, the box and the decision:** a pull request has to be closed too when a step of it needs a step or the new runtime of one below it that was closed or has to be closed;
any other one is built again without each such pull request below it. The rule asks whole pull requests, because the owner closes them whole. What a merged one brought is there.
A pull request that is not begun keeps the label of the plan, and the head speaks for it.

A merged, closed or not made pull request keeps the label of the plan. These words replace `boxOnClosed` and `boxOnNotMade`.

### D-5 — A runtime that directories share

**When.** Two directories share the request when the runtime, the file that states it, the kind of change and the target are equal. The file is the
one that 03f-1 saves (`stated_by.file`). When no file is known, they do not share.

| Case | Result |
|---|---|
| Different files | Separate requests, not linked |
| Same file, other targets | Two requests. The higher target is stacked on the lower one: they write the same line |
| Same file, one directory has a step that needs the new version and another has none | One request. It is named in both |

**On what it stands.** A pull request has one base branch, and all tests of all these directories must pass on the new version. So the trunks of the directories that share it
stand on each other, in the order of the record: the tests of the second stand on the updates of the first. The runtime stands on the last trunk. What needs it stands on the runtime.

No update waits for the runtime. Closing the runtime makes only those fall that need it. **The cost:** the trunk of the second directory is merged after that of the first, by choice of the plan. Its
tests say "Stacked on pull request 2 of `.`", and the head of the part says why.

- *Rejected:* a field "also needs" for a second base. No branch has two bases, so the plan would promise what nobody can build.
- *Rejected:* one request for each directory. Both would change the same line of one file.
- *Rejected:* the runtime on the first trunk only, when no step needs it. The tests of the other directories could not run on it.

**When a runtime upgrade is in the plan** is the rule of [03f](03f-runtime-sources.md#a-runtime-near-its-end-of-life): only when a step needs it, or its support ends within `runtime.upgrade_months_before_eol` (6 months without a setting).
So there is no optional one. Each has a number, and `group.optional` goes.

**In the record.** The unit stands once, in the first directory that shares it. New optional fields:

| Field | On | Meaning |
|---|---|---|
| `stated_file` | A runtime | The file of 03f. `support[].stated_by` stands beside the plan, and no rule may read it |
| `shared_with` | A unit | The other projects, each with `dir` and `ecosystem` |
| `parent_project` | A unit | The project of `parent`, when that is another one |
| `order_unknown` | A step | The IDs of steps for which D-1 knows no answer. Comes with 03c-1, the other three with 03c-3 |

`Build` places each project as today and then joins them in a second pass. `Check` does the same, so it still proves each record from its own inputs. **`algorithm` rises from 3 to 4** with 03c-1, because
the same evidence gives other bytes. (03f-4 took 3.) With 03c-3 it rises from 7 to 8. The schema stays v1: the fields are optional.

**Unit IDs.** A single major upgrade keeps `option_b` or `option_b-on-runtime`. With more than one group in a place, each is `major:<place>:<ID of its first step>`. The kind stays
`steps`. 09a ties the record of the work to the plan by its hash, so an ID must be unique in one plan only. A shared unit is named there once, under its own directory.

### D-6 — Counts

- Fixes count by unit, as today. Each major upgrade shows its own share. A shared runtime has no fix of its own.
- "of 21" counts the units of the directory, the runtime included. A shared runtime is a box in each directory, with the same name in both: "Pull request 3 of `.`, also for `frontend`". It
  counts in the first one only, so the total for the repository is the number of real pull requests.
- Phases do not change. Each major upgrade is in Phase 2, and "stop after Phase 1" means what it means today.

### Built: 03c-3, on 2027-01-01

Each line here is decided by the implementer on 2027-01-01, and those on living entries, two targets, cards and the merge list by the lead on 2027-01-02, after review pass 1. The owner has not seen any of them yet.

| Subject | What was built, and why |
|---|---|
| `algorithm` | 7 → 8. D-5 was written when it was 3, and other slices took 4 to 7. This slice raises it once |
| The runtime that is shared | One with a known `stated_file` and a known target. For a change of the build, the target has its line and its publisher. An unknown file or target shares nothing |
| A measured release | It comes first since [03f-3](03f-runtime-sources.md#built-03f-3-on-2027-01-01), and from no file. D-5 asks for the file of `stated_by`, so a project with one shares nothing, also when a file that both projects have stands beside it. Nobody knows then which file sets the version that runs |
| One line for each project | The first pull request of a project can stand on one other project only. So a project joins one line, with the first of its runtimes that can be shared. Audit plans at most one runtime for a project today, so nothing is lost |
| A project without a change of the runtime | It is not linked, although its runtime comes from the same file: its plan says nothing of the new version. This can matter for a directory whose updates need nothing and whose support date is not read |
| Who has the entry of the work | The project that has the unit. `Check` refuses an entry in another one, and names the right one. When a new plan shares a runtime that had several entries, one that lives (`merged`, `ready`, `open`) has the place before one that is `closed` or `not_made`. The order of the record decides only between equals. The others go to `earlier` with the new reason `duplicate`: another one has its place ([D-4 of 00](../scan-remediation/00-plans-folder.md#d-4-audit-carries-the-work-over-00b)) |
| The same upgrade | One in the same file, in whichever project the new plan has it. Two upgrades in different files are not the same, also when they go to the same version: the next audit would find today's version again. So an entry of `earlier` has its `stated_file` too. When one plan does not say the file, the entry stays with its own project, as before, and one with a known file comes before it. **Limit:** a plan that does not say the file also makes an entry of `requests` forget it. (After review passes 2 and 3) |
| A new plan without sharing | The entry goes to the project whose version still comes from that file. When none does, it is `replaced` in the project that had it, and the Agent brings its draft up to the new file |
| Two drafts and one planned pull request that does something else | The first one is `replaced`, and the others are `duplicate`. So the Agent changes one draft and not two |
| An `open` or `ready` draft that more projects share now | The Agent sets it back to `open` and runs the tests of each. Audit cannot know which tests ran |
| Two targets in one file | Each of the two pull requests names every other directory whose version it changes. Closing the higher one leaves the version of the lower one if that is merged, or else today's. The Agent runs the tests of every project on that file, on both drafts |
| A card that leaves the runtime as it is | It says that the version changes here too when a pull request for another directory is merged. So Option A, and the card of Phase 1, no longer promise today's version |
| "Review and merge, in this order" | The list follows the parents: each undecided pull request below one of its members stands before it, also one of another directory, which has its name beside it. One that nobody began has no number and is not in the list |
| The names | "pull request 3 of `.`" is the short name in sentences of another directory. Two projects in one directory get their ecosystem in brackets. The names of D-6 stay |
| The box in the second directory | On the page of a plan it has no state, but a link to the box that shows it. The list at the beginning of the page has one entry for one pull request, and its script fills one box. So the script, and with it the published pages, stay as they are |
| What falls when the runtime is closed | What needs it, in every directory that shares it. The rule of [04b D-8](04b-plan-and-work-files.md) goes across directories: one in the second directory that has to be closed counts as closed, and what stands on it is built again without both. Nothing falls when the runtime was not made |
| Two options | A shared runtime is not among those to close when its option is not chosen, because the other directory can want it. Its box keeps its state |
| The warning "N parts of this page raise it" | Its second sentence is now "The path of each says whether they share one pull request." where the file of each is known |

### D-7 — gh-stack

The owner uses gh-stack on GitHub. The Agent can use it there in a later slice, not specified here. The plan does not depend on it.

A gh-stack stack is [one line](../../../docs/using-gh-stack.md). A trunk with 18 branches on it is not one line. So the trunk and one path above it can be a gh-stack stack, and the others are ordinary
pull requests with the branch of the trunk as base. **Not verified** (no network): whether gh-stack points those others at `stage` after a merge, and what GitHub shows for them.

## Pull requests before and after

Measured on 2026-12-30 on the base of 03c-1 (`3e1fbcccb`), with the saved runs of 03f-4 drawn again without a network, before and after the change:

| Directory | Before | After | Why |
|---|---:|---:|---|
| juice-shop `.` | 14 | 20 | Seven major upgrades, each alone |
| juice-shop `frontend` | 7 | 7 | `ws` and `ethers` are linked |
| capital `frontend` | 25 | **26** | Two major upgrades. **Above 25.** 21 of them are forced versions, which this contract does not change |
| vuln-nextjs | 5 | 6 | Two major upgrades |
| vuln-symfony | 3 | 3 | |
| vuln-yarn-berry, vuln-yarn-classic | 4 each | 4 each | |
| DVWA `vulnerabilities/api` | 2 | 2 | |
| capital `.`, ThreatByte, Damn-Vulnerable-GraphQL-Application | — | — | Pinned Python packages have no order, so there is no plan |

No sample has a precaution, and none lost its plan. No recommended version changed. No sample shares a runtime, so the shared request needs a made-up record.

The saved records of the page are older and keep their steps: juice-shop `.` 16 → 20, its `frontend` 8, capital 24 → 25, vuln-nextjs 5 → 6, vuln-symfony 3, each Yarn sample 4, python-eol-plan 4.

## Existing tests and saved outputs that change

The owner approves this table before any of it is touched. **Each line of 03c-1 was done and run** with the code of 03c-1 on its base, `3e1fbcccb`, together with the changes that 03f and 13 wait for. A test that is not here MUST NOT change; if one fails, [stop](#order-of-work-and-stop-conditions).

### Slice 03c-1: major upgrades, the order and the labels

**Saved files, 18 changed and 3 new**

| File | Exact change |
|---|---|
| `internal/remediationplan/testdata/records/F1.json` | billing, `runtime:engine`: before `option_b`, parent `option_b` → `common`, mark `migration` goes |
| `…/records/M1.json` | web, `forced:option_b:row-6/matcher`: parent `option_b` → `common`, mark `migration` goes |
| `…/records/M2.json` | parcels, `runtime:engine`: place `common` → `option_b`. Its parent stays `tests` |
| `internal/planpage/testdata/records/`, 7 files | `algorithm` 3 → 4 in all. In python-eol-plan, vuln-yarn-berry and vuln-yarn-classic nothing else |
| of these: capital | `option_b` → two `major:option_b:…` (`cypress`, `start-server-and-test`). `runtime:node` after `common` and on it, place `option_b`. 13 forced versions of `option_b` stand on `common`, mark `migration` goes |
| juice-shop | `.`: `option_b` → five `major:option_b:…`; `runtime:node` and 8 forced versions on `common`, mark `migration` goes. `frontend`: `runtime:node` after `common` and on it, place `option_b`; the forced `minimatch` on `common` |
| vuln-nextjs | `option_b` → two `major:option_b:…` (`next`, `mongodb-memory-server`). The forced `minimatch` on `common` |
| vuln-symfony | `runtime:php` after `common` and on it |
| `internal/planpage/testdata/work/`, 4 files | `verademo.json`: `algorithm`. The three `*.work.json`: `plan_sha256`. `juice-shop.work.json`: the entry `option_b` of `.` → five entries, one for each new unit, each with its own number and address |
| `audit/internal/plansteps/testdata/{capital,juice-shop,vuln-nextjs,vuln-symfony}/plan.jsonl` | The same units as above. `TestSamplePlans` writes them with `-update` |
| `audit/testdata/remediation-plan/expected/4/` | **New:** `DVWA.json`, `ThreatByte.json`, `node-ordering.json`, written by `TestPlanBytesChangeOnlyWithAlgorithm` with `-update`. Folders 1 to 3 stay |

**Tests of the planner, 7.** With these changes and the three records above, the whole package passes.

| Test | Exact change |
|---|---|
| `TestUnitsStandInOrder` | `runtime:motor` after `common` and on it. `forced:option_b:bf` on `common`, without `migration` |
| `TestRuntimeStandsBelowWhatNeedsIt` | F1: `runtime:engine` on `common`, before `option_b`, without `migration`. The case `w1`, `w2`: the same, and `option_b-on-runtime` → `major:option_b:w1` and `major:option_b:w2` |
| `TestUnneededRuntimeStandsBeside` | The case with a removal: `runtime:engine` after `common` and on it, not on `removals` |
| `TestForcedVersionsStandApart` | `forced:option_b:g` on `common`, without `migration`. **Three cases that are refused today get a plan:** `f` waits and needs `g`, `g` does not wait (both on the runtime); `f` of Option B needs the common `g` (on `g`); `b, g, f` without a common step (`g` on the runtime, `f` on `g`) |
| `TestRuntimeNeedIsReadOrOpen` | The unit of `mail` is number 5 and not 4: `p.Units[3]` → `p.Units[4]` |
| `TestEveryFactOfACommonStepIsComparedOrPlacesNothing` | **Not in the first list.** It asks that each field of a step is named: `OrderUnknown` is a new one |
| `TestRecordsWrittenByHand` | None. It reads the three records |

**Tests of the adapter, 1:** `TestSamplesShowTheirFacts`. juice-shop `.`: the raise stands on `common`, not on `option_b`. juice-shop `frontend`, capital and vuln-symfony: the helper `beside` asks that the runtime stands on `common`, not on the tests. `TestSampleRecords` and `TestSamplePlans` keep their code and read the changed files.

**Tests of `audit/cli`, 2. Not in the first list.** The peers of D-1 come from `raw/remediation-inputs.json.gz`, so a plan is made from that file too. `TestPlanRebuildNamesTheFile` names it. `TestPlanWithoutRawIsNotChecked` gets two cases: when that file is missing or damaged, `audit report` keeps the saved plan and its page.

**Tests of the page, 16**

| Test | Exact change |
|---|---|
| `TestWholePageIsRetold`, `TestCasesThatNoOtherRecordShows`, `TestForkSaysWhatANewRuntimeBrings`, `TestChoice`, `TestWorkStandsInItsBox` | They use the helpers of `retell_test.go` and `recount_test.go`. `pathOf`: the order of the record, the majors of a place in one step, no optional step. `boxText`: the label line. `notesOf`, `tradeOf`: the words of D-4. The card of the runtime |
| `TestWholePageIsRetold`, also | The list in `numbers_test.go`: "Stands on step", "Stands on pull request", "The next step needs it.", "need it.", "each one: no later step", "No later step needs them.", "is optional.", "Optional: ", "are optional.", "no step is known to need it." and "No change is planned. For" go. The phrases of D-4 come |
| `TestWorkStandsInItsBox`, also | "Stands on …, which was closed. Check whether it still holds without it." → the words after the work. `look` takes the first link outside the label line, because the label has a link too |
| `TestApprovedPagesAfterTheWork` | It needs the mockups, all six at once. Eight of its nine allowed differences go: after an `-update` no page has them, and the test asks that each one is used |
| `TestSentencesAfterTheWork` | Two rows: "Merge or close? The application" → "Merge or close? Your builds". Seen as a failure in "no forced one made". In "a runtime not made" it is a sentence that must be absent, so it would pass without testing anything |
| `TestForkNamesItsQuestion` | The label in the box: "planned existing tests Stacked on pull request 1 sieve", and the same for `press` |
| `TestForcedVersionsStandApart` | "of 16" → "of 20". Boxes with "Stacked on pull request 2". The new sentence in step 3. The forced versions of Phase 2 are step 6. At the end: `hook` comes after the runtime and the major upgrade, not before |
| `TestRuntimeStandsWhereTheRecordSays` | The column `optional` goes. Titles without "The next step needs it." and "No step is known to need it.". "Kiln 7 → 9" is stop 6, with "Pull request 9 and pull request 13 are stacked on it.". "Stands on step 2." → the sentence of a choice. Card of M2: "New build of Engine 8." Card of vuln-symfony: "PHP 8.1.x → 8.6.x" |
| `TestEveryPullRequestHasABox` | The path has no link today. Now links to a label on the same page are right, and all others stay wrong |
| `TestTestsOfEachPullRequest` | It cuts the title at " You can". It cuts at the first sentence of D-4. "2 packages for the major upgrades" → "3 packages for the major upgrades". The title "1 major upgrade on the new Kiln" goes: that upgrade is in the step of the majors now |
| `TestRuntimeShowsLineAndPublisher` | The row of the runtime of M2 is the second and not the third |
| `TestADecisionSaysWhatFollows` | juice-shop: the runtime is stop 4 and not 6. Both runtimes get the words of D-4 for the trade, the merge and the close |
| `TestAForcedVersionUnderAnotherOne` | "Stands on pull request 3 of 4." → "Stacked on pull request 3" |
| `TestAPageSaysNoMoreThanTheRecord` | Six rows. "not known whether it is enough": no "optional", and the runtime stands in Phase 2. "line is not known": the label before `rope`. "Phase 2 needs": "Pull request 6 is stacked on it.", and "close pull request 6 of 6 too". "of which Phase 2 needs one": the same with 7 of 7. "left out later": "needs the new version" in place of "cannot move without it". "an optional raise": Option B costs also a new Kiln version |

**Mockups, 7 changed:** all pages in `mockups/` except maple-shop get the label, the sentences, the head and the explanation; juice-shop and Java also other numbers. `TestApprovedPagesAfterTheWork` compares each page after the work with the page of its plan. So the three pairs MUST be replaced together,
in one `-update`, after the owner approved them. `no-fix-available-capital.html` is read by no test and is written by hand. maple-shop stays: 03f-5 can draw it.

**Why the planner and the labels are one slice (03c-1 and 03c-2 in the build order):** a run with the planner and the order alone, and the old words, already breaks 12 of the 17 tests and the approved pages. Two slices would change the same tests twice and ask the owner for two approvals of the same pages.

### Forced npm versions, on `planner-declared-override`

What changes against its base, `planner-python-set-page`. New tests are not listed.

| Test or file | Exact change |
|---|---|
| `TestOverrideCommandsScoped` | One entry for two old versions with one target in place of two. The check behind the commands is taken off before the comparison; `TestTheCheckOfAForcedVersion` tests it |
| `TestSetCommandsRenderWhole` | The install no longer ends the entry of the override set: the checks follow it |
| `TestDigestDoubtOnTheCountingRow` | It looks up its doubt by the reason, because each version forced with npm has one too |
| `TestNothingIsLostFromTheEvaluatorToTheRecord` | A forced version can raise the project's own declaration of that package, and one plan must do so |
| `TestWholePageIsRetold` and the other tests with the helpers of `retell_test.go` and `recount_test.go` | The words for the project's own dependency, for a count that holds only when no old copy is left, and for `declaration_covers_override` |
| Random plans of the page, `random_test.go` | Some forced versions are of a package that the project declares |
| `pnpm_commands_integration_test.go` | The helper `without` is `withoutLine`. Its name was taken, so the tests with the tag `pmintegration` did not compile |
| `audit/testdata/digest/joint/`, `vendored/`, `dependencies.jsonl` and `digest.md` | The forced package has its check and the doubt `forced_copy_can_stay`. Its count is `1?`. The entry of the set shows the check and what to do with a listed copy |
| `docs/samples/dependency-audit/juice-shop/report.html` | One entry each for `minimatch` and `tar`. The counts of the two override sets are `13?` and `4?`. Their entries show the checks |
| The draft of the plan's schema in `internal/remediationplan/testdata/` | The same new fields and reason as in `audit/schema/` |

### Slice 03c-3: the shared runtime

Corrected after the build (decided by the implementer on 2027-01-01, not yet seen by the owner). The first version said that no saved output changes. That did not count the rise of `algorithm`, which D-5
asks for, and a saved runtime has a file since 03f-1. No unit of a sample changed.

| Test or file | Exact change |
|---|---|
| The schema of the plan in `audit/schema/`, its copy in `docs/audit/schema/`, the draft in `internal/remediationplan/testdata/` | The three optional fields. `order_unknown` came with 03c-1 |
| `internal/remediationplan/testdata/shared-runtime.json` | **New,** made up: two directories of different ecosystems, one file. It stands beside the folder `records/`, because `TestSwappingTheEcosystemLabelChangesNoResult` and `TestRecordsWrittenByHand` read that folder as records of one ecosystem |
| `internal/planpage/testdata/records/`, 7 files, and `work/verademo.json` | `algorithm` 7 → 8. In python-eol-plan also `stated_file` |
| `internal/planpage/testdata/work/`, 3 files `*.work.json` | `plan_sha256` |
| `audit/internal/plansteps/testdata/python-eol-plan/plan.jsonl` | `stated_file` |
| `audit/testdata/remediation-plan/expected/8/` | **New:** three records, written by `TestPlanBytesChangeOnlyWithAlgorithm` with `-update`. Folders 1 to 7 stay |
| `TestQueryPlan…`, the case "future version" in `audit/cli/query_plan_test.go` | The number that no build knows yet: 8 → 9 |
| `TestInstallPlanRules` and `TestInstallPlanProgress` in `agent/install` | Six more sentences of three cards. None that stood there before this slice goes |
| `TestAnEntryComesBack` in `internal/remediationplan` | The reason of a closed entry beside a new one for the same change: `replaced` → `duplicate` |
| `zazzles.remediation.plan-work.v3.schema.json` in `audit/schema/` and its copy in `docs/audit/schema/` | One more value of `reason`: `duplicate`. Version 3 is not released |
| Published samples and mockups | None |

### What the first trial could not tell, and what the build showed

- **The peers are read.** They are part of what `facts_sha256` covers now, so that hash changes in new records. Reading the saved releases costs up to 0.7 seconds for each plan (juice-shop).
- **No sample has a precaution,** a major upgrade joined by its peers, or a step without updates below it. Made-up records test their words.
- `agent` and `tools` had no failing test. Nothing in `agent/`, `tools/` or `cmd/` reads the record of the plan today.

## Files and size

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check |
|---|---|---|---:|---|---|
| 03c-1 | `planner-one-upgrade` | The last slice before it in [the order](implementation-plan.md), 13-1 | 57 counted, 22 fixtures, 1 mirror | The owner's word on the table, then the mockups approved | Each major upgrade is alone, unless a fact links it. Each box has one of two labels |
| 03c-3 | `shared-runtime-request` | 03f-3, the last slice before it | 46 counted, 17 fixtures, 2 mirrors | `stated_by` of 03f-1 | One runtime request for two directories |

**Build order:** 03e, 03d-1, 03f-0, 03f-1, 03f-4, 13, then 03c-1 with 03c-2 in one pull request, 03f-2, 03f-5, and last 03c-3. The names 03c-1 and 03c-2 were the planner and the labels; [the table](#existing-tests-and-saved-outputs-that-change) says why they are one. The shared runtime keeps the number 03c-3.

Both are counted. 03c-1 is over the warning of 50 in [PR slices](../../../standards/pr-slices.md) and under the limit of 75. The three guides of Audit can be a slice of their own, after it: then 54 are left. The peers and the other facts of `needs` cannot go first without another change of `algorithm`.

| Slice | Files |
|---|---|
| 03c-1 | `internal/remediationplan/units.go`, `place.go`, `check.go`, `build.go`, `record.go`, three tests · `audit/internal/plansteps/links.go`, `actions.go`, `plansteps.go`, two tests · `audit/cli/plan_peers.go`, which reads the peers, `plan_output.go`, `candidate_evidence.go`, `query_bundle.go`, three tests · `internal/planpage/stack.go`, `groups.go`, `path.go`, `rows.go`, `work.go`, `decide.go`, `view.go`, `words.go`, `page.html`, `page.css`, ten tests · the schema · seven mockups and their README · the documents below |
| 03c-3 | `internal/remediationplan/shared.go` (new), `build.go`, `carry.go`, `check.go`, `record.go`, `work.go`, a new test · `plansteps.go`, a new test · `audit/cli/query_plan_units.go`, two tests · the schema of the work file · `internal/planpage/shared.go` (new), `stack.go`, `path.go`, `groups.go`, `rows.go`, `work.go`, `decide.go`, `list.go`, `view.go`, `warnings.go`, `words.go`, `page.html`, a new test · the cards `stack.md`, `dependencies.md` and `recovery.md` · the schema · the documents below |

**Documents that the build brings up to date:**

| Document | What |
|---|---|
| [The guide of the plan](../../../../docs/audit/guides/remediation-plan.md) | What "independent" and "stacked" mean. Why stacking can be necessary: a release that runs only on the new runtime, one lockfile. How to merge a stack on a host that does not point the next one at the main branch. What to do when one in the middle is closed. Its parts on the path and on "Decision required" |
| [How Audit works](../../../../docs/audit/how-it-works.md#the-dependency-remediation-plan) | The table of the order becomes that of D-2, with why the runtime comes early. "A new runtime version that no step is known to need stands apart and is optional" goes. The two reasons get the third, the precaution. The shared runtime |
| [Standard of the page](../../../standards/remediation-plan-page.md#independent-or-stacked) | The sentences in [the next part](#the-standard-of-the-page) |
| [Implementation plan](implementation-plan.md), [index](index.md) | Two slices in place of one |
| [03f](03f-runtime-sources.md) | "Optional" goes with 03c-1 and not with 03f-5, because a runtime with a number cannot be called optional. 03f-5 keeps "Recommended" and the dates |

### The standard of the page

With the labels of D-3 the section "Independent or stacked" holds, except for two sentences:

- "Independent: It can be merged or closed in any order". It can be merged at any time. When the tests are closed, all others must be built again.
- "The page MUST say which reason holds", for each stacked one. Removals and updates get no reason in their step. The head says that they come first.

One sentence is missing: what a merged or closed pull request says. It keeps the label of the plan.

## Language-specific conditionals

**None in the planner, the adapter and the page.** Ranges go through `RangeMatcher` of the ecosystem table, as today. A line is a field of the step. With the same facts, another name of the language gives the same units.

**One where the saved releases are read,** `releasePeers` in `audit/cli/plan_peers.go`. The run saves npm releases under `packages` and those of PyPI and Packagist under `registries`. An absent `peer_dependencies` means "not read" in
the first and "this registry has no such field" in the second, where the reader even refuses one. No common fact says which of the two it is, so the reader looks at where the release was saved. It then gives one fact with
one meaning for all: the peers that the release names, none, or not known. Without this branch each pair of Composer upgrades would be stacked as a precaution, although nothing is unknown.

## The five questions

1. **Pattern:** changes that can be decided alone should be delivered alone, and order comes only from need or from a shared base.
2. **Rule and cases:** D-1. juice-shop `.` (six apart), juice-shop `frontend` (two linked), a made plan with two that are not known.
3. **Every language:** yes. The planner owns it. `plansteps` reads the facts. No form needs reading by language.
4. **Simplest version:** each major step alone, without groups. It would split `ws` from `ethers`, and neither could be installed.
5. **How it fails:** a plan that cannot be placed is refused with `plan_not_placed` and the names of the steps. A missing link gives a request whose own tests fail. A missing fact is said on the page.

**Random plans.** Of 200,000 random plans 101,277 have a place before and after, and 1,089 more get one. Six lose it: in each, the two options state another line for one common step, and such a record
contradicts itself. Forks in which a third step needs two upgrades of the common part keep their place, because those upgrades stand in one line.

## Acceptance

| # | Slice | Criterion | Evidence |
|---:|---|---|---|
| 1 | 03c-1 | Two major upgrades without a link have two units. With each fact of D-1 they have one | `majors_test.go`; `links_test.go` in `plansteps`, one case for each fact |
| 2 | 03c-1 | An unknown peer stacks the later one on the earlier one and writes `order_unknown` | `majors_test.go`, `links_test.go` |
| 3 | 03c-1 | The runtime stands on the trunk and right after it, needed or not. Only what needs it, or what a waiting change needs, stands on it | `majors_test.go`, also over random plans |
| 4 | 03c-1 | In random plans, two major steps of one unit are always linked by `needs` | The same test |
| 5 | 03c-1 | The units of the samples are those of [the table](#pull-requests-before-and-after) | `TestSamplePlans` |
| 6 | 03c-1 | The order of the page is always a valid order to merge: no box stands on a later one | `TestEachBoxHasOneLabel` in `planpage`, also over random records |
| 7 | 03c-1 | A runtime that no step needs has a number. A major upgrade that needs the runtime is a box in the step of the majors | `states_test.go`, `stack_test.go` |
| 8 | 03c-1 | Records of algorithm 1 to 3 are read as before | The saved folders 1 to 3 |
| 9 | 03c-1 | Each box has exactly one label, and it agrees with `parent`: only the tests are independent | `TestEachBoxHasOneLabel`, `TestWholePageIsRetold` |
| 10 | 03c-1 | Need, choice and precaution each give their own words | `TestEachStackHasItsReason`: one made plan for each. `TestNoPackageStandsOnItself` |
| 11 | 03c-1 | After the work, the cases of D-4 give their words. The head, the box and the decision say the same of a closed one | `TestLabelsAfterTheWork`, `TestWhatNeedsAClosedOneIsClosedToo`, `TestAWholePullRequestFalls`, `TestTheHeadSaysWhatTheBoxesSay` |
| 12 | 03c-1 | The page names no host and no tool, and explains "stacked" once | `TestStackedIsExplainedOnce` |
| 13 | 03c-3 | Same file and target: one unit, a box in both directories, counted once | `TestProjectsShareTheRuntimeOfOneFile`, `TestEachProjectSeesTheSharedRuntime`, `TestASharedRuntimeIsReplayed`. In `planpage`: `TestSharedRuntimeOnThePage`, `TestThreeDirectoriesOnOneFile`, `TestSharedRuntimeInTheList`, `TestSharedRuntimeInRandomPages`, `TestMergeListAcrossDirectories` |
| 14 | 03c-3 | Other file, or no file known: two units. Other target: two, stacked | `TestWhatIsNotShared`, `TestTwoTargetsOfOneFileStandOnEachOther`. For a measured release `TestAMeasuredRuntimeIsNotShared` in `plansteps` and `TestPlanNamesTheFileOfTheRuntime` in `audit/cli`. In `planpage`: `TestTwoTargetsOnThePage`, `TestWhatClosingTheHigherTargetLeaves`, `TestTheRuntimeChangesHereToo`, `TestNoSharedRuntimeWithoutAFile` |
| 15 | 03c-3 | No update stands on the runtime. Without the runtime only what waits for it falls | `TestSharedRuntimeInRandomPlans`. In `planpage`: `TestSharedRuntimeAfterTheWork`, `TestWhatNeedsAClosedSharedRuntimeCountsAsClosed` |
| 16 | 03c-3 | A record with a wrong `shared_with` or `parent_project` is refused | `TestCheckRefusesAWrongShare` |
| 17 | All | Another ecosystem name with equal facts gives equal units | `TestSharingAsksNoEcosystem` |

## Order of work and stop conditions

1. The run is repeated on the base of 03c-1, and the table is corrected. The owner approves it.
2. The planner: records and tests first, then the code. Then the order on the page and its test helpers. Then the labels and words.
3. The coordinator shows the seven pages. After approval they are written with one `-update`. Only then is 03c-1 ready for review.
4. 03f-2 and 03f-5, then 03c-3.

**Stop and ask when:**

- a test or saved output changes that is not in the table
- a sample gets another number of pull requests than the table says
- the precaution stacks a request in any sample
- a sample or a hand-written record gets `plan_not_placed`
- the second pass of D-5 needs more than one parent for a unit
- 03f saves no file for a runtime

## For the owner

| # | Question | Recommendation |
|---:|---|---|
| 1 | May the tests and saved outputs of [the table](#existing-tests-and-saved-outputs-that-change) change? | Yes. The run is repeated on the real base first, and a new line comes back to you |
| 2 | capital gets 26 pull requests, 21 of them forced versions. Is that acceptable? | Yes for now. Fewer would mean forced versions together, which is another decision |
| 3 | `sanitize-html` and `@types/sanitize-html` get two pull requests. Is that acceptable? | Yes. No saved fact links them |
| 4 | May the updates of a second directory wait for those of the first, when both share a runtime upgrade? | Yes. One branch has one base |

Decided by the owner on 2026-12-29: the order of the runtime, two labels, one plan without a split.
