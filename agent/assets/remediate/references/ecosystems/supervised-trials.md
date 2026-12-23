# Python and PHP trial guidance

These procedures support supervised investigation. The signed remediation
workflow still holds Python and PHP for qualification. Keep diagnostic captures
separate from supported receipts. Use the target's documented tool versions,
a disposable checkout, isolated configuration and no inherited credentials.
Inspect local help first. Require authority for resolution, installs and code
execution. Builds, plugins, scripts and even test collection can run code.

Capture eligible Python and Composer runs with `--remediation-facts` where
supported and authorized. Read recommendation evidence in `coverage.projects[]`
for both all and production scopes. Use the [recommendation evidence card](../recommendations.md)
to review actions and recover gaps. Keep the results separate from signed inventory.

## Compare the same producer

Before each run, record the trusted installer's bundle digest and the
SHA-256 of the Audit executable. Keep them outside the target. Inspect
`audit_build` in each coverage result. Two builds can both report `dev`
while using different revisions. A missing revision or modification
flag is unknown. Recorded metadata cannot prove executable identity.
If the binary changed, retain the original reports and recapture both
sides and both scopes with one verified binary. Check the interpreter
and platform again after switching tools.

## Check both scopes

For Python and Composer, run the strict coverage check before proceeding with
an affected package plan. From the target root, set `all_bundle` and `prod_bundle`
to the saved Audit runs and `work` to an existing private output directory.
Use the same full committed revision for both observations. The example retains
each exit code even when `set -e` is enabled.

```sh
revision=$(git rev-parse HEAD)
all_status=0
prod_status=0
./.zazzles/bin/remediate coverage --require-recommendations . "$revision" "$all_bundle" \
  > "$work/coverage-all.json" || all_status=$?
./.zazzles/bin/remediate coverage --require-recommendations . "$revision" "$prod_bundle" \
  > "$work/coverage-prod.json" || prod_status=$?
printf 'All coverage exit %s\nProduction coverage exit %s\n' "$all_status" "$prod_status"
```

Handle each scope's status independently.

- Exit 0 means recommendation evidence is available. Read the actions and
  verify the scope, revision, digests, holds, detector passes and limits.
- Exit 1 means the command failed. Diagnose and rerun that scope before
  relying on its output. Treat unexpected codes as errors too.
- Exit 2 returns diagnostic JSON with a planning hold. Preserve the JSON, read
  affected project reasons and recover or recapture within the grant. If offline
  evidence stays incomplete, continue independent supervised work and keep the
  affected assessment open.

Qualification and completion remain false. Investigate missing inputs, failed
passes and changed bytes.
An unpinned source needs the project's resolver. Keep any generated pins
separate from the original evidence. Never count aliases as additional
findings or use this output as a signed inventory.
