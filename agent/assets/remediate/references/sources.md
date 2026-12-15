# Code Scan and mixed work

Code Scan repairs require a separate handoff. Preserve the original fingerprint,
rule, source span, revision, affected callers, analyzer coverage and reproduction.
Plan focused behavior tests with a failing control. Obtain source-edit permission
and independent design review. An authorized verifier must rescan the exact
integrated revision, confirm coverage and check regressions. Missing analyzers or
excluded files keep the finding open.

For a mixed run, track dependency associations and code findings separately. Reuse
reviewed caller tests where relevant. Recheck both sources after any integration
change on the same commit. The local controller accepts dependency evidence only.
A successful dependency check leaves all source findings pending independent proof.

## Follow a caller through an edit

Use the installed `remediate` command for the following read-only steps. Check
`--help` for the available operations. If an operation or trusted run record
is missing, preserve the intake and request that evidence before proceeding.
Keep independent job records and original reports outside the target.

1. Choose the objective. For combined work, pin the pre-upgrade backlog,
   verify the integrated dependency handoff first and reconcile every original
   caller against that revision. For an explicitly source-only trial, leave
   dependency readiness unanswered.
2. Use `scan-inspect` to bind the baseline. Look up one finding, then read
   the exact invocation, operation and claim for each caller. Include folded
   members, linked work, checks, exclusions and prior decisions. Plan a
   failing regression check, normal behavior and an unaffected control.
3. Once authorized, make one small change. Repeat the tests and rescan the
   affected caller. If its ID changed, retrieve a fresh full inventory.
   Run `scan-locate` with a private JSON request containing `schema` set to
   `zazzles.agent.scan-location/v1` and the original and current complete
   bind requests in `before` and `after`. Look up each retained origin
   separately. Omit `carry_forward` even when empty. Retain those references
   for comparison and verification. Use `current_entry_id` only to read
   current evidence. A null destination requires investigation.
4. Read `holds` on exit 2. Each reason applies to its original entry or to
   the whole inventory. For `entry_ambiguous`, retain every competing registration for review.
   For incomplete scope, recover the full run. For a missing entry, examine
   moves, removal and coverage. Never select the first candidate or close
   work because a finding disappeared. Check the equivalent method, path,
   registration, caller and claim before repeating a focused rescan.
5. Use `scan-compare` on the original and trial evidence. Preserve remaining
   callers and new observations. Run `scan-verify` with independent behavior
   and review evidence on the final integrated revision. Repeat both proofs
   for mixed work. A recurrence requires prior acceptance under the original
   identity. An unaccepted repair stays open.
