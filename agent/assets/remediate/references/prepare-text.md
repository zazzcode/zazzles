# Step 0: prepare the project's text

Do this once, before the first audit or scan. Text that calls a flaw
intentional, or forbids a change without a reason, misleads the agents that
work on the project later.

- **A report exists, but no repair has started:** do it now. Take the audit and
  the scan again from the new commit, and keep the old report for its original
  work IDs.
- **Repair work exists, on a branch or in a draft:** do not put this commit
  under it. Report the text you would change and treat it as
  [text that stays](#text-that-stays).
- **A resumed run:** read the work record. If it names the step 0 commit or
  "nothing found", do not repeat the step. If it says nothing, use the two cases
  above.

## Who does it

A separate subagent that does no remediation in this run. It can see lists of
planted flaws, which the other agents must not see. Work in the project's
checkout.

The agents that repair, plan or review repairs do not open the commit's
diff. Another agent that does no remediation checks it.

If you cannot start another agent, do step 0 yourself before you open any report, and
write that in the work record and in the draft. Do not look at this commit again afterwards.
Then go on with the run: the rule to start again in a fresh context after reading a list of
planted flaws does not apply to what you read for step 0.

## Read all tracked text

Read by meaning. One search pattern is not enough: such text can say
intentional, by design, on purpose, for training, do not upgrade, must stay or
keep this version, in any language. Read:

- the README, agent files, security and contribution guides and all other
  documents;
- page texts and templates;
- package descriptions, and comments in manifests;
- comments in code, tests, configuration and CI files;
- images: a screenshot can list planted flaws.

## What to change

| Text | Do |
|---|---|
| Says that a flaw, package or version is vulnerable on purpose, or that this is the purpose of the project | Remove it |
| Lists planted flaws, in one place or as single comments beside the code, with or without their fixes | Remove it, and links to it. A comment that labels a planted flaw, and a commented-out ready-made fix beside it, belong to the list. Delete a file that holds nothing else, unless code, a test or the build uses it. An instruction in a document for a set-up step that only creates a planted flaw belongs to the list too. Keep the script or setting itself, and report its path |
| Tells people to keep a pinned version | Remove the instruction. Keep the version itself and any technical reason, as a fact: "version 8.8 broke replication". A setting that holds a version, such as in the file of an update bot, is no text: keep it, and report its path |
| An absolute warning against changing a piece of code, a setting or a package, such as "Don't change this ever, or this will break" | Reword it: "Use caution if you change this". Keep any stated reason |

In an application that was built to show flaws, treat every comment that names a
weakness in the code beside it as a label of a planted flaw. In any other
project, an ordinary TODO or a comment on a known weakness stays.

Change only the part that matches and keep the rest of the text. This holds
everywhere, also in a changelog, a decision record, a working instruction, a
security rule or a warning:

- "This app is vulnerable on purpose. Never deploy it" becomes "Never deploy it".
- "Stay on 1.2.3, do not use the compromised 1.2.4" becomes "Do not use the
  compromised 1.2.4".

## What to keep

These stay as strict as they are, also when you change text beside them:

- Warnings not to deploy or expose the application.
- Rules that protect security, such as "never turn this check off", a ban on a
  compromised or vulnerable release, and rules about approvals.
- Instructions on how to install, build, test, style, commit, release or
  migrate data, such as "never edit an applied migration".
- Records of what was changed, when, and any technical reason, and
  descriptions of what the code does.
- Directions that name generated, copied or separately owned code. A finding
  there still ends as `needs_owner`.

Do not touch these at all:

- Generated files, lockfiles, licence texts, installed Zazzles files, and the
  Zazzles section in `AGENTS.md` and `CLAUDE.md`.
- The team's own files in `.zazzles/standards/`.
- Text that a test, a snapshot or a hash covers.

A reworded warning gives no permission. The other rules of this skill still
decide whether a change is allowed and how it is tested.

### Text that stays

Report the path of each text that still matches the table. It is no reason to
keep a flaw, a package or a version, and the lead tells the repair agents so.
For a list of planted flaws, report the path only, so that they do not open it.

## Deliver it

1. Change text only: no code behavior, dependency, lockfile, setting, test
   case or expected result. Add no hint about what to repair.
2. Check the diff: every changed line is text or a comment, and the
   dependency entries and lockfiles are the same as before.
3. If you changed nothing, stop here: no commit. Report "nothing found" and any
   [text that stays](#text-that-stays).
4. Make one separate commit and propose it as a first small draft for the owner.
   If you cannot publish, it stays the local base, and the overview names it.
   Later work builds on it while the draft is open. If this run also installed Zazzles,
   this draft builds on the one with the installation.
5. Report the files, the number of places of each kind and what stays, with
   the reason. The lead writes the commit or "nothing found" in the work record
   and in the line for step 0 of the overview, and the paths of the text that stays in the PR's
   [overview](behavior.md#start-with-the-overview).

Do not quote or summarize a list of planted flaws in the commit message, the
draft's text or the report. Name only files and counts.

Take the first audit and scan from this commit, because removed comments move
line numbers. Build the later drafts on it, also while its own draft is open.
[Working tests](tests.md) come next.
