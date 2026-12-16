# Package 3: check families

Part of the [detection parity plan](../README.md). Rules for every specification: [shared contract](../contract.md). Starts after
[package 2](../package-2-records-and-access/README.md) is merged.

## Goal

The families that Python lacks today (exposure, mass assignment, account, configuration, NoSQL) get Python records, and the same form
gives the same record in all three languages: field writes, password storage, state in responses, weak settings, MongoDB operations,
account lookups, replies of other services, file name controls and browser values. Each family binds the existing questions to the
facts of packages 1 and 2. No new kind of check is added.

## Specifications

| # | Specification | Branch | Base | Est. files | Needs | Paid, at most | Boundary check |
| --- | --- | --- | --- | ---: | --- | ---: | --- |
| 23 | [Document databases](23-document-databases.md) | `scan-document-databases` | `stage` | 24 | 12, 15 | 120 | JavaScript requests equal |
| 22 | [Settings](22-settings.md) | `scan-settings` | 23 | 32 | 16, S11 | 60 | PHP requests equal |
| 20 | [Credential storage](20-credential-storage.md) | `scan-credential-storage` | 22 | 26 | 14, 15, S2 | 60 | Hint only stays Review |
| 19 | [Field writes](19-field-writes.md) | `scan-field-writes` | 20 | 30 | 15, 20, result of 17 B | 120 | Register goes down |
| 21 | [State exposure](21-state-exposure.md) | `scan-state-exposure` | 19 | 32 | 15, 20 | 80 | Old requests equal |
| 24 | [Account flows](24-account-flows.md) | `scan-account-flows` | 21 | 30 | 14, 15, 16, 20 | 70 | Old requests equal |
| 26 | [File name controls](26-file-name-controls.md) | `scan-file-name-controls` | 24 | 16 | decision 1 | 160 | Other path requests equal |
| 28 | [Browser values](28-browser-values.md) | `scan-browser-values` | `stage` | 30 | 06, decision 1 | 50 | Only media attributes change status |
| 25 | [Service replies](25-service-replies.md) | `scan-service-replies` | 28 | 24 | 12, decision 1 | 30 | One status rule |
| | Validation of the package | | | | all above | 60 | See below |

A base given as a number means the branch of that specification; once it is merged, the base is `stage`. Paid total: 810. Pull requests: 9.

## Order

| Wave | Lane A (judged families) | Lane B | Gate before the next wave |
| --- | --- | --- | --- |
| 1 | 23, then 22 | 28 | MongoDB records in Python and PHP measured; settings checks in three languages |
| 2 | 20, then 19, then 21 | 25 | Password, field write and exposure records in Python; register down |
| 3 | 24, then 26 | | All families have Python rows in the parity table |
| 4 | Validation of the package | | Below |

`stage` may rest after each wave. 20 comes before 19, because 19 uses the credential fields that 20 proves.

### What may run at the same time

- **Lane A** changes the judged families: every specification there edits `analysispacks/families.go` (the languages of a family),
  `judge/validation.go` (protocol versions for each record) or `judge/client.go`. So lane A is one stack.
- **Lane B** (28, 25) changes no protocol and no family's languages. 28 edits the browser and page files (`langjs/next_pages.go`,
  `langjs` inline scripts, `langpy/browser.go`, new PHP and Twig script readers) and the XSS policy. 25 edits the reply sources in the
  value flow and adds `judge/origin_policy.go`, with `judge/code_redirect.go`.
- Before each branch starts, the lead checks its planned files against the open branch of the other lane; a shared file means wait.
  25 and 21 both touch response values; if they share a file, 25 waits for 21.

## Validation of the package

On `stage` after the last merge, against the commit where the package started:

1. Offline comparison of all saved applications. Pass: no lost record except those the specifications name (old readers replaced record
   by record; records of 25, 26 and 28 that change status by their own rules); each new record grouped by cause.
2. Scan time of the largest saved application at most 10% higher.
3. Judged check of new and changed records only, at most 60 requests. Pass: the standard pass rule.
4. The register of specific code has at most 71 entries, or the lead explains each extra one.

## Decisions for the owner

| # | Decision | Recommendation |
| --- | --- | --- |
| 1 | Approve the three exceptions to "following only adds" of this package ([contract, rule 1.2](../contract.md#1-invariants)): 25 caps a path whose only source is a reply from a fixed or configured address at Review; 26 adds a guard for file name functions that can lead to Protected; 28 sets records on media attributes to not applicable | Yes, each with its own pass rule. Without it, 25 ships the new sources without the status rule, 26 keeps only the fact, and 28 keeps the records in Review with the attribute's effect shown |
| 2 | Data that came only from a fixed or configured service: Review at most, in every family (25) | Yes. It makes Python stricter for templates and milder for pages than today, and equal for all |
| 3 | Approve paid checks of at most 810 requests in this package | Yes |

## Start prompt

Paste into a new session in the worktree for this package. Replace each `<...>` first.

```text
You lead package 3 (check families) of the detection parity plan of Zazzles Code Scan.
Worktree lane A: <path>. Worktree lane B: <path, or "none">. Evaluation folder: <path>. Integration branch: stage.
Read AGENTS.md, then .zazz/specifications/scan/detection-parity/README.md, contract.md and package-3-check-families/README.md.
Then only the specification you start, with its required reading.
State: packages 1 and 2 merged at <commit>. Results of 17 and 29: <passed or failed, with the row of their section 8>.
Owner's answers to the decisions of this package: <1 to 3>.
Check pwd, branch, status and worktree list. Compare stage with the specifications; complete each specification in place from the
results of 17 and 29 and have it reviewed before its branch starts. Follow the waves and gates of the package README. Contract section 7
holds the rules for agents, money and reports.
Start: tell me the state in five sentences with the agents table for wave 1, then begin with the first open item.
```

## Change log

- 2026-12-15 · Package formed from review 1: 20 before 19; 22 and 23 first; 26 runs after package 1, and 10 is cut, so the two never
  run together; 27 cut.
