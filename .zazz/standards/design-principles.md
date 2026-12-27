---
last_updated_at: 2026-12-27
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

Language-specific algorithms and static application security testing (SAST) code MUST follow
the [existing package boundaries](../architecture/README.md#11-implemented-package-boundaries).
Put each rule in the [most widely shared layer that can express it correctly](../architecture/README.md#where-a-rule-belongs).
Keep language-specific reading in its language package. Follow the
[import directions for the shared core and language packages](../architecture/README.md#language-adapters-and-the-shared-core).

- Questions, facts, statuses and advice MUST be the same for every supported language ([one rule for every language](scan-design.md#one-rule-for-every-language)).
- When a language writes something in its own way, the part that reads it is a **Language Adapter**: a small, separate component that answers the questions of one shared function for one
  language. It reads and never judges.
- A Language Adapter is added only when the shared code cannot read the form. Say in the specification which form that is.
- An adapter MAY have its own algorithm to read a form. Its result has the same type and the same meaning in every language.

The proposed structure is in [Language Adapters](../proposals/language-adapters.md). Until it is approved, this section is the rule. Older pages call the whole package of a language
a "language adapter"; that use ends with the proposal.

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

**Stop rule.** When a third review finds one more form of the same problem, do not repair that form. Change the approach
([review passes](pr-process.md#review-passes-run-in-series)).

## Before you build: five questions

Answer them in the specification or, for a small change, in the pull request. A change of text, a test or a repair in one place that changes no design needs no answers.

1. Which pattern is this, without naming a sample, library, framework, database, driver or language?
2. Which rule finds it, and which three different cases show that?
3. Does it hold in every supported language? Which package owns the rule? Which Language Adapter, if any, is needed and why?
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
