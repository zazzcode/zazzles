# Proof that an attack is stopped, and required follow-ups

## 1. Capability

Three gaps from the remediation runs of 2026-12-22, each accepted by the owner on 2026-12-23:

- An upgrade cleared a high advisory in Audit while the application kept signing with a short key, the weakness that
  the advisory is about. The dev team or the owner must see this as required follow-up work.
- The same status code came back for a stopped attack and for any other failure, so it proved nothing.
- A safety rule refused an attack test, and nothing said that the agent must stop and what to record.

This deliverable changes the installed `remediate` skill and the matching user guides. Audit is unchanged.

## 2. Required reading

- [Skill organization](skill-organization.md), section 5, for the rule "a blocked attack must fail because of the fix".
- [Working tests before the first upgrade](tests-before-remediation.md).

## 3. Rules

| Rule | Place |
|---|---|
| A status code alone is no proof; show an error or log line that names the code that rejected the attack, or an ordinary request that differs only in the attack part and has a visible effect; a test may read the server log | `behavior.md` step 2 |
| If an attack test is impossible or not allowed, stop: no rephrasing, splitting or handing it on | `behavior.md` step 2 |
| For a package upgrade, a version check then counts, with "Cleared by version. Attack test: not done" and the reason; never "blocked" | `behavior.md` step 2 and "PR body" |
| A version check is not enough for the application's own code or an unsafe setting; those stay open. The structural proof that the source handoff allows for some Code Scan items stays valid | `behavior.md` step 2 |
| Lead, worker and reviewer of dependency work are sent to these rules; a reviewer asks for no attack test that is impossible or not allowed | `dependencies.md` step 4, `stack.md` review checklist |
| Read what each critical or high advisory is about, and the new version's security warnings; if the application's own setting is unsafe, the advisory is not fixed | `strategy.md` |
| Report it as "Required follow-up", directly under the result and named in the result line, with problem, risk, dev team, owner and done when | `behavior.md`, `dependencies.md` step 6 |
| Never create, request or print a production key | `behavior.md` |
| The Code Scan agent receives both reports and makes the dev team's part as a draft; without Code Scan work both parts stay open | `SKILL.md`, `sources.md`, `behavior.md`, user guides |

## 4. Decisions

**Decision.** A follow-up stays out of the Scan work list and its counts. **Why.** Only Scan evidence adds work to that
list, and its totals must match the saved report.

**Decision.** The code change for a follow-up needs the same permission for source edits as every repair. **Why.** The
report describes work; it grants nothing.

**Decision.** The Code Scan agent uses the two reports only for the follow-ups. **Why.** Only saved Scan evidence decides
which Scan items are eligible.

## 5. Acceptance criteria

1. Both installed copies of the behavior card hold the rules for proof and for a missing attack test, with the limit to
   package upgrades, and the dependency loop and the review checklist lead to them. `TestInstallProofRules`.
2. The strategy card sends an unsafe setting to the follow-up section, and that section holds the five points, the result
   line, the PR text and the rule about keys. `TestInstallRequiredFollowUp`.
3. `SKILL.md`, the source handoff and the dependency loop name the handover and the open follow-ups.
   `TestInstallRequiredFollowUp`.
4. The user guides name the follow-ups where they describe the result and the handover to Code Scan.
   `TestGuidesNameRequiredFollowUp`.

Not proved here: that an agent recognizes every such advisory. A short key with an upgraded library is the case to try in
the next run.

## 6. Out of scope

Detecting an unsafe setting in Audit or Code Scan.
