# Application scans with answer keys — 2026-12-15

[Package knowledge](../learnings/detection-generalization/package-knowledge.md#what-lists-of-libraries-cost-2026-12-15) ·
[Learnings](../learnings/detection-generalization/README.md)

One judged scan of each of twelve applications, compared with an answer key written from source before its analyst opened this run's results (five
analysts had seen some older result statements, see [limits](#limits)). The count shows where Code Scan misses a known weakness: a broken path, a form its check does not cover, a check
that only another language has, or no check at all. This record gives the inputs, how the keys were made, the counting
rule and the counts. It holds counts only: no weakness, route or file is listed, because repair tests use some of these
applications.

## Inputs

Scanner: a binary built from `stage` at `e888efd1`. Judge: OpenAI `gpt-6-luna`, one judged
scan per application, 2026-12-15. Every target was at its pin and clean before and after its scan. Output, keys, result
tables and checks are in `<DEV_ROOT>/zazzcode/zazzles/_test-findings/app-scans-20261215/`.

| Application | Language | Pin |
|---|---|---|
| ThreatByte | Python | `ede28f2` |
| vulnerable-node, shop | JavaScript | `d68f2a3` |
| vulnerable-typescript-app | TypeScript | `7f8b240` |
| DVWA | PHP | `a1978a2` |
| nodejs-goof | JavaScript | `add14ba` |
| python-insecure-app | Python | `b188493` |
| vulnerable-python-app | Python | `bf9c954` |
| vuln-symfony | PHP | `086f81f` |
| vuln-nextjs, application | JavaScript (Next.js) | `f5d47de` |
| oss-oopssec-store | TypeScript (Next.js, Prisma) | `2d530ef` |
| juice-shop | TypeScript (Express, Sequelize) | `f189f52` |
| vulnpy | Python, nine frameworks | `b81885e` |

Every scan exited 0 except vulnpy: its run manifest exceeded a size limit and was not written. Its `findings.json` is
complete (3,470 records, 640 judged attempts) and was used.

## How the keys were made

1. **Key, from source only.** One analyst agent for each application read the pinned source and wrote a key: entries,
   known weaknesses with their class, safe controls of the same kinds, and doubtful cases. The brief forbade every scan
   result: the run folders, other result folders, published sample reports and result sections of evaluation pages.
   Expected-findings sections were allowed as a starting point, each row checked against its line. Anything seen by
   accident had to be written into the key.
2. **Frozen.** Each key was finished before its analyst opened a result; its file time precedes its result table. The
   SHA-256 of all twelve keys was recorded, and the keys still match it. A result that shows a key to be wrong is
   corrected in the result table, with a date and the source line, never in the key.
3. **Result table.** The analyst then read the free and the judged scan and gave each known weakness one result.
4. **Check.** A second agent, independent of the analyst, checked each table against the source, the key and the
   judged records, and corrected the totals where it disagreed. The counts below are the checked totals.

## Counting rule

Lead, 2026-12-15. A record whose own claim is another class does not count as found, whatever its side answers say.

| Result | Meaning |
|---|---|
| Found | Confirmed, or a poor practice finding of the row's class |
| Review | A record of the row's class that the judge left in Review |
| Missed | The documentation or the adapter code covers this form, and there is no record for it: something broke on the way |
| Not covered, form | The check exists in this language, but not for this form, for example only for an ORM and not raw SQL |
| Not covered, language | Another language has the check; this one does not |
| Not covered, none | No language has the check. Out of scope (owner, 2026-12-15) |
| Marked safe wrongly | Protected on a known weakness |
| Wrong findings | Confirmed or poor practice records on safe code, judged from source |

## Counts

| Application | Known | Found | Review | Missed | Form not covered | Not in this language | In no language | Marked safe wrongly | Wrong findings |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| ThreatByte | 22 | 8 | 0 | 1 | 0 | 9 | 4 | 0 | 2 poor practice |
| vulnerable-node, shop | 39 | 6 | 5 | 6 | 7 | 1 | 14 | 0 | 0 |
| vulnerable-typescript-app | 22 | 10 | 0 | 0 | 8 | 0 | 4 | 0 | 0 |
| DVWA | 82 | 43 | 4 | 1 | 15 | 3 | 16 | 0 | 12 Confirmed, 24 poor practice |
| nodejs-goof | 28 | 8 | 2 | 1 | 8 | 0 | 9 | 0 | 0 |
| python-insecure-app | 9 | 3 | 1 | 0 | 0 | 1 | 4 | 0 | 0 |
| vulnerable-python-app | 20 | 8 | 0 | 0 | 0 | 8 | 4 | 0 | 0 |
| vuln-symfony | 35 | 31 | 1 | 0 | 0 | 0 | 3 | 0 | 1 Confirmed, 1 Protected with a false reason |
| vuln-nextjs, application | 19 | 13 | 1 | 0 | 3 | 0 | 2 | 0 | 0 |
| oss-oopssec-store | 49 | 15 | 1 | 0 | 15 | 3 | 15 | 0 | 2 Confirmed |
| juice-shop | 76 | 43 | 4 | 2 | 9 | 2 | 16 | 0 | 0 |
| vulnpy, by test case | 45 | 30 | 2 | 6 | 2 | 1 | 4 | 0 | 1 case, 30 records |
| **Total** | **446** | **218** | **21** | **17** | **67** | **28** | **95** | **0** | |

"Not in this language" includes rows that another language covers only in a nearby form. With exact forms only,
ThreatByte has 3 not in this language and 10 in no language, vulnerable-node 0 and 15.

Beside the table, not counted in it:

| Fixtures | Rows | Found | Review | Missed | Form not covered | Other |
|---|---:|---:|---:|---:|---:|---|
| vulnerable-node seed files | 20 | 6 | 1 | 10 | 3 | 8 rows have no route |
| vuln-nextjs prototype pollution fixtures | 17 exploitable | 14 | 1 | 0 | 2 | 2 Protected, both right; no wrong findings |

## Limits

- **Development applications.** All twelve were used to develop the scanner. No application here is unseen, so the
  counts do not show accuracy on other code.
- **One run each**, one judge, one scanner build.
- **One analyst for each key**, checked by a second agent. Both are models; a check shows that a row holds at its cited
  lines, not that the key is complete.
- **Results seen before a key was finished.** The juice-shop and vuln-nextjs analysts read a few result statements of
  older runs in their detection guides. The nodejs-goof analyst read another scanner's results. Two more saw a single
  result statement, one of them about another application. Each key says so, and the rows concerned were derived again from source.
- **What the counts do not split.** How many of the 67 forms not covered come from a list of libraries, and not from
  another missing form, was not counted.
