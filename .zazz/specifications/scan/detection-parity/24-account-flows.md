# 24 — Answers that reveal an account, and weak recovery

Branch `scan-account-flows`, base `scan-settings`. Wave 5. Pattern 26.
Parent: [plan](README.md) · [shared contract](contract.md)

Shorter. It needs [14](14-statement-columns.md), [15](15-record-operations.md), [16](16-entry-access.md) and [20](20-credential-storage.md).

## 1. Capability

A lookup of an account that answers differently when the account exists, and a recovery secret that can be guessed, are recorded in JavaScript, Python and PHP.

## 2. Behavior

1. **Lookup**: a `read` of 15 on a container with a proven credential field, selected by a request value, in an entry whose access is not `required`. The finder lists of Sequelize and Mongoose and the PHP statement patterns are removed when the records are equal.
2. **Two sides**: the branch on "no result". The responses of each side in order: status, body text, redirect, template, thrown error. The comparison of PHP (`langphp/branch_responses.go`) becomes the neutral rule: equal lists give no record; a part that is not read is `response_unresolved`.
3. A lookup that also compares a credential is a login, not a lookup. A login that answers "no such user" and "wrong password" differently is a lookup with two sides, if both answers come from the same statement's result.
4. **Recovery**: a value that the project stores or sends as a secret: its source and strength, defined by the language (`Math.random`, `random`, `rand`, `uniqid`, time, a digest of known values, against `crypto.randomBytes`, `secrets`, `random_bytes`). A secret is proven by use: it is compared with a request value before a change of a credential field.
   Delivery: `mail()` and Symfony Mailer of today; any other package call that receives the secret and an address is a delivery with unknown transport, Review.
5. **Questions and policy** of today, for all. `accountContractOK` (`judge/account.go:70`) accepts a neutral `secret-delivery-v1` for records without a mail contract.

## 3. Cost

One request for each lookup with different sides and for each secret: expected 0 to 4. Only functions that hold an operation of 15 are read for sides.

## 4. Tests and acceptance

| AC | Criterion |
| --- | --- |
| AC-1 | Registration, recovery and login forms in three languages, with SQL, an ORM and an invented ORM |
| AC-2 | Safe: equal answers, an answer in a background job, an entry behind a check, a lookup on a container without a credential |
| AC-3 | Weak and strong secret sources of each standard library; an invented mail package |
| AC-4 | Requests of today's records are byte-identical; no lost record |

## 5. Measurement

At most 70 requests, half safe, standard pass rule.

## 6. What stays specific, and why

The Symfony user provider and Symfony Mailer, as contracts of today. Random sources belong to the languages.

## 7. Change log

- 2026-12-15 · Drafted. About 30 counted files.
