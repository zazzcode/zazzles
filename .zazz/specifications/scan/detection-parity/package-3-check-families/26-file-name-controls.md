# 26 Functions that keep only the file name

Branch `scan-file-name-controls`, base `scan-account-flows`. Package 3, wave 3, lane A. Pattern 28.
Parent: [package 3](README.md) · [shared contract](../contract.md)

## 1. Capability

A correct use of "keep only the file name" is recognized in JavaScript, Python and PHP, and the model gets one consistent statement about it.

This is a small **precision step**, one of the exceptions of [contract, rule 1.2](../contract.md#1-invariants): a new guard can lead to Protected. It needs the owner's approval (decision 1 of [package 3](README.md#decisions-for-the-owner)).

## 2. Behavior

1. **One neutral guard**: `component_sanitizer`, which exists. It is set for `path.basename`, `path.parse(x).base`, `os.path.basename`, `Path(x).name`, `basename`, and for `secure_filename` as today, when the result is the last part joined to a directory that the request does not supply, and nothing decodes or changes it afterward.
2. **What it does not cover** stays visible as facts of today: the result `..` or an empty name, which `basename` can return and `secure_filename` cannot; a backslash on Windows; a name that overwrites another file.
   A guard from a `basename` function protects only if the code also excludes `..`, or the joined path is used in a way where `..` names a directory and the operation needs a file. If that is not read, the guard is listed and the record stays in Review.
3. **Contradiction removed**: for a value with this guard, the fact "carries its operand into the result …; it is not a validator" (`langpy/path_claims.go:90`) is not sent. One fact replaces it, in the place of the sentence it contradicted. That is the one measured case in which a fact in a request helped.
4. **Question**: the choice `lexical_boundary` names the second form: "… or the value was reduced to its last path component by a function that removes every separator, and is joined to a fixed directory". Only records that carry this guard get the new protocol version of the path questions. All other path requests keep their bytes.
5. Replacing separators by a pattern counts only in the form that exists today (`langjs/path_guards.go:200-206`).

## 3. Tests and acceptance

| AC | Criterion |
| --- | --- |
| AC-1 | Read, write and upload, in three languages: the function before the join, after the join, before a decoding step, on the directory part, shadowed, in a helper, with and without an exclusion of `..` |
| AC-2 | With stubbed answers: a boundary answer is accepted for a listed guard and rejected without one |
| AC-3 | No request without this guard changes |
| AC-4 | No known vulnerable record becomes Protected |

AC-1 and AC-2 are package and judge tests with stubbed answers; AC-3 is `recorddiff --requests`; AC-4 is the paid check of section 4.

## 4. Measurement, rule fixed now

All judged records with the guard, plus 20 vulnerable and 20 safe synthetic forms over the three languages, before and after, and the neutral sentence on 20: at most 160 requests. Pass: at least 15 of 20 safe forms leave the state "finding"; all 20 vulnerable forms stay findings or Review, none Protected; no other judged record of the set gets worse beyond
the neutral movement. If it fails: keep the guard fact in the record, keep the old question, and record the result.

## 5. What stays specific, and why

`secure_filename`, one library function with a documented effect. The others belong to the languages. An unknown sanitizer stays `unknown`.

## 6. Cost

None. At most 0 more requests in a scan.

## 7. Change log

- 2026-12-15 · Drafted. About 16 counted files.
- 2026-12-15 · Review 1: package 3, after package 1, so it no longer runs beside 10, which is cut.
