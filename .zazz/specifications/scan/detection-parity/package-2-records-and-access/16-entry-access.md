# 16 What runs before an operation, and who the caller is

Branch `scan-entry-access`, base `stage` after package 1. Package 2, wave 1, lane B. Pattern 18. Point 5 of section 3 needs the result of
[29](29-experiment-package-operations.md); until then such values stay `unknown`.
Parent: [package 2](README.md) · [shared contract](../contract.md)

The facts are fixed here. How the model uses them is decided by [17](17-experiment-access-and-fields.md), and only
[18](18-record-access.md) reads them in the scanner.

## 1. Capability

Every entry says which checks run before its handler and before each operation, and which values identify the caller, in JavaScript,
Python and PHP, with any framework. Go lists and saves them. It does not call them enough, and it sends them nowhere in this change.

## 2. Why

A claim about missing permission needs the checks that exist. Express and Symfony have an access reader; Python, Next.js, plain PHP and
unknown frameworks have none ([pattern 18](../01-patterns.md#18-who-may-call-this-entry)).

The existing access record cannot simply be filled for more entries. `EntryFacts.Access` is sent in authorization and account requests
(`judge/authorization.go:176`, `judge/account.go:227`) and read by the policy (`judge/authorization.go:39-53`) and by the saved-report
reader (`analysis/saved_protection.go:141`). Filling it for new entries would change requests and statuses of records that exist today.

## 3. Behavior

1. **A new saved field**, `EntryFacts.Checks`, optional. `EntryFacts.Access` and everything that reads it stay as they are.
2. **Checks before the handler**, in the order in which they run: middleware and wrappers of the route, its router and the application;
   decorators; dependencies of a signature (`Depends(...)` and similar); included files in PHP that run before the operation. For each:
   position, source, and a kind found by structure:

   | Kind | Structure |
   | --- | --- |
   | `may_stop` | On some way it answers or throws, and on another it continues |
   | `always_continues` | It only continues |
   | `package_check` | A function of a package; its arguments are shown; what it does is not read |
   | `unread` | Neither |

3. **Checks inside.** The conditions between the start of the handler and the operation where one side leaves. Each operand gets an
   **origin**: `request`, `caller`, `stored`, `constant` or `unknown`, with evidence. 16 defines this type in `parse`;
   [15](15-record-operations.md) uses it for its selectors.
4. **Caller values.** A value is `caller` when code of the project shows that the server established it: a session read; a member of the
   request that a check before the handler assigned (`req.user = ...`, `g.user = ...`, `request.state.user`); the return value of a
   dependency of the project. The evidence is the assignment or the dependency. A name alone, such as `user`, proves nothing.
5. **Values from a package call**, such as the payload that a token verifier returns, are `unknown`, shown with the call, and lead at
   most to Review. They become `caller` only for a call that [29](29-experiment-package-operations.md) classified as `checks_secret` (the request is built by [15](15-record-operations.md); until 15 is merged the value is `unknown`),
   if 29 passed for that kind. No list of token or session libraries is written.
6. Values that the request can set without a check, such as a cookie or a header, stay `request`.
7. `Checks.complete` is true only when the whole chain was read. An entry whose chain holds no check and was read completely has an
   empty list with `complete` true.

## 4. Cost and bounds

The chain is read once for each registration; a check's body at most once for each project. 64 checks for each entry, then the gap
`access_chain_limit` and `complete` false. No requests.

## 5. Tests and acceptance

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | The same five applications in JavaScript, Python and PHP give the expected `Checks`: no check; a project check that reads a session; a package check with an invented name; a check that only logs; a check on one route of two | Package tests |
| AC-2 | A check registered after the route, or on another router, is not in the chain | Package tests |
| AC-3 | Caller values by each way of 3.4; a value from an invented token verifier is `unknown`; a forged header, a cookie and a request field named `user` are `request` | Package tests |
| AC-4 | Every judged request of all saved applications is byte-identical, and no status changes | `recorddiff --requests`, replay of saved answers |
| AC-5 | Both readers accept old and new reports | Reader tests in `scan/internal/analysis` and `agent/internal/codescan` |

## 6. Measurement

None. No request and no status changes (AC-4).

## 7. What stays specific, and why

The readers of Express order, Symfony configuration and the three authentication packages of today stay for `Access`. They let the judge
say "adequate" from a contract. Session and dependency access of known Python frameworks belongs to their framework lines. An unknown
package check is shown as `package_check`; the model may weigh it in 18.

## 8. Out of scope

Whether a check is enough; roles and their order; configuration outside the project. Using `Checks` in a request or a policy: 18.

## 9. Change log

- 2026-12-15 · Drafted. About 30 counted files.
- 2026-12-15 · Reviews 1 to 3 of the plan applied; the plan's change log says what changed.
