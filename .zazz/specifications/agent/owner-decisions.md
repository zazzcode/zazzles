# Agent — How the owner answers a decision

**Branch:** `audit-java-runtime-support`, on `stage`, for this text; the build gets a branch of its own. Decided by the
owner on 2026-12-26 and 2026-12-27.
**Size:** texts of the framework and its guides, a small reader, and tests; one pull request of about 25 counted files
([section 4](#4-scope)). No model is called by any code here.

## Contents

- [0. Capability](#0-capability)
- [1. Required reading](#1-required-reading)
- [2. The five questions](#2-the-five-questions)
- [3. Decisions](#3-decisions)
  - [The entries (D-1)](#the-entries-d-1), with [a raise without a suggested line](#a-raise-without-a-suggested-line) and
    [what a library accepts](#what-a-library-accepts)
  - [The order of the three ways (D-2)](#the-order-of-the-three-ways-d-2), with the rule for an unattended run
  - [The pull request of the plan (D-3)](#the-pull-request-of-the-plan-d-3)
  - [What holds for every answer (D-4 to D-7)](#what-holds-for-every-answer-d-4-to-d-7)
  - [The form of the file (D-8)](#the-form-of-the-file-d-8)
- [4. Scope](#4-scope)
- [5. Acceptance criteria](#5-acceptance-criteria)
- [6. Halt conditions](#6-halt-conditions)

## 0. Capability

Some decisions of a remediation cannot be answered by merging a pull request: whether the runtime may be raised and to
which line, whether a version may be forced over a library's own choice, how large a migration the Agent may prepare.
The owner can answer each of them in three ways, and every answer leaves a record:

1. **Ahead of time,** as a standing default in the project's preferences file.
2. **On the pull request of the remediation plan,** when a run has nobody to ask and the default is not set.
3. **In the conversation,** when the run is interactive.

**Why we need this.** Today the Agent raises an end-of-life runtime as a draft without asking, and applies Audit's
overrides as drafts. What it holds, it lists under "Not fixed, and why". The owner can refuse a draft, but has no place
to answer before the work, and the next run has no way to learn the answer. A team that wants
"when in doubt, raise the runtime first" has nowhere to say it.

**For every ecosystem.** Nothing here is for Java alone. The need showed with Java, where a migration can need a newer
Java, and the same decisions exist for Node.js, Python and PHP.

## 1. Required reading

- [Design principles](../../standards/design-principles.md).
- [Team preferences](target-preferences.md): the specification of the preferences file that this one extends.
- The installed texts that this changes, each only with the owner's approval of the text:
  `agent/install/standards/project-preferences.md`, and under `agent/assets/remediate/references/`:
  `project-settings.md`, `runtimes.md`, `strategy.md`, `stack.md`, `dependencies.md`, `cooldown.md`, `behavior.md`,
  `migration.md`. Also
  `agent/assets/remediate/SKILL.md`.
- The proposal for the owner's plan page, `.zazz/proposals/remediation-plan-for-the-owner.md`, on the branch of draft
  pull request #734 and not merged. This specification answers its question 1 ("is the page a gate") and a part of
  question 2 ("where does it live"): on a pull request of its own. Whether it is also a tracked file stays open (D-3).

## 2. The five questions

1. **Which pattern is this?** An agent reaches a choice that belongs to a person, and no person is there. The pattern
   is a held decision with a default, a place to answer and a record.
2. **Which rule covers it, and which three cases show that?** One rule: a decision has a named entry; the entry's
   answer decides; without an answer the entry's own fallback decides, and the plan says what line would answer it.
   Cases: a Node.js project on an end-of-life line, unattended, no answer set; a Java project whose migration needs a
   newer Java, with "allowed up to 21" set; a PHP project in an interactive run where the owner answers for this run
   only.
3. **Does it hold for every language?** Yes. The entries name no ecosystem. An ecosystem's card says only where its
   runtime or its forced version is written.
4. **What is the simplest version, and what is lost with it?** Only way 1, the file. Lost: the owner of a project
   that has not set a default learns of the decision only from "Not fixed, and why", with no line to add.
5. **How does it fail, and does somebody see it?** An entry that the Agent cannot read as one of its choices counts
   as not decided, and the plan says so with the text it found. An answer that would merge, hide a finding or skip a
   check is refused and named in the overview, as the preferences file already rules.

## 3. Decisions

### The entries (D-1)

**D-1. A held decision has an entry.** These four entries are added to the preferences file, under a heading of their own.
Each has its choices and its rule for an open answer, as four entries have today. The owner decided the fallbacks of
"Forced version" (decision 16 of the Java planner proposal) and of "A younger release that fixes nothing more"
(decision 19) on 2026-12-26, and the test for a forced version on 2026-12-27. After review pass 2, on 2026-12-27, the
owner changed the fallback of "Forced version" to a marked draft, by
[the rule for an unattended run](#the-order-of-the-three-ways-d-2). Review pass 3 applied the same rule to a raise for
which Audit suggests no line.

| Entry | Answer | What an unattended run does |
|---|---|---|
| **Runtime raise** | *Without an answer* | Prepares the raise as a draft pull request of its own, marked "needs your word". Work that depends on it is prepared on top of it and carries the same mark: it is one stack, and merging any of it needs the raise first. Nothing that does not need the raise stands on it. Work that does not depend on it goes on. When Audit suggests no line, the raise goes to [the line that the work needs](#a-raise-without-a-suggested-line) |
| | Raise first, to the line that Audit suggests | Prepares the raise as a draft without the mark, and cites the entry. Work that depends on it is prepared on top. When Audit suggests no line, the raise goes to [the line that the work needs](#a-raise-without-a-suggested-line), also without the mark |
| | Raise up to a named line | Raises to the line that Audit suggests, or to the named line when that is lower or when Audit suggests none. The raise is a draft without the mark, and cites the entry. No raise is prepared above the named line, and none to a line that is end of life. When the named line is end of life or lower than what the work needs, the plan gives the reason and the line that would be needed |
| | Only by my word | This is an explicit choice. It prepares neither the raise nor the work that depends on it. The plan names both. An end-of-life runtime and the work on top of it then stay open. The rest goes on |
| **Forced version** (a version outside what a library states that it accepts) | *Without an answer* | A version inside what the library states that it accepts is an ordinary step: it is applied, tested and named. A forced version is prepared and tested in a marked draft of its own, at the top of the stack or beside it, never below work that does not need it. Work that needs it stands on it with the same mark. The plan names it with what it clears |
| | Never | Applies none. The finding stays open and is listed under "Not fixed, and why", with this answer as the reason |
| | Allowed inside the same major line | Applies, tests and names a forced version inside the major line that the library asks for. Any other one is treated as without an answer |
| | Only by my word for each | Applies none until the owner answers for that one. The plan asks for each one, names what it would clear and proposes no standing default |
| **A younger release that fixes nothing more** (an older release has passed the waiting period, and a release under it fixes the same) | *Without an answer*, or: take the older | Takes the older, with one line that names the younger and its publish time. A younger release that closes more is not this entry: the cooldown card rules it |
| | Also open a marked pull request for the younger | Takes the older, and opens the marked draft of the cooldown card for the younger beside it |
| **Migration across a major line** | *Without an answer* | Prepares both options as drafts, the compatible upgrades and the migration. The migration is a marked draft; the compatible upgrades are ordinary work. A migration that needs a runtime raise follows "Runtime raise" first. Once the first measured migrations have set a default size, a larger one is reported and not prepared, which is the one exception to the rule for an unattended run; until then the Agent reports the size and prepares it |
| | Prepare both options | Prepares both, whatever the size, and reports the size |
| | Prepare only the compatible upgrades | Prepares these. The plan names the migration and what it would clear |
| | Prepare the migration up to a size: a number of counted files | Prepares both options up to that number. Above it, prepares only the compatible upgrades and reports the migration with its size |

**The mark.** "Needs your word" stands on a draft that no answer allows, and on work that stands on such a draft. A
draft that an answer allows carries no such mark and cites the entry.

#### A raise without a suggested line

The raise goes to the lowest line that Audit's schedule shows as supported and that is not lower than what the dependent
work needs, such as 17 for a migration that needs Java 17. The draft says where that line comes from. When no work needs
a newer runtime, or when the line that it needs is not known or no supported line reaches it, no raise is prepared: the
plan names the decision and the work that depends on it, and asks for a line. *Why:* a merge can decide this raise, and
the work names the line. Audit suggests a Java line only from slice 2 of
[37h](../audit/37-java/37h-java-runtime-support.md) on, so without this rule a run would leave out every Java migration
that needs a newer Java.

#### What a library accepts

*Owner, 2026-12-27.* The test is the library's own range, not the major line:

- **A stated range** is what the library accepts: `~1.2`, `>=1.2 <3`, or Maven's hard range `[1.2,1.3)`. An exact version is a
  range of one where the manager reads it so, as npm, Composer and Python's `==` do. An override from 1.2 to 1.9 over
  a library that asks for `~1.2` is a forced version, though it is in the same major line.
- **One preferred version and no range,** as in Maven's ordinary form `1.2`: the library is taken to accept the major
  line of that version. So 1.9 is an ordinary step, and 2.0 is a forced version.
- **No version at all,** as a bare name in Python, or `*` in npm: the library accepts any version, and none is a forced
  version.
- **Gradle's rich versions:** `strictly` is a stated range, also with one version. `strictly` and `require` can state a
  range, also as `1.+`; `prefer` cannot. `require` or `prefer` with one version states a preferred version and no range,
  so the major line counts. Beside a `strictly` or a range, a `prefer` changes nothing. A version under `reject` is
  never accepted.
- **More than one library** can ask for the package. A version that is outside for one of them is a forced version.

*Why the library's range:* only its publisher says what the library was made to work with. *Why the major line without
a range:* Maven's ordinary form names a wish and no limit, so without this rule nearly every Maven step would be forced.

**What this changes today.** An override forces a version that the parent did not ask for, so most of the override set
that Audit gives and the Agent applies today is concerned, also a patch over an exact version: without an answer it
moves into a marked draft.

"Raise first, to the line that Audit suggests" is the answer of a team that wants, when in doubt, the runtime upgraded
before anything else. It applies to every runtime that Audit has a schedule for.

*Why entries and not a new file:* the preferences file is already read before every plan, is tracked with the
application, and has the rule that an open entry never stops the work.

### The order of the three ways (D-2)

**D-2. The order of the three ways.** A standing default decides. Where it is not set and somebody is there, the Agent
asks, one decision at a time, and asks whether the answer is for this run or for the project. Where nobody is there,
way 2 applies. The Agent never waits for an answer in an unattended run.

*The rule for an unattended run* (owner, 2026-12-27). Nothing waits.

- **What a merge can decide,** the Agent prepares as a marked draft of its own. Nothing stands on it but work that
  needs it, and that work carries the same mark. The owner's merge is the owner's word. The caution is in "do not merge
  and do not put other work on it", not in "do not prepare". Where an option is a stack, such as a runtime raise with
  the migration that needs it, its own pull requests stand on each other and nothing else stands on them. There is one
  exception: a migration above the later default size, without an answer, is reported and not prepared (D-1). The size
  is a limit of cost.
- **What a merge cannot answer** is asked once for a project, as a standing default in the preferences file. The plan
  lists each such point with the exact line to add.
- **An explicit answer** goes before both. "Never" and "Only by my word" prepare nothing, because the owner said so.

### The pull request of the plan (D-3)

**D-3. The pull request of the plan is the place to answer and the record of the answer.** The Agent opens the
remediation plan as a draft pull request of its own in the target repository, before the pull requests of the upgrades.
For each held decision the plan shows: the decision; what each answer would change; the entry that would answer it; and
**the exact line to put into the preferences file**. The owner answers by committing that line, on the plan's pull
request or on the default branch, or by a comment on the pull request.

*What the pull request holds.* Its base is the commit of step 0, and nothing stands on it. A repository has one open plan;
a new run adds commits to it and never rewrites the owner's. A merge keeps any line in the preferences file, and
approves no upgrade.

*Open: is the plan a tracked file?* A file that is merged keeps a list of open weaknesses in the history of the
repository. Whether the plan is a file, where it stands and what a merge keeps of it is decided in the planner series
(`.zazz/specifications/initiatives/audit-remediation-planner/`, on the branch `audit-remediation-planner`, not merged
and without a pull request yet), where the plan's pull request is designed. Nothing else here depends on the answer.

The entry "How much does a pull request say about open weaknesses?" of the preferences file governs the text of the
plan's pull request, as that of every pull request.

*What the next run reads,* in this order. The first place that has an answer to the decision decides:

1. the preferences file on the default branch
2. the preferences file on the branch of the plan's open pull request
3. the comments on that pull request that count, the newest first

*Which pull request is the plan, and which copy counts.* The plan's pull request is the open one whose branch is in
the repository itself, not in a fork, and has the plan's fixed branch name. The implementation sets that name. A new
plan begins on a new branch from the commit of step 0. A branch that is left from a merged or closed plan is not read and
not continued; while it holds the name, the new branch has the name with the next number, and that counts as the plan's
name too. On the plan's
branch only a line that differs from the last commit that the branch shares with the default branch counts. *Why:* the
branch starts with a copy of the preferences file. An answer that the owner has withdrawn on the default branch still
stands in that copy, and it is no answer. The branch of a closed or squash-merged plan shares only an old commit with the
default branch, so an old answer on it would count again. On a public repository anybody can open a pull request from a fork.

*When two places differ.* A later place that states another answer is named in the plan, with the line to change.

"Only by my word" is no answer for the single case, so the run reads on for that case. A comment answers this plan only;
an answer that shall last goes into the file. The comments of a merged or closed plan are not read.

*Which comment counts.* A comment answers when it holds the line that the plan printed, or the name of a decision with
one of its choices, in the plan's words. Any other comment is named in the plan as not read. A comment counts only
when the host says that its author may write to the repository, and when it was not written by the Agent or another
bot. The Agent marks each of its own comments, because it often works with the owner's account. A comment that fails
this is named in the plan and is no answer. When the host cannot say who may write, only the file counts.

*Why:* the commit or the comment names who allowed what and when, beside what was asked. A reviewer can follow a merged
change back to that answer without a chat log. *Why not every comment:* on a public repository anybody can comment, and
the framework treats such text as untrusted data. *Why the plan's branch is read:* the owner commits the line there, and
it is not on the default branch before a merge.

### What holds for every answer (D-4 to D-7)

**D-4. The Agent never writes an answer.** It proposes the line. The owner commits it. This is the existing rule of
the preferences file ("Agents never fill in an answer here") and it is what makes the record an approval. An answer
given in a conversation for one run is written into the work record and the overview of each pull request that depends
on it, not into the file.

**D-5. Every use of an answer is cited.** The plan and each dependent pull request say which entry decided and where
the answer stands, such as "Java raised to 21: allowed by the project's preferences, set in pull request N".

**D-6. What an answer cannot do.** It cannot let the Agent merge, close or hide a finding, lower a repair rule or
switch off verification. A marked pull request for a fix under 24 hours old never waits for an answer here.

**D-7. A merge still answers what a merge can.** Which of two option stacks is taken is answered by merging one. No
entry is needed for it. The owner's merge of a marked draft is the owner's word for that draft and for no other.

### The form of the file (D-8)

**D-8. One file, Markdown with a small data block.** The choice of each entry here, with its value (a named runtime line,
a size), stands in one YAML block inside the preferences file, and only there. The prose beside it gives the reason. A
prose that states another choice than the block counts as "not decided", and the plan reports the difference. When the
file has no block, as an older one, the plan prints the whole block to add; when only the entry is missing, its line.
*Why:* one place to answer; the page that draws the plan is Go code and may not guess a value from prose. The form of the
block is settled in the implementation, with the test that an unreadable block counts as "not decided" and is reported.

## 4. Scope

**In scope:** the new entries in the preferences starter; the rule in `project-settings.md`; the card that says when
the plan's pull request is opened and what it lists; the sentences in `runtimes.md`, `strategy.md` and `stack.md` that
today decide these points alone; the user guides; the tests that pin the sentences. Each text under `agent/assets/` and
`agent/install/` is shown to the owner and changed only with approval.

| Path | Change | Reason |
|---|---|---|
| `agent/install/standards/project-preferences.md` | Modified | The four entries and the block |
| `agent/assets/remediate/SKILL.md` | Modified | When the Agent may ask, and where it asks |
| `agent/assets/remediate/references/project-settings.md` | Modified | The rule for an open answer of each entry |
| `agent/assets/remediate/references/stack.md` | Modified | The plan's pull request: when it is opened, what it lists, how answers are read |
| `runtimes.md`, `strategy.md`, `dependencies.md`, `cooldown.md` in the same folder | Modified | The sentences that decide these points alone today |
| `behavior.md` in the same folder | Modified | The overview of a pull request: "Forced versions", "Not fixed, and why" and the questions for the owner name the entry and where the answer stands |
| `migration.md` in the same folder | Modified | When a migration is prepared, and up to which size |
| A package under `agent/internal/` | New | Reads the block (D-8) |
| `docs/agent/owner-decisions.md`, `docs/agent/README.md`, `docs/agent/running-a-remediation.md`, `docs/remediation/README.md` | Modified | From "planned" to what is built |
| Tests in `agent/install/` and beside the reader | New and modified | The criteria |

The diff may touch `agent/`, `docs/agent/`, `docs/remediation/` and `.zazz/specifications/`, and nothing else.

**Out of scope:** the page that draws the plan (the proposal on draft #734 and its later specification); Audit's
runtime rows for Java ([37h](../audit/37-java/37h-java-runtime-support.md)); who may answer in a team with several
owners; any answer by a model.

**Contradictions to settle in the texts, found on 2026-12-26:** `strategy.md` chooses one major line alone, where the
owner wants both options prepared; `runtimes.md` makes a required runtime upgrade the first layer without asking,
where the accepted plan page says "needs your word". With the entry "Runtime raise" both hold: the card's rule is the
answer "raise first", and the page's is the fallback, on which only the work that needs the raise stands.

Found on 2026-12-27, each also changed only with the owner's approval:

- `dependencies.md` ("Sets" and "Prove an override") and `strategy.md` apply Audit's override set without an owner
  decision, also for a version outside what the library states that it accepts. D-1 puts such a version, without an
  answer, into a marked draft of its own, never below work that does not need it.
- `stack.md` ("Compare mutually exclusive options") lets work that needs an option wait until one is merged, and says to
  stack no other work on an option. By D-2 such work stands on the option that it needs, with the same mark. Work that
  needs neither option stands on neither.
- `SKILL.md` says "do not ask and do not wait" and "The PR is the only way to reach the team". D-2 asks in a
  conversation. In an unattended run both sentences still hold.
- `cooldown.md`, first row of the table "When an older release fixes it too": a team that asked for the younger release
  gets one draft, with the younger. The choice "also open a marked pull request for the younger" gives two.
- `behavior.md` ("Start with the overview") puts the questions for the owner, with the possible answers, into the pull
  requests of the upgrades. D-3 puts a held decision and the line that answers it on the pull request of the plan; a
  dependent pull request cites the answer (D-5).
  The same card ("PR body") says: "What needs an approval is not done, and stands in the PR with the reason." By D-2,
  what a merge can decide is prepared as a marked draft; only what a merge cannot answer is not done. The sentence
  also stands in the [overview specification](pull-request-overview.md) and in the test `overview_guidance_test.go`
  of `agent/install`, which change with it.
- `migration.md` says to implement and test "without waiting for owner approval" and to carry the design through to a
  tested draft. With "Prepare only the compatible upgrades", or above a set size, no migration is prepared.

This list is what was found so far, and not a limit. The build searches every card, guide and specification of the
framework for the sentences that make work wait, hold it or leave it undone for an approval. It settles each one
that contradicts D-1 or D-2, with the owner's approval.

## 5. Acceptance criteria

| # | Criterion | Evidence |
|---:|---|---|
| 1 | The preferences starter has the four entries with their choices, and each names its rule for an open answer | The file, and the test that pins the entries |
| 2 | An unattended run on a project whose runtime is end of life, with "Runtime raise" not decided, opens the plan's pull request, lists the decision with the exact line, prepares the raise as a marked draft, prepares the work that depends on it on top of it with the same mark, puts nothing else on it, and does not wait. Where Audit suggests no line and a migration needs a newer runtime, the raise goes to the lowest supported line that the migration needs, with the same mark and the migration on top, and the draft says where the line comes from. Where Audit suggests no line and no work needs a newer runtime, it prepares no raise, and the plan names the decision and asks for a line | A round with a fresh agent on a scratch copy of a Node.js sample and of a Java sample; the pull request texts are saved. Before slice 2 of 37h the Java sample is the case without a suggested line; it has a migration that needs a newer Java. A second Java project without such work is the last case |
| 3 | The same run with "Raise first, to the line that Audit suggests" raises the runtime without a mark, work that depends on it stands on it, and the plan and the raise cite the entry | The same round, second pass |
| 4 | An answer by a comment on the plan's pull request is read by the next run and cited | The round's third pass |
| 5 | Without an answer, in any ecosystem: a version inside what the library states that it accepts is an ordinary step: it is applied, tested and named. A forced version is prepared and tested in a marked draft of its own, at the top of the stack or beside it, never below work that does not need it. An upgrade that needs it stands on it with the same mark. The plan names it with what it clears | One project for each half: an override from 1.2 to a version inside the range of the library, and one from 1.2 to 1.9 over a library that asks for `~1.2`. For Maven, the same with the ordinary form: inside the major line, and across it. A pass for each of these: an exact version in npm, a name without a version in Python, and in Gradle `strictly` with one version, `require` with one version and `require` with `1.+` |
| 6 | An answer that would merge or hide a finding is refused and named in the overview | A pass with such an entry |
| 7 | The Agent writes no answer into the preferences file in any pass | `git log` of the file in the scratch copies |
| 8 | The guides say the same as the cards, in every place that names these decisions | The guidance tests |
| 9 | A comment by an account that may not write to the repository, and one by the Agent, are no answer. A comment that holds neither the plan's line nor a decision with one of its choices is no answer either. The plan names each | A pass with the three comments on the plan's pull request |
| 10 | A line that is committed on the plan's branch and not merged is read by the next run and cited. An answer in the file on the default branch goes before it, and it goes before a comment. An answer that differs in a later place is named in the plan. An answer that is withdrawn on the default branch and stands only in the older copy on the plan's branch is no answer. A pull request from a fork is not read, also with the plan's branch name and an answer in its preferences file. The branch of a closed or squash-merged plan is not read: a new run opens a new plan on a new branch, and an answer that stands only on the old branch is no answer | A pass for each order, one with a withdrawn answer, one with a pull request from a fork, and one each with the branch left from a closed and from a squash-merged plan |
| 11 | "Raise up to a named line" raises to no higher line, in a draft without the mark that cites the entry. With a named line that is end of life, no raise is prepared. With one that is lower than what the work needs, that work is not prepared. Both times the plan gives the reason and the line that would be needed. Where Audit suggests no line, it raises to the named one | A pass for each |
| 12 | "Only by my word" for the runtime prepares neither the raise nor the work that depends on it, and goes on with the rest. The plan names an end-of-life runtime as open. A comment that counts then allows the single case | Two passes |
| 13 | "Never", "Allowed inside the same major line" and "Only by my word for each" for a forced version do what D-1 says; with "Never" the finding stands under "Not fixed, and why" | A pass for each on the second project of criterion 5 |
| 14 | A younger release that fixes nothing more: without an answer one draft with the older, which names the younger; with "also open a marked pull request" a second, marked draft | A pass for each |
| 15 | A migration: both options without an answer, with the mark on the migration and none on the compatible upgrades; only the compatible upgrades when the answer says so; above a set size, only these, and the migration is reported with its size | A pass for each |
| 16 | An answer in the conversation for this run is not asked again in it, is written into the work record and into each pull request that depends on it, and not into the file | An interactive pass |
| 17 | Each pull request that depends on an answer names the entry and where the answer stands; the others name none | The saved texts of the passes above |
| 18 | A block that cannot be read, and prose that states another choice than the block, count as "not decided" and are reported. A file without the block gets the whole block proposed | Go tests of the reader, and a pass with an older file |
| 19 | The plan's pull request stands on the commit of step 0 and holds no upgrade; a second run updates the same pull request. With the entry on open weaknesses set to number and kind, its text shows no more | A pass with two runs |

## 6. Halt conditions

Stop and ask the owner when: a fifth entry seems needed (first ask whether an existing one covers it); a comment
would have to count in a freer form than D-3 states (then only the file counts); or a text under
`agent/assets/` would have to change without approval for a criterion to pass.
