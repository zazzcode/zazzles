# Declared facts

[Specification history](../../index.md#declared-facts) · Code Scan · Started 2026-12-28

**Purpose, in the owner's words, 2026-12-28:** "I also do not want any library or function names
hard coded — this is what we built this [for]", and "the idea was to centralize 'names' for
functions and libraries in the Go data structure instead of scattered through the code." The rows
stand in one Go file for each language. On the findings: "we need less 'review' and more
vulnerable or protected".

**State:** planned a second time on 2026-12-28. The owner agreed to a simpler approach:
[centralize first, tighten second](implementation-plan.md#the-approach-centralize-first-tighten-second).
The first plan is in git at commit `e5306342e`. The new plan is written and not approved.
The owner answered every open decision of the plan on 2026-12-28, and wants all of it worked on
over the next days: "do cheap items first but we will do all". Contract 09 is written. Contract
07 was written new and adopted, and is being corrected after its first review. Contract 08 is
being redesigned. The contract of the first slice is not written yet. Nothing is built.
**Owner:** the project owner.
**Branches:** the plan and every specification are on `scan-declared-facts-plan`, in one pull
request to `stage`. The implementation follows as a
[stack on that branch](implementation-plan.md#pull-requests), one active branch at a time in one
worktree.
**Name:** the owner calls this initiative "Declared Facts". The two proposals keep their file
names, which say "unread code facts". Both mean the same thing.

## What it is

Code Scan meets names of code that it does not read: a function of a package, a class of a
framework, a builtin of the language. Today each reader holds such names as quoted strings in its
own Go code, at 983 places. This initiative puts them into one typed table, with one rows file
for each language, and the reader asks the table where it compared strings. Each language file
has one table for each category, and a category is named after a weakness family of the scanner:
`command`, `sql`, `path`, `ssrf` and so on.

A **row** is a name as the reader matches it, a tag for what the reader uses it for, the data
that the reader held beside it, and a status: `unverified`, moved as it was, or `checked` against
the real library or language.

The work has two tracks.

| Track | What it does | What changes in a scan |
| --- | --- | --- |
| 1 · Centralize | Moves the existing names into the rows files, as they are. A test stops any new quoted name in a reader | Nothing. The output is byte-identical |
| 2 · Tighten | One small change at a time: a row checked against the real library, a binding by origin, a repair of a wrong credit | The records that the change lists, measured at a judged checkpoint |

## Two examples

**Track 1.** The Python reader holds 28 command calls, such as `subprocess.run` and `os.system`,
in a table of its own, reads the spelling of some of them at four more places, and names 16 of
them again in a second list. After the
[first slice](implementation-plan.md#the-first-slice-the-command-calls-of-python) they are 28
rows in `declared_facts_python.go`, the reader asks the table, and every scan is equal.

**Track 2.** On the sample vuln-nextjs two safe pages call `DOMPurify.sanitize` from
`isomorphic-dompurify`. The scanner records `sanitized`, the model answers `unknown`, and both
records stay in Review. The lead put it to the owner as "a checked row could clear them", and the
owner said: "this is exactly what I mean by increasing accuracy". That is the goal. Whether a
checked row changes the model's answer for these two records is not shown yet, so
[the demonstration](implementation-plan.md#t2-1--the-demonstration-dompurify) starts with a
cheap trial of the changed request.

## Who benefits

| Who | What changes |
| --- | --- |
| A person who adds support for a library | A few lines of data in one file, in place of reader code |
| A reviewer | One list of every name, and for each whether it was ever checked. The unverified rows are the list of what still rests on a spelling |
| The owner | The count of hard-coded names only falls, by a test. Records are decided where one checked row is what was missing |
| A person who reads a report | Fewer safe records in Review, and no wrong Protected from a name that was never checked |

## What it delivers, and what it does not

- **Track 1 moves no finding, by design.** Its measure is
  [centralization](implementation-plan.md#centralization): the names that left the readers.
- **Track 2 can decide at most tens of records, not hundreds.** In the judged run of 2026-12-28
  on the eight samples, 1,128 of 1,930 records are in Review and 41.6% are decided. On the older
  saved reports 33 Review records name a library or builtin call in their blocking evidence, 29
  of them on vuln-nextjs. That is an upper bound, not a count of records that such a call blocks ([the scale](implementation-plan.md#the-scale-said-plainly)).
- **The larger lever for "less Review" is outside this initiative:** 913 of the 1,128 were never
  sent to the model. [#350](https://github.com/zazzcode/zazzles/issues/350) and
  [#429](https://github.com/zazzcode/zazzles/issues/429) own them, and that work runs beside this
  one in its own worktree, `scan-issues-350-429`, as the initiative
  `scan-review-finding-reduction`.
- **The launch of version 1.0.0.** Nothing waits for it.
  [The order of work](implementation-plan.md#the-order-of-work): two cheap items first, then the
  first slice, contract 07 once its correction passes a fresh review, then the next moves of
  track 1 and the items of track 2 as their trials justify them.
- **A checked row with a proven origin may credit a protection**
  ([the rule](implementation-plan.md#the-rule-on-crediting); owner, 2026-12-28). No such row
  ships before the report says [what the Protected rests on](implementation-plan.md#what-a-protected-rests-on).
- **The general rule stays first.** A row is the known answer for a name. It is never needed to
  find a weakness.
- **Judged scans are approved** for this initiative with `gemini-decision-1`, for the baseline
  and each checkpoint (owner, 2026-12-28).
- **Package sources are downloaded for a check and never committed**
  ([the download rule](implementation-plan.md#the-download-rule); owner, 2026-12-28).

## Where it will improve findings

The owner asked for this account on 2026-12-28. The headline number is
[the decided share](implementation-plan.md#the-headline-number-the-decided-share): the records
that end as a finding or as Protected, against the records in Review, with each decided record
checked as right.

- **A safe record in Review because the scanner cannot vouch for a library call.** The two
  DOMPurify records are the first case, and a trial comes before anything is built for them.
  Builtins of JavaScript, such as `Number` and `JSON.parse`, are the next: 29 Review records of
  vuln-nextjs name such a call. How many of them a row would decide is not shown. Some would move
  toward a finding, not toward Protected.
- **Records that lost their place.** On vuln-symfony 14 XSS records went from Protected to Review
  between the saved report and the run of 2026-12-28. It is the named target for PHP, and most of
  its repair is [#864](https://github.com/zazzcode/zazzles/issues/864).
- **A wrong Protected.** A function of a PHP project with the name of a builtin gets the
  builtin's credit ([#809](https://github.com/zazzcode/zazzles/issues/809)). `md5($x, true)` and
  `strip_tags($x, '<a>')` are credited as safe
  ([#861](https://github.com/zazzcode/zazzles/issues/861), [#860](https://github.com/zazzcode/zazzles/issues/860)).
  The JavaScript reader trusts a name that a local hides
  ([#808](https://github.com/zazzcode/zazzles/issues/808)). A wrong Protected is worse than a
  record in Review.
- **How it is measured.** Contract 09 takes the baseline, and each change of track 2 is judged by
  [its pass rule](09-findings-baseline.md#d-5--the-pass-rule-the-three-gains-and-how-each-is-computed).
  The plan [ranks the candidates](implementation-plan.md#the-ordered-list) by the records that
  each can decide.

## Limits

- **A name can be moved more easily than it can be checked.** A method name with no proof of its
  receiver becomes a row, and stays `unverified` until the receiver is bound.
- **Not every name is in a table today.** Well under half of the 3,492 counted occurrences are.
  The rest are `switch` arms, comparisons and patterns, which move one function at a time
  ([where the approach is weak](implementation-plan.md#where-the-tag-approach-fails-or-is-weak)).
- **No fact comes from a model answer at scan time or from a file of the scanned project.**

## Boundaries

| Part | Owner |
| --- | --- |
| The table, the lookup, the rows files, the ratchet test and every move of names | This initiative |
| The goals, the safety rule and the options that were weighed | The proposal [Declared facts](../../../proposals/unread-code-facts.md) |
| The kinds, the proofs, the check of a row and the wording for the standards: the reference for track 2 | The proposal's [implementation plan](../../../proposals/unread-code-facts-implementation.md) |
| Records that were never sent to the model | [#350](https://github.com/zazzcode/zazzles/issues/350), [#429](https://github.com/zazzcode/zazzles/issues/429) |
| A PHP value with a declared scalar type counts as text | [#864](https://github.com/zazzcode/zazzles/issues/864) |
| One question for each unread callee in place of word lists | [#329](https://github.com/zazzcode/zazzles/issues/329) |

## Work bundle

| Material | What it shows | Used by |
| --- | --- | --- |
| [Implementation plan](implementation-plan.md) (2026-12-28) | The goals with their measures, the two tracks, the row and the lookup, the first slice, the roadmap, the ranked changes of behavior and the decisions that wait for the owner | Every specification |
| [Proposal: declared facts](../../../proposals/unread-code-facts.md) (2026-12-27) | The goals, the safety rule, where the table applies | The owner's sign-off; track 2 |
| [Proposal: implementation plan](../../../proposals/unread-code-facts-implementation.md) (2026-12-27) | The ten kinds, the binding in each reader, the check of a row | The contracts of track 2 |
| [Inventory](../../../evaluation/unread-code-facts-inventory.md) (counted at `f726a044b`) | Every counted place with a name of unread code | The roadmap of track 1 |

## Specifications

| # | Specification | State |
| ---: | --- | --- |
| 09 | [The baseline, the census and the sample fixtures](09-findings-baseline.md) | First. Written, not approved, not built. [Three amendments](implementation-plan.md#the-existing-contracts) follow from this plan |
| 20 | The table, the lookup, the ratchet and the command calls of Python | Track 1, the first slice. An [outline in the plan](implementation-plan.md#the-first-slice-the-command-calls-of-python). No contract is written |
| 21, 22 | The module operations of JavaScript; its output libraries and template engines | Track 1. [Outlines](implementation-plan.md#track-1--the-roadmap). No contract is written |
| 23 | The DOMPurify demonstration | Track 2. A trial comes first. An [outline](implementation-plan.md#t2-1--the-demonstration-dompurify). No contract is written |
| 07 | [The origin proof for a PHP function name](07-php-builtin-proof.md) | Track 2. Written new and adopted by the owner on 2026-12-28. Its first review found three faults. Built once the corrected prototype passes a fresh review |
| 08 | [The builtins of PHP that credit, as rows](08-php-builtin-rows.md) | Track 2. Written for the first plan. A redesign is in progress |
| 01 | [The table and the lookup](01-table-and-lookup.md) | Superseded by the first slice. A reference for the first checked rows |
| 02 | [The standard and the list of known exceptions](02-standard-and-known-exceptions.md) | Superseded. The list is not built |
| 03 | [The saved fields, both readers and the report](03-saved-fields-and-readers.md) | Returns in a slim form, by the owner's requirement: the saved reference on a record and the line of the report. To rewrite before the first checked crediting row |
| 04 | [The lock-file proof in the Twig reader, and the trial](04-twig-lock-proof.md) | Deferred |
| 05 | [The seven Twig names leave the reader](05-twig-names-leave-the-reader.md) | Deferred |
| 06 | [The two Encore rows](06-encore-rows.md) | Deferred |

Contracts 01 to 08 were written for the first plan and still cite its sections. The plan lists
[what each is now](implementation-plan.md#the-existing-contracts) and
[the links that no longer resolve](implementation-plan.md#not-verified).

## Open decisions

None today. The owner [answered N-1 to N-9](implementation-plan.md#answered) on 2026-12-28. The
next questions come with a contract, and the plan lists
[what waits for track 2](implementation-plan.md#waiting-for-track-2). An
[appendix](implementation-plan.md#appendix-the-decisions-of-the-first-plan) maps the 45 numbers
of the first plan to their state. No slice is built before its contract is reviewed and its open
questions are answered.

## The combined check

One example is followed through both tracks: `subprocess.run` from a quoted key to a row with
equal output, and `DOMPurify.sanitize` from a row of a catalog for which the model answers
`unknown`, through a trial of the changed request, to a checked row. The plan names
[the test that proves each step](implementation-plan.md#verification-and-review).

## Documents by date

| First recorded | Document |
| --- | --- |
| 2026-12-28 | [01 — The table and the lookup](01-table-and-lookup.md) (a contract; superseded, not built) |
| 2026-12-28 | [02 — The standard and the list of known exceptions](02-standard-and-known-exceptions.md) (a contract; superseded, not built) |
| 2026-12-28 | [03 — The saved fields, both readers and the report](03-saved-fields-and-readers.md) (a contract; to rewrite in a slim form, not built) |
| 2026-12-28 | [04 — The lock-file proof in the Twig reader, and the trial](04-twig-lock-proof.md) (a contract; deferred, not built) |
| 2026-12-28 | [05 — The seven Twig names leave the reader](05-twig-names-leave-the-reader.md) (a contract; deferred, not built) |
| 2026-12-28 | [06 — The two Encore rows](06-encore-rows.md) (a contract; deferred, not built) |
| 2026-12-28 | [07 — The origin proof for a PHP function name](07-php-builtin-proof.md) (a contract; written new and adopted on the same day, being corrected after its first review, not built) |
| 2026-12-28 | [08 — The builtins of PHP that credit, as rows](08-php-builtin-rows.md) (a contract; being redesigned, not approved, not built) |
| 2026-12-28 | [09 — The baseline, the census and the sample fixtures](09-findings-baseline.md) (a contract; not approved, not built) |
| 2026-12-28 | [Implementation plan](implementation-plan.md) (a plan; the second plan of the day, not approved) |
