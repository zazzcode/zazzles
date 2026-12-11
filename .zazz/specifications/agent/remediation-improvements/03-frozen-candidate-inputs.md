# 03 — Native request construction and qualification

## Capability

An operator can build a native request from one validated audit bundle and explicit trusted
policy, then qualify isolated resolution trials against the inherited frozen comparison.
The output preserves the distinction between generated request, qualified trial and approval.
This layer addresses B1–B4 from the regression handoff.

## Required reading

- [Frozen Audit loop profile](01a-audit-loop-profile.md) and [solve-loop consumer](01b-solve-loop.md).

- [Audit capture context](../../../../docs/audit/query.md#capture-context) and
  [consumer checks](../../../../docs/audit/query.md#consumer-checks).
- [Native request and result](../11-native-candidate-planning.md#request-and-result),
  [qualification matrix](../11-native-candidate-planning.md#recipe-qualification-matrix), and
  [retry evidence contract](../13-resolved-candidate-retry.md#runtime-and-evidence-contract).
- [Stack review procedure](../../../docs/using-gh-stack.md) and [testing standard](../../../standards/testing.md).

## Invariants

- Generated requests carry only facts from validated bundles and rules from explicit operator policy.
- Shared frozen inputs, the observed detector receipts and the installed package inventory bind each assessment.
- Existing trusted trials, current run limits, reviewed exact apply and evidence isolation remain mandatory.
- No new recipe runs on a real project without qualified, separately approved execution evidence.

## Scope and review shape

One draft PR from `remediation-03-frozen-candidate-inputs` to `remediation-02-audit-evidence` in the existing
`remediation-agent-sca-mvp` worktree. This contract ships with its implementation. Scope is
restricted to this specification and the paths below.

| Paths | Change |
| --- | --- |
| `agent/internal/nativecandidate/{cli,request,compare,capture,qualification*,composer_policy}*.go` and new `request_build*.go` | Derive and validate a v1 request, report held reasons and use the existing recipe qualification seam. |
| `agent/testdata/native-candidate/`, `docs/{audit,agent}/` and the installed native-candidates guide | Add reproducible evidence and document the workflow. |

General package-manager discovery, remote fixture retrieval, production-only audit shortcuts and
automated item approval are out of scope.

## Decisions and behavioral contract

1. Add local `native-candidate request --bundle DIR --objective FILE --policy FILE --out NEW_FILE`.
   Derive side ID from Audit, target/advisory rows and severity from validated evidence, and the
   capture timestamp, runtime/groups, lineage, project roots, version and input digests from the
   observed capture. Match the caller's verified Git parent and exact tree. Policy supplies
   the input-tree handle, tool executable digest, image digest, approved recipes and paths,
   collateral and budgets. Resolve existing handles relative to an explicitly trusted policy
   root. Emit output-relative bundle, objective and input-tree handles that satisfy the v1
   path constraints.
   Refuse missing or conflicting facts. Generate deterministically in sorted canonical form,
   validate with the current request decoder, and write atomically in a new private destination.
   Return bounded evidence-specific diagnostics. An input derived from the bundle cannot override
   a policy choice or name a host command.
2. Normalize the documented equivalent separator for runtime/platform naming at intake into the
   existing wire format. Classify contradictions such as a different architecture or PHP/Node
   version before trial dispatch. Preserve backwards compatibility for existing approved requests.
3. Document how to prepare and independently pin a retained manifest with the existing harness,
   and demonstrate one authorized project-shaped synthetic npm round trip that yields an eligible
   candidate. A missing operator trial remains a specific hold. For Composer, record platform,
   plugin and Flex identities, the pinned recipe, and the resolved lock and allowed recipe/package
   movement on plugin-off and authorized isolated plugin-on paths. If equivalence cannot be proved
   within a bounded scope, keep `flex_equivalence_unknown`. Runtime and plugin choices stay in
   explicit policy.

## Agent implementation rules

Verify the assigned branch against its immediate base. Reuse the established entry points and
match the repository standards for touched paths. The lead owns branch changes, integration,
publication and evidence. Contributors edit disjoint paths if delegated. An independent verifier
reviews the exact implementation diff without editing it. Keep target evidence and run records
local. Surface missing evidence and halt when a required invariant cannot hold.

## Acceptance criteria and test strategy

| Acceptance | Evidence |
| --- | --- |
| A3.1 | Generate twice from the same fixture and compare bytes. Feed the output to the existing proposal command and observe the expected eligible or held disposition. Cases for unobserved digest, unknown row, wrong parent and mismatched architecture produce no request. |
| A3.2 | A retained success and a missing-trial hold traverse the real command boundary. A Composer plugin-sensitive resolution divergence yields the named hold and compact evidence. |
| A3.3 | Existing input schemas, retry and reviewed apply tests retain their results. |

Run `go test ./audit/...` and `go test ./agent/internal/nativecandidate`. Start with fixtures under
`audit/testdata/compare` and `agent/testdata/native-candidate`. Document the positive and fail-closed
operator transcripts.

## TDD entry point and execution sequence

Start with a failing public CLI request test using an existing synthetic comparison bundle. Wire the
builder through the existing CLI, request decoder and trusted Audit client. Suggested skeleton is
`buildRequest(ctx, client, bundle, objective, policy) (Request, error)` with fact extraction followed
by policy binding and validation. Keep output ownership at the CLI. Then integrate the retained manifest path, and exercise runtime diagnostics and
Composer qualification before running the package checks.

## Definition of done

- [ ] Acceptance evidence covers positive and negative outcomes using the specified fixtures.
- [ ] Existing behavior passes the scoped checks for the touched packages or installed assets.
- [ ] A fresh verifier checked the exact head and the lead opened one draft against the assigned base.
- [ ] The parent-relative diff contains only this layer and excludes private evidence.

## Open questions

None required to start this slice. Record implementation discoveries that change the contract and
return them to the lead before implementing the affected behavior.

## Run log protocol

Append commands, results, deviations and reviewer findings to
`.zazz/ephemeral/remediation-improvements-03-run-log.md`. Read its latest entry when resuming.

## Agent implementation prompt

> Work in the existing `remediation-agent-sca-mvp` checkout on `remediation-03-frozen-candidate-inputs`.
> Load the required reading, follow this contract and use the acceptance sequence. Keep a local run
> log and return changed paths, exact test results, and unresolved risks to the lead. Preserve the
> previous layer and existing user edits. Keep sample-specific policy and private evidence out of the diff.
>
> Verifier prompt. In fresh context, read this specification, pin the parent and exact head,
> reproduce the named checks from the synthetic fixtures and report evidence for every acceptance
> criterion. Report unverifiable or failing cases with paths. Make no source edits.

## Implementation and review change log

No contract changes recorded.
