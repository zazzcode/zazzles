# Code Scan and mixed work

Code Scan repairs require a separate handoff. Preserve the original fingerprint,
rule, source span, revision, affected callers, analyzer coverage and reproduction.
Plan focused behavior tests with a failing control. Obtain source-edit permission
and independent design review. An authorized verifier must rescan the exact
integrated revision, confirm coverage and check regressions. Missing analyzers or
excluded files keep the finding open.

## Choose the repair

In the private plan, map the affected operation and each caller to an
expected result, a control and a rollback. Keep unrelated changes separate.
For shared code or contract changes, follow the [refactor design](migration.md)
and return here for source verification. Use the [regression checklist](behavior.md)
before editing.

- **Logging**. Keep the event useful with a fixed message or approved fields.
  Use benign fixtures to check every argument and the event count on success
  and rejection. Keep sensitive values out of evidence. Check the downstream
  call and response against the contract.
- **Query parameters**. Bind values through the driver. Check ordinary
  punctuation, user boundaries, empty results and intended search semantics.
- **Text output**. Encode for the actual output context or use a text renderer.
  Check literal text, normal interaction and every variant sharing the renderer.

Keep independent proof for other operations. A test for one route cannot
establish the behavior of a sibling.

## Follow a caller through an edit

Use the installed `remediate` command for the following read-only steps. Check
`--help` for the available operations. If an operation or trusted run record
is missing, preserve the intake and request that evidence before proceeding.
Keep independent job records and original reports outside the target.

1. Check the pinned objective. Use the verified integrated dependency
   revision for combined work, or the requested base for explicit source-only
   work. Preserve all prior work and histories even after a queue clears.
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
   callers and new observations. For each disappearance retain the original
   work ID and missing relation. Require independent removal evidence for
   the intended change, verified caller coverage or authorized retirement,
   and a reviewed disposition for the exact pair.
6. Run `scan-verify` in `final` mode on the integrated revision. Require a
   fresh full capture of the original objective with independently recorded
   `purpose` set to `final`, plus independent behavior and review evidence.
   For combined work require a fresh, independently accepted Audit execution
   covering both scopes (`all_dependencies` and `production`) on that exact
   commit and tree. Never reuse the integrated baseline execution.
   A recurrence requires prior acceptance and behavior
   proof under the original identity. An unaccepted repair stays open.
