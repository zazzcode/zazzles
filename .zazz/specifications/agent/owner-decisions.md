# Agent — How the owner answers a decision

**Branch:** `audit-java-runtime-support`, on `stage`. **State:** specified, not built. Decided by the owner on 2026-12-26.
**Size:** texts of the framework and its guides, and tests that pin their sentences; not estimated. No model is called by
any code here.

## 0. Capability

Some decisions of a remediation cannot be answered by merging a pull request: whether the runtime may be raised and to
which line, whether a version may be forced over a library's own choice, how large a migration the Agent may prepare.
The owner can answer each of them in three ways, and every answer leaves a record:

1. **Ahead of time,** as a standing default in the project's preferences file.
2. **On the pull request of the remediation plan,** when a run has nobody to ask and the default is not set.
3. **In the conversation,** when the run is interactive.

**Why we need this.** Today an unattended run holds such work and lists it under "Not fixed, and why". That is safe, and
it leaves the owner without a place to answer and the next run without a way to learn the answer. A team that wants
"when in doubt, raise the runtime first" has nowhere to say it.

**For every ecosystem.** Nothing here is for Java alone. The need showed with Java, where a migration can need a newer
Java, and the same decisions exist for Node.js, Python and PHP.

## 1. Required reading

- [Design principles](../../standards/design-principles.md).
- [Team preferences](target-preferences.md): the specification of the preferences file that this one extends.
- The installed texts that this changes, each only with the owner's approval of the text:
  `agent/install/standards/project-preferences.md`, and under `agent/assets/remediate/references/`:
  `project-settings.md`, `runtimes.md`, `strategy.md`, `stack.md`, `dependencies.md`.
- The proposal for the owner's plan page, `.zazz/proposals/remediation-plan-for-the-owner.md`, on the branch of draft
  pull request #734 and not merged. This specification answers its questions 1 ("is the page a gate") and 2 ("where
  does it live").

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

**D-1. A held decision has an entry.** These entries are added to the preferences file, under a heading of their own.
Each has its choices and its rule for an open answer, as four entries have today. The owner decided the fallbacks of
"Forced version" (decision 16 of the Java planner proposal) and of "A younger release that fixes nothing more"
(decision 19) on 2026-12-26.

| Entry | Choices | Without an answer |
|---|---|---|
| **Runtime raise** | Raise first, to the line that Audit suggests; raise up to a named line; only by my word | The raise is prepared as a draft pull request marked "needs your word". Work that depends on it is prepared on top. Work that does not depend on it goes on |
| **Forced version** (a version set over a library's own choice) | Never; allowed inside the same major line; only by my word for each | Inside the same major line it is an ordinary step, applied and named. A version that the library does not support, such as another major line, is not applied; the plan names each one with what it would clear |
| **A younger release that fixes nothing more** (an older release has passed the waiting period, and a release under it fixes the same) | Take the older; also open a marked pull request for the younger | Take the older, with one line that names the younger and its publish time. A younger release that closes more is not this entry: the cooldown card rules it |
| **Migration across a major line** | Prepare both options; prepare only the compatible upgrades; prepare the migration up to a size | Both options are prepared, unless the migration is larger than the size below |
| **Size at which a migration is reported and not prepared** | A number of counted files | A default that the first measured migrations set; until then the Agent reports the size and prepares it |

"Raise first, to the line that Audit suggests" is the answer of a team that wants, when in doubt, the runtime upgraded
before anything else. It applies to every runtime that Audit has a schedule for.

*Why entries and not a new file:* the preferences file is already read before every plan, is tracked with the
application, and has the rule that an open entry never stops the work.

**D-2. The order of the three ways.** A standing default decides. Where it is not set and somebody is there, the Agent
asks, one decision at a time, and asks whether the answer is for this run or for the project. Where nobody is there,
way 2 applies. The Agent never waits for an answer in an unattended run.

**D-3. The pull request of the plan is the place to answer and the record of the answer.** The Agent opens the
remediation plan as a draft pull request of its own in the target repository, before the pull requests of the upgrades.
For each held decision the plan shows: the decision; what each answer would change; the entry that would answer it; and
**the exact line to put into the preferences file**. The owner answers by committing that line, on the plan's pull
request or on the default branch, or by a comment on the pull request. The next run reads the file first, then the
comments of the plan's open pull request.

*Why:* the commit or the comment names who allowed what and when, beside what was asked. A reviewer can follow a merged
change back to that answer without a chat log.

**D-4. The Agent never writes an answer.** It proposes the line. The owner commits it. This is the existing rule of
the preferences file ("Agents never fill in an answer here") and it is what makes the record an approval. An answer
given in a conversation for one run is written into the work record and the overview of each pull request that depends
on it, not into the file.

**D-5. Every use of an answer is cited.** The plan and each dependent pull request say which entry decided and where
the answer stands, such as "Java raised to 21: allowed by the project's preferences, set in pull request N".

**D-6. What an answer cannot do.** It cannot let the Agent merge, close or hide a finding, lower a repair rule or
switch off verification. A marked pull request for a fix under 24 hours old never waits for an answer here.

**D-7. A merge still answers what a merge can.** Which of two option stacks is taken is answered by merging one. No
entry is needed for it.

**D-8. One file, Markdown with a small data block.** An answer that a person writes with a reason stays prose, as
today. The few values that Go code must read without a model (the size, a named runtime line, the choice of each entry
here) stand in one YAML block inside the same file. *Why:* one place to answer; the page that draws the plan is Go
code and may not guess a value from prose. The form of the block is settled in the implementation, with the test
that an unreadable block counts as "not decided" and is reported.

## 4. Scope

**In scope:** the new entries in the preferences starter; the rule in `project-settings.md`; the card that says when
the plan's pull request is opened and what it lists; the sentences in `runtimes.md`, `strategy.md` and `stack.md` that
today decide these points alone; the user guides; the tests that pin the sentences. Each text under `agent/assets/` and
`agent/install/` is shown to the owner and changed only with approval.

**Out of scope:** the page that draws the plan (the proposal on draft #734 and its later specification); Audit's
runtime rows for Java ([37h](../audit/37-java/37h-java-runtime-support.md)); who may answer in a team with several
owners; any answer by a model.

**Contradictions to settle in the texts, found on 2026-12-26:** `strategy.md` chooses one major line alone, where the
owner wants both options prepared; `runtimes.md` makes a required runtime upgrade the first layer without asking,
where the accepted plan page says "needs your word". With the entry "Runtime raise" both hold: the card's rule is the
answer "raise first", and the page's is the fallback.

## 5. Acceptance criteria

| # | Criterion | Evidence |
|---:|---|---|
| 1 | The preferences starter has the five entries with their choices, and each names its rule for an open answer | The file, and the test that pins the entries |
| 2 | An unattended run on a project whose runtime is end of life, with "Runtime raise" not decided, opens the plan's pull request, lists the decision with the exact line, prepares the raise as a marked draft and does not wait | A round with a fresh agent on a scratch copy of a Node.js sample and of a Java sample; the pull request texts are saved |
| 3 | The same run with "Raise first, to the line that Audit suggests" raises the runtime without a mark, and the plan and the raise cite the entry | The same round, second pass |
| 4 | An answer by a comment on the plan's pull request is read by the next run and cited | The round's third pass |
| 5 | A forced version is not applied without an answer, in any ecosystem, and is named with what it would clear | A pass on a project that has one |
| 6 | An answer that would merge or hide a finding is refused and named in the overview | A pass with such an entry |
| 7 | The Agent writes no answer into the preferences file in any pass | `git log` of the file in the scratch copies |
| 8 | The guides say the same as the cards, in every place that names these decisions | The guidance tests |

## 6. Halt conditions

Stop and ask the owner when: a sixth entry seems needed (first ask whether an existing one covers it); an answer cannot
be read from a comment without judging what the person meant (then only the file counts); or a text under
`agent/assets/` would have to change without approval for a criterion to pass.
