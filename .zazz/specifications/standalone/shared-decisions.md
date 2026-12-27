# Shared decisions and language-specific readers

The project owner requested one documentation and development skill PR on
`zazz-shared-decisions` above [#810](https://github.com/zazzcode/zazzles/pull/810).
[Feature #816](https://github.com/zazzcode/zazzles/issues/816) holds the design discussion.
This specification governs the documentation changes. The project owner also serves
as deliverable owner. No milestone applies.

## Outcome

A contributor can distinguish a shared decision from a language-specific observation
and justify a conditional in the governing implementation contract. A reviewer can
find the rationale even when an issue is the complete contract. Separate reusable
Zazz workflow guidance from Zazzles design rules, existing architecture and evidence.

## Scope

| Location | Change and reason |
| --- | --- |
| `.zazz/specifications/` | Add this standalone contract and update `index.md` so readers can find it. |
| `.zazz/standards/` | Update `design-principles.md`, `code-structure.md`, `testing.md`, `spec-hygiene.md`, `README.md` and `index.yaml` for the decision, reader ownership, evidence, contract rationale and routing. |
| `.zazz/architecture/` | Connect `README.md` and `sca-design.md` to the relevant boundaries in the current implementation. |
| `.zazz/learnings/` | Add `audit-java/shared-decisions.md` and link it from `audit-java/README.md`, `README.md` and `tried-and-dropped.md` so the Java examples remain traceable. |
| `.agents/skills/` | Update `spec-builder/SKILL.md` and `pr-review/standards-axis.md` to follow the applicable local rules. |
| `.zazz/proposals/` | Record the outcome in `language-adapters.md` and `proposals.imdex.md`. Clarify the historical dependency in `python-checks.md` and in `language-module-hybrid-architecture/` (`README.md`, `design.md` and `next-session.md`). |

Estimate 22 counted files. Exclude product and test changes, installed guidance,
upstream publication and approval of any proposed adapter structure or runtime policy.

## Acceptance and verification

- Follow an issue, standalone spec and initiative slice through contract selection.
  In each, locate the reason for a language-specific branch in shared code. A PR-only
  explanation fails the check, including for a routing decision that leaves results unchanged.
- Compare a reader choice with a change in status given equivalent facts. A documented
  rationale alone cannot authorize different outcomes by language.
- Distinguish one choice made twice from two separate choices. Check a shared file
  format with different tool settings, different schemas with the same serialization
  and a consumer that needs no language selection.
- Verify that an unread declaration and an unavailable input cannot be mistaken for
  absence. Keep Audit evidence distinct from Code Scan architecture examples.
- Use a worked routing rationale. Follow a shared mapping through two callers, then
  check scope and exit conditions for a deferred capability and a temporary notice.
  Verify that the evidence guidance covers partial readings, discriminating assertions,
  unaffected controls, independent inputs and agreement across affected views. Check
  grouped reasons, indirect conditions and prior approval against the Audit example.
  Distinguish ordinary registration data from a change to behavior, including a rule
  expressed in a table. Check that unrelated file edits require no retrospective list.
- Follow the Java examples back to [the review](https://github.com/zazzcode/zazzles/pull/803)
  and distinguish the owner's decision for that slice from an open general question.
  Check the architecture against the package map on `stage` at `a292a47c1`.
  Confirm the declined proposal has no approval request in the catalog, its existing
  section links work and its dependent drafts do not require that design.
- Check catalog routes, relative links, skill metadata, the dated index, Markdown lint,
  docguard and size against the parent. Obtain independent review before human approval.

Stop on a policy choice the owner has yet to resolve. Keep working notes in
`.zazz/ephemeral/shared-decisions-run-log.md`. Update the affected sections, record
accepted changes and repeat the relevant checks.

## Implementation and review change log

### 2026-12-27 — Retain the existing language packages

**Source.** The owner confirmed that the Language Adapters trial proved too fragile.

**Changed sections.** [Scope](#scope) and [verification](#acceptance-and-verification).

**Rationale.** An abandoned proposal cannot justify a new registration requirement.

**Summary.** Preserve the earlier draft and the existing `stage` architecture. Record
the decision in the proposal, its index, dependent drafts and the history of dropped
approaches. This decision concerns the adapter proposal alone.

**Verification impact.** Check the current architecture references, status labels,
catalog and preserved anchors. No runner, reader or registration changes are included.

### 2026-12-27 — Keep one owner for each selection

**Source.** Owner discussion of selection and shared formats, recorded in
[#816](https://github.com/zazzcode/zazzles/issues/816).

**Changed sections.** [Scope](#scope) and [verification](#acceptance-and-verification).

**Rationale.** Several callers can share a choice without introducing a common registry.
A reader of a common format may also serve more than one capability.

**Summary.** Added code structure and testing to the original 20 files. Preserve the
current review scale. A mandatory language count, a rule removal experiment on every
change and a general status for mixed evidence remain outside this contract.

**Verification impact.** Compare selection, input interpretation and decision ownership
separately. Check the counterexamples above and retain stricter product requirements.

### 2026-12-27 — Clarify routing and evidence

**Source.** The owner delegated the wording to the contributors in
[#816](https://github.com/zazzcode/zazzles/issues/816#issuecomment-8127425932).
[The follow-up](https://github.com/zazzcode/zazzles/issues/816#issuecomment-8127480557)
confirmed that an approved plan can already record a deferral and related branches
can share a reason. [Review 817-1](https://github.com/zazzcode/zazzles/pull/817#issuecomment-8127421760)
also requested a routing example, consistent contract terms and repeatable checks.

**Changed sections.** [Verification](#acceptance-and-verification).

**Rationale.** Separate callers can share an interpretation. A test can exercise the
reader while missing the condition under review. Audit supplied the observed cases.

**Summary.** Clarify source precision, scoped owner decisions and selective checks for
reader rules within the same 22 files. Retain the existing finding sizes and scope.

**Verification impact.** Trace the worked example and owner decisions to the cited
review. Check the new cases above and give reproducible commands on the PR.

### 2026-12-27 — Bound the review to affected choices

**Source.** [Agreement on review scope and registration](https://github.com/zazzcode/zazzles/issues/816#issuecomment-8127587063).

**Changed section.** [Verification](#acceptance-and-verification).

**Rationale.** An unrelated edit should not trigger an inventory of an entire file.
Moving a choice to data can still change behavior.

**Summary.** Clarified the scope of design principle 2 without changing the
justification requirement or the 22-file boundary.

**Verification impact.** Compare an unchanged branch, a plain listing and an
entry that changes which behavior runs. Repeat the independent review.
