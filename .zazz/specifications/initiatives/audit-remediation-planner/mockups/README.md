# Mockups of the dependency remediation plan

The latest version that the owner approved of each page (2026-12-29), and no older one. Git history has the earlier ones. A page
here shows the look and the words. The [page standard](../../../../standards/remediation-plan-page.md) and the
[contract](../03b-page-form.md) decide where they differ. Open a page in a browser: it is one file, without a script.
The pages of the product have the [list of pull requests](../09b-pull-request-list.md) and its script since 2026-12-30. The mockups do not.

| Page | What it shows | Its data | Used by |
|---|---|---|---|
| [One phase: vuln-symfony](one-phase-vuln-symfony.html) | The simplest plan: 23 updates in one pull request, nothing forced, no major upgrade. The PHP upgrade is the last of three pull requests | Audit's saved data of 2026-12-29 | 03b |
| [Two options: Java](two-options-java-verademo.html) | A complex upgrade of verademo. Option A keeps Java 8 and Spring Boot 2. Option B raises Java to 21 and Spring Boot to 4.2, with forced versions | The steps, fixes and open packages come from a trial of the paused Java planner on 2026-12-26. The raise of Java, which steps need it, the grouping and the support date were added by hand | [Requirements for Java](../java-requirements.md), 03b |
| [Two phases: juice-shop](two-phases-juice-shop.html) | A repository with two parts, two phases, forced versions and a new Node version | Audit's saved data of 2026-12-28 | 03b |
| [Two options, after the work](two-options-java-verademo-after-the-work.html) | The Java plan after the work: "PR #123" as an underlined link in place of "planned", its state and test result. Choose Option A or B, and each pull request says "review and merge" or "close this one" | As above. The numbers, states and results of the pull requests are made up | [09a](../09a-page-after-the-work.md) |
| [One phase, after the work](one-phase-vuln-symfony-after-the-work.html) | The vuln-symfony plan after the work | The plan is real. The numbers, states and results of the pull requests are made up | [09a](../09a-page-after-the-work.md) |
| [Two phases, after the work](two-phases-juice-shop-after-the-work.html) | The juice-shop plan after the work | The plan is real. The numbers, states and results of the pull requests are made up | [09a](../09a-page-after-the-work.md) |
| [A runtime near its end of life: maple-shop](runtime-near-eol-maple-shop.html) | The form of the labels. The Node upgrade as a recommended step, right after the updates. "Independent" or "Stacked on pull request N" in each box, and what stacked means. One pull request for each major upgrade | maple-shop is made up, and so are its Node 22 and the target 24. Packages, versions and counts are from Audit's saved data of 2026-12-29 of another app, drawn with a trial build | [03c](../03c-one-upgrade-one-request.md), [03f](../03f-runtime-sources.md) |
| [No fix available: capital](no-fix-available-capital.html) | A Python part without an ordered plan, and packages that no release fixes | Audit's saved data of 2026-12-28 | 03b, [the data that the page is missing](../implementation-plan.md#the-data-that-the-page-is-missing) |

The product's own Go code drew the plans. In maple-shop the labels, the Node step and the explanation were put in afterwards. In the pages after the work, the links, states and test results were put in
afterwards. Since [09a](../09a-page-after-the-work.md) the product draws these pages itself from a record of the work. A test names each
difference, and its `-update` replaces the files after the owner approved the pages of the product. Since [03c](../03c-one-upgrade-one-request.md)
all pages except maple-shop are the product's own, with a label in each box.

**When the owner approves a new version,** replace the file and keep its name. Remove a page that no longer shows the
approved form. A page MUST say in its first lines what is made up. It MUST NOT hold a home path, a private name or a secret.
