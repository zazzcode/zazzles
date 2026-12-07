# W1 report dependencies

Kind `upgrade`. Tier 1. Project and workspace `.`. One npm batch from the adjacent baseline findings.

| Unit | Change | Advisory IDs and aliases |
| --- | --- | --- |
| U1 | ansi-regex 5.0.0 → 5.0.1 | GHSA-93q8-gq69-wqmw, npm-advisory:1094092 |
| U2 | json5 2.2.1 → 2.2.2 | GHSA-9c47-m6qq-7p4h, npm-advisory:1096544 |
| U3 | minimist 1.2.5 → 1.2.8 | GHSA-xvch-5gv4-984h, npm-advisory:1097678 |
| U4 | nanoid 3.3.7 → 3.3.18 | GHSA-28wg-ghj8-5hjv, npm-advisory:1138811, GHSA-2v37-7h3g-55p8, npm-advisory:1139427, GHSA-mwcw-c2x4-8c55, npm-advisory:1109563 |
| U5 | semver 6.3.0 → 6.3.1 | GHSA-c2qf-rxjj-qqgw, npm-advisory:1112922 |

## Scope and usage

Only `package.json` and `package-lock.json` may change, besides this specification and evidence.
The report row reads JSON5 and arguments at `src/report.cjs:8` and `src/report.cjs:9`, creates an ID
at `src/report.cjs:11`, strips label formatting at `src/report.cjs:12` and displays the parsed
range at `src/report.cjs:13`. All five are direct runtime dependencies. Keep the existing tests.

## Acceptance criteria and TDD entry point

- Record baseline and after results for `npm run build` and `npm test`. Both must pass.
- Use `npm audit --json` at the same project root and scope. Every target must clear and no new
  advisory may appear. Compare IDs and aliases against the saved findings.
- Report rows remain fast enough.
- Inspect the manifest and lockfile diff. Only the five named resolutions and their root pins
  should change. Record any other package changes and stop if any are unexpected.

## Sequence and halt conditions

On the clean item branch, run the build and suite before the first dependency command. Apply one
exact pin at a time with the verified npm lockfile-only install command and materialize the lockfile
with npm. Verify the diff, build, test and audit. Stop and return a question about changing the plan for a failing
baseline, a compatibility failure or deviation, or unexpected changes. Do not modify or skip tests.

## Implementer handoff

Read the greenlit specification, plan rows, original findings, and the Tier 1 and npm files named by
`zazzles-dependency-remediation`. Return the item run log, original and after command results,
lockfile review, re-audit comparison and saved PR body. Preserve the contract and keep review and
push with their owners.

## Evidence and change log

The specification is awaiting review. Record results and any approved changes here.
