---
last_updated_at: 2026-12-31
---

# Design principles

## The Bitter Lesson

> The "Bitter Lesson" is the observation that simple, general-purpose algorithms that scale with raw computing power consistently outperform complex systems built on human-crafted rules.

This is the owner's design philosophy for Zazzles (2026-12-27). When a new case seems to need
an exception, ask what a general method could do with more computation. Compare the results
on different cases and account for the cost. Keep the [correctness checks](#3-elegant-before-complex),
[work bounds](#4-nothing-fragile) and [permissions for paid work](../../AGENTS.md#credentials-and-live-model-calls).

The four principles below apply to every design, change and review. An agent brief for any
of those tasks MUST name this page as required reading (owner direction, 2026-12-24).

## 1. General before specific

**Start with a general algorithm.** You MUST look for a solution that covers the whole pattern
without code specific to a sample application, library, framework, database or driver.
In Code Scan, a library, framework, database or driver name MAY add precision. Finding the
weakness MUST NOT depend on that name. Add specific code only as a last step and explain
in the specification what the general algorithm cannot do.

For Code Scan, follow [the general rule first](general-detection.md#frameworks-and-libraries-the-general-rule-first)
and [the order of decisions](general-detection.md#when-something-is-not-detected).

## 2. One rule for every programming language

**In Zazzles, every language-specific conditional in shared code MUST have an explicit
[justification in the implementation contract](spec-hygiene.md#justifying-a-language-specific-conditional-in-zazzles)**
(owner decision, 2026-12-27). This includes reader selection and capability checks,
even when the result stays the same. The requirement applies equally to a direct
comparison and a helper that branches on language identity. Include a field or flag
that only one language can set under the schema, validation or implementation.
Seeing it in just one sample does not establish such a restriction. See the
[Audit contract example](../learnings/audit-java/shared-decisions.md#grouping-the-rationale).

Each contract covers the conditionals the change introduces, modifies or affects
indirectly. An unrelated edit in the same file requires no retrospective inventory.

A plain registration entry is data. Justify the selection rule once at its owner.
When an entry changes which behavior runs, name that effect in the contract and
cite the applicable rationale. A policy exception in a table still needs the same
justification as a branch in code.

For a shared policy decision, hold the typed facts, reference data, policy and any
model answer constant. Changing the language name alone MUST NOT change a status,
confidence, limit, reason, ordering or recommendation. Compare deterministic decisions
at that boundary. Independent model responses can vary. Explaining a conditional
does not waive the rule. The [Java runtime review](../learnings/audit-java/shared-decisions.md#what-changed-in-review)
shows how a language-specific observation can accompany a shared limit.

Language-specific algorithms and static application security testing (SAST) code MUST follow
the [existing package boundaries](../architecture/README.md#11-implemented-package-boundaries).
Put each rule in the [most widely shared layer that can express it correctly](../architecture/README.md#where-a-rule-belongs).
Keep language-specific reading in its language package. Follow the
[import directions for the shared core and language packages](../architecture/README.md#language-adapters-and-the-shared-core).

- Questions, facts, statuses and advice MUST be the same for every supported language ([one rule for every language](scan-design.md#one-rule-for-every-language)).
- A language reader establishes facts from the forms it understands. It MUST leave
  judgments to the shared rule. Its reading algorithm can vary by language, but the
  fact it supplies has the same type and meaning for every consumer.
- Reuse existing readers and shared functions. Add language-specific reading only
  when the shared code cannot read a form. Name that form in the
  [governing implementation contract](spec-hygiene.md#where-the-contract-lives).
  Keep stricter specification requirements, including those for
  [Code Scan reader changes](code-structure.md#1-package-layout).

See [shared decisions and readers](code-structure.md#shared-decisions-and-readers) for
selection and shared formats, and [testing](testing.md#evidence-for-readers-and-shared-decisions)
for verification.

For Code Scan, follow the [existing language packages and shared core](../architecture/README.md#language-adapters-and-the-shared-core).
The owner [declined the proposed adapter structure](../proposals/language-adapters.md#outcome)
after the trial. Existing readers and syntax helpers remain in use.

## 3. Elegant before complex

A solution is elegant when a few rules cover many cases and a reader can say why it is right.

- Of two solutions that do the job, you MUST take the one with fewer rules, exceptions and states.
- Before you add a rule, try to remove one, or change the question so that the rule is not needed.
- Do not build for a need that nobody has yet ([anti-slop rules](code-structure.md#4-anti-slop-rules)).
- Simple does not mean less correct. A simpler solution that loses a real weakness, or calls weak code safe, is not a solution.

## 4. Nothing fragile

You MUST NOT ship a fragile algorithm or a fragile architecture. It is fragile when one of these is true:

| Sign | What to do instead |
|---|---|
| It needs a list of all the ways in which code can do something, and each review finds one more | Accept only the forms that are known and read, or ask the model a closed question |
| The same code, written in another ordinary way, gives another result | Find the property that both ways share, and test both |
| It concludes something from code that it did not read | Say what was read, and leave the rest open |
| It was tested only on the sample that it was written for | Test it with other names and other shapes |
| A change in one place breaks another place without a failing test | Make the connection visible in one type or one table, and test it |
| Its time grows with the number of paths or copies | Change the walk so that it does not, set a limit, and say what happens there |

**Stop rule.** When a repair introduces a new wrong result or behavioral regression, or when a
third review finds one more form of the same problem (flag and compare alternatives on the
second), do not repair that form. Change the approach or declare a bounded limit with a linked
issue ([review passes](pr-process.md#review-passes-run-in-series)).

## Before you build: five questions

Answer these questions in the implementation contract or, for a small change, in the
pull request. A text edit, test or local repair that changes no design needs no answers.
These shortcuts never waive the [contract requirement for language-specific conditionals](#2-one-rule-for-every-programming-language).

1. Which pattern is this, without naming a sample, library, framework, database, driver or language?
2. Which rule finds it, and which three different cases show that?
3. Does it hold in every supported language? Which package owns the rule? Which form, if any, needs language-specific reading and why?
4. What is the simplest version, and what would be lost with it?
5. How does it fail, and does somebody see it when it does?

## Desired ✅

```text
SQL is recognized by the statement text in the argument. One rule, three languages, no driver named: 159 of 159.
# .zazz/learnings/detection-generalization/sql-driver-independence.md
```

## Not desired ❌

```text
A list of driver forms, 683 lines: 0 of 30 on code that it was not written for.
# .zazz/learnings/detection-generalization/database-package-operations.md

A guard for each case in which a printed pnpm command is wrong: five reviews, each with a new case.
# .zazz/learnings/tried-and-dropped.md, repairs and dependency updates
```

What we tried and why it failed is on [one page](../learnings/tried-and-dropped.md). Read it before you propose something new.
