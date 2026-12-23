# Discuss the recommendations with the owner

Read this before the first recommendation. The examples are invented.

## One recommendation, one message

Before you write, read the evidence and the current text in `stage` again. If a merged or open pull request already solves
it, say so and propose to close it. Then use this order:

1. **Where we are and what it is about:** the number in the list and how many are left, and a plain title.
2. **The problem,** with an example from the run. The owner has not read the notes, so explain it from the start.
3. **What changes:** where, and the exact new text if it is short. Offer the full text if it is long.
4. **How sure we are:** in how many applications it happened, what you checked yourself, what is not known.
5. **Your advice:** accept, change, wait or reject, with the main risk or condition.
6. **What it depends on,** if anything.
7. **One question.** Then stop. Do not show the next recommendation in the same message.

Use plain words and short sentences. Explain a report term or a file name the first time. Do not send the whole list
for approval, even when many items look simple.

### Desired ✅

> **Recommendation 4 (8 left after this one): count the tests before we trust them**
>
> **Problem.** In one of the three sample applications the test command succeeded, but it ran no tests at all: the search pattern matched no file.
> The agent then called two upgrades "tested".
>
> **Change.** The installed skill gets one rule: "Record how many tests ran. A command that succeeds with zero tests counts as no tests."
>
> **How sure.** I ran the command on the unchanged application and saw the same result. It happened in one application of three, but
> several common test tools behave like this.
>
> **My advice:** accept. It costs the agent one line in its report. It does not show whether the tests are good ones; recommendation 5 is about that.
>
> Shall I add this rule?

### Not desired ❌

> Items 4, 5 and 7 (entry 3 only) are P1 skill deltas per G-3 and G-9. OK to proceed with all?

It asks for three decisions, explains no problem, and uses numbers and terms that only the notes explain.

## Read the answer

| The owner | You |
|---|---|
| Accepts | Record it, hand it to a builder, show the next recommendation |
| Accepts with a change | Repeat the changed rule in one or two sentences, record it, go on |
| Sets a condition that leaves a case open, or that can be read in two ways | If the readings lead to different behavior, propose the full rule and ask one short question before you go on. If not, say your reading, record it as yours, and go on |
| Asks a question or doubts | Answer it, with new evidence if needed. The recommendation stays open; ask again |
| Proposes something simpler | Check that it covers the evidence. Say what it would miss, if anything. The owner decides |
| Says later | Status `deferred`, with the condition for taking it up again. Offer a GitHub issue |
| Rejects | Status `rejected`, with the reason. Do not bring it back without new evidence |
| Takes up an earlier one again | The later decision wins. Mark the old text as replaced and tell its builder at once |
| Decides several at once, unasked | Record each one. Name any that has a risk they have not seen, before it is built |

Never record a decision that the owner did not make. Silence and approval of a neighboring item are not decisions.

Show the full proposed skill or standard text when the owner asks. Before the next recommendation, put at most a few lines:
the recorded change, and the agent, role and model of what you started, as a small table if there are several. The owner is
still asked one thing.

## Words for agents

Text that you agree on for the skill, the standards or a report:

- names the steps, the source and what to report. It never says "check by hand" or "manually";
- is one general rule, where that is possible, instead of a list of cases;
- says what was found and what was not checked. It never says "nothing is left open" or "all clear" without the scope;
- leaves out a warning about a tool's mistake when the tool is being corrected.

## Decision table

`decisions.md` starts with the run, the `stage` commit you compared with, and the order by topic. Then one row for every
number:

```markdown
| # | Topic | Status | Decision and conditions | Built in |
|---|---|---|---|---|
| 4 | Tests | accepted | Rule as shown. See "Record 4" | draft pull request <link>; one line for each if there are several |
| 5 | Tests | changed | Only for packages that the upgrade moves. See "Record 5" | builder started |
| 6 | Reports | open, being discussed | | |
| 7 | Reports | deferred | After the new report format is merged | issue <link> |
```

Status is one of `open`, `accepted`, `changed` (accepted, but not as the list had it, also when you improved the text before
you showed it), `deferred`, `rejected` or `merged into <number>`. Add "being discussed" to the one that is in front of the
owner, so that a new session knows where to go on.

## Decision record

Write it before you do anything else with a decision. While a condition is still being cleared up, the row stays
`open, being discussed`, with the owner's words in it:

```markdown
## Record <number>
- **Decided:** <accepted | changed | deferred | rejected> by the owner, <date>. Reason, in the owner's words where they gave one.
- **Agreed text or behavior:** <exact words; this is what the builder uses>
- **Where:** <Audit, Code Scan, remediate tool, installed skill, installed standard, report>
- **Conditions and limits:** <when it applies, when it does not, what must stay. Mark your own reading as "lead's reading">
- **Replaces:** <earlier text that no longer counts, or "none">
- **Depends on, and grouped with:** <numbers, pull request>
- **To see it in `stage`:** <file and section, or test; filled in when it is merged>
```
