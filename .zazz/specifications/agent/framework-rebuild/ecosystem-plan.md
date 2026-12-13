# Python and PHP remediation implementation plan

## Boundary and deliverables

Extend [ecosystem qualification](11-source-coverage.md) with independently
reviewable [Python](python.md) and [PHP and Symfony](php.md) adapters.
Existing Audit detection is an input. Neither ecosystem has signed remediation
qualification in this preview. Keep Audit and Code Scan unchanged.

The lead selects strategy, tradeoffs and review units. The installed skill
explains how to collect evidence. Go must own inventory binding, adapter
selection, validated arguments, comparison, state transitions and recovery.
Native tools own resolution. Never reuse JavaScript package identities or
interpret an unsupported detector as an empty result.

## Test-first sequence

1. Pin a clean authorized app per ecosystem and retain toolchain, platform,
   source, lockfiles, inputs, deployed groups and positive baseline behavior.
   Record missing prerequisites separately. Use the
   [Audit contracts](../../../../docs/audit/how-it-works.md#python-audits).
2. Start with a failing offline test for each new capability. Define a typed
   Go adapter contract in Agent for project discovery, exact input binding,
   proposed command arguments and evidence interpretation. Reuse the existing
   controller, journal, actor permissions, comparison and installer. Prove
   that npm and pnpm receipts still replay unchanged.
3. Implement read-only intake first. Require an expected project and input
   ledger, environment matrix and matching result per required pass. Key
   associations by ecosystem, project, resolved identity, scope, environment
   and advisory. Preserve raw IDs and aliases. Reject ambiguous joins.
4. Implement one bounded resolver at a time in a disposable checkout. Allow
   only reviewed executable identities and typed options. Deny path escapes,
   credential inheritance and unapproved setup or network effects. Record
   redacted output, exit status, duration and changed files. Interrupt before
   and after materialization. Verify recovery cannot double-apply changes.
5. Rehearse baseline, native proposal where supported, targeted trial and
   unchanged control. Check locked and installed versions, independent scope
   coverage, caller behavior, CI and all new or unresolved findings. Repeat on
   the integrated revision and every authorized published head.
6. Promote only the tested combinations. Run Agent race tests, vet, Markdown,
   installed skill and signed journey checks, then independent exact revision
   review. Update capability documentation and the gap log in the same stack.

## Diagnostic evidence contract

For both adapters, preserve the recorded Audit build from the manifest,
including unknown revision and modification state. Keep executable identity
unverified. A matching target revision cannot bind an observed source
absent from Git. Keep the input held and retain readable observations.
Exercise distinct development builds, missing metadata and an untracked
requirements file through the installed `TestReadOnlyPythonCoverage` path.
Repeat both ecosystem regressions and the signed journey. This diagnostic
does not authorize resolver execution or certify generated inputs.

## Acceptance and recovery

Mixed projects must keep unaffected work eligible when one environment fails.
Test one repository with a held Python interpreter and an eligible Composer
root. Complete the independent trial and verify the aggregate stays open.
Reject stale captures, changed toolchains, missing groups, empty test runs,
mixed sources, unsupported matchers and detector disagreement. Preserve
positive findings even when other inputs fail. Refused operations leave the
checkout and accepted journal head intact. Resume from the last verified head
after an interrupted or rejected trial.

For each app report actual versions, scope counts, exact transitions, tests
and skips, evidence holds, elapsed time to draft and verified result. Distinguish
observations from signed closure. If existing Audit evidence cannot establish
identity or common advisory provenance, retain the hold and specify the missing
contract. Do not modify protected modules to bypass a gap.
