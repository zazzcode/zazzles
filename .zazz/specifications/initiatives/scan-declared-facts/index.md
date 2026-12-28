# Declared facts

[Specification history](../../index.md#declared-facts) · Code Scan · Started 2026-12-28

**State:** planned and specified on 2026-12-28. The [implementation plan](implementation-plan.md)
and [eight contracts](#specifications) are written. Nothing is approved and nothing is built.
**Owner:** the project owner.
**Branches:** the plan and every specification are on `scan-declared-facts-plan`, in one pull request
to `stage`. The implementation follows as a [stack on that branch](implementation-plan.md#pull-requests),
one active branch at a time in one worktree.
**Name:** the owner calls this initiative "Declared Facts". The two proposals keep their file names,
which say "unread code facts". Both mean the same thing.

## What it is

Code Scan meets a call or a name whose code it does not read: a function of a package, a class of a
framework, a builtin of the language. Today each reader holds such names in its own Go code and
decides by the spelling. This initiative builds one checked table for them. A reader proves where a
name comes from and asks the table. The shared rules decide what follows.

A **declared fact** is one checked statement of a closed kind about one symbol that the scanner
does not read. It applies only together with a proof of where the name comes from.

## An example

A Twig page of a Symfony project:

```twig
<p>{{ items|length }} results for {{ q }}</p>
```

`q` is a request value, and Twig escapes it. The escaping protects only if the scanner knows where
`q` stands on the page. That depends on what the filter `length` writes before it.

| | What the scanner does |
| --- | --- |
| Today | The PHP reader has the string `"filter length"` in a `switch`. Any filter of that spelling counts, in any project, at any version. Nobody recorded a check against Twig |
| After deliverable 04 | The reader says: a filter `length`, no import, and the project defines no such filter. The table has one row for that name, of the package `twig/twig`, checked at two versions. The project's `composer.lock` has the package at `v3.21.1`, inside the checked range. The record of `q` names the row, the version and the line of the lock file. The status is the same as before |
| After deliverable 05 | In a project without a lock file the row does not bind. `q` is `unknown`, with a gap that names the filter and the reason |

The same lookup later serves `htmlspecialchars` in PHP, `escape-html` in JavaScript and
`send_from_directory` in Python.

## Who benefits

| Who | What changes |
| --- | --- |
| A person who reads a report | A credit from library code names its row, its package and its version. A missing credit says why: no lock file, a version outside the range, two packages |
| The owner | Fewer wrong credits: a project function with the name of a builtin no longer gets the builtin's protection ([#809](https://github.com/zazzcode/zazzles/issues/809)), and a wrong fact is found by the check of its row before it ships. Fewer safe records in Review, where a checked row gives a field its place back |
| A person who adds support for a library | A few lines of data and a check, in place of reader code. A generated page lists every row for a person who does not read Go |
| A reviewer | One list of every place that credits today without a proof. Its first part is closed. Its second part, for what no kind of the table can hold, grows only with a justified specification |

## Where it will improve findings

The owner asked for this account on 2026-12-28. Each point says what is known, how it is known, and
how the [baseline of deliverable 09](implementation-plan.md#findings-metrics) measures it.

- **Wrongly Protected weaknesses. This is the strongest case.** Today the scanner credits
  protections by the spelling of a name.
  - A function of the project that is called `htmlspecialchars` gets the credit of the builtin
    ([#809](https://github.com/zazzcode/zazzles/issues/809)).
  - `md5($x, true)` and `strip_tags($x, '<a>')` are credited as safe
    ([#861](https://github.com/zazzcode/zazzles/issues/861), [#860](https://github.com/zazzcode/zazzles/issues/860)).
    This was read in the code and run with the builtin. It was not reproduced by a scan.
  - Until [#788](https://github.com/zazzcode/zazzles/pull/788) merged on 2026-12-28, `stage`
    credited all 15 escaped Twig fields of vuln-symfony without knowing where they stand. Today it
    credits none of them, and the seven Twig names still credit by their spelling on other pages.
  - A value from code that was not read can pass an escaping output, such as a helper that returns
    a `SafeString`, and the field is credited as escaped
    ([#804](https://github.com/zazzcode/zazzles/issues/804), [#819](https://github.com/zazzcode/zazzles/issues/819),
    [#300](https://github.com/zazzcode/zazzles/issues/300)). The record exists. Its credit is wrong.
  - The reviews of this plan and its contracts on 2026-12-28 found more places that credit by a
    name and that no list had: `get_param_as_bool` in `scan/internal/langpy/calls.go`, `digitGuard`
    with `phpDigitPatterns` in `scan/internal/langphp/sql_digit_guard.go`, `accountCall` in
    `scan/internal/langphp/recovery_delivery.go`, the arms for `fopen`, `readfile`, `file` and
    `unlink` in `scan/internal/langphp/calls.go`, and `apply` in
    `scan/internal/langphp/twig_functions.go` for the seven Twig names. They were read or probed.
    None was scanned on a sample. Deliverable 02 lists each one.

  Each of these can hide a real weakness as Protected. **How 09 measures it:** the records that
  leave Protected at each checkpoint, each with its reason, and, with a judged scan, the known
  weaknesses of a key that are Protected before and after.
- **Missed records.** The adding kinds give records that do not exist today, such as a template
  that is rendered from text in code ([#801](https://github.com/zazzcode/zazzles/issues/801)).
  **How 09 measures it:** the new records at a checkpoint, by `TestCompareApplications`. A weakness
  that has no record cannot be counted from a report: only an answer key shows that it is missed.
- **Noise from unknown library calls, with a qualification.** #300 measured one thing: when a
  value from unread code is kept `unknown`, the Django sample goes from 122 to 212 records, and
  the 90 more are Review records, mostly from calls of the object-relational mapper. So the safe
  rule costs noise, and rows for what those calls do can take it back. **The measured ceiling is
  small.** The saved reports of seven samples, of the scanner at `676776b3d`, have 985 records in
  Review. A fact about a callee could move 334 of them, 61 of those name a library or a builtin in
  a gap, and on 33 that callee is a listed blocker
  ([the census](implementation-plan.md#the-gap-census), verified independently). Of the libraries
  that the proposal identified, only `DOMPurify.sanitize` blocks a record, on 2 records: the
  readers credit the others already. The candidates are builtins such as `Number`.
  **How 09 measures it:** the census, before and after, as records in Review for each unread
  callee that is a blocker.
- **More requests to the decision model, and more findings only where the weakness is real.** The
  owner's thought: "missed records will send more requests to the judge so ideally that would
  result in more findings".
  - **A new record is judged.** Every record whose status an answer can change is sent, and a
    scan has no cap ([records that are not sent](../../../architecture/decisions.md#records-that-are-not-sent),
    [judge every finding](../../../standards/scan-design.md#judge-every-finding)). Equal records
    are judged once (`EquivalenceSignature` in `scan/internal/judge/equivalence.go`). So each new
    record of an adding kind is at most one more paid request for each scan.
  - **A record whose credit is withdrawn** is the same record with other evidence. It is one more
    request only where a scanner rule had settled it without one. Its status can change either way.
  - **A request is not a finding.** Only a Confirmed vulnerability, a Confirmed data exposure and
    a Poor practice are findings ([the statuses](../../../architecture/decisions.md#the-statuses)).
    A new record becomes one only when the policy concludes it from the model's answer and no
    blocking gap is left. Otherwise it is one more record in Review.
  - So more records give more findings where the code is weak and the model confirms it, and more
    Review records where it is not. **How 09 measures it:** offline, the number of records that a
    scan would send. With a judged scan, the Confirmed records against the key.

## The goal is a measured change of the findings

The owner widened the deliverable on 2026-12-28: the first libraries of JavaScript and TypeScript,
PHP and Python are a part of it, and the findings on samples of all three groups must improve in
both directions. The plan fixes [the samples, the counts and the pass rule](implementation-plan.md#findings-metrics)
before any code. A first census of saved reports says where the gain can come from, and how large it can be: of
985 records in Review on seven samples, the rows can move a few dozen, most of them in the
JavaScript samples. The [scanner comparison](../../../../docs/scan/scanner-comparison.md) counts
22 wrong findings and 256 missed weaknesses on nine applications, and a row changes neither
number directly. The plan says [which meaning of "false positive"](implementation-plan.md#the-metrics)
each of its numbers uses.

## Limits

The plan states these plainly, because the owner's goal is more true positives and fewer false
positives ([what the owner gets](implementation-plan.md#what-the-owner-gets-and-when)).

- **Deliverables 01 to 04 change no status.** They build the table and prove the binding.
- **Deliverables 05 and 06 move records away from Protected.** It is the price of the rule on
  locked versions: a project without a locked, checked version loses the credit of these names.
  The owner decides 05 with a count, and 06 with decision 8.
- **On the sample vuln-symfony the table alone brings at most 2 of 15 escaped Twig fields back,**
  and only when the sample declares and locks the Encore bundle. About 7 more wait for
  [#864](https://github.com/zazzcode/zazzles/issues/864), which is not part of this initiative.
- **Request inputs, entries, access rules and data models of frameworks stay code.** So do what a
  check accepts and the words of grammars
  ([what the proposal does not cover](../../../proposals/unread-code-facts.md#what-this-proposal-does-not-cover)).
- **No fact comes from a model answer at scan time or from a file of the scanned project.**

## Boundaries

| Part | Owner |
| --- | --- |
| The table, the lookup, the saved fields, the standard and the moves of names in deliverables 01 to 08 | This initiative |
| What the owner decides, the options and the safety rule | The proposal [Declared facts](../../../proposals/unread-code-facts.md). It stays the record of the decision |
| Types, kinds, example rows, the wording for the standards, slice detail | The proposal's [implementation plan](../../../proposals/unread-code-facts-implementation.md). It is not moved: the plan here cites it by section |
| A PHP value with a declared scalar type counts as text | [#864](https://github.com/zazzcode/zazzles/issues/864). The row for `Twig\Markup` lands with it |
| One question for each unread callee in place of word lists | [#329](https://github.com/zazzcode/zazzles/issues/329) |
| Three wrong credits of today that the checks found | [#860](https://github.com/zazzcode/zazzles/issues/860), [#861](https://github.com/zazzcode/zazzles/issues/861), [#862](https://github.com/zazzcode/zazzles/issues/862). Deliverable 08 repairs a part of the first two |

## Work bundle

| Material | What it shows | Used by |
| --- | --- | --- |
| [Implementation plan](implementation-plan.md) (2026-12-28) | The deliverables in order, the shared decisions, the stack, the sizes, the measurement, and the decisions that wait for the owner | Every specification |
| [Proposal: declared facts](../../../proposals/unread-code-facts.md) (2026-12-27) | The purpose, the twelve decisions, the safety rule, where the table applies | The owner's sign-off; the shared decisions of the plan |
| [Proposal: implementation plan](../../../proposals/unread-code-facts-implementation.md) (2026-12-27) | The Go sketches, the ten kinds, the binding in each reader, the tests, the proposed wording | Each specification cites the section that it builds |
| [Inventory](../../../evaluation/unread-code-facts-inventory.md) (counted at `f726a044b`) | Every counted place with a name of unread code, and every place that can credit | Deliverable 02, which makes the list of known exceptions again at its own base |

## Specifications

The plan has the [table of the specifications](implementation-plan.md#specifications-to-write), with
the branch, what each depends on, and the models.

| # | Specification | State |
| ---: | --- | --- |
| 01 | [The table and the lookup](01-table-and-lookup.md) | Written, not approved, not built |
| 02 | [The standard and the list of known exceptions](02-standard-and-known-exceptions.md) | Written, not approved, not built |
| 03 | [The saved fields, both readers and the report](03-saved-fields-and-readers.md) | Written, not approved, not built |
| 04 | [The lock-file proof in the Twig reader, and the trial](04-twig-lock-proof.md) | Written, not approved, not built |
| 05 | [The seven Twig names leave the reader](05-twig-names-leave-the-reader.md) | Written, with a start gate: the count of 04 and decision 7 |
| 06 | [The two Encore rows](06-encore-rows.md) | Written, with a start gate: decisions 8 and 9 |
| 07 | [The builtin proof for PHP](07-php-builtin-proof.md) | Written, not approved, not built |
| 08 | [The builtins of PHP that credit, as rows](08-php-builtin-rows.md) | Written, not approved, not built |
| 09 to 17 | [The first libraries in three language groups](implementation-plan.md#phase-4--the-first-libraries-in-three-language-groups): the baseline and the census, the origin functions of JavaScript and Python, their first rows, trusted markup, render calls, the framework roots, the path receiver, and the rows that the census ranks | Planned. No contract is written |
| — | Arm M of the trial, a paid probe | Held. It needs the owner's word |

## Open decisions

The plan lists [every decision that waits for the owner](implementation-plan.md#decisions-for-the-owner):
the twelve of the proposal, each with the answer that the plan assumes, seven that the planning
added, seven that the contracts added, and nine that the owner's direction of 2026-12-28 added. No deliverable starts before the owner has answered the ones that block it.

## The combined check

One example is followed through every deliverable: the page above, in a project that locks
`twig/twig`. The plan says [which named test proves each step](implementation-plan.md#verification-and-review),
and what is compared before and after on which samples.

## Documents by date

| First recorded | Document |
| --- | --- |
| 2026-12-28 | [01 — The table and the lookup](01-table-and-lookup.md) (a contract; not approved, not built) |
| 2026-12-28 | [02 — The standard and the list of known exceptions](02-standard-and-known-exceptions.md) (a contract; not approved, not built) |
| 2026-12-28 | [03 — The saved fields, both readers and the report](03-saved-fields-and-readers.md) (a contract; not approved, not built) |
| 2026-12-28 | [04 — The lock-file proof in the Twig reader, and the trial](04-twig-lock-proof.md) (a contract; not approved, not built) |
| 2026-12-28 | [05 — The seven Twig names leave the reader](05-twig-names-leave-the-reader.md) (a contract; not approved, not built) |
| 2026-12-28 | [06 — The two Encore rows](06-encore-rows.md) (a contract; not approved, not built) |
| 2026-12-28 | [07 — The builtin proof for PHP](07-php-builtin-proof.md) (a contract; not approved, not built) |
| 2026-12-28 | [08 — The builtins of PHP that credit, as rows](08-php-builtin-rows.md) (a contract; not approved, not built) |
| 2026-12-28 | [Implementation plan](implementation-plan.md) (a plan; review passes 1 and 2 taken in, not approved) |
