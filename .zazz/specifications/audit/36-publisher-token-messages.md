# Dependency Audit 36: refused token and unfinished publisher checks

**Branch:** `publisher-token-messages`, from `stage`; one draft pull request.
**Requested by:** the owner, 2026-12-23
([issue #597](https://github.com/zazzcode/zazzles/issues/597), added points 2 and 3).
**Builds on:** [Audit 30](30-publisher-advisories.md).
**Evaluator change:** none. No finding, total, state or reason changes.

## Problem

- GitHub answers an expired or wrong token with HTTP 401, also for a public repository. Audit said
  "GitHub gave no access", which names neither the token nor what to do.
- Two audits of one lockfile counted different numbers of affected copies, because the rate limit
  stopped the check with the publishers at a different place. Nothing in the report said so.

## Decisions

- **No new reason.** A request that carried the token and got HTTP 401 keeps the reason `no_access`
  and has the cause `HTTP 401, token refused`. The published schema, `audit compare` and the
  installed agent text read the reason, and `cause` is free text. A 401 without a token keeps the
  cause `HTTP 401`.
- **Older bundles** have the cause `HTTP 401`. A replay words them as before, also when a token was
  set: the saved answers do not say that the request carried it.
- **One refusal is enough.** After the first one, Audit sends no further request to GitHub, as with
  a used-up limit. GitHub can block a user for a time after several refused requests, and would
  then answer 403, which reads as "no access". Requests already under way still go out. Cached
  answers are still used.
- **Where it is said:** the message of the run, and the verdict on the publishers' advisories, which
  `digest.md`, `summary.md` and `report.html` show. The list of packages that were not checked has
  its own line, "GitHub refused the token".
- **Stopped early** is decided by the packages, not by the state of the check. A package left open
  as `rate_limited`, `offline`, `failed` or with a refused token can be answered in another run. The
  state `partial` or `failed` can also come only from lasting reasons, such as `not_on_github`, and
  then the sentence would be wrong. `no_access` for one repository, a project that was not audited,
  a private package and an undecided advisory are lasting too. So are the `failed` causes `too many
  pages`, `unexpected redirect` and `unrecognized response`, which come from Audit's own limits on
  an answer.
- **Sentence:** "This check stopped early. Do not compare the counts of this audit with the counts of
  another audit." It follows the counts in the verdict.
- **Replay:** an older bundle with such a package now gets this sentence. `findings.json` does not
  change.

## Acceptance

| ID | Check | Test |
|---|---|---|
| AC1 | A refused token has its own cause, GitHub is not asked again, and the saved file holds no token | `TestTokenRefused` |
| AC2 | HTTP 401 without a token, and HTTP 403 and 451, stay "no access" | `TestPublisherStates`, `TestPublisherTokenRefused`, `TestTokenNoAccess` |
| AC3 | The message, the digest, the summary and the report say that the token was refused and what to do, and no output or saved file holds it, also when the answer repeats it | `TestPublisherPrivacy`, `TestPublisherTokenRefusedCount` |
| AC4 | The sentence follows a check that the limit, a failed lookup, the offline flag or a refused token left open, and no complete check, check without the flag or check left open for lasting reasons | `TestPublisherStateTexts`, `TestPublisherLastingFailure`, `TestPublisherTokenRefused`, `TestDigestMarkdownGolden` |

## Not included

A line at the start of a run about the request limit. It is not decided (issue #597).
