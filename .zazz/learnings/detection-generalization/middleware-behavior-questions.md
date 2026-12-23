# Asking what a middleware function does, then whether it is weak

**Finding.** Two closed questions find most weaknesses in middleware that hold no dangerous call. Asking first what the code does,
and only then whether that is weak, found the same 19 of 21 held-out weaknesses as asking directly, with 8 wrong claims instead of 18.
It is not exact enough for more than Review: 8 of 39 held-out functions had a wrong claim, against a limit of 10%.

2026-12-22. Gemini `gemini-decision-1` only, 291 paid requests, 0 failures. 85 functions: 46 invented (23 pairs of a weak and a safe twin)
and 39 real ones of six sample applications. Labels and the pass rule stood before the first request. Not built: it is
[step 14](../../specifications/report-shared-code-middleware/14-middleware-behavior.md) of the shared code plan.

| Rule, on held-out rows, one run | Limit | Result | |
| --- | --- | --- | --- |
| Expected weaknesses reported | at least 80% | 19 of 21 (90%) | pass |
| Safe functions with a false report | at most 10% | 2 of 20 (10%) | pass, at the limit |
| All functions with a wrong claim | at most 10% | 8 of 39 (21%) | **fail** |

## Results

Rows: 85 functions. 46 invented (23 pairs of weak and safe twin), 39 real. Reported = step 1 `does` and step 2 `vulnerable` or
`weak_practice`. "Safe, wrong" = safe functions with any false report. Final wording (w2).

**Held-out (39 functions, run once)**

| Language | Rows | Weaknesses | Step 1 yes | Step 2 confirmed | Safe functions | Safe, wrong | Wrong extra behaviors | Step 2 cannot tell |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Python | invented | 4 | 4 | 4 | 4 | 0 | 1 | 0 |
| Python | real | 3 | 2 | 2 | 1 | 1 | 2 | 0 |
| JS/TS | invented | 4 | 4 | 4 | 4 | 0 | 1 | 0 |
| JS/TS | real | 5 | 5 | 4 | 7 | 1 | 4 | 1 |
| PHP | invented | 4 | 4 | 4 | 4 | 0 | 0 | 0 |
| PHP | real | 1 | 1 | 1 | 0 | - | 0 | 0 |
| **All** | | **21** | **20** | **19** | **20** | **2** | **8** | **1** |

Python alone misses rule 2 (1 of 5 safe functions). PHP has one real held-out row and no real safe one.

**Tuned (46 functions; not evidence of accuracy)**

| Language | Rows | Weaknesses | Step 1 yes | Step 2 confirmed | Safe functions | Safe, wrong | Wrong extra behaviors | Step 2 cannot tell |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Python | invented | 4 | 4 | 4 | 4 | 1 | 3 | 0 |
| Python | real | 6 | 6 | 6 | 1 | 0 | 0 | 0 |
| JS/TS | invented | 4 | 4 | 4 | 4 | 0 | 2 | 0 |
| JS/TS | real | 7 | 7 | 6 | 11 | 1 | 1 | 0 |
| PHP | invented | 3 | 3 | 3 | 3 | 0 | 2 | 1 |
| PHP | real | 1 | 1 | 1 | 0 | - | 1 | 0 |
| **All** | | **25** | **25** | **24** | **23** | **2** | **9** | **1** |

**Twins.** No safe twin was reported for its own behavior, in either part (0 of 23). One tuned safe twin got another, wrong one.

**Baseline, step 2 for all 20 behaviors without step 1 (held-out).** Same 19 found and the same 2 safe functions wrong, but 18
wrong extras instead of 8, on 13 functions instead of 8. It also used 33% more tokens. **Step 1 pays for itself.** The answers to
the 49 questions asked both ways were identical to the last digit: the judge answers each question on its own, so questions in one
request do not influence each other.

**Deciding line.** The wire format allows it: a second closed question with one choice for each numbered line. By my reading 42 of
the 43 confirmed weaknesses had the right line, and the other named the line where the call starts. It is usable as evidence.

**Neutral control.** 10 tuned requests with one neutral sentence added, 23 answers: 0 changed between reported and not reported,
3 changed choice, average shift 0.05, largest 0.16.

## Every miss and every false report

**Misses (held-out)**

| Function | Weakness | Why |
| --- | --- | --- |
| vuln-django-play-plus `accounts/middleware.py:8` | ORIG-023, logs request data | The logging is in a library base class whose source is not in the project. Step 1 said `cannot_tell` (0.59). Correct for what it was shown |
| juice-shop `server.ts:183-184` | allows every origin (`cors()`) | A library call with no options. Step 1 yes, step 2 `cannot_tell`. The default of the library is not in the source |

**Miss (tuned):** vulnerable-node `server.js:90`, error text in the page. Under w2 the first choice was `safe_here`, although the two
weakness choices together had 0.54. The next line of the same function (`:94`, the whole error object) was reported, so its card stays. Adding up the two choices would have kept it;
that is an idea for the next measurement, not a result.

**False reports (held-out)**

| Function | Wrong behavior | Why |
| --- | --- | --- |
| vuln-django-play-plus `api/exceptions.py:6` (**safe**) | b17, data shared between requests | Sets a flag on the database connection object. Arguable, but I had not allowed for it |
| juice-shop `server.ts:343` (**safe**) | b05, goes on after a failed check | Reads "always calls next" as passing a failed check. There is no check |
| VCX-nestjs-key `apps/gateway/src/edge/edge.ts:62` | b19, other check switched off | Second name for the removed security headers (b09 was right) |
| vuln-django-play-plus `integrations/middleware.py:16` | b19 | Same |
| vulnerable-node `server.js:54` | b09, protection header | Second name for the cookie flags (b10 was right) |
| juice-shop `server.ts:184` | b01, origin copied from the request | Wrong name for "every origin" |
| invented p09 weak (JS) | b06, role from the caller | The role comes from the unchecked token, so the text is literally true. Counted as false because I had not listed it |
| invented p23 weak (Python) | b08, written to a log | It is a response header, not a log. The model chose "no line does this" |

**False reports (tuned), safe functions:** juice-shop `lib/insecurity.ts:175` (b07; the token is looked up in a table of checked tokens)
and the invented safe twin that sets debug to off (b17). The other 7 extras are on 6 weak functions: b17 four times, b19 twice, b20 once.

**A weakness the list cannot see:** VCX-nestjs-key `apps/accounts/src/legacy/legacy-token.guard.ts:43` (AUTH-001), a token checked
without naming the allowed algorithms. No behavior describes it. The function was reported for its committed secret only. This is the
main risk of the approach: what is not on the list is not asked. An open "anything else?" would make the model guess, so the list has
to grow from security knowledge, reviewed like the check list of a family.

## Wording

**What worked (w2, frozen before the held-out run).** The behaviors are shortened below.

Step 1, 20 items in one request: "Does this function do the following? {behavior}"

| Choice | Text |
| --- | --- |
| `does` | A statement in these lines does exactly this, for some or all requests. |
| `does_not` | No statement in these lines does this. The lines may do something related, but not this. |
| `cannot_tell` | It depends on code or settings that are not shown. |

Step 2, only for `does`: "Behavior: {behavior} With the whole function in view, what is this behavior here?"

| Choice | Text |
| --- | --- |
| `vulnerable` | The function does this, and a caller or another site can use it to get data, rights or actions that the application does not mean to give. |
| `weak_practice` | The function does this, and it lowers a protection of the application, but it does not by itself give a caller data, rights or actions. |
| `safe_here` | The function does this in a way that gives no one data, rights or actions that they should not have, and lowers no protection. |
| `not_done` | The function does not do this. What it does on these lines is something else, which this text does not describe. |
| `cannot_tell` | It depends on code or settings that are not shown. |

The task text of step 2 also says: "Judge each behavior only for what its own text says; another behavior of the same lines has its own question."

**The 20 behaviors:** Origin header copied into the answer (b01); every origin allowed (b02); debug on (b03); error text in the
response (b04); goes on after a failed check (b05); identity from the caller (b06); token read without checking the signature (b07);
secret to a log (b08); protection header removed (b09); cookie attributes left out (b10); check left out for some requests (b11);
secret compared with an ordinary operator (b12); secret written in the source (b13); client address from a header (b14); link built
from the request's host (b15); response stored for others (b16); request data kept in shared memory (b17); all fields copied (b18);
another check switched off (b19); internal data in the response (b20).

**What did not work.** The first wording (w1) found all 25 tuned weaknesses but gave 38 wrong reports, on 21 of 46 functions; 5 of 23
safe functions were wrong. A weak function got the same weakness under several names. w2 narrowed 11 behavior texts, said "exactly
this", and gave "something else" its own choice: 9 wrong reports on 8 functions, for one lost answer.

**Tried on paper, not useful:** keeping one item for each deciding line. On held-out rows it dropped 3 right answers and removed no wrong
one (declared before the run as a second reading).

## Requests, tokens and cost

| Round | Requests | Input tokens |
| --- | ---: | ---: |
| Tuned, w1: step 1 and step 2 | 46 + 42 | 110,342 + 60,103 |
| Tuned, w2: step 1 and step 2 | 46 + 40 | 126,166 + 45,545 |
| Held-out, w2: step 1 and step 2 | 39 + 29 | 106,839 + 31,684 |
| Held-out baseline | 39 | 183,903 |
| Neutral control | 10 | 14,083 |
| **Total** | **291** | **678,665** |

That is about twice the planned 150 and under the stop at 300: two tuning rounds and the baseline cost more than planned.
**Per function: 1.7 requests and about 3,550 input tokens** (baseline: 1 request, 4,700). About 0.2 s a request. The project records
no price, so I give tokens, not money.

What a scan would add, if every function that passes the "runs around requests" question is asked:

| Sample | Functions | Requests | Input tokens | Basis |
| --- | ---: | ---: | ---: | --- |
| VCX-nestjs-key | 25 | about 44 | about 89,000 | measured in the design probe |
| juice-shop | about 44 | about 77 | about 156,000 | 22 in a half sample, doubled |
| vuln-django-play-plus | 10 | about 17 | about 36,000 | measured in the design probe |
| laravel-vuln-lab | 2 | about 4 | about 7,000 | its two middleware |
| vulnerable-node, nodejs-goof | not measured | | | I tested 6 and 2 functions |

Asking only functions that were **placed** on entries is cheaper: VCX has 12 real middleware functions, so about 21 requests.

## What this settles of issue 480

| Row | Settled? | Evidence |
| --- | --- | --- |
| CORS, `Origin` copied from the request, in middleware | **Yes** | 5 of 5 found, 3 of them held-out (Django, VCX, Laravel lab 14). Both safe twins (fixed list) stayed silent |
| CORS, `*` written as a header | Yes, on one held-out row | Reported as weak practice (0.59 for both weakness choices together); its twin stayed silent |
| CORS through a library call (`cors()`, Juice Shop) | **No** | Needs a Go rule that sends the call and its options, and the default of the call as knowledge next to the question |
| Debug mode switched on at runtime, in middleware | **Likely, not proven** | 2 of 2 found (Laravel lab 17, one invented), but both fell in the tuned half. The safe twin was not reported for debug but got a wrong b17 |
| Cookie flags, cookie written in middleware or a session set up there | **Yes** | 5 of 5 found, 3 held-out. Both safe twins stayed silent |
| Cookie flags, cookie written in a route handler (Laravel lab 15) | **No** | It is not middleware, so nobody asks. Needs the rule of issue 480 that makes each cookie write a candidate |

The session settings rows are library calls on a registration line, not project functions. They work only if Go sends that call.

## Honest limits

- **Small numbers.** 21 held-out weaknesses. One answer more or less moves a rate by 5 points. Each behavior has 1 to 5 weak rows, so no
  behavior is measured on its own. PHP real code: 2 functions.
- **The twins are easy.** I wrote them, they are short, and each has one clear difference. 12 of 12 held-out weak twins were found
  against 7 of 9 real weaknesses. The real rows are the better guide.
- **Blindness.** The behavior list and the twins were frozen before I read a sample function. I had read issue 480, the brief and the design
  review, which name some of these weaknesses and functions. I had seen the held-out real functions when I wrote w2; I changed texts only
  from tuned answers.
- **One author wrote the labels**, checked against the catalogs where one exists.
- I picked the functions. A scan would also ask handlers and helpers that pass the first filter by mistake; not measured.
- **Status: Review only.** Failing the third rule does not support anything higher, and "not reported" is never Protected.
