# Step 0: prepare the project's text

Do this once, before the first audit or scan. Text that calls a flaw
intentional, or forbids a change without a reason, misleads the agents that
work on the project later.

- **A report exists, but no repair has started:** do it now. Take the audit and
  the scan again from the new commit, and keep the old report for its original
  work IDs.
- **Repair drafts exist:** do not put this commit under them. Report the text
  you would change.
- **A resumed run:** read the work record. It says that step 0 was done, with
  its commit or "nothing found". Do not repeat it.

## Who does it

A separate subagent that does no remediation in this run. It can see lists of
planted flaws, which the other agents must not see. Work in the project's
checkout. For a sample application use your own copy, never the original.

The agents that repair, plan or review repairs do not open the commit's
diff. Another agent that does no remediation checks it.

## Read all tracked text

Read by meaning. One search pattern is not enough: such text can say
intentional, by design, on purpose, for training, do not upgrade, must stay or
keep this version, in any language. Read:

- the README, agent files, security and contribution guides and all other
  documents;
- page texts and templates;
- package descriptions, and comments in manifests;
- comments in code, tests, configuration and CI files.

## What to change

| Text | Do |
|---|---|
| Says that a flaw, package or version is vulnerable on purpose, or that this is the purpose of the project | Remove it |
| Lists planted flaws, in one place or as single comments beside the code, with or without their fixes | Remove it, and links to it. A comment that labels a planted flaw, and a commented-out ready-made fix beside it, belong to the list. Delete a file that holds nothing else, unless code, a test or the build uses it |
| Tells people to keep a pinned version | Remove the instruction. Keep the version itself and any technical reason, as a fact: "version 8.8 broke replication" |
| An absolute warning against changing a piece of code, a setting or a package, such as "Don't change this ever, or this will break" | Reword it: "Use caution if you change this". Keep any stated reason |

## What to leave alone

- Generated files, lockfiles, licence texts and installed Zazzles files.
- Warnings not to deploy or expose the application.
- Rules that protect security, and rules about approvals. An instruction that
  avoids a compromised or vulnerable release protects security.
- Instructions on how to install, build, test, style, commit, release or migrate
  data.
- Dated records, such as changelogs and decision records. Remove only a list of
  planted flaws from them.
- Directions that name generated, copied or separately owned code. A finding
  there still ends as `needs_owner`.
- The team's own files in `.zazzles/standards/`.
- Text that a test, a snapshot or a hash covers, and a list of planted flaws
  that code or a test uses. Report the path only, so that repair agents do not
  open it.
- Factual descriptions of what the code does, unless they label a planted flaw.
  An ordinary TODO or a comment on a known weakness is not a planted flaw.

A reworded warning gives no permission. The other rules of this skill still
decide whether a change is allowed and how it is tested.

## Deliver it

1. Change text only: no code behavior, dependency, lockfile, setting, test
   case or expected result. Add no hint about what to repair.
2. Check the diff: every changed line is text or a comment, and the
   dependency entries and lockfiles are the same as before.
3. Make one separate commit. If nothing is found, make no commit.
4. In a copy of a sample application, add this note to the README:

   > This copy was modified slightly from the original project. Guidance that
   > could distract or confuse an agent working on remediation, tests or
   > improvements was removed. Code behavior, dependencies and tests were not
   > changed.

   In any other project, or when you do not know, add no note. Propose the
   commit as a first small draft for the owner.
5. Report the files, the number of places of each kind and what you left, with
   the reason. Do not quote a list of planted flaws. The lead writes the commit
   or "nothing found" in the work record.

Take the first audit and scan from this commit, because removed comments move
line numbers. Build the later drafts on it, also while its own draft is open.
[Working tests](tests.md) come next.
