# 20 How a password is stored

Branch `scan-credential-storage`, base `scan-settings`. Package 3, wave 2, lane A, before 19. Pattern 21.
Parent: [package 3](README.md) · [shared contract](../contract.md)

It binds existing questions to facts of [14](../package-2-records-and-access/14-statement-columns.md) and [15](../package-2-records-and-access/15-record-operations.md). Standalone fix [S2](../standalone-fixes.md#s2-password-record-protected-against-its-own-facts) must be merged first. It proves the credential fields that [19](19-field-writes.md), [21](21-state-exposure.md) and [24](24-account-flows.md) use. The lead completes this file in place from the merged facts, and has it reviewed, before its branch starts.

## 1. Capability

A password that is stored as one fast digest, or as plain text, is recorded in JavaScript, Python and PHP, for any store.

## 2. Behavior

1. **Digest** as a fact of the value: one call of a fast digest of the standard library (`crypto.createHash`, `hashlib`, `md5`, `sha1`, `hash`), also in separate statements (`h.update(x)`, `h.digest()`). It stays on the value through encoding and concatenation, as PHP's `digest` side fact does. Algorithm, salt and repetition as today.
2. **Plain**: a request value reaches a credential column and passed no digest and no unread function.
3. **Credential column or field.** Proven by use, as [18](../package-2-records-and-access/18-record-access.md) does, in this order: a column that is compared with a digest, with a password check, or together with an account name in a statement whose empty result refuses the login; a field that a password check of the language reads (`password_verify`, `crypto.scrypt`, `crypto.timingSafeEqual`,
   `hmac.compare_digest`); a framework contract of today. A column name such as `password` is a hint: with a hint only, the record stays in Review.
4. **Where**: a written or compared slot of 14, a written field of 15.
5. **Questions**: the two of today, with no new answer. Plain text is the existing weak-storage check applied to code: today a Symfony hasher `plaintext` is already a fast digest (`analysispacks/account.go:30-38`). A plain value is a `password_hash_candidate` with algorithm `plaintext`. Go settles that no digest was applied, so only `password_input` is asked; the policy treats `plaintext` as Symfony's `plaintext` hasher is treated today. These records take a protocol version of their own; other requests keep their bytes. Digests use the contracts of today plus `python-password-digest-v1`; plain values the contract of their language.
6. `setDataValue` and the Mongoose `set` option are read as functions of the project's model (06, 07); their special code is removed when the records are equal.

## 3. Cost

No walk: facts travel with values. One request for each distinct write or comparison, expected 0 to 3 for a typical application.

## 4. Tests and acceptance

| AC | Criterion |
| --- | --- |
| AC-1 | Register, change and login forms in three languages with text SQL, parameters, an ORM and an invented ORM; digest in a helper; digest in separate statements |
| AC-2 | Safe: an adaptive function of the standard library, an unknown package function such as `hash(x)` of an invented package (Review, never a finding), a checksum of a file, a cache key |
| AC-3 | A plain password that is only compared with a stored digest through a check function gives no plain record |
| AC-4 | No lost record; PHP and JavaScript requests of today are byte-identical |

AC-1 to AC-3 are package tests with the judge stubbed; AC-4 is `recorddiff --requests`.

## 5. Measurement

New Python and SQL records and all plain records: at most 60 requests, with 15 safe forms. Standard pass rule.

## 6. What stays specific, and why

Symfony's hasher configuration and hasher class: rules in a file and an interface. Digest functions belong to the languages. An unknown hashing package gives Review with its name.

## 7. Change log

- 2026-12-15 · Drafted. About 26 counted files.
- 2026-12-15 · Reviews 1 to 3 of the plan applied; the plan's change log says what changed.
