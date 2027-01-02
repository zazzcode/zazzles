# Audit remediation planner 04b — The plan file and the work file

**Feature:** [Audit remediation planner](index.md) · **Integration branch:** `stage`, merged by a person
**Drafted:** 2026-12-30 (model: Claude Opus 5.6) · **State:** 04b-1 and 04b-1b are merged. 04b-2 is built on 2027-01-01, with the [texts for the Agent](04b-card-texts.md)
**Follows:** [the owner's decision O8](implementation-plan.md#two-files-each-with-one-job), [09a](09a-page-after-the-work.md) and [09b](09b-pull-request-list.md)

[Capability](#capability) · [Slices](#slices) · [Decisions](#decisions) · [Tests that change](#existing-tests-and-saved-outputs-that-change) ·
[Five questions](#the-five-questions) · [Acceptance](#acceptance) · [Open](#open)

## Capability

`remediation-plan.json` says what to do, and `remediation-work.json` what became of it. The page is a view of both, and the list at
its beginning is a copy of the work file. So a person, a tool and the Agent write one form.

The owner, 2026-12-30: "so the HTML can be driven from the JSON, and the agent instructions use the same JSON", "let's implement
this first before we build more on the remediation process", "and make sure it is documented in our reporting documentation on how it works".

## Slices

| Slice | What it does | Needs |
|---|---|---|
| 04b-1 | One form for the work file and the list, one reader, and the guides | 09a, 09b |
| 04b-1b | The published schema of the work file, a sample after the work, and the whole flow in "How it works" (owner, 2026-12-30: "all this needs to be documented, with reference to sample JSON and HTML") | 04b-1 |
| 04b-2 | The Agent writes the work file after each pull request, and draws the page again with `audit plan draw` ([D-5](#d-5--the-agent-writes-the-progress) to [D-7](#d-7--a-plan-that-cannot-be-read)) | [04](implementation-plan.md#the-specifications); the owner's word on the card texts |

04b-1 changes nothing under `agent/`, and neither the plan record nor its schema or `algorithm`.

## Decisions

### D-1 — The list is the record

The page has a document of `zazzles.remediation.plan-work/v2`, with an entry for each planned pull request. The type is `Work` in
`internal/remediationplan`, and the types `List` and `Listed` are gone. The [reference](../../../../docs/audit/reference/records.md#the-record-of-the-work) has each field.

| Was in only one of the two | Now |
|---|---|
| `planned` (list) | A state of the record. Such an entry is the same as none, but for its note |
| `status` (list), `state` (record) | `state` |
| `note` (list), `reason` (record, only for `not_made`) | `note`, for each state. With `not_made` it says why |
| `tests`, `read_at`, `ecosystem`, `unit` (record) | In both |
| `name`, `title`, `about` (list) | Optional in both, for the reader. Nothing is decided from them |
| `id`, `directory` (list) | Gone. `dir`, `ecosystem` and `unit` name the entry, as in the plan. The `template` of the page has the box of each |

**Each entry has the same keys**, but for the optional ones. So one that is copied and changed is complete.

*Rejected:* two forms with a converter, because each new field is then added three times; and one flat list, because each entry then repeats
`dir` and `ecosystem`.

### D-2 — The number can come from the address

A person who writes an address into the page gives no number. So `number` can be left out when the address ends with it, such as
`/pull/123`. An address without a number at its end needs the key. When both are there, the key wins: on some hosts the address ends with
something else. An empty address with a number stays allowed, as in 09a.

### D-3 — One set of rules

`Work.fits` in Go checks both. The script of the page asks for the same rules, because it runs without Audit. `audit report` therefore
refuses a list with a mistake: page and plan stay, one line says why, exit 3. Before, it carried the mistake over.

- The form of an address has one owner, `AddressForm`. The page hands it to its script, so there is no second one. It is a closed
  form: known characters are taken, and all others are refused.
- The page also hands its script the fingerprint of its own plan. So a list from an older page is refused, although its IDs can fit.
- **The script checks only what a box shows:** which box an entry is about, `state`, `number`, `url`, `tests` and `note`, and that the list is about its plan.
  Everything else is left to `audit report`, because it changes no box or the JSON reader of a browser does not show it. Examples are a key given twice, an
  unknown or empty key, a number written as `7.0`, another `schema`, a missing `read_at`, a `title` that is no text, and a project that stands there twice or without a plan.
  `TestListHasOneRule` gives one table to both.
- A message names a key by its place without a slash before it. With one, Audit takes it for a path of the machine and does not print it.
- **A list that is not found is not "no list".** A page with a script has one. When it does not stand where Audit writes it, or the page is no longer
  UTF-8, another tool changed the page, and `audit report` leaves the page as it is.

### D-4 — Pages and files of before

| What stands in the folder | What `audit report` does |
|---|---|
| A page with the list of 09b that nobody changed | Draws the page again |
| Such a page with changes | Leaves it, prints one line that begins with `list:` and names `remediation-work.json`, exits 3 |
| A `remediation-work.json` of `v1` | Refuses it as another schema. Nothing in Zazzles ever wrote one |

*Rejected:* taking the changes over. A note of 09b does not say whether the tests passed, so the result would be invented.

### D-5 — The Agent writes the progress

After each pull request the Agent changes its entry in `remediation-work.json` in the [plans folder](../scan-remediation/00-plans-folder.md), and runs
`audit plan draw`. A later session reads the same file, corrects the states from the host and goes on with the plan. The owner
approved the [texts](04b-card-texts.md) on 2027-01-01.

- **No command writes an entry.** The Agent edits the JSON, and `audit plan draw` checks it. A command would be a second way in with rules of its own.
- **"Nothing to do" is `not_made` with a note,** not `planned`: the page shows the choice between two options only when no planned pull request
  waits. So the guide and the schema no longer say that `not_made` always means a failure.
- **Audit asks no host.** The page says when the states were read, and a merge shows after the next run of the Agent.

### D-6 — One real pull request can stand for several planned ones

[One rule of `stack.md`](04-card-texts.md#stackmd-5-what-a-draft-stands-on-the-one-rule) makes one draft out of two that need each other, and projects that take their runtime from one file share its draft. Until now the
second entry was refused, because the first had its number. Now several entries can have one number or address when their number, `url`, `state` and
`tests` are exactly the same. Each can have its own note. Anything else is refused as before: then one of the entries is a mistake.

Go and the script of the page have the same rule, and the message says what to do. *Rejected:* a field that names the other unit. It would be a third place
that says what the number already says.

### D-7 — A plan that cannot be read

When `remediation-plan.json` in the plans folder cannot be read, for example because of its rights or because it is over 16 MiB, `audit query plan` gives the cause, and no longer
advises `audit plan save`: that command refuses this file too, because nobody can say whose plan it is. The same holds when nobody may read the folder itself.

### D-8 — One that was not made has no branch

Decided by the lead on 2027-01-01 after review pass 1 of 04b-2, and **not yet seen by the owner**. Until 04b-2, "not made" meant that the work failed. The Agent also writes it for
work that is held and for work that was not needed, such as tests that already run. The page then told the owner to build good pull requests again, or to close them.

- **Not made:** there is no branch, so nothing stands on it. The page passes over it, as over a merged one: "Stacked on pull request 1. Pull request 2 below it was not made."
  It asks for nothing because of it. When the plan says that the upper one needs it, the box adds: "The plan says that this one needs it, so read there why." Pull requests above it that nobody began stay "planned", until the Agent says what became of them.
- **Closed: one rule for the whole chain.** One that needs a closed one has to be closed too, and then it counts as a closed one. Each other one above is built again without every closed one below it, however
  far down. Else a refused change comes back with the next merge. The Agent does this in the next session, as `stack.md` says: new base, merge it in, and one commit that takes out the rest. No published branch is
  rewritten, and no second pull request is needed. The page names every such pull request in the box. (Review passes 1 to 3 each found one more form, so the rule no longer speaks of a place in the chain.)
- **The words for one above a closed one** are true before and after it was built again: "Merge this one only after it was built again without that one." Until now they were "This one cannot be
  merged as it is: it must be built again without that one." The page cannot see whether that was done. The note of the entry says it. The words above the path are of the same kind:
  "What is stacked on a closed one must be built again without it, before you merge it." The label stays that of the plan.

*Rejected:* a field or a state for "nothing to do". A held one and a failed one have no branch either, so the page would still be wrong for them. The note says which of the three it is.

## Existing tests and saved outputs that change

In the eleven `remediation-plan.html` of the samples only two messages, the script and its hash change, by D-6. 04b-2 changes these tests, all by D-8:

| Test in `internal/planpage` | Held | Holds now |
|---|---|---|
| `TestLabelsAfterTheWork` | One above a "not made" one must be built again. "This one cannot be merged as it is: …" | It stands on the nearest one that was made. "Merge this one only after …". One more case |
| `TestWhatNeedsAClosedOneIsClosedToo` | What needs a "not made" one must be closed too | Only what needs a closed one |
| `TestTheHeadSaysWhatTheBoxesSay`, and the head in the first two | "Those stacked on it must be built again without it." Only for those directly above | "What is stacked on a closed one must be built again without it, before you merge it." Every closed one is named |
| The decision before the work, in `TestWhatNeedsAClosedOneIsClosedToo` | "The other one stacked on it must be built again without it." | The same sentence as above the path |
| `TestChoice` | One above a "not made" one stands under "Check first" | It stands under "Review and merge". Only one above a closed one stands under "Check first" |
| The second telling of the page (`retell_test.go`, `work_test.go`) | The same as the page | The new rule, written a second time |

The rows below are those of 04b-1.

| What | How | Why |
|---|---|---|
| `internal/planpage/list_test.go`, `audit/cli/plan_list_test.go` | The new form; more cases for tests, numbers and notes | D-1 to D-3 |
| `internal/remediationplan/work_test.go` | `reason` is `note`, each entry has all keys. "Merged with a reason" was refused and is now allowed | D-1 |
| `internal/planpage/work_test.go`, `work_styles_test.go` | One that was not made has the keys of D-1 | D-1 |
| `TestWorkHostileText` in `work_styles_test.go` | An address with markup is now refused. The one that is drawn has other marks of HTML | D-3 |
| `TestWordsStandInTheCatalog` | One more text that a machine reads, `<script` | D-3 |
| `TestWorkOfAnotherLabel` in `sentences_test.go` | Compares what a reader sees, without the list, because the list now names the ecosystem | D-1 |
| Three `*.work.json` under `internal/planpage/testdata/work/` | The new form with the same values | D-1 |
| `TestSchemaKeywordSubset` | One more schema in the list | 04b-1b |
| Ten `remediation-plan.html` of the samples | Only the list, the words of the script, the script and its hash | D-1 |

The approved pages after the work do not change.

## The five questions

1. **Pattern:** the same facts saved in two forms.
2. **Rule:** one type and one reader; the page has a copy. Cases: a plan nobody began, a plan with some entries, a plan with two options.
3. **Every language:** yes. `internal/remediationplan` and `internal/planpage` own it. Nothing asks for a language or package manager, so there is
   no language-specific conditional.
4. **Simplest version:** this one. Leaving two forms would have cost no code now, and the Agent would have to know both.
5. **How it fails:** the page shows one message with each wrong entry, or `audit report` prints one line and exits 3.

## Acceptance

| # | What holds | Test |
|---:|---|---|
| 1 | The list of a page after the work can be saved as the record, and gives the same page | `TestListHasEveryPullRequest` |
| 2 | Each entry names its project and unit as the plan does, and leads to its box | The same |
| 3 | An entry with `planned` changes nothing but its note | `TestPlannedInTheWork` |
| 4 | Go and the script refuse the same mistakes: state, tests, address, number, a doubled one, note | `TestWorkRecord`, `TestListScript`, `TestListHasOneRule` |
| 5 | A page that is drawn again keeps every value, also when only a note or `read_at` was written | `TestListIsKept`, `TestReportKeepsTheList`, `TestBegun` |
| 6 | A page of before is drawn again, or refused with the name of the file | `TestListIsKept` |
| 7 | The guides say who writes which file, and what the Agent does not do yet | Read by the reviewer |
| 8 | The published schema has the states, results, addresses and times of the reader. What it cannot say stands in its description. The list in every published page fits it | `TestSchemaOfTheWork` |
| 9 | The published sample after the work is what Audit draws from its two files | `TestAuditPlanningGalleryAfterTheWork` |
| 10 | The cards say when the Agent writes an entry, and each state in their table, with the address and the result that it names, is one that Audit takes. Their example too | `TestInstallPlanProgress`, new |
| 11 | A later session goes on with the saved plan, and the skill is found with "repair the dependencies" and "go on with the plan" | The same |
| 12 | Several entries can have one real pull request when all that is said of it is the same. Go and the script of the page agree, and the page says what to do otherwise | `TestOnePullRequestForSeveral`, `TestListWithOnePullRequestForTwo`, new |
| 13 | For a plan or a folder that cannot be read, no command changes the folder, and the query does not advise `save`. A mistake in the work file is named with its file | `TestPlanThatCannotBeRead`, `TestPlansFolderThatCannotBeRead`, new; `TestQueryFromThePlansFolder` |
| 14 | The guides say that the Agent writes the progress | `TestGuidesSayWhoWritesTheProgress`, new |
| 15 | Because of one that was not made, the page asks nobody to build again or to close one above it. A closed one still does | `TestLabelsAfterTheWork`, `TestWhatNeedsAClosedOneIsClosedToo`, `TestChoice` |
| 16 | A list of what to merge or close names a real pull request once | `TestListsNameAPullRequestOnce`, new |

## Open

- A new audit carries the progress over since [00b](../scan-remediation/00-plans-folder.md#d-4-audit-carries-the-work-over-00b). The record is `zazzles.remediation.plan-work/v3` there, with the list `earlier`.
- A refresh that reads the states from the host is slice 09.
