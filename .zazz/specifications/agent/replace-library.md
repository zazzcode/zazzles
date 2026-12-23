# Replace a package that has no safe version

## 1. Capability

When no release fixed a weakness, the replacement card named four options without an order, a method of comparison or a limit
for own code. The owner decided on 2026-12-23 that the agent first replaces the part that the application really uses, because
many applications use only a few functions of a library. This deliverable changes the installed `remediate` skill and the user
page.

## 2. Required reading

- [Choose a safe version and prove it is used](choose-version.md).
- [The pull request tells the team everything](pull-request-overview.md).

## 3. Rules

- Order: list what is used; the language or platform; a small module of its own; another maintained package.
- Own code fits in one file with some functions, under 500 lines. Another package needs a small change and no difference that
  users notice. If neither fits, or users would lose a function, the work is not started: the finding is not fixed, with the
  reason and a required follow-up.
- No own code for encryption, sign-in, sessions, cleaning HTML or parsing untrusted data. The package's source is never copied.
- Old and new code run on the same input, also hostile input, and every difference is explained.
- Every replacement has a draft of its own. Two good options may become two drafts, "Option A" and "Option B".
- For a package that comes in through a parent, the parent is replaced, and only when it cannot be upgraded or removed.
- The Code Scan agent, which receives the required follow-ups, does not start a replacement that was left out.

## 4. Decisions

**Decision.** The card gives a few examples of built-in functions and no list. **Why.** A list gets old. The agent reads the
documentation of the version that the application runs on.

## 5. Acceptance criteria

1. Both installed copies hold the order, the limits and the case in which the work is not started. `TestInstallReplaceLibrary`.
2. The cards that name a replacement lead to this order, and no card has a replacement started that was left out. `TestInstallReplaceLibrary`.
3. The user page describes the rule. `TestRemediationRulePages`.

Not proved here: that an agent follows the card. No run has replaced a package by own code yet.

## 6. Out of scope

A preference with which a team allows or limits replacements. It comes with the review of the installed standards.
