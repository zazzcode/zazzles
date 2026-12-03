# Credential fields in eager-loaded response records

## Capability

Extend response disclosure spec 07 to account for records loaded through an ORM relationship.
When the HTTP response emits a related record, follow its fields from the verified association
query to the body and record which credential fields remain after projection and serialization.
A parent record may carry the entire related value, or the handler can select or rename it.

## Required reading

- [Response disclosure 07](../detection-generalization/07-response-disclosure.md#semantics),
  [storage identity 01](../detection-generalization/01-storage-identity.md#semantics) and
  [information exposure](../../../../docs/scan/analysis/information-exposure.md).
- `scan/internal/langjs/{xss_storage,xss_response,mass_assignment,account,owner_reference}.go`,
  `scan/internal/analysis/authorization.go`, `scan/internal/analysispacks/authorization.go` and
  `scan/internal/judge/authorization.go`.

## Invariants and decisions

1. **One emitted-value trace.** Reuse 07's verified response binding, entry/access evidence and
   `data_exposure` facet. At the read, represent each included record by its parent model,
   association path and alias, related model identity, applicable projection and source spans.
   Carry that shape through `await`, resolved `.then` callbacks, aliases, a returned list,
   object wrappers and supported request-independent field selections. A mere read does not
   establish emission. Collect one claim per response path and field set with all relevant
   association evidence.
2. **Bind the credential role to the exact model and field.** Reuse census role evidence where it
   is keyed by a verified model identity. Where a legacy census lookup is keyed only by attribute
   name, retain the originating model evidence before consuming it here. A same-named field on a
   sibling model or schema cannot inherit the role. Fixture roles must come from source-backed
   evidence such as a credential digest stored by the field's setter or the field's verified use
   as a credential verifier. Require the role before emitting a credential-disclosure candidate.
3. **Apply removals at the level they affect.** Include parent, related-model and serialization
   controls in the trace. A parent column projection can keep a related row and leave its columns
   intact. A response projection can remove that whole row or select a safe field. Apply query
   options, scopes and serializers using the verified library and actual receiver. Model
   overrides of an exclusion, for example an unscoped include, as a different projection
   decision. Require evidence for removal. Dynamic options or unknown serializers on a known
   credential-bearing response path stay Review with a focused blocker. An unresolved association
   without a credential basis remains a coverage gap.
4. **Keep disclosure and access evidence independent.** Show the emitted field and access
   constraints together. Authentication alone cannot establish that a caller needs a stored
   credential. The disclosure policy considers the evidenced subject, audience and field purpose.
   A confirmed outcome requires a known credential-bearing payload, its path to a verified
   response, and consistent judgment of access and disclosure. Preserve PHP and existing Node
   authorization policies outside this extension.

## Scope and review shape

Use JavaScript/TypeScript with the verified response forms from the current scanner. Required
association adapters are the following:

| Adapter | Relationship evidence | Projection controls |
| --- | --- | --- |
| Sequelize v6 | Verified finder and model bindings, declared association, model or object-form include, alias, two-level nested include | Literal related `attributes` allow-list or exclusion, applicable related `defaultScope`, explicit unscoping, supported serializer |
| Prisma v6 | Verified client, schema relation, literal `include` and nested `select` | Related field selection and the emitted response shape |
| Mongoose | Verified query, schema `ref`, literal query `populate` path | Populate field selection, applicable schema `select: false`, and a supported serializer when used |

Justify each adapter's behavior with its API contract. [Sequelize eager loading](https://sequelize.org/docs/v6/advanced-association-concepts/eager-loading/),
[Sequelize scopes](https://sequelize.org/docs/v6/other-topics/scopes/),
[Prisma v6 relation queries](https://www.prisma.io/docs/orm/v6/prisma-client/queries/relation-queries),
[Mongoose population](https://mongoosejs.com/docs/populate.html).

Code scope is the read and response trace and supporting role evidence in `scan/internal/langjs/`,
authorization facts and policy in `scan/internal/{analysis,analysispacks,judge,report}/`, and their
tests. Update the information exposure and authorization analysis guides, the
[information exposure](../../../../docs/scan/detection-capabilities/information-exposure.md) and
[missing authorization](../../../../docs/scan/detection-capabilities/missing-authorization.md)
detection-capabilities pages, and the
[application security analyzer design](../../../architecture/application-security-analyzers.md).
Use the [shared review plan](README.md#shared-implementation-and-verification). Other frameworks,
raw SQL joins, dynamic polymorphic relationships, arbitrary serializer execution, GraphQL,
templates and logging have separate coverage boundaries.

## Acceptance criteria and test strategy

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | A related credential reaches the response in each supported adapter. Aliasing, a wrapped list and two-level Sequelize nesting preserve the model and emitted field. | `TestResponseDisclosureAssociation`, with independent fixture names and at least two response shapes. Assert the model identity, source-backed credential role, association path, response operand and required judge evidence. |
| AC2 | A related allow-list/exclusion, a default scope, a modeled serializer, Prisma nested `select`, and Mongoose field selection or schema exclusion remove the right field. Parent projection and explicit unscoping controls preserve an exposed related field where applicable. | Paired fixtures in `TestResponseDisclosureAssociationProjection`. No safe twin can be Confirmed. |
| AC3 | Query-only code, fake ORM/response objects, same-named unrelated model attributes, unused loaded records and related models with no credential basis yield no credential-disclosure record. Unknown options or serializers on a supported credential path stay Review. | `TestResponseDisclosureAssociationBasis` plus stubbed judge policy and existing authorization regressions. |
| AC4 | After the fixtures, the sample's `routes/memory.ts:24-25` eager load and response appear with the related credential's basis and entry evidence. Existing authorization and diagnostic findings preserve their outcomes. | Offline sample scan and existing-pipeline regression checks. Record findings per entry and compare the three source-independent ORM fixtures. The broader [07 gates](../detection-generalization/07-response-disclosure.md#acceptance-criteria) cover additional direct-response forms and held-out code. |

## Execution, done and halt conditions

Verify the storage identity and response emission paths used by each adapter. Begin with the
unprojected Sequelize case, add the shared association payload shape and model-bound credential
join, then verify Prisma and Mongoose against the same producer. Assess the Juice Shop change
after controlled positive and safe cases. Record the full 07 gates and held-out evaluation
separately when that broader spec is implemented.

Stop when a safe projection can be Confirmed, when an adapter needs a name rule, or when one
of the required binding proofs is missing. Record the uncovered form and its missing evidence.

## Implementation session prompt

Implement 03 in `fix-juiceshop-gaps` after verifying its prerequisites. Read this contract and
the 07 gates. Begin with the Sequelize fixture pair, deliver shared association and projection
evidence for all three adapters, and record scoped verification in the shared run log.

## Implementation and review change log

### 2026-12-03 — Bounded association implementation

Storage identity 01 and response disclosure 07 are still drafts. This implementation uses
verified Sequelize model bindings, Mongoose registry-backed schema definitions and Prisma
accessors linked to a nearby schema. It reuses the Express and Next.js HTTP response binding.
A model-bound digest setter or a verified bcrypt/bcryptjs or otplib verifier operand establishes
a credential role. Independent fixtures exercise the adapters and removal controls. Broader
storage identity, direct-record disclosure, request-selected response keys and the 07 held-out
application gates still need separate verification.

The initial OpenAI run found a missing component-evidence alias on the photo-wall candidate.
A focused rerun after the binding fix confirmed the password digest and TOTP secret in the same
response. See the [current measurement](../../../evaluation/fix-juiceshop-gaps-results.md).
