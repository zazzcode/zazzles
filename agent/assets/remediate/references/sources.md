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
