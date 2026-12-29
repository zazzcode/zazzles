# Records of the work, for the tests of the page

A plan and what became of its planned pull requests. The tests draw the pages after the work from them.

| File | What is real | What is made up |
|---|---|---|
| `verademo.json` | The versions, fixes and open packages come from a trial of the paused Java planner on the sample application verademo, 2026-12-26 | The raise from Java 8 to 21, which steps need it, the grouping into pull requests and the support date of Java 8. The record says so in its limits. Audit does not plan Java |
| `verademo.work.json` | Nothing | All: numbers, addresses, states, results and the time |
| `juice-shop.work.json`, `vuln-symfony.work.json` | Nothing. Their plans are the saved records in `../records/` | The same |

Each `plan_sha256` is the hash of its plan file. When a plan file changes, its hash here changes too:

```bash
shasum -a 256 internal/planpage/testdata/work/verademo.json internal/planpage/testdata/records/juice-shop.json internal/planpage/testdata/records/vuln-symfony.json
```

Addresses stand only under `https://git.example/`, which leads nowhere.
