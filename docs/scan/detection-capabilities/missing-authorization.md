# Missing authorization

[Detection capabilities](../detection-capabilities.md) · [Analysis rules](../analysis/authorization.md) · [CWE-862](https://cwe.mitre.org/data/definitions/862.html) · [CWE-639](https://cwe.mitre.org/data/definitions/639.html) · [CWE-291](https://cwe.mitre.org/data/definitions/291.html)

Code Scan reports an operation that changes or reveals a record the request selects when
no recorded guard and no entry rule covers it. The scanner lists the guards and the
entry's access. The decision model judges whether they are enough. Select the family
with `--only-family authorization`. The family reads JavaScript, TypeScript and PHP. Python has no
adapter for it, so a Python application gets no authorization record.

A confirmed record is `missing-authorization`, or `address-based-access` when the only
guard is an address check.

## What is reported

| Facet | Reported when | Remediation |
| --- | --- | --- |
| `object_level` | A request-selected record is updated or deleted, or a file named by one of its fields is written or deleted, with no adequate guard and inadequate entry access | Authorize the operation on that record |
| `function_level` | A role-source field is written. On a created record the written value comes from the request | Do not let the request choose a privilege, and require the same access on every entry that writes the field |
| `data_exposure` | A response or template returns a credential, login identifier or role source of a request-selected or enumerated record | Return those fields only to a caller the entry's access admits |

## Access sources

| Source | What is read | Result |
| --- | --- | --- |
| `access_control` `path` | A supported prefix pattern against the route path up to the first `{` | First match wins |
| `access_control` `route` | The route name | Exact match |
| `PUBLIC_ACCESS`, `IS_AUTHENTICATED_ANONYMOUSLY` | The role string | Authentication `none` |
| Any other role | The role string | Authentication `required`, role listed |
| Firewall `security: false` | The same path subset | Authentication `none` |
| `form_login`, `http_basic`, `json_login` | The firewall key | Evidence on the entry |
| `#[IsGranted]`, `@IsGranted`, `denyAccessUnlessGranted` | A role argument on the class or the action | Merged with the rule. A non-role leaves access unresolved |

## Subject and operation

The subject is `request_selected` when a route placeholder or a request value chooses
the record, `enumerated` when every record is loaded, `session_user` when the record is
the logged-in user, and `created` when the action constructs it. A session user and a
created record that receives no request-derived role are not candidates. A dynamic
property write stays a mass-assignment candidate and is not also an authorization
candidate.

## Guards

| Kind | What it is |
| --- | --- |
| `ownership_check` | The record is compared with the session user, or the query is scoped to that user |
| `role_check` | `isGranted` exits before the operation |
| `authenticated_check` | A missing user exits before the operation |
| `secret_check` | A stored field of the record is compared with a request value |
| `address_check` | The peer address is compared with literal addresses |
| `guard_unclassified` | A private helper was followed and its body is not one of those kinds |

## Plain PHP

A plain PHP file has no access configuration, so its entry access is not recorded and
`access_adequacy` rests on the source alone. Two shapes are recorded:

| Shape | Record |
| --- | --- |
| An address check is the only guard of a constant SQL write, or of a file write or delete | A candidate with no facet; a confirmed record is `address-based-access` |
| A SQL `UPDATE` or `DELETE` whose `WHERE` clause compares a column with a request value | An `object_level` candidate on subject `table:<name>`. A `WHERE` part read from `$_SESSION` is an `ownership_check` guard of form `query_scope` |

A row selected only by a session value is not recorded. Pages that are anonymous by design,
such as a recovery page that stores a token on the row a submitted address selects, are
recorded too; the model judges them. `SELECT` and `INSERT`, statements with bound parameters,
and `WHERE` comparisons other than `=` are not read.

## Recorded and decidable

An entry rule that matches, a modeled guard, the subject, the operation and the census
fields of a write or a read. Peer entries that write the same field are listed with
their access. An address-guarded record lists the server-side requests in the same
report. Those requests are not changed.

## Recorded in Review

| Gap | Why it is in Review |
| --- | --- |
| `access_rule_unresolved` | The path expression is outside the supported subset |
| `access_rule_condition_unmodeled` | The rule uses `ips`, `host`, `port`, `allow_if`, `requires_channel`, `request_matcher` or `attributes` |
| `voter_unmodeled` | `IsGranted` is not a role, or it takes a subject |
| `access_expression_unmodeled` | The check is an expression |
| `authenticator_unmodeled` | The firewall uses `custom_authenticators` |
| `guard_unclassified` | A private helper's check has no modeled kind |
| `symfony_config_unread` | `security.yaml` could not be read |
| `address_trust_configuration_unread` | A framework client address depends on trusted-proxy configuration that was not readable. When the files are readable, `address_trust` is `configured`, `not_configured` or `partial` from `trusted_proxies`, Apache `remoteip` and nginx `real_ip`. The gap does not by itself block the claim |

## Not recorded

A write of the session user's own record. A created record whose role fields are not
request-derived. A key-controlled write, which mass assignment already owns. A read of
a field that is not a credential, a login identifier or a role source. Command
execution guarded only by an address. Voters, expressions and custom authenticators
beyond the gap. Access is not a protection for any other claim.

## JavaScript and TypeScript (Express)

An `object_level` candidate is recorded for a state change on a record the request selects:
a Sequelize `Model.update`, `destroy`, `increment` or `decrement` with a `where` option, an
instance `update`, `destroy` or `save` on a record `findByPk` or `findOne` returned, or an
`update` or `remove` on a Mongo-style collection the NoSQL family models. A selector key carries a
request value that reaches it without a server-side keyed store. A second key that is not the
request's, or a request field that a middleware on the entry's chain overwrites, is recorded as an
`ownership_check` guard in the `query_scope` form. A Sequelize model counts only when it is
declared as a class that extends the imported `Model` (`class User extends Model`, then
`User.init(...)`). The same calls on a model from `sequelize.define(...)` give no authorization
record. Generated finale-rest update and delete
endpoints are selected by their `:id` parameter. An Express entry's access is `required` when a
verified authentication middleware (`express-jwt`, `passport.authenticate`, `requiresAuth()`)
precedes the handler, `unresolved` when a local middleware ends the response on one branch and
calls `next()` on another, and `none` otherwise.

For a generated endpoint, Code Scan checks whether an earlier same-method, same-path handler
ends dispatch. The known cases include a resolved asynchronous handler that always sends the
response through a supported wrapper. A possible ordinary continuation, route skip, or
intervening error recovery retains the generated operation in the scan.

A separate `data_exposure` claim covers credential-backed fields emitted from verified Sequelize,
Prisma and Mongoose associations. The existing request-selected owned-record claim and this
credential claim can apply to the same response. The decision model weighs access to the
credential fields even when the caller is authenticated. See
[relationship and projection coverage](information-exposure.md#credential-fields-in-related-response-records).

A scoped question can identify whether an authenticated collection update only records the
actor's own participation in a shared record. It requires source evidence for the actor, the
membership check and the paired update. A supported shared interaction is Not Applicable for
the ownership claim. An unresolved effect stays in Review.
