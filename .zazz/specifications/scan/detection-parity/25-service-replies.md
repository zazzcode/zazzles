# 25 — The reply of another service as data

Branch `scan-service-replies`, base `stage` after [12](12-operation-names.md). Wave 5, beside the families. Pattern 27.
Parent: [plan](README.md) · [shared contract](contract.md)

Shorter. It needs one decision of the owner.

## 1. Capability

Data that came from another web service is named as such when it reaches a dangerous operation, with one meaning and one status rule for every language and family.

## 2. Behavior

1. **Source** `external_response`: the body of a reply, as text, bytes or decoded JSON, and its headers, from any recognized outbound call: `fetch` and Node `http`, `urllib`, PHP streams and cURL, the HTTP clients of today, and calls that [29](29-experiment-package-operations.md) classifies as outbound. The address is kept with the source: `fixed`, `configured`, `request`.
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

## 5. Measurement

Records with a request-chosen address: at most 30 requests, standard pass rule.

## 6. What stays specific, and why

The outbound clients of today until 29 replaces them. An unknown client gives an unmodeled result ([09](09-helper-results.md)), which shows in Review.

## 7. Change log

- 2026-12-15 · Drafted. About 24 counted files.
