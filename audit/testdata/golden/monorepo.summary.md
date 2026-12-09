# Dependency audit · monorepo

## Repository overview

Layout: monorepo · Scope: all · 2026-11-29T12&#58;00&#58;00Z

| Directory | Project | Language | Tool | Status | Advisories | Fixes |
| --- | --- | --- | --- | --- | --- | --- |
| clients&#47;web | web | TypeScript | pnpm 11.25.0 | audited | 0 critical · 1 high · 0 moderate · 0 low · 0 info · 0 unknown | 1 |
| services&#47;api | mixed | JavaScript | npm 12.2.0 | audited | 1 critical · 1 high · 2 moderate · 0 low · 0 info · 0 unknown | 3 |
| services&#47;ml | services&#47;ml | Python | pip-audit | failed | — | — |
| tools&#47;gen | tools&#47;gen | Go |  | unsupported | — | — |

## Run conditions

- clients&#47;web (pnpm): Release age: declared 1440 minutes (`pnpm-11-default`); effective: not applied (candidate evaluation off).
- services&#47;api (npm): Release age: declared none; effective: not applied (candidate evaluation off).

## Database and image declarations

0 image declarations · 0 database service declarations · 0 locked driver records.

- driver&#95;inventory&#95;incomplete&#58; services&#47;ml &#40;python&#41;

## Findings

4 distinct advisory IDs · 1 critical · 1 high · 2 moderate · 0 low · 0 info · 0 unknown.

4 affected package-version records · 5 advisory occurrences.

4 affected installed copies.

[Installed copy evidence](remediation.json)

Production records: 3 (4 distinct advisory IDs). Development-only records: 1 (1 distinct advisory ID).

Records with a fix: 4. Records without a fix: 0.

Advisory detail was not fetched (offline).

### Critical and high libraries

- clients&#47;web · semver 7.3.7 · high · semver 7.5.2 &#40;minor&#41;

- services&#47;api · minimist 0.0.8 · critical · mkdirp 0.5.6 &#40;patch&#41;

- services&#47;api · semver 7.3.7 · high · semver 7.8.6 &#40;minor&#41;

## Project status

- services&#47;ml · python · failed · requirements.txt&#58; requirements not pinned&#59; use pip-compile or uv pip compile &#40;requirements.txt line 1&#41;

- tools&#47;gen · go · unsupported · unsupported ecosystem&#58; go

## Limits

- repository discovery skipped 2 build&#44; cache&#44; metadata or output directories

- services&#47;ml &#40;python&#41;&#58; only listed packages were audited&#59; transitive dependencies not listed are outside coverage

- services&#47;ml &#40;python&#41;&#58; directness is unknown from flattened requirements pins

See [report.html](report.html) for details and [Dependency Audit rules](https://github.com/zazzcode/zazzles/blob/stage/docs/audit/rules.md) for how to read the results.
