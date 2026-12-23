# Scanner comparison on six samples

- **Owner request** 2026-12-22: run three competing static scanners on six sample applications, log
  the results so they can be compared with Code Scan, update the sample documentation and add
  how-to guides for Bearer and OpenGrep. Advise whether CodeQL can run for free.
- **Owner decisions, same day:** run CodeQL on GitHub in public copies of the applications. Show the other scanners in their
  best light: publish only tuned results for Semgrep CE, OpenGrep and Bearer, and both setups for CodeQL. Leave out OpenGrep's own
  rules. Code Scan's numbers are added later. Show each score as detected (false positives).
  Add OWASP BenchmarkPython with its own table and discussion, and as a row of the main table.
  Count false positives for every application, and confirm each result outside a key in the source before it counts.
- **Builds on** [the comparison of 2026-11-24](juiceshop-nextjs-hardening-2.md), its
  [counting rules](../../evaluation/comparison-results.md#counting-rules) and the
  [sample reference policy](../../../docs/samples/reference-policy.md).

## Scope

| Sample | Pin | Answer key |
|---|---|---|
| OWASP Juice Shop | `f189f52` | Existing |
| OSS OopsSec Store | `2d530ef` | Existing |
| VulnerableSymfony | `086f81f` | Existing |
| DVWA | `a1978a2` | Existing |
| capital | `70c0bfd` | New, written here |
| vulnapp-python | `700c477` | New, written here |
| vuln-django-play-plus, added by the owner on 2026-12-22 | `70ea299` | In the application |
| OWASP BenchmarkPython, added by the owner on 2026-12-22 | `f129148` | OWASP's, in the application |

Scanners: Semgrep CE, Bearer CLI, OpenGrep and CodeQL, free editions only. Semgrep CE and OpenGrep use the same rules. The setups are in
the [test configuration](../../evaluation/scanner-test-configuration.md).

## Acceptance

| ID | Evidence |
|---|---|
| AC1 | Each scanner has a saved run for every sample it can analyze, at the pinned revision, with version, rule revision or hashes, exact command and exit status |
| AC2 | Every sample checkout is at its pin and clean after the runs |
| AC3 | One configuration per published column for all samples. Rules are chosen by language and purpose, not by an answer key. The documents say that tuning came after a first scored run. Parse errors, timeouts and skipped files are reported |
| AC4 | Curated results with paths relative to the sample root and a `metadata.json` are under `docs/samples/<sample>/<scanner>/`. No local path, credential or registry rule text is committed |
| AC5 | Found counts follow the existing counting rules. Result counts are labelled as counts and not as scores |
| AC6 | The keys of capital and vulnapp-python are written from source, upstream documents and public write-ups by an agent that is given no scanner result (owner, 2026-12-22). Each row is checked at its source line |
| AC7 | The results table says that CodeQL cannot analyze PHP |
| AC8 | Bearer and OpenGrep each have a how-to guide whose commands were run |
| AC9 | The test configuration gives versions, rule sources, options, lost files and decisions made by hand |
| AC10 | True and false positives are shown together for every application. Each result outside a key has a verdict, a reason and a proof line from the source, and the documents describe the review and its limits |
| AC11 | The published setups are balanced (owner, 2026-12-23): test files are left out, and one stated limit for all scanners switches off rules that are mostly false. The rules, the lost detections, the count with all rules and the count with one application left out are published |

## Pull request

One pull request to `stage`: the tables, the keys and the saved results that they link to. About 39 counted files, with the
found list and the scoring tests that the first review added. The 72 saved result and
provenance files are declared as generated: `write-sample-copies.py` writes them from the raw output, and `--check` compares them.

## Out of scope

Paid editions, Code Scan results and a source review of new false positives. No detector, rule or report code changes.
