# Sensitive fields of a stored record: what we expect on the samples

**For the lead and the reviewers. Who builds the change does not open this page.** It is an estimate from reading the source against the rules of the [specification](../specifications/scan/sensitive-record-fields.md) on 2026-12-25. Nothing was built and no model was asked. The numbers of the places are those of its [inventory](../specifications/scan/sensitive-record-fields.md#samples-with-this-weakness).

## Estimate

| Expected result | Places | Python | JavaScript | TypeScript |
| --- | --- | ---: | ---: | ---: |
| Finding expected, 13 | P2, P4, P5, P11, P12, P13, J1, J3, T1, T2, T3, T6, T7 | 6 | 2 | 5 |
| Finding possible, 9 | P6 (a list for an admin page?), P7, P8 (a business function?), P9, P10 (the model must know the package's user model), T4 (computed write in a loop), T5 (password masked, emails stay), T9 (the source computes the token), J5 (emails in a list joined by an unread call) | 5 | 1 | 3 |
| Review, 4 | P1 (fixed text), P3 (own data, and a fixed number when the record is missing), J2 and T8 (own data) | 2 | 1 | 1 |
| Known miss with a gap, 1 | J4 | 0 | 1 | 0 |
| **27** | **26 records at best** | **13** | **5** | **9** |

Outside the inventory: V1 and V2 give a finding (expected), V3 to V5, V7 and V8 are asked about and end in Review, and vuln-demo-app `server.js:296` is Review by rule. "26 at best" is the claim of the rules on code that shaped them. If the owner reverses [L2](../specifications/scan/sensitive-record-fields.md#decisions-taken), P4 and V2 become Review.

**No place is expected to end as Not applicable.** A hard-coded value bars it, and so does an origin that was not read. P3 has both a stored and a hard-coded card number, so it stays Review also if the model finds nothing private.

## CAP-03, every step

capital gives no finding. The owner wanted one on CAP-03, and its card values are fixed text in the source.

1. The route and its handler are found. Works today. The returned value is the response, and `ProfileInResponse(profile=…)` is a constructed project class. New, slice 1.
2. The parameter `profile` is filled by a provider that is not followed, so the origin of its fields is `unread`. Its declared type is the class with the four card fields: `declared_only`.
3. For one user name the handler writes fixed text into the four fields (`profiles.py:25` to `:29`). For every other name the fields keep what the provider put in. So they also have the origin `literal`.
4. All four card names, with the two that slice 1 adds, and also `username` are on the list. **The route is recorded and asked.**
5. The model sees the literals in the handler and the sentence that fixed text does not count. What is left is the name, a biography, a picture and two flags. Expected answer: `nothing_private`. **Not measured.**
6. The origins `unread` and `literal`, and `declared_only`, each bar Not applicable. **Status: Review. No finding.** When the scanner can follow the provider, only `literal` is left for the card fields, and the status stays Review.

## The rest of capital

About 17 of 24 routes would be asked, because articles and comments contain the same profile class with its card fields and `username`: three profile routes, two for comments, about seven for articles, two for the user, and three for sign-up and login. The names of variables, and routes that are asked about only because an unread call got a listed name, are not in this count, so it can be higher. No finding is expected there, and all end in Review. The old login, `authentication_old.py:32` (CAP-09), sends `username` and `email` of the account that the request names, with no password check: possible as `private_data`, and not counted above. `membership.py:20` neither logs nor returns the card number that it takes. CAP-08 is recorded today by the command analyzer; CAP-01 and CAP-11 belong to the shared access check (issue 645).
