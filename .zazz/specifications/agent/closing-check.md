# Check the whole run before the final message

## 1. Capability

The rules about reviews, the final audit, published branches and the last overview stand in different cards. In a long
run, or after a new session, an agent can end without one of them. The installed `remediate` skill gets one short list,
"Before your final message". The owner accepted it on 2026-12-23.

## 2. Required reading

- [Manage dependency branches](../../../agent/assets/remediate/references/stack.md): the work record and saved reviews.

## 3. Rules

- The list has five points: each pull request has a passed review of its latest version or says "Not reviewed by
  another agent"; each review is saved in full, word for word; a final audit of the last version is saved; no published
  branch was replaced; the last pull request shows the final state of the whole run.
- If something is missing, the agent does it without asking, within the limits of the cards: no review round after the
  last one and no forced push to repair a branch. If it cannot, it says so in the pull request, under "Not fixed, and
  why" of the overview. A run without a pull request puts the overview where the card says.
- With several drafts, the final audit also covers one commit that holds every reviewed dependency draft.
- The branch point means no rewrite and no forced push. The proof is that the pushed commits are still in the branch.
- The agent copies the list into its work record at the start of the run and updates it as pull requests are finished.
  A point is done only with its proof beside it, such as the reviewed commit, the saved review report or the audit folder.
- Each point links the rule that it repeats. The list adds no new rule about reviews, audits or branches.
- Who marks a pull request ready does not change.

## 4. Decisions

**Decision.** The list stands in the skill file, not in a card. **Why.** A card that is not opened cannot help at the
end of a run.

**Decision.** No new file for the run. **Why.** The work record exists already, and a new session reads it.

## 5. Acceptance criteria

1. Both installed copies hold the list with the five points in order, the rule for a missing point, the copy into the
   work record and the proof rule. `TestInstallClosingCheck`.
2. The order of a run leads to the list at its start and at its end. `TestInstallClosingCheck`.
3. The list links the expected rules, and each link reaches a heading of an installed card. `TestInstallClosingCheck`.
4. The user rules name the check. `TestGuideNamesClosingCheck`.

Shown only by the next run: its work record holds the list with a proof beside each point, and its pull requests say
what could not be done.

## 6. Out of scope

A tool that checks the list, and any change of who marks a pull request ready.
