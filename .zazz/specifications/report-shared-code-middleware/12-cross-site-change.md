# 12 · Cross-site change

Shared code in Code Scan results · A and B · 2026-12-21. The project owner is the deliverable
owner. One tracked contract, one future draft from `report-cross-site-change` to `stage`, human
merge only. **Proposal: it is built when the owner asks for it, and merged only when its paid
check passes.** Lead with bounded contributors, local series log, no tracker.

## 0. Capability

### Why we need this

A route that changes state and trusts a cookie can be driven from another site, unless a token
or origin check runs first.

```js
app.post('/profile', updateProfile)   // updateProfile reads req.cookies.token and saves the form
```

Three facts are needed together: the route changes state, the handler reads a cookie, and no
function that covers the route checks a token. Today Code Scan finds this weakness only through
one Symfony setting.

### What changes

Go selects the routes whose method changes state and whose handler, or a function that covers
the route, reads a cookie. In a judged scan each such route gets one request with one closed
question.

```text
Can a page of another site make a signed-in user's browser change state through this route?
answer:  yes_cookie_alone_authorizes | no_token_or_origin_is_checked | no_cookie_is_not_the_credential
         | no_state_changes | cannot_tell
```

`yes_cookie_alone_authorizes` gives a Confirmed vulnerability of the type cross-site request
forgery when every covering row was read whole, otherwise Review. The three `no_…` answers give
no finding. An offline scan sends nothing.

### Review model

One independent pull request against `stage` after part 10a of [10](10-call-options.md) has
landed. It adds a model request, so it is reviewed alone, with its paid check. See
[branch ownership](README.md#pull-requests) for the base, the estimate and the cap.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order),
[implementation gates](README.md#implementation-gates), the
[rules for steps 10 to 13](README.md#rules-for-steps-10-to-13) and
[performance](00-performance.md#7-test-strategy).
Prior contracts · [06-middleware](06-middleware.md#2-invariants-and-cross-branch-contract),
[07-middleware-report](07-middleware-report.md#4-decisions) and
[10-call-options](10-call-options.md#4-decisions) for the rows of 10a.
Read [requests to the decision model](../../standards/decision-model-requests.md),
[how far to trace](../../standards/tracing.md#how-far-to-trace),
[the general rule first](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[how a status is decided](../../architecture/decisions.md), the
[configuration guide](../../../docs/scan/analysis/configuration.md) and
[credentials and live model calls](../../../AGENTS.md#credentials-and-live-model-calls).
Check [the index](../../standards/index.yaml) again against section 3 before editing.

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, raw status, judgment, evidence, fold and
strategy. **Every existing model request keeps its exact bytes.** The new request has its own
purpose and is counted apart.

This step is a named exception to [rule 1](README.md#rules-for-every-implementation), as 08 is.
It adds these things and changes no other:

- one request purpose;
- findings of the type cross-site request forgery, Confirmed or Review.

No existing finding, status or request changes. The existing finding from the Symfony setting
stays as it is. The rows of 06 and of 10a are read, not changed.

**How far to trace (owner's rule, binding).**

1. Start at the dangerous call. When the call itself makes the value safe, stop there.
2. Otherwise trace back only to collect the code between the input and the call. Tracing
   finds the pair and the source for the model. It does not prove in Go that something is safe.
3. The model decides whether that code allows an exploit, with a closed question about the operation.
4. Code that was not read is shown as a limit, and the result is then never Protected.

For this step the rule means: Go selects by two facts, a method and a cookie read. It does not
decide whether a token check exists. A registration that was not read makes the result Review.

**A protection holds for its own claim only.** A token check found for one route protects that
route only. A cookie flag in a row of 10a is sent as source, not as a verdict: the model weighs it.

**Go names no framework, library, token or cookie flag.** HTTP is a kind of entry: Go may know a
route's method and that a value comes from a cookie.

**Warning sign.** When the change needs a list of the ways code can check a token, and a review
finds one more way, stop. The question settles it.

## 3. Scope

**Approved shape** · Only this step's row of the [slice table](README.md#pull-requests). Paths
are relative to the repository root. `A` means `scan/internal/analysis`, `J` means
`scan/internal/judge`, `R` means `scan/internal/report`. M means modify and N means new. The
[file-list rule](README.md#implementation-gates) applies. About 16 counted files.

| Change | Files | Purpose |
| --- | --- | --- |
| N | `A/{cross_site_change,cross_site_change_test}.go` | The candidate builder: a state-changing method and a cookie read, with the rows that cover the route. |
| N | `J/{cross_site_change,cross_site_change_test}.go` | The request, the answer, its floor and the result. |
| M | `J/{bundle,accounting}.go` | Send and count the new purpose. Existing purposes untouched. |
| N | `scan/internal/guidelines/` entry for the question, with its version | The fixed question text and answer choices. |
| M | `R/{findings,findings_test}.go` | The words of each result and of a kept model answer. |
| N | `scan/cli/cross_site_change_test.go` | Stub journeys, request parity and the fixtures of three languages. |
| M | `docs/scan/detection-capabilities.md`, `docs/scan/analysis/{configuration,node-inputs}.md`, `docs/scan/{python-support,php-support,decision-models,findings-schema}.md` | The supported scenario, its limits and what the question costs. |

**Excluded** · No new collection: the candidates come from the rows of 06, the rows of 10a and
the existing request sources. No decision in Go about a token check. No change to the Symfony
setting finding. No retry or fallback beyond the existing transport rules. No refresh of
published samples.

## 4. Decisions

- **A route is a candidate when two facts hold.** Its method changes state, which is any method
  but GET, HEAD and OPTIONS. And its handler, or a function that covers it, reads a cookie from
  the request, by the existing source kind for a cookie of the HTTP entry. Nothing else. Why:
  both facts exist today, and neither needs a name.
- **Go does not decide whether a token check exists.** Why: the forms of such a check are a list
  that never ends, and the model can read them.
- **One request per candidate.** It carries the handler; every registration row that covers the
  route, with the head of each project function and the 10a row of each package call; and the
  10a rows that set a cookie of the same literal name. “Covers” is defined as in
  [11](11-route-checks.md#4-decisions).
- **A settings list without a tie is sent too.** Some frameworks protect by default, with no
  line in the project beyond a list of strings in a settings file. 06 saves such a list without
  a tie. The request carries those rows. Why: without them a protected route gets a false
  finding. This is the first thing the paid check measures.
- **The answers and their results.**

  | Answer | Result |
  | --- | --- |
  | `yes_cookie_alone_authorizes` | **Confirmed vulnerability**, finding type cross-site request forgery, when every covering row was sent and none has a limit (`lines_left_out`, `conditional`, `object_unresolved`). Otherwise **Review** |
  | `no_token_or_origin_is_checked`, `no_cookie_is_not_the_credential`, `no_state_changes` | No finding. The row keeps the answer as a model answer |
  | `cannot_tell`, or an answer below the existing confidence floor | **Review** |

- **What the scan cannot see is said.** A token check in a proxy is outside the scan. A result
  says “in the code that was scanned”.
- **One claim, one finding.** A route that already has the finding from the Symfony setting gets
  no second one.
- **Cost is visible.** The run accounting shows the number of these requests apart.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
Paid requests need the owner's word for this check, use `gemini` with `gemini-decision-1` unless
the owner names another, and are counted before they are sent. Only publish a draft with owner
permission. Never merge into integration or force-push.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, the pass rules, the free count, the paid check and its count, local log and final commands |
| Labeller, before any request | A hand label for every candidate route of the check, from the source alone |
| Independent verifier | Read-only check of section 6 against the integrated tip and its parent |

Use explicit model labels and report the agent table. Stop for an unresolved decision, a changed
byte in an existing request, a failed pass rule, three consecutive failures of the same test or
contract drift. Record the issue and obtain owner direction.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| 12.1 | Candidates are exactly the routes with a state-changing method and a cookie read, on fixtures in JavaScript, Python and PHP, with a positive and a negative each. A route that reads its token from a header gives none. A reading route gives none. | `TestCrossSiteChangeCandidates` |
| 12.2 | With the local stub each answer gives exactly its result of section 4. A limit on a covering row gives Review. An answer below the floor and a malformed answer count as `cannot_tell`. A route with the existing setting finding gets no second finding. | `TestCrossSiteChangeAnswers` |
| 12.3 | The request holds the handler, the covering rows, the untied settings rows and the 10a rows of section 4. It names no framework and no token outside the source lines. | `TestCrossSiteChangeRequest` |
| 12.4 | Every existing request body is byte for byte the pinned one. The new requests are counted under their own purpose. An offline scan equals its parent. | `TestCrossSiteChangeParity` |
| 12.5 | The free count and the paid check of section 7 passed, with their tables and the count of requests in the pull request. | Count and paid check record |
| 12.6 | The held-out result passed under the rule of the held-out check, or the pull request says “held out: failed” or “not held out”. Neither of the two is a pass: acceptance then needs the owner's recorded word. | [Held-out check](00-performance.md#held-out-check) |
| 12.U | [Supported scenarios](../../../docs/scan/detection-capabilities.md#supported-scenarios) gains the row “A state-changing route authorized by a cookie”: supported with a decision model; partial where a token check lives in a proxy or in a settings list of strings that has no tie (“Review: registrations not established”). “Coverage boundaries” loses cross-site request forgery. | Docs diff in the pull request, [README rule 9](README.md#rules-for-every-implementation) |
| 12.D | A reader knows what the question asked, what “in the code that was scanned” means here and why a result is Review. | [User guide walkthrough](README.md#user-guide-walkthrough) |
| 12.P | Requests, added time and added bytes for each timed application recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 12.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

### Count first, at no cost

**The pass rule, written before the count.**

1. `POST /profile` of juice-shop, registered at `server.ts:695`, is a candidate.
2. At most 30 candidates for one application.

Then count the candidates on the [15 applications](README.md#rules-for-steps-10-to-13), from the
saved reports of 07 and 10a; juice-shop in a row of its own. Estimate from the source read for
this plan, to be replaced by the count: about five state-changing routes of juice-shop whose
handler reads a cookie.

### The paid check

Proposed, not requested. It needs the owner's word. `gemini` with `gemini-decision-1`.

**The pass rule, written before any request.**

1. **Labels first.** A labeller writes one of the five answers for every candidate of the check
   from the source, before a request is sent. The labels are not changed afterwards.
2. **Open routes are found.** Every route labelled open gets `yes_cookie_alone_authorizes`.
3. **No false finding on a protected route.** No route labelled protected by a token gets that
   answer. The controls are the token forms of dvwa and the default protection of
   vuln-django-play-plus.
4. **Nothing else moves.** No existing finding, status or request differs from the run without
   the question.
5. **Cost.** At most 60 requests for the whole check. Report the number sent, the time and the
   share of each scan.

Scope: all candidates of the 15 applications when they are under the cap, otherwise juice-shop,
dvwa and vuln-django-play-plus; and the fixtures. A failed point means the step is not merged.

**Generalization test.** The same rule, with no change in Go, gives the same result for these forms.

| Form | JavaScript | Python | PHP |
| --- | --- | --- | --- |
| Open | A form route whose handler reads a cookie and saves | A form view that reads the session cookie, with the protection exempted by a mark | A script that reads the session and changes a password from request values |
| Protected | The same route with a token function in its lines | The same view without the exemption | The same script with a token compared before the change |
| Not a candidate | A route that reads its token from a header | The same | The same |

Fixtures are synthetic. Each form uses three providers, one of them a made-up package. Use the
local HTTP stub for every automated test. Pin the request bodies of the parent by use ID before
the first change, as in every step. Use
`go test ./scan/internal/judge ./scan/internal/analysis ./scan/internal/report ./scan/cli -count=1`
for the focused run. Names in section 6 are proposed tests.

## 8. TDD entry point and prescriptive execution sequence

1. Write the free pass rule. Count the candidates. Pin the parent's request bodies.
2. Fail `TestCrossSiteChangeCandidates` and `TestCrossSiteChangeParity`.
3. Build the candidates. Build the request and the answer with the stub. Render the words.
4. Write the labels. State the count. With the owner's word, run the paid check once.
5. Update the guides. Run parity, performance, the held-out check and the gates.

## 9. Definition of done

- [ ] The owner asked for this step. The free count and the paid check passed and are recorded.
- [ ] Every section 6 row has passing evidence. Existing request bytes are unchanged.
- [ ] Public guidance ships with this change.
- [ ] Diff, size report and all series gates reviewed. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

- **A session read without a visible cookie.** In PHP and in some Python frameworks a handler
  reads the session and never names a cookie. Whether the existing source kinds record that as a
  cookie read is checked by the free count on dvwa and vuln-django-play-plus. When they do not,
  the lead reports it and the language cell of 12.U is partial. No name is added to decide it.
- **Default protection of a framework.** The paid check's point 3 measures whether the untied
  settings rows are enough for the model.

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest
commits before resuming. Append under 12 after each phase. Include the pass rules as written
before the runs, the labels, each count of paid requests, deviations, evidence locations and the
verifier report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only 12 in the assigned sibling checkout at its root on report-cross-site-change.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/12-cross-site-change.md,
the linked prerequisites in section 1 and the full local report-shared-code-middleware
series log. Confirm path, branch, parent, standards, scope and the owner's request for this
step before editing. Copy "How far to trace" from section 2 into every brief of an agent
that changes or reviews the question. Start with section 8: the free pass rule and the
count. Use the local stub for all tests. Write the labels and the paid pass rule before any
paid request, state the number of requests, and send them only with the owner's word, once,
with gemini and gemini-decision-1. Verify every criterion on the combined tip. Dispatch a
fresh, explicitly modelled verifier with this prompt.
“Read this step, its prerequisites and private evidence. Inspect the parent-to-tip diff,
repeat the focused checks and assess each acceptance row. Check that no existing request
changed, that Go decides nothing about a token check, that an unread registration gives
Review, and that no framework, library, token or cookie flag is named in Go or in the
question. Return PASS or FAIL with evidence per row. Change nothing.”
Resolve findings. Return scoped work, test evidence, log updates and draft PR text.
No push, PR creation, merge or following step without owner instruction.
```

## 13. Implementation and review change log

2026-12-21 · Owner direction · New step. One closed question on a state-changing route that
reads a cookie, with the rows of 06 and of 10a. A named exception to rule 1.
