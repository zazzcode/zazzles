# 16 — What runs before an operation, and who the caller is

Branch `scan-entry-access`, base `stage` after [13](13-handler-registration.md). Wave 2, after 13 in the same lane. Pattern 18.
Parent: [plan](README.md) · [shared contract](contract.md)

Shorter: the facts are fixed here; how the model uses them is decided by [17](17-experiment-access-and-fields.md).

## 1. Capability

Every entry says which checks run before its handler and before each operation, and which values identify the caller, in JavaScript, Python and PHP, with any framework. Go lists and shows them. It does not call them enough.

## 2. Why

A claim about missing permission needs the checks that exist. Express and Symfony have an access reader. Python, Next.js, plain PHP and unknown frameworks have none. Today a missing access record would not contradict the answer "access is adequate"
(`judge/authorization.go:41-53`), so a Python record could become Protected for no reason.

## 3. Behavior

1. **Checks before the handler.** In the order in which they run: middleware and wrappers of the route, its router and the application; decorators; dependencies of a FastAPI-like signature; included files in PHP that run before the operation. For each: position, source, and a kind found by structure:

   | Kind | Structure |
   | --- | --- |
   | `may_stop` | On some way it answers or throws, and on another it continues |
   | `always_continues` | It only continues |
   | `package_check` | A function of a package; its arguments are shown; what it does is not read |
   | `unread` | Neither |

2. **Checks inside.** The conditions between the start of the handler and the operation where one side leaves. Their operands have origins as in [15](15-record-operations.md): request, caller, stored, constant, unknown.
3. **Caller values.** A value is `caller` when the server established it: a session read; a member of the request that a check before the handler assigned, such as `req.user = …`, `g.user = …`, `request.state.user`; the return value of a dependency; a token payload that a verifying call returned. The evidence is the
   assignment or the verifying call. A name alone, such as `user`, proves nothing. Values that the request can set without a check, such as a cookie or a header, stay `request`.
4. **The access record.** `EntryAccess.Authentication` gets the value `unresolved` for every entry where a check `may_stop`, `package_check` or `unread` exists and no contract of today decides, and `none` only when the whole chain was read and no check exists. Next.js, Python, plain PHP and unknown frameworks get a record.
   **A missing access record bars Protected** for every claim that rests on access. This is a policy change and only blocks.
5. Express and Symfony records of today keep their values and requests. New text goes only into the new requests of 17 and 18.

## 4. Cost and bounds

The chain is read once for each registration; a check's body at most once for each project. 64 checks for each entry, then the gap `access_chain_limit`. No requests.

## 5. Tests and acceptance

| AC | Criterion |
| --- | --- |
| AC-1 | The same five applications in JavaScript, Python and PHP: no check; a project check that reads a session; a package check with an invented name; a check that only logs; a check on one route of two |
| AC-2 | Order: a check that is registered after the route, or on another router, is not in the chain |
| AC-3 | Caller values by each way of 3.3; a forged header, a cookie and a request field named `user` are `request` |
| AC-4 | An access claim without an access record is not Protected with stubbed answers at 0.99 |
| AC-5 | Express and Symfony records and requests are byte-identical |
| AC-6 | Both readers accept old and new reports |

## 6. Measurement

None. No judged request changes.

## 7. What stays specific, and why

The readers of Express order, Symfony configuration and the three authentication packages of today. They let the judge say "adequate" from a contract. An unknown package check is shown as source with `package_check`; the model may weigh it, and it stays Review until measured. Session and dependency access of known Python
frameworks belongs to their connectors.

## 8. Out of scope

Whether a check is enough; roles and their order; configuration outside the project.

## 9. Change log

- 2026-12-15 · Drafted. About 30 counted files.
