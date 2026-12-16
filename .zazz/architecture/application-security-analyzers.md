# Application-security analyzers

[Architecture overview](README.md#overview)

This document owns the design of the five families `exposure`, `mass-assignment`, `authorization`, `account` and
`configuration`: how they record evidence, what they leave to the decision model, and the facts they share. They were added
for PHP in November 2026 by the [Symfony application-security lane](../specifications/scan/symfony-more-analyzers.md) (PRs 42, 43, 45 and
46) and read Express applications since [PR #48](https://github.com/zazzcode/zazzles/pull/48). None has a Python adapter (checked
2026-12-15). Languages, packs and protocols are in the [analyzer table](analysis-packs.md#current-implementation-status).

The [analysis rules](../../docs/scan/analysis/README.md) own the user-facing rule tables. The specifications own the decisions and their
acceptance evidence. What a new analyzer must touch is in the [analyzer standard](../standards/analyzers.md).

## Why these families are operation-centered

The injection families are flow-centered. Their claim is that a request value reaches an
operand, so the record is a set of dependency paths from a source to a sink slot, and each path
carries its own protection.

The application-security claims are about what an operation does on a reachable entry, not about
which bytes reach it:

- **Information exposure** has no request source at all. A reachable `phpinfo()` discloses the
  same configuration whatever the caller sends.
- **Mass assignment** has a source, but the claim is about the *names* the request supplies, not
  the values. The record follows key origin, not value content.

So these records center on the operation: the operation and its contract, the entry, the
conditions that dominate it, and the facts of the object it acts on. Dependency paths appear only
where the claim has a source, and only for the part of the value the claim is about.

## What is recorded and what the model judges

The scanner records source evidence with a cited contract. It adds no scanner-side verdict.

| Family | Scanner records | Model judges |
| --- | --- | --- |
| `exposure` | The diagnostic operation, what its contract says it reveals, the entry and whether it is served, every dominating condition | Whether the output is internal state and whether a recorded guard restricts the caller |
| `mass-assignment` | That the property names come from a whole request bag, the write shape, the target class and storage, key guards, the census roles of the target's fields | Whether the names are request-chosen, whether a guard limits them adequately, whether the target has a field the request should not choose |
| `authorization` | One protected operation, how its record is selected, guards, the access of the entry, peer entries that write the same field | Whether the request selects the record, whether a guard is enough, whether the entry's access is enough |
| `account` | An account lookup with its two responses; a recovery secret sent by mail; a password digest and its basis | Whether the responses tell an account exists; who receives the secret and how strong it is; whether the input is a password and the digest fast |
| `configuration` | One setting, its scope and the application facts joined to it | Whether the setting is in effect, whether it is a weakness, whether a mitigation removes it |

A guard is evidence, not a filter. The scanner emits the candidate either way, because whether
`if ($debug)` or a role check is enough is a judgment. The only "no claim" cases are a missing
entry (exposure) and a name the code fixes (mass assignment).

## Security-field census

The census is the fact that these families share
([lane contract §2.3](../specifications/scan/symfony-more-analyzers.md#23-facts-a-lower-branch-exposes)). For each stored field of a
Symfony project it records the roles that source evidence establishes, one evidence item per role
at the establishing source. It is computed once per project, deterministically, and cached on the
PHP source set (`langphp/security_fields.go`).

| Role | Evidence | Limit |
| --- | --- | --- |
| `credential` | `getPassword()` of a `PasswordAuthenticatedUserInterface` class, or a field written from a password-hash call | A hash written through more than one setter step is not followed |
| `login_identifier` | The entity user provider `property` in `security.yaml`, or `getUserIdentifier()`/`getUsername()` | Custom user providers are not read |
| `role_source` | Fields `getRoles()` reads, and fields a lifecycle callback reads when it writes one | One step: a call into another method or service records `security_fields_unresolved` |
| `name_hint` | A closed list of field names | A hint only; it never sets another role |
| `recovery_secret` | A recorded `secret_check` compares the field through its getter ([account security](#account-security-branch-3)) | Added after the other families copied their facts, so no earlier record changes |

Roles come from what the framework or the code does with a field. An application can call its
privilege flag anything, and the framework contract still finds it; the transfer fixture proves
that with different class, field, route and shape names. The hint list exists for code with no
contract (plain PHP, non-user entities) and is passed to the model labeled as a hint.

The census keys fields by the storage key `doctrine_storage.go` builds (`php-sql:<table>.<column>`).
A plain-PHP target has no table; its hints are keyed `php-object:<class>.<property>`.

**JavaScript census** (`langjs/mass_assignment.go` `securityFields`, keyed `js-attribute:<class>.<attribute>`):
`credential` (a set accessor storing a fast digest), `name_hint`, and `owner_reference`
(`langjs/owner_reference.go`, specification 22). The owner role is the foreign key of a Sequelize
`belongsTo` or a Mongoose `ref` to a model holding a credential attribute. Its search, `ownerKeys`,
follows the owned-model search of `authorization_reads.go` without changing it. It reads one step,
and non-literal options record `owner_reference_unresolved`. Specification 06, a draft, is to reuse it as its
identity-field basis. Before the census, `handwrittenOverwrites` drops attributes that registered
stages or the handler assign as `req.body.<name>`. It reuses `overwrittenFields`, the rule
generated finale-rest endpoints already apply in `resources.go`. Only a record with an
`owner_reference` field selects `mass-assignment-components-v2`.

## Key origin versus value origin

The PHP flow model tracks value origin as dependency paths. A foreach over a request bag binds
both its key and its value variable to the bag's paths, which is right for content: either
variable carries request text.

Mass assignment needs a narrower fact: that the *keys* are request-controlled. A value whose keys
the request controls comes only from a whole-bag reader (`all()`, `getPayload()->all()`,
`toArray()`, a whole superglobal). The key variable of a foreach over such a value carries a
request-key side fact (`phpValue.keySources`), with the iteration binding as its transfer. An
array built with literal keys never does, even when its values are request text.

The side facts (`keySources`, `keyGuards`, the `toArray` bag source and the exposure
`diagnostic` marker) ride through joins and transfers but are never content. No other claim reads
them, so no existing record changes. A literal `array_intersect_key` list rides the bag as a
`key_allow_list`; dominating `in_array` and `property_exists` tests are read from the write's
enclosing conditions.

## Family registration pattern

Each family is wired like `deserialization` but owns every component it selects:
`pack.<family>`, `claim.<family>`, `evidence.<family>`, `flow.<family>`,
`language.<family>.php` and `language.<family>.javascript`, its contracts (one for PHP and one for Node.js in exposure and
authorization; two for PHP mail and one password digest each for PHP and Node.js in account; mass assignment and configuration
have none), and its own copies of the PHP and Symfony input components
(`source.php-input-<family>-v1`, `source.symfony-input-<family>-v1`). No shared component gains a
compatibility entry, so no existing selected digest or request changes.

The policy order is in the [analyzer standard](../standards/analyzers.md#what-protected-needs). Facts reach the
request as one object for each family, such as `exposure` and `mass_assignment`, whose evidence is cited by `eN` reference.
Finding types are listed in a report only when a record of the kind exists.

## Information exposure

Record shape (`analysis.ExposureFacts`): `operation`, `subject` (`configuration`,
`environment`, `runtime_state`, `stack`), `flag`, `entry_served`, `guards`. One candidate per
operation per entry. Required roles: `diagnostic_operation`, `entry`, `control_flow`.

Direct-output operations are recorded at the call. A value-returning operation marks its value,
and the candidate is recorded at the output sink that emits it (`echo`, `print`, a `Response`
body, a Twig interpolation). A Twig record is anchored at the interpolation in the template, and its
guards are the conditions that dominate the `render` call. A marked value never output records
nothing.

Guards are the guard engine's dominating conditions. The shared engine does not treat `throw` as
terminating; changing that would change existing requests, so the exposure record also cites an
earlier `if` whose only branch ends in `throw`. Making the shared engine model `throw` is a
recorded follow-up.

Not read: exception output and Twig `dump()`. Debug mode and profiler settings belong to `configuration`.

## Mass assignment

Record shape (`analysis.MassAssignmentFacts`): `shape`, `target_class`, `target_stored`,
`key_guards`, `security_fields`, `mapped_fields`. One candidate per write per entry. Required
roles: `input_source`, `key_origin`, `property_write`, `target_class`, `control_flow`.

The existing wildcard storage writer (`storage_write_wildcard`) stays a writer of every mapped
field exactly as before; the claim cites the same position as its sink and changes no stored link.
Form, serializer and request-payload mapping onto an entity are recorded with a named gap: their
field sets depend on form types, serializer groups and validation that this version does not read.

Bounds in PHP: one census step, no Doctrine XML or YAML mapping, no `extract`/`parse_str`. A write through a named setter is
a question of authorization.

## Authorization

Record shape (`analysis.AuthorizationFacts`): facets, subject class and provenance, the
operation, census fields, guards, `method_safe`, peer access and, for an address guard,
the ids of SSRF uses in the same report. One candidate per operation per entry. Protocol
`authorization-components-v9` (Symfony branch 3 judges listed roles by who holds them; hardening 3 adds the `written_values` fact of an update and names an object-level read in the access question). Required roles: `subject_selection`, `protected_operation`,
`entry_access`, `control_flow`. Contracts `php-authorization-operation-v1` and `node-authorization-operation-v1`.

Entry access is context. In PHP it is computed from `access_control`, firewalls and
`IsGranted` before the action is walked, in Express from the middleware chain. It never protects another family's claim.
The design is [entry access and authorization](entry-access-and-authorization.md).

Bounds: one private helper, no voters or expressions beyond a gap, no trusted-proxy
configuration, no command-execution claim. A role name is a string.

### Related-record response disclosure

The JavaScript and TypeScript adapters produce association rows with a model identity, a read span,
projected fields and a path relative to the emitted value. Query projections apply at their owning
row. Serializer projections apply when that row is emitted whole. Wrappers prefix paths; direct
member reads can bypass a model serializer. The role index joins against the exact model field
when pending HTTP emissions are finalized, after the analysis has collected setters and verifier
operands across entries. The existing owner-reference detector continues to use its own evidence.

The Node authorization contract carries the resulting `data_exposure` with
`authorization.response_fields`. Protocol `authorization-response-disclosure-v1` also requires
`response_emission`, `response_binding` and `credential_role`. Projection gaps block the
confirmed outcome. The [association specification](../specifications/scan/fix-juiceshop-gaps/03-eager-loaded-response-disclosure.md)
records the supported storage bindings, HTTP response forms and release evidence.

## Account security (branch 3)

[Branch 3](../specifications/scan/symfony-more-analyzers-3.md) of the lane added family `account` with three
kinds and protocol `account-components-v2`. The registration has `KindQuestions`, set by
this family only, so each kind is asked its own questions from one claim component. The
operation contract is optional per kind, as for `pollution`: enumeration has none.

**Why enumeration is not validation.** The `account-creation-validation` type asks whether
required fields are enforced before an account is stored. Enumeration asks whether two
responses differ, and it also occurs in recovery flows where no account is created.

**Lookup-branch-response model** (`langphp/account_enumeration.go`). At a Doctrine finder
on an account class (a `UserInterface` class or a provider entity) whose criteria hold a
request value, the reader finds the first `if` on the result variable (truthiness, a null
test, `count`, `empty`, `mysqli_num_rows` for plain PHP) and reads each side's responses in
order until the action returns, continuing after the `if` when a side does not return. A
record is made only when the two lists differ. *Why compare responses with each other:*
the scanner does not know which wording reveals an account; a phrase list would encode one
application's vocabulary. The model weighs the difference. Entries with access `required`
are skipped; `unresolved` access and `response_unresolved` are blocking gaps. A lookup that
includes the `credential` field is a login and is out of scope; in plain PHP the credential
fields are the columns a statement writes from a password hash or digest.

**Secret-to-mail model** (`langphp/mailer.go`, `recovery_delivery.go`). A source marks
its value with a secret side fact that survives encoding, digests, string functions, URL
generation and concatenation, keeps the source's strength, and changes no other claim's value.
The same fact carries `secret_bits`, computed only from literal arguments: `8n` for
`random_bytes` and `openssl_random_pseudo_bytes`, `log2` of a `random_int` span rounded down
to one decimal, 122 for `Uuid::v4`, and `len * log2(alphabet size)` for
`ByteString::fromRandom` (default alphabet 62). `bin2hex` and `base64_encode` keep the count.
A digest caps it at the output size (`md5` 128, `sha1` 160, `sha256` 256, `sha384` 384,
`sha512` 512). `substr` with a literal length over a hex or base64 value caps it at `len*4`
or `len*6`. Concatenating two secrets adds the counts; joining a secret with a non-secret
keeps the secret's count. Any other call sets the bits unknown unless the secret is returned
unchanged. The transform copies the secret before writing bits. Message objects record recipient and content operands
(`api.symfony-mailer-v1`, `api.php-mail-v1`); a send whose content carries a secret records
the recipient's origin:

| Recipient origin | Result |
| --- | --- |
| Stored field of the looked-up account | No record |
| The scalar lookup criterion | `recipient_validated: full` |
| A request value used as an array (foreach, spread, an `array`-typed parameter) while the lookup read one element | `partial`, both use sites, `recipient_count: request_controlled` |
| A request value with no lookup | `none` |

*Array-shape fact:* a framework request reader returns an array for `name[]=`, so a check
of element zero says nothing about the rest. A post-pass after every entry fills the stored
field, adds census role `recovery_secret` when a recorded `secret_check` compares that field
through its getter, and keeps a stored-address record only for a weak secret. The census
role is added after the other families copied their facts, so no earlier record changes.
Mail contracts are a delivery sink for this claim only, never an XSS, header or SSRF sink.

**How a password is established** (`langphp/password_hash.go`). A fast digest marks its
value; the record is made when the value is written to a census `credential` field, when a
password-hasher class returns it from `hash()`, when `security.password_hashers` selects a
fast algorithm or names such a class by `id`, or (plain PHP) when a digest of a request
value reaches a SQL column that a `SELECT` compares. Class and configuration records belong
to the firewall's form-login check-path entry, where Symfony verifies passwords, or to the
project's first entry when no check path resolves: the claim needs no HTTP entry of its own.
A variable name establishes nothing. In JavaScript the record is made where a `crypto` digest is stored by a model setter or compared
with a credential column (`langjs/account.go`).

**JavaScript.** Enumeration reads Sequelize and Mongoose finders in Express entries without a login (`langjs/enumeration.go`). Recovery
delivery has no JavaScript adapter: its policy accepts the two PHP mail contracts only.

**Gaps.** `response_unresolved`, the entry-access gaps of branch 2 (blocking for
enumeration), `password_digest_unmodeled` for `crypt` and `hash_pbkdf2` (blocking).
Recovery has no specific gap; an unmodeled mail client makes no record.

## Configuration (branch 4)

The design is in [configuration analysis](configuration-analysis.md): allow-listed framework and deployment files, scopes, checks and
joined application facts. [Branch 4](../specifications/scan/symfony-more-analyzers-4.md) added it, together with SSRF through a shell URL
client, which is a contract of the `ssrf` family. In JavaScript the family reads session-cookie options and directory-listing
middleware (`langjs/configuration.go`).
