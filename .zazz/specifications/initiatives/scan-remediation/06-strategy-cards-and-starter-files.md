# Code Scan remediation 06: strategy cards and starter files

[Initiative](index.md) · [Shared rules](implementation-plan.md#shared-rules) · **Needs:** [04](04-specification-and-two-pull-requests.md), and the owner's approval of each changed text

[Capability](#capability) · [Decisions](#decisions) · [Scope](#scope) · [Acceptance](#acceptance) · [Stop and ask](#stop-and-ask)

## Capability

The installed cards help an Agent to repair several findings of one route together, to answer a Review item, and to build one protection for many routes.

## Decisions

### D-1: Several findings of one route

**Example:** input validation, an injection and a log line in one handler. The Agent plans one check of the input at the start of the route and one set of tests, and not three patches that overlap.
This stands once in `sources.md`, and not in each card. **Why:** it holds for every pair of strategies.

### D-2: Real or not

Each card under `agent/assets/remediate/references/strategies/` already has a pattern to check. Where it does not say it, it gets two short lines: what in the code shows that the problem is real, and what shows that it is not.
"Not real" needs the file and line of the protection, and a test that fails without it. [04](04-specification-and-two-pull-requests.md#d-2-the-way-of-one-item) says in which pull request the test stands.

### D-3: One protection for many routes

`limit-records-to-the-caller`, `enforce-the-field-policy` and `secure-the-setting` say what a shared check needs: a list of every route behind it, the routes that stay open to anyone, and a test for both.

### D-4: The starter files of the target

- `.zazzles/specs/README.md` and `specs-index.md` speak of refactors today. They get a place for the specification of a repair: item, plan, state and both pull requests. The rule about the yes changes already in [04](04-specification-and-two-pull-requests.md#d-4-where-the-texts-go).
- `project-preferences.md` gets the kinds of answers that come back in Code Scan, such as allowed redirect targets, or 403 or 404 for another person's record.
- An update keeps what a team changed, as today.

## Scope

**In:** `sources.md` and the cards that D-2 and D-3 name, the three starter files, their checksums, and the tests that read them.
**Out:** new strategies or kinds of weakness, the coding standards of the target.

## Acceptance

| # | What holds | Test |
|---:|---|---|
| 1 | Each strategy that the scan can name still has its card | The existing tests of the cards |
| 2 | Each strategy card says what shows "real" and "not real" | `TestCardsAnswerReviewItems` (new) |
| 3 | An update brings the new starter text where nobody changed it, and leaves a changed file | The existing tests of the starter files, with the new texts |
| 4 | The texts are those that the owner approved | Read by the reviewer |

## Stop and ask

- A card would need a rule for one library or framework.
