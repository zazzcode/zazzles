# 25 The reply of another service as data

Branch `scan-service-replies`, base `scan-browser-values`. Package 3, wave 2, lane B. Pattern 27.
Parent: [package 3](README.md) · [shared contract](../contract.md)

Rule 3 is an exception of [contract, rule 1.2](../contract.md#1-invariants) and needs the owner's approval (decisions 1 and 2 of [package 3](README.md#decisions-for-the-owner)). Without it, 25 ships rules 1, 2 and 4 only.

## 1. Capability

Data that came from another web service is named as such when it reaches a dangerous operation, with one meaning and one status rule for every language and family.

## 2. Behavior

1. **Source** `external_response`: the body of a reply, as text, bytes or decoded JSON, and its headers, from any recognized outbound call: `fetch` and Node `http`, `urllib`, PHP streams and cURL, the HTTP clients of today, and calls that [29](../package-2-records-and-access/29-experiment-package-operations.md) classifies as outbound. The address is kept with the source: `fixed`, `configured`, `request`.
   Decoded JSON counts in Python too; today only `.text` and `.content` do (`langpy/values.go:264`).
2. The address of a request is never the content of its reply. PHP treats the address as the content today; that false path goes.
3. **One status rule.** Recommendation, open to the owner: a path that holds only a reply from a `fixed` or `configured` address is Review at most, in every family. A reply from an address that the request chose is request data. Today the same path is Review for templates and Confirmed for XSS in Python. The rule lives in one place, `judge/origin_policy.go`, and the template
   family's own rule (`judge/code_redirect.go:51-70`) uses it.
4. The record shows the address and says whose data it is.

## 3. Cost

No new walk. Records with only such a source: expected 0 to 10 for a typical application. They are not sent to the model when the status can be at most Review and no other source is present: 0 more requests, and fewer in Python.

## 4. Tests and acceptance

| AC | Criterion |
| --- | --- |
| AC-1 | Text, JSON and header into output, command, SQL text, template and file, in three languages, for each kind of address |
| AC-2 | A path with a request source and a reply source is judged on the request source |
| AC-3 | No record is lost; each status that changes by rule 3 is listed with the owner's decision |
| AC-4 | At most 5% more records for each saved application |

AC-1 and AC-2 are package tests with the judge stubbed; AC-3 and AC-4 are `recorddiff` on all saved applications.

## 5. Measurement

Records with a request-chosen address, and every record whose status rule 3 changes: at most 30 requests. Pass: the standard pass rule, and every record that rule 3 moves from Confirmed to Review has only a reply from a `fixed` or `configured` address as source, checked by the lead from its facts.

## 6. What stays specific, and why

The outbound clients of today until 29 replaces them. An unknown client gives an unmodeled result ([09](../package-1-following-code/09-helper-results.md)), which shows in Review.

## 7. Change log

- 2026-12-15 · Drafted. About 24 counted files.
- 2026-12-15 · Review 1: rule 3 is a named exception with its own pass rule; lane B of package 3.
