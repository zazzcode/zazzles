# Decisions that need the owner

[Remediation Framework](README.md) · [Remediation rules](../remediation/README.md) · [Running a remediation](running-a-remediation.md)

**Planned, not built.** This page says how you will answer the decisions that an agent may not make for you. Today the
agent raises an end-of-life runtime as a draft without asking, applies Audit's overrides as drafts, and lists what it
holds under "Not fixed, and why".

## Which decisions these are

Most choices are answered by merging a pull request or leaving it. A few are not:

| Decision | Example |
|---|---|
| May the runtime be raised, and to which line? | Node.js 18 to 24; Java 8 to 21 |
| May a version be forced over a library's own choice, when it is outside what that library says it accepts? | Version 1.9 of a package, where a library asks for `~1.2` |
| How far may a migration go? | Prepare the move to a new major line, or only the compatible upgrades |
| When an older release and one under 24 hours old fix the same, which one? | Take the older, or also get a marked pull request for the younger |

They are the same for every language and package manager.

## Three ways to answer

**1. Ahead of time, for the whole project.** Put your answer into `.zazzles/standards/project-preferences.md` in your
repository and commit it. The agent reads that file before every plan. The file is Markdown. Your
choices stand in one small YAML block inside it; the text beside the block gives your reasons. A team that wants the runtime upgraded first
whenever it is out of support answers "Raise first, to the line that Audit suggests" once, and no run stops for it.

**2. On the pull request of the plan.** When a run has nobody to ask and you have set no default, the agent opens the
remediation plan as a draft pull request. For each open decision it shows what each answer would change and the exact
line to add to your preferences file. Commit that line, there or on your default branch, or answer in a comment. The next
run reads the file on your default branch first, then the file on the branch of the plan, then the comments. A comment
answers this plan only. It counts only when its author may write to the repository, and never when an agent or a bot
wrote it.

**3. In the conversation.** When you work with the agent at your desk, it asks you, one decision at a time, and asks
whether your answer is for this run or for the project.

## What you can rely on

- **The agent never writes your answer for you.** It proposes the line. You commit it.
- **There is a record.** The commit or the comment shows who allowed what and when, beside what was asked. Each pull
  request that depends on an answer says which answer it used and where it stands.
- **No answer lets the agent merge, hide a finding or skip a check.**
- **Nothing waits in an unattended run.** Without an answer the agent prepares what it can as a draft marked "needs
  your word" and goes on with the rest.
- **A marked pull request for a fix under 24 hours old never waits for these answers.**

## Without an answer

| Decision | What the agent does |
|---|---|
| Runtime raise | Prepares the raise as a draft pull request marked "needs your word" |
| Forced version | A version inside what the library says it accepts is an ordinary step. One outside is not applied; the plan names it with what it would clear. A library that names one version and no range, as is usual in Maven, is taken to accept the major line of that version |
| A younger release that fixes nothing more | Takes the older one and names the younger with its publish time |
| Migration | Prepares both options, the compatible upgrades and the migration, and you merge one |
