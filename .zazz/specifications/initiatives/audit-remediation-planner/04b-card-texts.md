# Audit remediation planner 04b — The texts for the Agent

**Belongs to:** [04b](04b-plan-and-work-files.md#d-5--the-agent-writes-the-progress) · **Approved by the owner:** 2027-01-01, as written here, except [these points](#changed-after-the-approval) · **Cards:** `agent/assets/remediate/`

The Agent reads the plan since [04](04-agent-reads-the-record.md). With these texts it also writes what became of each planned pull request, and a later session goes on from there.
One sentence of the order of a run came with them: "If work on a saved plan has begun, go on with that plan."

## 1. `dependencies.md`: new section after "Apply a plan row"

````text
## Write down what became of each pull request

The owner follows your work on the page, so keep it true. `remediation-work.json` beside the plan has one
entry for each planned pull request that was begun. Write or change an entry each time something happens to it:
its draft opens, its tests or its review end, you hold it, or the owner merges or closes it. Then draw the page again:

```sh
./.zazzles/bin/audit plan draw
```

Only the lead writes this file, in the checkout that has the plan. An entry stands in `requests` of its project:

```json
{"dir": ".", "ecosystem": "npm", "requests": [
  {"unit": "option_b", "state": "open", "url": "https://github.com/OWNER/REPO/pull/12", "tests": "passed", "note": ""}]}
```

`dir`, `ecosystem` and `unit` are those of the plan. Each time, set `read_at` to the time now in UTC, such as
`2027-01-01T12:00:00Z`, and read the states of your other pull requests from the host too. Change nothing else.

| `state` | When |
|---|---|
| `open` | The draft exists, and its tests or its review are not finished, or you hold it. For a held one, `note` begins with "Held:" and says why |
| `ready` | Its tests passed and its latest version passed the review. It stays a draft on the host: only the owner marks it ready there |
| `merged`, `closed` | The owner did it |
| `not_made` | There is no pull request. `note` says why in one line: what failed, "Held:" with the reason, or "Nothing to do:" with the reason. `url` is `not created yet` and `tests` is `not_run` |

- **`tests`** is `passed`, `failed` or `not_run`, for the latest version.
- **`note`** is one line of at most 500 characters for the owner. Use plain words and no secret.
- **One pull request for two planned ones:** give both entries the same `url`, `state` and `tests`.
- **Two pull requests for one planned one:** the entry has the last of them, and `note` names the others. It is `ready` or
  `merged` only when all of them are.
- **Drafts only as local branches:** leave the entry out. Name the branches in your final message,
  and say that the page does not show them.
- **Work that the plan does not have,** such as a removal that you found, has no entry. Name it in the overview.

If the command refuses, the page stays as it was. Correct the entry that the message names, and run it again.
````

## 2. `recovery.md`: new section at the beginning

````text
## Go on with a saved plan

Do this when somebody says "go on with the plan", and whenever `./.zazzles/bin/audit query plan` finds a plan and its
`remediation-work.json` has entries:

1. Read the state of each pull request in that file from the host. Correct the entries and
   [draw the page again](dependencies.md#write-down-what-became-of-each-pull-request). Look also for
   local branches of drafts that were never published, and do not do their work again.
2. Correct [every draft above a closed one](stack.md#what-a-draft-stands-on), also one that is `ready`, unless its `note` says
   that this was done.
3. Go on in the order of the plan with the first planned pull request that has no entry, is `open`, or has a `note` that begins
   with "Held:". For one that is `open`, do what its checks and reviews ask for. Pass over a held one unless its reason is gone.
4. Leave the others. Do not make a closed one again: the owner decided.
   What stands on a merged one now stands on the branch into which it was merged.
5. Save no other plan while this one has open work.

The work record in `.zazzles/runs/`, as below, has more details, but another computer does not have it. The plan and the pull
requests are then enough.
````

## 3. `SKILL.md`, the description that a coding agent reads to choose the skill

Today: "Use it to plan, review, verify and resume work on Audit findings" becomes:

````text
Use it when someone says "repair the dependencies" or "go on with the plan", and to plan, review, verify and resume work on Audit findings
````

## 4. `SKILL.md`, "Publish each draft as soon as its unit is done": one more sentence

````text
Then [write down what became of it](references/dependencies.md#write-down-what-became-of-each-pull-request), so that the
owner's page shows it.
````

## 5. `SKILL.md`, "Before your final message": point 6

````text
6. Every planned pull request has its entry in `remediation-work.json`, except a draft that is only a local branch, and the page
   is drawn after the last change. Proof: the path that `audit plan draw` printed. Name this page in your final message.
````

## 6. `SKILL.md`, the index: one more row under "Audit: packages and runtimes"

````text
| A plan is saved in the project, or someone says "go on with the plan" | [Go on with a saved plan](references/recovery.md#go-on-with-a-saved-plan) |
````

## 7. `stack.md`, "What a draft stands on": the first points

````text
- **A unit without a draft,** because there was nothing to do, its work failed or it is held: what stood on it stands on its `parent`.
  What needs a unit that failed or is held, is held with it. For a held runtime, that is each step whose `runtime.state` is `needed`.
- **A unit whose draft the owner closed** counts as one without a draft. So does each one that needs it, because it cannot be
  built again. Without a draft it is `not_made`. With a draft, write "Held: it needs PR #N, which was closed. Please close this
  one too" into its `note`, and do no more work on it.
- **Free each draft that stays from all of those below it,** also one that is `ready`. Go from the lowest one up:
  1. Point it at the nearest draft below it that stays, or at the branch into which that one was merged.
  2. Merge this new base into it.
  3. Take out what it still has of their changes with a new commit. A published branch is never rewritten.
  4. Proof: `git diff` against the new base shows only its own change. Then test and review it again, and write
     "Built again without PR #N" into its `note`. N is the real number, and each closed one is named.
````

## 8. Texts for 00b

With [00b](../scan-remediation/00-plans-folder.md#d-4-audit-carries-the-work-over-00b) Audit carries the progress over to a new plan. The owner approved two texts for it word for word.

`dependencies.md`, "Run Audit": the sentence "If it says that the new plan is `remediation-plan.next.json`, work on an earlier plan has begun: go on with that earlier plan." becomes:

````text
If work on an earlier plan has begun, it carries the entries over that still fit, and lists the others as `earlier`. Close no pull request because of that list: name it in the overview, and the owner decides.
````

`recovery.md`, "Go on with a saved plan": the last point of [section 2](#2-recoverymd-new-section-at-the-beginning) becomes:

````text
5. Save a new plan only when the owner asks for a new audit, or when every planned pull request is `merged`, `closed` or `not_made`. Audit then carries your entries over.
````

## Changed after the approval

**Not yet seen by the owner.** The lead decided it overnight on 2027-01-01, as the owner asked.

| Where | Old | New | Why |
|---|---|---|---|
| `SKILL.md`, "Before your final message", point 6 | "Every planned pull request has its entry, and the page is drawn after the last change." | "Every planned pull request has its entry in `remediation-work.json`, except a draft that is only a local branch, and the page is drawn after the last change." | The card "Write down what became of each pull request" says to leave out drafts that are only local branches. The word "entry" has no link now, because `TestInstallClosingCheck` holds the links of this list. The paragraph "Publish each draft as soon as its unit is done" links to the card |
| `dependencies.md`, state `open` | "… and its tests or its review are not finished" | Added: "or you hold it. For a held one, `note` begins with "Held:" and says why" | A draft that exists and is held had no state (review pass 1 of 04b-2) |
| `dependencies.md`, state `not_made` | "what failed, or "Nothing to do" with the reason" | "what failed, "Held:" with the reason, or "Nothing to do:" with the reason" | The same |
| `dependencies.md`, local branches | "Name the branches in your final message." | Added: "and say that the page does not show them" | The page shows such work as not begun |
| `recovery.md`, step 1 | | Added: "Look also for local branches of drafts that were never published, and do not do their work again." | A later session would have done that work twice |
| `recovery.md`, step 2, new | | "Correct every draft above a closed one, also one that is `ready`, unless its `note` says that this was done." | Nothing said who does it. A merge would have brought the refused change in |
| `recovery.md`, step 3 | "the first planned pull request that has no entry or is `open`" | "the first planned pull request that has no entry, is `open`, or has a `note` that begins with "Held:"." Added: "Pass over a held one unless its reason is gone." | A later session would have gone back to a held draft each time, and never to held work without a draft |
| `recovery.md`, step 4 | "Leave those that are `ready`, `merged`, `closed` or `not_made`." | "Leave the others." | Shorter, and right for a held one |
| `stack.md` | "A unit without a draft, because there was nothing to do or it is held"; "What needs a held unit is held with it." | "… because there was nothing to do, its work failed or it is held"; "What needs a unit that failed or is held, is held with it." | Failed work was missing |
| `stack.md` | | The two points on a closed draft in [part 7](#7-stackmd-what-a-draft-stands-on-the-first-points) | One rule for everything above a closed one (review passes 2 and 3) |
| `recovery.md`, "Go on with a saved plan", new point 6, with 00b | None | "An entry of `earlier` that is `open` or `ready` with the reason `replaced`: the new plan has other steps for the same planned pull request. Change that draft to the new steps, and write its entry in `requests` again. Do not open a second one. Pass over a held one, as in point 3. Name all the others in the overview: only the owner closes them." | No card said what to do with an open draft whose steps the new plan changed. The Agent would open a second one for the same planned pull request |
| `recovery.md`, "Go on with a saved plan", new point 7, with 00b | None | "`save` names a `merged` or `not_made` one that the new plan still asks for: see whether the audited commit has its merge, and whether its `note` still holds. If the commit lacks the merge, audit one that has it. If the change is gone or did not help, or the `note` no longer holds, make it again, and write the new pull request into its entry." | Point 4 says to leave merged ones, so a repair that was lost again was never made (review of 00b) |
| `dependencies.md`, "Run Audit", with 00b | | Added after the approved sentence: "[Resume safely](recovery.md#go-on-with-a-saved-plan) says which of them you change." | The two cards disagreed on an open draft that is `replaced` |
