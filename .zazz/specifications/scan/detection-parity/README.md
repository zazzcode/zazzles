# Detection parity: one level of detection in JavaScript/TypeScript, Python and PHP

A plan of three packages of specifications, for a separate session. It closes the gaps between the languages in a general way, for
every application, with as little framework specific code as possible. Nothing in this folder is implemented yet.

**Owner's request, 2026-12-15.** Level out what each language detects. Build a general list of the missed patterns, then a plan and
specifications. Include Zazzles issue 224. Solutions are general, fast, and use the decision model as the judge. Parts that can be
merged and then stop.

## Goal

1. **General first.** The decision model and general patterns do the work, so that a new framework, database or library needs no
   scanner change ([contract, rule 0](contract.md#1-invariants);
   [scan design](../../../standards/general-detection.md#the-goal-general-patterns-and-the-decision-model)).
2. **Equal level.** The same code form gives the same kind of record in each language that has the form.
3. **Nothing silent.** Where analysis stops, the report says where and what lies behind it.
4. **Never less safe.** No known weakness is marked Protected, and no record is lost.

## Read

| File | For |
| --- | --- |
| [Patterns](01-patterns.md) | What is missed, in which language, why, and whether Go or the decision model has to change |
| [Shared contract](contract.md) | Rules for every specification: invariants, performance, tests, comparison, measurement, leading a package |
| [Standalone fixes](standalone-fixes.md) | Small fixes outside the packages, some of them needed first |
| [Specific code](specific-code.md) | What Code Scan knows by name today, and what can replace it |
| [Inventory](inventory.md) | Facts for each family and language, with file and line |
| [Final validation](90-final-validation.md) | The last wave: all sample applications, the unseen ones, samples and summary |

## The three packages

Each package ends in a good state of `stage`. The owner can stop after any of them. No specification needs a result of a later
package.

| Package | Goal | Specifications | Pull requests | Paid requests, at most |
| --- | --- | --- | ---: | ---: |
| [1 Following code](package-1-following-code/README.md) | Records that vanish today because the scanner stops reading: choice statements, callbacks, loops, objects, helpers, entries registered in a function or another module, scan time | 02 to 09, 11, 13 | 14 | 800 |
| [2 Records and access](package-2-records-and-access/README.md) | Who may act on a record that the request chooses, for any store and any library | 12, 14 to 18, 29 | 5, and 2 result pages of experiments | 1,100 |
| [3 Check families](package-3-check-families/README.md) | The families that Python lacks, and the same rule in all three languages | 19 to 26, 28 | 9 | 810 |
| [Standalone fixes](standalone-fixes.md) | Small fixes; some are needed before package 1 | S2 to S16 | 14, if none is done before | 150, and 80 for S13 to S16, which came later |
| [Final validation](90-final-validation.md) | All sample applications, two unseen ones, refreshed samples | 90 | 3 documents | 1,200 to 2,500 |

Order: the standalone fixes that a package needs, then 1, 2 and 3. The experiments of package 2 (17 and 29) change no scanner file and
may run while package 1 is built, once the owner approves their counts. Each package has its own smaller validation at its end.
[90](90-final-validation.md) is the last wave of the whole plan.

### What was cut from the first draft, and why

| Cut | Why | What stays open |
| --- | --- | --- |
| 10, evidence for each arm of a choice statement | It finds nothing new and changes judged requests (150 paid requests). [05](package-1-following-code/05-branch-paths.md) keeps every value that issue 168 asks to keep | The evidence part of issue 168, on the issue |
| 27, library name and version in the request | Evidence only, no record found or lost (150 paid requests) | Pattern 30, as a lead in the learnings |
| 04 section 4.4, one rule for limits in PHP deserialization | It moves records toward Protected and is unrelated to visible stops | Pattern 37, under "not in this plan" |
| 16 moved from package 1 to package 2 | Its facts are read only by 17 and 18. In package 1 it would ship a saved field that nothing reads | Nothing |
| The "nothing found" notice of 13 | It stands alone and is small | [S9](standalone-fixes.md#s9-a-web-project-without-entries-says-so) |
| 13c, Django, out of package 1 | It waits for the owner's Django sample application | Open after the plan; 13 section 7 describes it |
| 06b section 4.5 split into 06c | A change of its own: four producers read followed functions | Nothing |
| The table of the earlier session's fix queue | Its items are now in the specifications and standalone fixes | Nothing |

Together: 28 pull requests in the packages and 2,710 paid requests during their work, against 27 and 2,940 in the first draft. The
standalone fixes add at most 10 pull requests and 150 paid requests; four of them (S9 to S12) are new, from the reviews, the docs audit
and the lead.

## Go or decision model?

Of 39 patterns, 35 need the Go part, and 23 need nothing else. All 17 misses of the first round are Go: the model never saw them. So
the plan follows the code first, then recognizes the operation, then asks. The model gets one new question, about permission for a
record that the request chooses ([17](package-2-records-and-access/17-experiment-access-and-fields.md)), and one experiment about what
a call into an unknown library does ([29](package-2-records-and-access/29-experiment-package-operations.md)). Both have a fallback that
still shows the record. Details are in [the patterns](01-patterns.md#the-answer-to-the-owners-question).

## How success is measured at the end

Measured in [90](90-final-validation.md) on a frozen scanner. Pass rules are written there before the run.

| Measure | Today | Goal |
| --- | --- | --- |
| Known weaknesses missed in the twelve applications | 17 | at most 3 |
| Known weaknesses outside a check's form or language | 95 | about 27 |
| Known weaknesses marked Protected | 0 | 0 |
| Share of wrong findings | first round | not higher |
| Specific entries in the register | 86 | at most 71 |
| Scan time of the largest saved application | 38 to 57 seconds | at most 20% higher for each package ([contract, section 2](contract.md#2-performance)) |
| A handler with 40 optional filters | does not finish in Python and PHP | under 2 seconds |

Not in this plan: checks that exist in no language, new precise framework connectors, and the topics
[at the end of the patterns](01-patterns.md#not-in-this-plan).

## Decisions for the owner that span packages

Each package README has its own decisions. These hold for the whole plan.

| # | Decision | Recommendation |
| --- | --- | --- |
| 1 | Approve the split into three packages, the cuts above, and paid checks of at most 2,860 requests during the work (2,710 in the packages, 150 in standalone fixes), each specification under its own cap. The final validation (90) needs its own approval | Yes |
| 2 | Records of an unknown framework or library stop at Review | **Decided for routes of an unknown framework (owner, 2026-12-16): no.** An unsafe answer of the model is Confirmed, and the record is never Protected. For calls of an unknown library it stays at Review, until the owner says otherwise |
| 3 | Remove old framework code inside a package, once the comparison shows no loss | Yes. Otherwise both ways must be kept up |
| 4 | One or two worktrees for each package | One: the repository rules want no extra worktree for steps of one task. Finish lane A of a wave, then lane B. Two lanes at once save time and need the owner's word |
| 5 | Publish the report of vulnerable-python-app without a licence | No, unless its author agrees ([90](90-final-validation.md#6-published-samples)) |

## Risks

| Risk | Answer |
| --- | --- |
| A safe-looking conclusion from code that was half read | Contract rule 1.2 and its table of every step that could drop or settle something, tested with the change off and on |
| Scan time | 03 comes first. The second walk runs only where a noted form needs it; its cost is measured in 03. Each specification and each package has a time limit |
| Too many new Review records | Counts are limited in each specification and reported. Records are not hidden |
| An experiment fails | The record still shows, with the facts and without a request |
| A request change moves other answers | A new protocol for each changed record; unchanged requests keep their bytes; neutral control |
| No unseen application for JavaScript and PHP | Said in every result. The owner may add one |

## Change log

- 2026-12-15 · Package drafted at the owner's request. Analysis with synthetic offline scans; no paid request, no scanner change.
- 2026-12-15 · Lead: one worktree as the default; findings of the documentation check and issues 237 to 239 added.
- 2026-12-15 · Review 1: three packages; exceptions to "following only adds" named; 16 writes a new field; 20 before 19; 10 and 27 cut;
  one general rule for Python entries; gaps of the docs audit added.
- 2026-12-15 · Review 2: every merge structure listed and measured; 13a path shape (lead); 13c after the plan; 06c; S11, S12.
- 2026-12-15 · Review 3, lead's decision: two walks and an add-only merge (contract rule 1.2, built in 03) replace the rules against
  single forms; 15 owns the `operation_kind` request; one rule for old authorization contracts; counts corrected.
- 2026-12-15 · Review 4: the entry is fixed by the first walk; the key of the merge; 03 split into 03a and 03b; time limits set from a
  measurement.
- 2026-12-15 · Review 5, the owner's checkpoint: the key of the merge is the chain of enclosing helper calls.
- 2026-12-15 · Review 6 and the owner's decision: the merge compares operations, not call paths.
