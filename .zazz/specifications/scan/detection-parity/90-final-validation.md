# 90 Final validation with the sample applications

The last wave of the whole plan, after package 3 or after the last package the owner chose to build. Several branches, see section 9.
Each package has its own smaller validation; this one is the only judged scan of all sample applications.
Parent: [plan](README.md) · [shared contract](contract.md)

This file may name applications. It is for the lead, the analysts and the checkers. **Agents who implement or review scanner code do not read answer keys, result tables, checks, summaries or per-record results, and do not need this file.**

## 1. Capability

The owner gets one honest answer: what did the package change on known applications, and what does it find on applications that nobody tuned for? The published samples then show the current scanner, and one or two applications are named for repair.

## 2. The evaluation folder

Local, outside Git. The start prompt gives its path; here it is `$EVAL`.

| Part | Content | Use |
| --- | --- | --- |
| `src/` | Clean clones at fixed commits, listed in `PINS.txt` | Input of every scan. Never changed. `git status` in each must be clean; the scripts record it |
| `keys/`, `KEY-HASHES.txt` | Frozen answer keys of twelve applications, with digests | Never edited. Check the digests first. A wrong key row gets a dated correction in the table, with the source line |
| `tables/`, `checks/`, `SUMMARY.md` | Results of the first round and their independent checks | The **old** side of the comparison. Where a check corrects a table, the check counts |
| `BRIEF-analyst.md` | How a key is written | For section 5 |
| `BRIEF-analyst-phase2.md` | How a result table is written, with the **counting rule** at its end | For section 4. The same rule for old and new |
| `bin/free.sh SCANNER OUTDIR app…` | Scan without a model | Section 3 |
| `bin/judged.sh SCANNER OUTDIR app…` | Judged scan: `gpt-6-luna`, no cap, `JUDGE_RPM=4500`, `JUDGE_TPM=1800000`. It passes only the OpenAI key to the scanner | Section 4. The script reads the key from the `.env` of one worktree; set the path in its line `ENVF` |
| `bin/judged-entry.sh` | The same for one entry, with `EXTRA` and `LABEL` | Paid checks during the package |
| `bin/diff_records.py OLD NEW app…` | Compares records of two folders | Until `tools/recorddiff` ([02](package-1-following-code/02-parity-table.md)) exists, and once beside it |
| `bin/compare.py A B [-v]` | Compares the status of two judged reports of one application | Section 4 |

The twelve: ThreatByte, vulnerable-node, DVWA, vulnerable-typescript-app, nodejs-goof, python-insecure-app, vulnerable-python-app, vuln-symfony, vuln-nextjs (and its exported pollution fixtures), oss-oopssec-store, juice-shop, vulnpy. For vulnerable-python-app the scan of the copy without comments, `vulnerable-python-app-blanked`, is the one
that counts, because comments with labels reached the model.

## 3. After every merged piece, offline

1. Build the scanner from `stage` before and after the merge. Keep both, named with their commit.
2. Run `free.sh` for both, then the comparison.
3. No record may be lost, except those that the specification named in advance. Explain each difference in one line: cause, specification, expected or not.
4. Record scan time and steps for each application.
5. An unexplained loss stops the next merge.

The lead does this. An implementer gets the counts and a synthetic form of a problem, never the record.

## 4. At the end: one frozen scanner, all twelve

1. **Freeze.** All chosen packages are merged, the checks pass, and no detection change is open. Note the commit, the build and its digest. From here on, a change of the scanner starts this section again, and section 5 is not repeated.
2. **Plan.** Preview the request count for each application. The first round had about 1,250 judged records for the twelve and the fixtures. Write the expected new number and the rules of step 6 into the run log before the first request.
3. **Scan** with `judged.sh`, all twelve and the fixtures. Transport retries of the scanner are allowed, nothing else. Every application must end with `failed=0` and nothing left unjudged.
4. **Tables.** One Opus analyst for each application writes a new table by `BRIEF-analyst-phase2.md`, with the old result beside the new one for each key row.
5. **Checks.** A second Opus agent, not the analyst and not an implementer, checks each table against source and records, as in the first round.
6. **Compare old with new:**

   | Measure | Rule |
   | --- | --- |
   | Known weaknesses marked Protected | 0 |
   | Found in the first round and no longer found | 0, or each explained and shown to the owner |
   | Missed | Down from 17 to at most 3, each explained |
   | Not covered for form or language | Down from 95; the plan expects about 27 to stay |
   | Wrong findings | Not up in share of all findings. Each one is its own row |
   | Scan time, requests, tokens | Reported for each application |
   | Specific entries | The register's number, old and new |

7. These applications were used to find the patterns. The result shows that the work does what it says. It does **not** show that it generalizes. Every report says so.

## 5. Applications that nobody has seen

**`capital`** (fork `zazzcode/capital-py-fixed`, commit `70c0bfd9`), Python.

1. Nobody reads or scans it before. That includes its documentation, its issues and its published audit sample.
2. After section 4 is complete, one Opus agent that has seen no result writes the key from the source by `BRIEF-analyst.md`. The lead stores its digest.
3. The frozen scanner scans it **once**: offline and judged.
4. A second agent writes the table, a third checks it. The same counting rule.
5. The result is reported as it is. Nothing is tuned on it in this plan. A cause that it shows becomes a pattern in a new issue, without the application's names.

**`vuln-django-play-plus`**, a second unseen Python test, when its extension is built; otherwise "not measured". Nobody who works on the
scanner reads its `.zazz/` folder, issue, tests or pull requests. Its key agent writes the key from the source first, then compares.

Report both apart from the twelve. Both are Python. JavaScript and PHP stay without an unseen application; say so.

## 6. Published samples

Follow [how samples are refreshed](../../../../docs/samples/README.md#refresh-as-zazzles-improves). One draft pull request for each group, merged last, after the owner has seen section 4.

- **Ten stay**: juice-shop, vulnerable-typescript-app, nodejs-goof, ThreatByte, python-insecure-app, vulnpy, oss-oopssec-store, vuln-nextjs with its pollution report, DVWA, vuln-symfony. Use the judged reports of section 4, not new scans. Each sample README gets target commit, scanner commit, date, judge, scope and results.
- **vulnerable-python-app replaces vulnerable-flask-app.** Its source has no licence. The report contains source excerpts. **The owner decides before anything of it is published.** Without a yes, vulnerable-flask-app goes or stays as the owner says, and no report of the new application is committed.
- Check that a fresh oss-oopssec-store report exports to HTML and SARIF: its records with `grouped_use_ids` stopped that before.
- Excerpts of VulnerableSymfony are under CC BY-NC-SA 4.0; keep its notice.
- Declare the generated HTML, SARIF and JSON in the `pr-size` block, with the command and the check.

## 7. Documents

- **Evaluation guides**: the corrections that the checks confirmed. For DVWA (`.zazz/evaluation/dvwa-detection-guide.md`) six, from its key and check. For VulnerableSymfony (`.zazz/evaluation/vuln-symfony-detection-guide.md`) the seven listed in section 3 of `checks/vuln-symfony.md`. Read the source line again before each change.
- **Sample catalog** (`.zazz/project/vulnerable-sample-apps.md`): commits, roles, and which applications were used in development.
- **Evaluation record**: the tables of sections 4 and 5 in `.zazz/evaluation/`, without copied source beyond what the samples publish.
- **Learnings**: one page in the [learnings folder](../../../learnings/detection-generalization/README.md): which general rule replaced which specific code, what each experiment showed, what did not work, and what is not measured.
- The [scanner comparison record](../../../evaluation/scanner-comparison.md) and its [short page](../../../../docs/scan/scanner-comparison.md) if their numbers change. [Detection capabilities](../../../../docs/scan/detection-capabilities.md) and the [inventory](inventory.md) say what holds now.

## 8. Summary and the next step

One page for the owner, in plain words: a table of all applications with old and new results, the two unseen ones apart, what still is not found and why, and one or two applications for repair.

Reasons that count for a repair candidate: real weaknesses in several classes that the scanner shows; the application builds and starts here; its own tests show an attack before and after; a licence that allows a public fork; and answers can be hidden from the repair agents. The lead's current favorite is **vulnerable-node-fixed**. Its application code
is the same as the scanned commit, it has its own attack tests, a licence and a fork. Its documents, comments, tests and one script describe the flaws and must be hidden first, and it needs databases to start, which nobody has checked.

**No repair starts before the strategy session's design test has passed.**

## 9. Pull requests and acceptance

| Order | Branch | Content |
| --- | --- | --- |
| 1 | `docs-parity-results` | Sections 4, 5 and 7, without samples |
| 2 | `docs-samples-refresh` | The ten samples |
| 3 | `docs-sample-python-app` | The replacement, after the owner's decision on the licence |

| AC | Criterion |
| --- | --- |
| AC-1 | The key digests are equal to `KEY-HASHES.txt` before and after |
| AC-2 | Each table was checked by an agent that wrote neither the table nor scanner code |
| AC-3 | Old and new are counted by the same rule, and each changed row has a cause |
| AC-4 | `capital` was scanned once, with the frozen build, and its key is older than the scan |
| AC-5 | Every claim names application, language, judge and number. What was not measured is listed |
| AC-6 | Sample exports are equal to a second export from the same JSON |
| AC-7 | The summary names the repair candidate and the owner's next decision |
| AC-8 | The pass rules of section 4, step 6, are in the run log before the first request of step 3 |

## 10. Cost

About 1,200 to 2,200 requests for the twelve and up to 150 for each unseen application. This is the standing live check for each application; the whole run still needs the owner's word, because it is larger than one sample.

## 11. Change log

- 2026-12-15 · Drafted at the owner's request to move the remaining sample work into this package.
- 2026-12-15 · Reviews 1 to 3 of the plan applied; the plan's change log says what changed.
