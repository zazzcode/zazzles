# How the remediation framework's documents are organized

**Draft for the owner · 2026-12-26 · The remediation Agent, every ecosystem.** Nothing here is approved. It
records a question that the owner raised on 2026-12-26 and proposes a review before anything is moved.

> **Later than this page (2026-12-27).** [Owner decisions](../specifications/agent/owner-decisions.md) is merged as a
> specification and is not built: the installed cards and the preferences file are unchanged. It specifies the rule for a
> run that nobody attends and four entries for the preferences file. Its section "Scope" lists the
> sentences of the cards that contradict it. The review proposed here starts from that list. Generating the plan is now
> the initiative `audit-remediation-planner`, for every ecosystem (on a branch of that name, not merged on that day). The
> search for Java is one input of it.

[The question](#the-question) · [What exists](#what-exists) · [What was found](#what-was-found-on-2026-12-26) ·
[Rules to state once](#rules-to-state-once) · [The review](#the-review-that-is-proposed) ·
[A new ecosystem](#what-a-new-ecosystem-needs) · [Questions](#questions-for-the-owner)

Related: [Java remediation plans](audit-java-remediation-plan.md) and
[the remediation plan as a page for the owner](remediation-plan-for-the-owner.md).

## The question

The owner stated a rule: the goal is pull requests, and when there are two options with different benefits
or risks, the workflow opens two pull requests and the owner chooses which to merge. The owner then asked
where such a rule belongs, in standards, strategies or the workflow, and whether the framework's documents
are organized well enough that a rule is found where it is needed.

## What exists

The installed framework is `agent/assets/remediate/`: one skill page with a table of situations, and about
forty cards under `references/`, about 4,300 lines, with a card for each package manager. The user guides
are under `docs/remediation/` and `docs/agent/`. A test keeps some sentences of the cards and guides equal.

## What was found on 2026-12-26

Three cases from one day of work on Java, each a sign of the same thing:

| Case | What happened |
|---|---|
| **A fix younger than 24 hours.** | The rule is complete and has its own card. A proposal for Java was written without it, and its first repair forbade every young release, which would have blocked a fix that attackers already use. The card for choosing a version does not point to the cooldown card; three other places do |
| **Two options, two pull requests.** | The rule exists in three places and in other words: one sentence in the middle of the strategy card, a section in the card for branches, and the worked case in the cooldown card. None states it as a decision that the Agent makes at named points |
| **The size and depth of a stack.** | The cards said 70 files where the owner's aim is 50, and "nothing is stacked on an option" where the owner wants an option to be a stack. The owner decided both on that day. The change of the cards is #754; the card shows whether it is merged. The default of three dependent layers is still there and can meet a stack of slices |

## Rules to state once

Each of these should have one owner card, and the others link to it:

| Rule | Decided by the owner | Stated today |
|---|---|---|
| Two options with different benefits or risks give two pull requests; the owner merges one | 2026-12-26 | Three places, as above |
| Two options, not more: the two best. Others are named with the reason | 2026-12-26, in discussion | Nowhere |
| An option that is too large is a stack of its own; "merge only one stack" | 2026-12-26 | The card for branches, with #754 |
| Work that both options need stands below the fork, once | 2026-12-26, in discussion | Follows from "the same parent"; not said |
| Tests that can fail come before any option | 2026-12-26, in discussion | The card for working tests; not tied to options |
| Fixes are grouped into fewer pull requests, each under 50 files where possible | 2026-12-26 | The card for branches, with #754 |
| A fix under 24 hours old is never lost: the older one is the default, the young one gets a marked draft | Built 2026-12-24 | The cooldown card |

The points where the Agent chooses between two options, as far as they are known: a major line against the
supported one below; an upgrade against a replacement of the library; a young fix against an older one; a
forced version against waiting for the library's parent; for Maven, the compatible upgrades against a
migration.

## The review that is proposed

A review by an agent that has not written the cards, read-only, with its model shown. Its questions:

- Which cards say what must hold, which say how to choose, and which give the order of steps? Where does one
  card mix them, so that a reader who looks for a rule must read a procedure?
- For each decision that the Agent makes, is there one place that states it, and does the skill's table lead
  to it from the situation in which it comes up?
- Which rules stand in more than one card in different words, and which card should own each?
- Is every rule about choosing a version reachable from every place where a version is chosen?
- Which sentences does the owner need in a guide, and are the guides and the cards kept equal where they say
  the same?
- What would an agent miss that reads only the card for its situation? Test it: give a fresh agent one
  situation and the skill, and see which rule it does not find.

The result is a list of recommendations for the owner, one at a time, as the skill `zazzles-improvement-loop`
says. **No text under `agent/assets/` changes without the owner's approval.**

## What a new ecosystem needs

Java has no card, and the framework holds a package manager without one. Before a Maven card is written,
the list of what every card must answer should exist, taken from the cards that are there: the files; how a
plan row is applied; how the installed result is checked; the minimum age of a release; overrides; the
runtime; what is held. The Maven card is then written against the list, and the list shows what the other
cards lack.

## Questions for the owner

| # | Question | Recommendation |
|---:|---|---|
| 1 | Run the review before the Java texts are written, or beside them? | Before. The Maven card should be written against the result |
| 2 | Is "two options, not more" a rule of the framework? | Yes, with the others named in the overview |
| 3 | Does the default of three dependent layers stay, now that an option can be a stack of slices under 50 files? | Decide after the first Java stack is measured: how deep it is with tests, common upgrades and slices |
| 4 | Should the upper size, 100 files, also come down, as it is 75 for Zazzles itself? | Not decided. The aim of 50 comes with #754, which leaves the upper size |
