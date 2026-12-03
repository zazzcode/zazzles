# Juice Shop results after the Daybreak gap fixes

The 2026-12-03 evaluation used the `fix-juiceshop-gaps` worktree (base `3bcae18` with the
three local implementations) and Juice Shop at
`f189f521266f42c6bd05884468292000cee852ed`. The target checkout was clean before and
after the scans. Each full run selected every analyzer and used the default judge limit.
The [published sample](../../docs/samples/juice-shop/README.md) uses the Gemini
[directory and document refresh](#directory-and-document-reruns).

## Provider results

These totals count raw records. The HTML report folds equivalent occurrences at the
same sink and shows fewer rows.

| Decision model and run | Entries | Records | Confirmed | Practice | Protected | Review | Requests | Input tokens | Failed |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Gemini, previous published run | 194 | 305 | 54 | 1 | 6 | 244 | 84 | 409,018 | 0 |
| OpenAI `gpt-6-luna`, first full run | 194 | 348 | 51 | 3 | 3 | 291 | 126 | 625,063 | 1 |
| OpenAI `gpt-6-luna`, final-policy offline replay | 194 | 348 | 52 | 3 | 3 | 290 | 85 reused | 387,273 reused | 0 |
| Google `gemini-decision-1`, final full run | 194 | 348 | 55 | 1 | 6 | 286 | 85 | 412,413 | 0 |

Gemini's HTML shows 43 Confirmed, 1 practice, 6 Protected and 160 Review after grouping.
The offline OpenAI replay shows 42 Confirmed, 3 practice, 3 Protected and 162 Review.
Both providers found 41/41 positives in the original key, including practice findings,
and 45/75 in the extended key. The frozen comparison keeps its historical denominator.

## Daybreak cases and outbound evidence

| Case | Previous report | OpenAI, final policy | Gemini, final run |
| --- | --- | --- | --- |
| D1. Related credentials in the photo-wall response, `routes/memory.ts:24–25` | No disclosure record | Confirmed | Confirmed |
| D2. Configured URL in the log, `lib/webhook.ts:40` | No logging record | Review | Review |
| N1. Outbound destination, `lib/webhook.ts:18` | 70 raw observations with an origin label | One Review row links 70 raw observations across 42 entries with source provenance | Same |

D1 is a source-verified vulnerability at this pin. The public `GET /rest/memories` registration
at `server.ts:658` emits a related user record. The evidence traces the password digest to the
setter at `models/user.ts:73` and the TOTP secret to the verifier at `routes/2fa.ts:31`.
The one added response record names both fields. The other 347 candidate IDs match the
spec 02 offline run. The Daybreak finding is outside the historical 75-row comparison.

D2 traces the full configured URL from the helper default through the verified outbound
destination and logger. In reviewed source, the deployment setting can be an ordinary endpoint
or a URL that grants access. A missing credential role is the blocker. The 42 invocation
records fold into one Review row. The claim class remains distinct from the existing
access-log case `JS-LOG-01`.

The other Daybreak cases were outside these three specs. See the
[scope decisions](../specifications/scan/fix-juiceshop-gaps/README.md#scope-decisions).
The final Gemini report retains three previously reviewed false-positive locations
(`server.ts:294`, `routes/fileServer.ts:32`, `server.ts:307`). The OpenAI replay has
four previously reviewed false-positive locations (`server.ts:294`,
`routes/orderHistory.ts:36`, `routes/likeProductReviews.ts:35` and `:50`, with the last
two counted for authorization). Unrelated unkeyed results retain their prior review status.

## Iteration and reproducibility

The first OpenAI run kept the D1 candidate unassessed because the response receiver was
missing from the component selector's `sink_binding` evidence slot. A one-request rerun
after linking the verified receiver confirmed D1 (3,265 input tokens). The first
full Gemini run used 127 requests and 671,046 input tokens. It confirmed D1 and elevated
three D2 contexts based on a destination-only role. Reviewing the input evidence showed
no stronger credential basis in those contexts. The scheduler now retains those cases
in Review before dispatch and policy requires a source-backed credential operand. The
final full Gemini run made 42 fewer requests. The final-policy OpenAI replay used exact
saved request/response matches from the initial run and focused rerun with zero misses
and no further billable calls. All four live runs had zero provider or decoder failures.

The Gemini sample metadata stores the pin, exact binary hash and original JSON hash.
Subsequent changes excluded deliberately unassessed logging records from the CLI
incomplete-assessment count and added an inline-guard control. The saved scan
findings and assessment data are unaffected. All findings are static source judgments.

## Generated route follow-up

The prior Gemini sample contains an additional false positive on the generated
`DELETE /api/Cards/:id` at `server.ts:529`. The explicit registration at `server.ts:469`
answers first. Its delete uses a caller-scoped query at `routes/payment.ts:70`.
The original Gemini request included the generated write, ID selector and unresolved
access middleware. Its evidence omitted the earlier handler and its response behavior.
The model therefore judged authorization on an operation that never receives this request.

The follow-up reused Express route registration order and verified wrapper resolution.
A handler with a continuation parameter can preempt a generated route when the verified
response path ends ordinary dispatch, the continuation cannot advance or escape, and an
earlier sibling or intervening error middleware cannot resume dispatch. Unknown effects
retain the candidate. The anonymous fixtures cover a terminal wrapper, ordinary continuation,
route skipping, aliases, a chained callback and possible error recovery.

The offline scan changed 194 to 193 entries and 348 to 347 raw uses. It removed only
the generated card-delete entry and its authorization candidate. The explicit card delete
remains eligible for authorization assessment, and the generated basket update keeps its
reachable path. The target remains pinned at `f189f5212`.

| Authorization-only paid run | Requests | Confirmed | Protected | Review | Input tokens | Max request bytes |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| OpenAI `gpt-6-luna` | 18 | 11 | 3 | 4 | 58,301 | 16,361 |
| Google `gemini-decision-1` | 18 | 10 | 5 | 3 | 60,455 | 16,110 |

Both runs completed with zero failed requests and zero retries. The final source reproduced
all 18 exact paid request digests for each provider. Both retain the explicit
card delete as Protected and the photo-wall disclosure as Confirmed. The reachable basket
update stays Confirmed on Gemini and Review on Luna. All retained authorization verdicts
match each provider's earlier results. These are scoped reruns. The full-scan table above
preserves the earlier full measurements.

## Applicability reruns

The scanner verifies that a document insert's operand stores data using the package binding
and API contract. The authorization analyzer supplies a resolved actor, the membership check,
the selected record, and the paired write. The model assesses the effect and who may perform
it. Unknown effects retain Review. These gates use API and operation evidence across
applications.

| Claim and source | OpenAI, previous | Gemini, previous | Both after the fix |
| --- | --- | --- | --- |
| Ownership for shared participation at `routes/likeProductReviews.ts:35,50` | Two Confirmed, both false positives | Two Protected | Two Not Applicable after judgment |
| NoSQL injection at `routes/createProductReviews.ts:23` | Review | Protected | Not Applicable from verified insert contract |
| NoSQL injection at `routes/order.ts:164` | Review | Review | Not Applicable from verified insert contract |
| Ownership at the explicit address read and delete and card delete | Three Protected | Three Protected | Three Protected |

The guarded operations are `routes/address.ts:18,29` and `routes/payment.ts:70`. The NoSQL
selector claim in the review participation route stays Confirmed for both models. It is
independent of the ownership claim. The earlier explicit card handler serves the delete
request, so the generated card delete has no record.

| Current combined report | Entries | Records | Confirmed | Practice | Protected | Not Applicable | Review | Reviewed false positives |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| OpenAI `gpt-6-luna` | 193 | 347 | 50 | 3 | 3 | 4 | 287 | 2 |
| Google `gemini-decision-1` | 193 | 347 | 54 | 1 | 3 | 4 | 285 | 3 |

| Fresh authorization and NoSQL runs | Requests | Input tokens | Max request bytes | Exact offline replays |
| --- | ---: | ---: | ---: | ---: |
| OpenAI `gpt-6-luna` | 25 | 126,570 | 41,276 | 58 |
| Google `gemini-decision-1` | 25 | 133,019 | 40,587 | 58 |

Each provider had zero failures and zero retries. The two data-only inserts used zero model
requests. The largest fresh request was 41,276 bytes, below the 60 KB working target and the
65,536-byte limit. Unaffected provider assessments were matched against the exact current
request bytes before replay. The published Gemini HTML shows 43 Confirmed, 1 practice,
3 Protected, 4 Not Applicable and 159 Review after grouping. Its four Not Applicable
records are hidden by default and available through the checkbox.
[Sample provenance](../../docs/samples/juice-shop/metadata.json)

Both providers found 41 of 41 frozen positives, with Luna reporting three practice findings
and Gemini one. Both found 45 of 75 extended rows. The confirmed photo-wall disclosure
sits outside both keys. Luna's remaining reviewed false positives are the public listing and
the delivery-status selector. Gemini retains the public listing, the bounded file read and
the published API description. Counts reflect reviewed locations.

Challenge completion can require runtime state, deployment settings, multiple actions,
or seeded data. The static answer keys count source-reviewable weaknesses and leave those
challenge conditions outside their denominator.

## vuln-nextjs paid reruns

After the applicability fixes, both providers ran all analyzers with the default judge limit on
an export of `f5d47de3b684f532141b8b4127060189c236dfd6`. Both runs produced 54 records
from 37 entries.

| Decision model | Keyed Confirmed | Practice | Protected | Review | Reviewed false positives | Requests | Input tokens | Max request bytes |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| OpenAI `gpt-6-luna` | 13/13 | 1 | 9 | 31 | 0 | 27 | 121,218 | 25,749 |
| Google `gemini-decision-1` | 13/13 | 0 | 10 | 31 | 0 | 27 | 125,507 | 25,270 |

The automated key flags Luna's practice finding on `pages/secure/redirect.js` because the
key labels it a negative control. The prior source review established a real redirect weakness.
Gemini leaves that claim in Review and marks `pages/secure/ssrf.js:26` Protected. Both runs
completed with zero failures and zero retries.
[Final reruns](#final-vuln-nextjs-paid-reruns) ·
[Counting decision](comparison-results.md#counting-rules)

## NoSQL operand and path reruns

The 2026-12-03 follow-up used scanner `2b82e039` on Juice Shop
`f189f521266f42c6bd05884468292000cee852ed`. Both providers assessed NoSQL and
path traversal. Each report replays 71 unaffected provider judgments against
exact request matches, for 83 completed assessments across 347 raw records.

| Source claim | Luna before | Luna after | Gemini before | Gemini after |
| --- | --- | --- | --- | --- |
| Delivery-status NoSQL, `routes/orderHistory.ts:36` | Confirmed false positive | Protected | Review | Protected |
| Bounded file-read path traversal, `routes/fileServer.ts:32` | Review | Review | Confirmed false positive | Protected |

The NoSQL evidence separates the primitive string equality operand from the boolean and
fixed-string update values. The path evidence links the filename guard, the argument binding,
the shortening helper, and the final file response under a fixed POSIX base. Luna answered
Protected for the file read and reported no containment control. The policy retained the
inconsistent answers in Review. The other three matching file response records gained
component evidence and retained their existing Review outcomes.

| Model | Confirmed | Practice | Protected | Not Applicable | Review | Reviewed false positives |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| OpenAI `gpt-6-luna` | 49 | 3 | 4 | 4 | 287 | 1 |
| Google `gemini-decision-1` | 53 | 1 | 5 | 4 | 284 | 2 |

Both models found 41 of 41 frozen positives and 45 of 75 extended cases, including
the previously counted practice findings. The photo-wall disclosure remains Confirmed
outside the keys. The reviewed false positives left are the public directory listing
on both models and the public API description on Gemini.
[Directory listing spec](../specifications/scan/fix-juiceshop-gaps/06-directory-listing-disclosure.md) ·
[Rendered documentation spec](../specifications/scan/fix-juiceshop-gaps/07-rendered-document-content.md)

| Fresh assessment | Requests | Input tokens | Maximum request bytes | Failures |
| --- | ---: | ---: | ---: | ---: |
| OpenAI `gpt-6-luna` | 12 | 102,865 | 41,276 | 0 |
| Google `gemini-decision-1` | 12 | 109,951 | 40,587 | 0 |

The published Gemini HTML contains 42 Confirmed, 1 practice, 5 Protected, 4 Not Applicable,
and 158 Review rows after grouping. The asset hashes and run scope are in the
[metadata](../../docs/samples/juice-shop/metadata.json).

## Directory and document reruns

The 2026-12-03 follow-up used scanner `8034c7c1` on Juice Shop
`f189f521266f42c6bd05884468292000cee852ed`. Both providers assessed insecure
configuration and information exposure. Each report replays 74 unaffected
provider judgments against exact request matches, for 83 completed assessments
across 347 raw records.

| Source claim | Luna before | Luna after | Gemini before | Gemini after |
| --- | --- | --- | --- | --- |
| Public advisory directory listing, `server.ts:294` | Confirmed false positive | Review | Confirmed false positive | Review |
| Rendered OpenAPI document, `server.ts:307` | Review | Review | Confirmed false positive | Not Applicable |

The listing evidence identifies published advisory material and supplies no sensitive
artifact or runtime writer. Both models answered benign. The scanner keeps Review because
the source inventory leaves runtime additions unresolved. The documentation evidence traces
the initializer to the checked-in OpenAPI file. Luna answered unknown and Gemini answered
benign for internal-state disclosure. The four keyed directory listing positives retained
their Confirmed verdicts, and both reports retain the photo-wall credential disclosure.

| Model | Confirmed | Practice | Protected | Not Applicable | Review | Reviewed false positives |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| OpenAI `gpt-6-luna` | 48 | 3 | 4 | 4 | 288 | 0 |
| Google `gemini-decision-1` | 51 | 1 | 5 | 5 | 285 | 0 |

Both providers found 41 of 41 frozen positives and 45 of 75 extended cases, including
the previously counted practice findings. The frozen key reports zero control findings.
Source review of the observed changes brings the reviewed false-positive counts from
one to zero for Luna and two to zero for Gemini. Results outside the reviewed set
retain their original review status.

| Fresh assessment | Requests | Input tokens | Maximum request bytes | Failures |
| --- | ---: | ---: | ---: | ---: |
| OpenAI `gpt-6-luna` | 9 | 23,823 | 15,841 | 0 |
| Google `gemini-decision-1` | 9 | 24,596 | 15,590 | 0 |

The published Gemini HTML contains 40 Confirmed, 1 practice, 5 Protected, 5 Not Applicable,
and 159 Review rows after grouping.
[Sample metadata](../../docs/samples/juice-shop/metadata.json)

## Final vuln-nextjs paid reruns

On 2026-12-03, scanner `b07fe54b` ran all analyzers with the default judge limit on
a Git archive of lab revision `f5d47de3b684f532141b8b4127060189c236dfd6`.
Each run made 27 provider requests and produced 54 records from 37 entries.

| Decision model | Run | Keyed Confirmed | Practice | Protected | Not Applicable | Review | Reviewed false positives |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| OpenAI `gpt-6-luna` | `run-3880745575` | 13/13 | 1 | 9 | 0 | 31 | 0 |
| Google `gemini-decision-1` | `run-1577716709` | 13/13 | 0 | 10 | 0 | 31 | 0 |

| Decision model | Completed assessments | Input tokens | Maximum request bytes | Failures | Retries |
| --- | ---: | ---: | ---: | ---: | ---: |
| OpenAI `gpt-6-luna` | 27 | 121,218 | 25,749 | 0 | 0 |
| Google `gemini-decision-1` | 27 | 125,507 | 25,270 | 0 | 0 |

The provider responses and every record's verdict matched the earlier applicability runs.
The scorer flagged Luna's practice finding on `pages/secure/redirect.js:10` as a control
finding. The existing source review confirmed the redirect weakness, which accounts for the
difference between Luna's automated control count and reviewed false-positive count.
Gemini left the redirect in Review and classified the same-origin outbound request at
`pages/secure/ssrf.js:26` as Protected, and Luna left it in Review.
[Counting decision](comparison-results.md#counting-rules)

The Gemini JSON, HTML and SARIF regenerated from the new provider responses match the
published artifacts byte for byte. The sample metadata records the new run and scanner
binary hash.
[Published sample](../../docs/samples/vuln-nextjs/README.md#full-application-scan) ·
[Sample metadata](../../docs/samples/vuln-nextjs/metadata.json)
