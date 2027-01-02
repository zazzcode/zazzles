# Initiatives and specifications

[December 2026](#december-2026) · [November 2026](#november-2026) · [October 2026](#october-2026) · [Documents by initiative](#documents-by-initiative)

Choose a month for standalone work, earlier individual records and initiatives. Open an
initiative for its plan and supporting material, or use **Documents** to jump to its files.
This single page keeps every title searchable without opening each plan.

Dates show the first recorded work, newest first within each list. An initiative uses
its first plan date. Imported states reflect the [earlier module record](spec-index.md)
and can be incomplete or out of date. An omitted state or dash means no individual state was recorded here.
See the [roadmap](../project/implementation-plan.md) for delivery targets and product status.

[Directory guide](README.md) · [Index rules](../standards/spec-hygiene.md#maintaining-the-specification-index) · [Audit guide](audit/README.md) · [Remediation guide](agent/README.md)

## December 2026

| First recorded | Area | Initiative or individual document | Recorded state |
| --- | --- | --- | --- |
| 2026-12-31 | Code Scan | **[Code Scan remediation](initiatives/scan-remediation/index.md)** · [Documents](#code-scan-remediation) | Plan and specifications 00 to 07 written, nothing built |
| 2026-12-31 | Code Scan | [Poor practice in Code Scan HTML](standalone/scan-poor-practice-clarity.md) | In review ([#1056](https://github.com/zazzcode/zazzles/pull/1056)) |
| 2026-12-30 | Audit | [Dependency Audit 39: a default folder for reports](audit/39-default-report-folder.md) | In review |
| 2026-12-29 | Code Scan | [Look up a variable without copying the file's mentions](standalone/scan-page-mention-lookup.md) | Merged ([#955](https://github.com/zazzcode/zazzles/pull/955)) |
| 2026-12-28 | Code Scan | **[Declared facts](initiatives/scan-declared-facts/index.md)** · [Documents](#declared-facts) | The second plan of 2026-12-28: centralize first, tighten second. Pull request [#894](https://github.com/zazzcode/zazzles/pull/894). The state of each document is in [its list](#declared-facts) |
| 2026-12-28 | Code Scan | [One follow-up request with the source that the model asked for](standalone/judge-follow-up-request.md) | Draft, owner decisions open |
| 2026-12-28 | Project | [Copy development skills by task](standalone/portable-development-skills.md) | In work |
| 2026-12-28 | Project | [A proposal skill for open decisions](standalone/portable-proposal-builder.md) | In work |
| 2026-12-28 | Code Scan | **[Scan review finding reduction](initiatives/scan-review-finding-reduction/index.md)** · [Documents](#scan-review-finding-reduction) | Planned; deliverables 1 to 4 started by the owner, nothing merged. The initiative page has the state of each. 05 specified and reviewed, small form recommended; 02, 03 and 04 are an alternative route, not recommended. Also orders [350 L](report-shared-code-middleware/350-log-configured-address.md), [issue 896](https://github.com/zazzcode/zazzles/issues/896), [issue 905](https://github.com/zazzcode/zazzles/issues/905) and [issue 906](https://github.com/zazzcode/zazzles/issues/906) |
| 2026-12-28 | Code Scan | [One shared analyzer for internal state and error text in a response](standalone/shared-data-exposure.md) | Draft, owner decisions open |
| 2026-12-28 | Project | [State the purpose and scope of each skill](standalone/skill-purpose-and-scope.md) | In work |
| 2026-12-27 | Audit | **[Audit remediation planner](initiatives/audit-remediation-planner/index.md)** · [Documents](#audit-remediation-planner) | In work. The plan file, the plan page, the work file and the report with only findings are merged. The query for the plan (04a) too. Next: 04, the Agent works from the plan, not built. The owner approved its texts on 2026-12-31 and 2027-01-01. Scope since 2026-12-28: npm, pnpm, Yarn, Python and PHP; Java as requirements |
| 2026-12-27 | Project | [Bug evidence and separate review of test changes](bug-evidence-and-test-approval.md) | — |
| 2026-12-27 | Code Scan | [772 · A check counts for a value when it reads a place that holds the value](scan/772-check-places.md) | Paused 2026-12-28. Tried, not built: its reviews found forms that the rule gets wrong, and no rule to build is settled ([issue 772](https://github.com/zazzcode/zazzles/issues/772)) |
| 2026-12-27 | Code Scan | [Emitted HTML in EJS and Handlebars](scan/js-emitted-template-markup.md) | Merged (PR #786) |
| 2026-12-27 | Code Scan | [Emitted HTML in Twig](scan/php-emitted-twig-markup.md) | In review (PR #788) |
| 2026-12-27 | Project | [Separate Zazz framework and Remediation skill authoring](skill-authoring.md) | In work |
| 2026-12-27 | Project | [Shared decisions and language-specific readers](standalone/shared-decisions.md) | In work |
| 2026-12-27 | Project | [Find initiatives and specifications by date](standalone/specification-history.md) | In work |
| 2026-12-27 | Project | [Standards and agent guidance](standards-and-methodology.md) | In work |
| 2026-12-26 | Remediation | [The installer connects AGENTS.md and CLAUDE.md](agent/agent-files.md) | In review |
| 2026-12-26 | Remediation | [Coding guidelines for Python in target applications](agent/coding-guidelines-python.md) | In review |
| 2026-12-26 | Remediation | [How the owner answers a decision](agent/owner-decisions.md) | Specified, not built |
| 2026-12-26 | Code Scan | [Java account enumeration](scan/java-account-enumeration.md) | Planned |
| 2026-12-26 | Code Scan | [Java record authorization](scan/java-authorization.md) | Planned |
| 2026-12-26 | Code Scan | [Java session cookie settings](scan/java-configuration.md) | Planned |
| 2026-12-26 | Code Scan | [Java document operations](scan/java-document.md) | Planned |
| 2026-12-26 | Code Scan | [Java diagnostic response output](scan/java-exposure.md) | Planned |
| 2026-12-26 | Code Scan | [Java GraphQL resolver entries](scan/java-graphql.md) | Planned |
| 2026-12-26 | Code Scan | [Java unary gRPC service entries](scan/java-grpc.md) | Planned |
| 2026-12-26 | Code Scan | [Java HTTP handlers in their ordinary forms](scan/java-handler-forms.md) | In work |
| 2026-12-26 | Code Scan | [Java HTTP access declarations](scan/java-http-access.md) | Planned |
| 2026-12-26 | Code Scan | [Java request-selected fields](scan/java-mass-assignment.md) | Planned |
| 2026-12-26 | Code Scan | [Java password storage](scan/java-password-hash.md) | Planned |
| 2026-12-26 | Code Scan | [Java recovery delivery](scan/java-recovery-delivery.md) | Planned |
| 2026-12-26 | Code Scan | [Java multipart upload writes](scan/java-upload.md) | Planned |
| 2026-12-26 | Code Scan | [Java declared field validation](scan/java-validation.md) | Planned |
| 2026-12-26 | Code Scan | [Java reflected HTML output](scan/java-xss.md) | Planned |
| 2026-12-26 | Code Scan | [Python Flask configuration roots](scan/python-config-roots.md) | In review (PR #781) |
| 2026-12-26 | Code Scan | [Python scope of decorator paths](scan/python-decorator-paths.md) | — |
| 2026-12-26 | Code Scan | [Python names of a function around a handler, and what a definition computes](scan/python-definition-reads.md) | In review (PR #780) |
| 2026-12-26 | Code Scan | [Python cost of repeated enclosing lookups](scan/python-enclosing-cost.md) | — |
| 2026-12-26 | Code Scan | [Python inline template arguments](scan/python-inline-arguments.md) | In review (PR #779) |
| 2026-12-26 | Code Scan | [Python route methods supplied by a call](scan/python-route-methods.md) | — |
| 2026-12-26 | Code Scan | [Python type names in enclosing functions](scan/python-type-bindings.md) | — |
| 2026-12-25 | Audit | [pnpm command test fixtures](audit/pnpm-fixture-layout.md) | In work |
| 2026-12-25 | Audit | **[Java dependency support](initiatives/java-dependency-audit/index.md)** · [Documents](#java-dependency-support) | Paused on 2026-12-28; not part of release 1.0.0 |
| 2026-12-25 | Project | [Language support guidance](language-guidance.md) | In work |
| 2026-12-25 | Code Scan | [Shared access check: the question and its measurement](scan/645-shared-access-check-question.md) | — |
| 2026-12-25 | Code Scan | [One access question for a stored record that the request chooses](scan/645-shared-access-check.md) | — |
| 2026-12-25 | Code Scan | [Which call arguments already contain a collected use?](scan/argument-use-containment.md) | Pilot |
| 2026-12-25 | Code Scan | [Registration and report files](scan/evidence-file-layout.md) | In work |
| 2026-12-25 | Code Scan | [Java callable inventory](scan/java-callables.md) | In work |
| 2026-12-25 | Code Scan | [Java script source](scan/java-code.md) | Planned |
| 2026-12-25 | Code Scan | [Java process launch arguments](scan/java-command.md) | Planned |
| 2026-12-25 | Code Scan | [Java object deserialization](scan/java-deserialization.md) | Planned |
| 2026-12-25 | Code Scan | [Java HTTP entries and invocation ownership](scan/java-http-context.md) | In work |
| 2026-12-25 | Code Scan | [Java logging adapter](scan/java-logging.md) | In work |
| 2026-12-25 | Code Scan | [Java outbound HTTP observations](scan/java-outbound.md) | Planned |
| 2026-12-25 | Code Scan | [Java path handling](scan/java-path.md) | In review |
| 2026-12-25 | Code Scan | [Prototype writes in a project with Java](scan/java-prototype-writes.md) | Merged (PR #692) |
| 2026-12-25 | Code Scan | [Java redirect destinations](scan/java-redirect.md) | Planned |
| 2026-12-25 | Code Scan | [Registered Java methods](scan/java-registration.md) | In review |
| 2026-12-25 | Code Scan | [Shared Java methods in logging reports](scan/java-shared-methods.md) | In work |
| 2026-12-25 | Code Scan | [Java SQL statement text](scan/java-sql-text.md) | In review |
| 2026-12-25 | Code Scan | [Java server-side request destinations](scan/java-ssrf.md) | Planned |
| 2026-12-25 | Code Scan | [Java template source](scan/java-template.md) | Planned |
| 2026-12-25 | Code Scan | [A value that an earlier line gave a page is asked about by itself](scan/page-values-set-earlier.md) | In review (PR #663) |
| 2026-12-25 | Code Scan | [PHP reader layout](scan/php-reader-layout.md) | In work |
| 2026-12-25 | Code Scan | [Python call and route context](scan/python-call-context.md) | In work |
| 2026-12-25 | Code Scan | [Python reading repairs](scan/python-reading-repairs.md) | In work: slices 1 and 2 merged (PR #668, #739), slice 5 in review (PR #771) |
| 2026-12-25 | Code Scan | [Python value collection by responsibility](scan/python-value-layout.md) | In work |
| 2026-12-25 | Code Scan | [JavaScript and Python reader files](scan/reader-file-layout.md) | In work |
| 2026-12-25 | Code Scan | [Runner names and single-entry reports](scan/runner-ownership.md) | In work |
| 2026-12-25 | Code Scan | [Project sensitive data fields](scan/sensitive-data-fields.md) | In work |
| 2026-12-25 | Code Scan | [Improve the information exposure analyzer: sensitive fields of a stored record in a response](scan/sensitive-record-fields.md) | Planned. The free count and each paid check wait for the owner's word |
| 2026-12-24 | Code Scan | [Give each invocation its own question, with the code it depends on](scan/invocation-evidence-repair.md) | In review, three slices (PR #670, #671, #672) |
| 2026-12-24 | Code Scan | [Which invocation does the decision model see?](scan/invocation-evidence.md) | In review (PR #669) |
| 2026-12-24 | Code Scan | [A page is found when its name does not stand in the call](scan/pages-named-elsewhere.md) | In work |
| 2026-12-23 | Remediation | [Find what an upgrade changed in the application](agent/check-upgrade-changes.md) | In progress |
| 2026-12-23 | Remediation | [Choose a safe version and prove it is used](agent/choose-version.md) | In progress |
| 2026-12-23 | Remediation | [Check the whole run before the final message](agent/closing-check.md) | In review |
| 2026-12-23 | Remediation | [Check commands for the team, and advisories that a release only warns about](agent/command-and-warning-checks.md) | In review |
| 2026-12-23 | Remediation | [`remediate installed`: what an install really contains](agent/installed-packages.md) | Built, in review |
| 2026-12-23 | Remediation | [`remediate outcome`: explain unpaired copies](agent/outcome-several-copies.md) | In progress |
| 2026-12-23 | Remediation | [Review-fix loop for pull requests](agent/pr-review-fix-loop.md) | In review |
| 2026-12-23 | Remediation | [Prepare the project's text before a run](agent/prepare-project-text.md) | In progress |
| 2026-12-23 | Remediation | [Proof that an attack is stopped, and required follow-ups](agent/proof-and-follow-up.md) | In progress |
| 2026-12-23 | Remediation | [Look up the publishers' own advisories](agent/publisher-advisories-lookup.md) | In progress |
| 2026-12-23 | Remediation | [Set up the optional GitHub token for publisher advisories](agent/publisher-token-setup.md) | In review |
| 2026-12-23 | Remediation | [The pull request tells the team everything](agent/pull-request-overview.md) | In progress |
| 2026-12-23 | Remediation | [Plan upgrades in Python and PHP, and remove unused packages](agent/python-php-planning.md) | In progress |
| 2026-12-23 | Remediation | [Prove a fix in Python and PHP, and cover what Audit does not check](agent/python-php-proof.md) | In progress |
| 2026-12-23 | Remediation | [User documentation of the remediation rules](agent/remediation-rules-docs.md) | In progress |
| 2026-12-23 | Remediation | [Replace a package that has no safe version](agent/replace-library.md) | In progress |
| 2026-12-23 | Remediation | [Organize the installed skill and standards](agent/skill-index.md) | In progress |
| 2026-12-23 | Remediation | [Starter files on an update of the installation](agent/starter-file-updates.md) | In review |
| 2026-12-23 | Remediation | [Working tests before the first upgrade](agent/tests-before-remediation.md) | In progress |
| 2026-12-23 | Remediation | [Working rules for reviews, models and runs](agent/working-rules.md) | In review |
| 2026-12-23 | Remediation | [Zazzles improvement loop](agent/zazzles-improvement-loop.md) | In review |
| 2026-12-23 | Audit | [Dependency Audit 26: reports say what is open](audit/26-report-open-findings.md) | In review |
| 2026-12-23 | Audit | [Dependency Audit 28: Show until when a version line gets security fixes](audit/28-support-dates.md) | In work (issue #499) |
| 2026-12-23 | Audit | [Sort release lists once](audit/29-sort-releases-once.md) | In review |
| 2026-12-23 | Audit | [Dependency Audit 30: Check every installed package against its publisher's own advisories](audit/30-publisher-advisories.md) | In work (issue #523) |
| 2026-12-23 | Audit | [Dependency Audit 31: help, tools that are not used, and the last line](audit/31-tool-lookup-help.md) | In review |
| 2026-12-23 | Audit | [Dependency Audit 32: PHP record, code spans, Packagist status, Yarn 4 commands](audit/32-small-data-fixes.md) | In review |
| 2026-12-23 | Audit | [Count a copy as cleared only when it does not come back](audit/33-clears-check.md) | In review |
| 2026-12-23 | Audit | [Dependency Audit 33: Python pins that have to move](audit/33-python-pins-to-move.md) | In review |
| 2026-12-23 | Audit | [Dependency Audit 35: facts beside the plan](audit/35-python-and-age-facts.md) | In review |
| 2026-12-23 | Audit | [Dependency Audit 36: refused token and unfinished publisher checks](audit/36-publisher-token-messages.md) | — |
| 2026-12-23 | Audit | [Hold a release whose new dependency is too young](audit/36-young-dependencies.md) | In review |
| 2026-12-23 | Code Scan | [A call that names a page is recorded, and the decision model says whether it renders](scan/page-calls.md) | In work |
| 2026-12-22 | Remediation | [Skill organization and rules from the first end-to-end run](agent/skill-organization.md) | In progress |
| 2026-12-22 | Audit | [Audit gaps from the first end-to-end remediation](audit/25-first-run-gaps.md) | Slice 1 in review |
| 2026-12-22 | Code Scan | [Scanner comparison on six samples](scan/scanner-comparison-six-samples.md) | — |
| 2026-12-22 | Code Scan | [A finding with an unread helper function is sent to the decision model](scan/unread-helper-functions.md) | In work |
| 2026-12-22 | Code Scan | [A finding whose page output was not read is sent to the decision model](scan/unread-page-output.md) | In work |
| 2026-12-21 | Audit | [Dependency Audit 22: Yarn fix commands and lifting the Agent's Yarn hold](audit/22-yarn-commands.md) | — |
| 2026-12-21 | Audit | [Dependency Audit 23: Yarn local, git and URL dependencies](audit/23-yarn-local-deps.md) | — |
| 2026-12-21 | Audit | [Dependency Audit 24: Yarn sample applications, Berry and v1 with workspaces](audit/24-yarn-samples.md) | — |
| 2026-12-21 | Project | **[Agent tooling](initiatives/agent-tooling/index.md)** · [Documents](#agent-tooling) | — |
| 2026-12-21 | Code Scan | [328 · A form-route record shows every use of its handler](scan/328-form-route-uses.md) | In work. A first. B a draft until its paid check |
| 2026-12-20 | Audit | [Dependency Audit 06: Yarn (classic and Berry)](audit/06-yarn.md) | — |
| 2026-12-20 | Audit | [Audit 21 — CycloneDX inventory](audit/21-cyclonedx.md) | — |
| 2026-12-19 | Audit | **[Audit HTML reports](initiatives/audit-html/index.md)** · [Documents](#audit-html-reports) | — |
| 2026-12-19 | Shared | **[Result outcomes](initiatives/result-outcomes/index.md)** · [Documents](#result-outcomes) | — |
| 2026-12-19 | Project | [Project default and HTML report view selector](report-detail-views.md) | Planned after the 350 checkpoint |
| 2026-12-17 | Code Scan | [Common forms of Python web code](scan/python-common-forms.md) | In work |
| 2026-12-16 | Code Scan | **[Shared code in reports](initiatives/shared-reports/index.md)** · [Documents](#shared-code-in-reports) | — |
| 2026-12-16 | Code Scan | [Express: no route is dropped without a word, and a guard counts only where it runs](scan/express-dropped-routes.md) | Merged (PR #262) |
| 2026-12-16 | Code Scan | [Fastify and Hapi: routes in plugins and on servers made in a function](scan/fastify-hapi-plugins.md) | — |
| 2026-12-16 | Code Scan | [Functions that are called from outside the project](scan/functions-called-from-outside.md) | In work |
| 2026-12-16 | Code Scan | [Gemini is the standard decision model](scan/gemini-standard-model.md) | In work |
| 2026-12-16 | Code Scan | [Routes of Node servers without the name of a framework](scan/general-node-routes.md) | — |
| 2026-12-16 | Code Scan | [Next.js: pages that are classes](scan/nextjs-class-pages.md) | — |
| 2026-12-16 | Code Scan | [The parts of a Node route are values](scan/node-route-values.md) | In work |
| 2026-12-16 | Code Scan | [Operations that are known by their name](scan/operations-known-by-name.md) | In work |
| 2026-12-16 | Code Scan | [One project list of sensitive field names for Code Scan and the Agent](scan/project-sensitive-fields.md) | Merged (PR #260) |
| 2026-12-16 | Code Scan | [Every branch of a Python elif chain is followed](scan/python-elif-chains.md) | Merged (PR #255) |
| 2026-12-16 | Code Scan | [Missed log calls in Python, and no false "Protected"](scan/python-log-calls.md) | Merged (PR #258) |
| 2026-12-15 | Remediation | [Target application standards and team preferences](agent/target-preferences.md) | Merged (PR #233) |
| 2026-12-15 | Code Scan | **[Detection parity](initiatives/detection-parity/index.md)** · [Documents](#detection-parity) | — |
| 2026-12-15 | Code Scan | **[Remediation strategies](initiatives/remediation-strategies/index.md)** · [Documents](#remediation-strategies) | — |
| 2026-12-15 | Remediation | **[Source remediation workflow](initiatives/source-remediation/index.md)** · [Documents](#source-remediation-workflow) | — |
| 2026-12-15 | Code Scan | [Read the handlers of an Express route chain](scan/express-route-chains.md) | Merged (PR #251) |
| 2026-12-15 | Code Scan | [Generated lists in the Code Scan user pages](scan/generated-document-lists.md) | Merged (PR #246) |
| 2026-12-15 | Code Scan | [Follow a function called through its module](scan/js-module-member-calls.md) | Merged (PR #231) |
| 2026-12-15 | Code Scan | [No hard caps on the decision-model judge](scan/no-judge-cap.md) | Merged (PR #228) |
| 2026-12-15 | Code Scan | [A password record is never cleared against its own evidence](scan/password-record-basis.md) | Merged (PR #253) |
| 2026-12-15 | Code Scan | [Tests for the places a new analyzer must fill](scan/registered-kinds-tests.md) | Merged (PR #243) |
| 2026-12-15 | Code Scan | [A large project gets its run manifest](scan/run-manifest-limit.md) | Merged (PR #254) |
| 2026-12-15 | Code Scan | [Find the path table of a WSGI application by its use](scan/wsgi-path-registry.md) | Merged (PR #252) |
| 2026-12-14 | Code Scan | **[Remediation evidence](initiatives/remediation-evidence/index.md)** · [Documents](#remediation-evidence) | — |
| 2026-12-14 | Code Scan | [Document scope 1 — filter-scope facts for MongoDB document operations](scan/document-scope-1-filter-facts.md) | Stopped 2026-12-15, not implemented. A new attempt needs a new proposal |
| 2026-12-14 | Code Scan | [Document scope 2 — authorization candidates for MongoDB document operations](scan/document-scope-2-authorization.md) | Stopped 2026-12-15, not implemented. A new attempt needs a new proposal |
| 2026-12-14 | Code Scan | [Document scope 3 — filter peers for MongoDB authorization candidates](scan/document-scope-3-filter-peers.md) | Stopped 2026-12-15, not implemented. A new attempt needs a new proposal |
| 2026-12-13 | Audit | [Candidate OSV advisory page validation](audit/candidate-advisory-page-validation.md) | — |
| 2026-12-13 | Audit | [Audit comparison capture for Python pins](audit/python-comparison-pins.md) | — |
| 2026-12-13 | Code Scan | **[Remediation reporting](initiatives/remediation-reporting/index.md)** · [Documents](#remediation-reporting) | — |
| 2026-12-13 | Project | [PR slices and file-count limits](pr-size-limits.md) | Merged (PR #180) |
| 2026-12-12 | Audit | **[Audit review evidence](initiatives/audit-review-evidence/index.md)** · [Documents](#audit-review-evidence) | — |
| 2026-12-12 | Remediation | **[Dependency remediation framework](initiatives/remediation-framework/index.md)** · [Documents](#dependency-remediation-framework) | — |
| 2026-12-12 | Audit | **[Runtime lifecycle](initiatives/runtime-lifecycle/index.md)** · [Documents](#runtime-lifecycle) | — |
| 2026-12-10 | Audit | [Audit 14 — Workspaces with several services: read them, attribute copies to members, select a member](audit/14-workspace-members.md) | — |
| 2026-12-10 | Audit | [Audit 15 — Compare two audited dependency states](audit/15-bundle-comparison.md) | — |
| 2026-12-10 | Audit | [Audit 16 — Audit the owner when a workspace member keeps its own lockfile](audit/16-member-lockfiles.md) | — |
| 2026-12-10 | Audit | [Audit 17 — Uninstalled optional npm peers are not graph gaps](audit/17-optional-peers.md) | — |
| 2026-12-08 | Audit | [Audit 11 — Reconcile residual routes after consolidation](audit/11-consolidated-residual-routes.md) | — |
| 2026-12-08 | Audit | [Audit 12 — Accept and report npm release-age settings](audit/12-npm-release-age-settings.md) | — |
| 2026-12-08 | Project | [CI selective tests](ci-selective-tests.md) | Merged (PR #95) |
| 2026-12-08 | Audit | **[Audit output for agents](initiatives/audit-output/index.md)** · [Documents](#audit-output-for-agents) | — |
| 2026-12-07 | Audit | [Candidate recommendations on real lockfiles](audit/10-real-target-recommendations.md) | — |
| 2026-12-06 | Audit | [Dependency Audit 09: Candidate recommendations](audit/09-candidate-recommendations.md) | — |
| 2026-12-05 | Remediation | [Dependency relationships and coverage](agent/03-1-parent-upgrades-and-closeout.md) | — |
| 2026-12-05 | Remediation | [Baseline evidence](agent/03-2-pilot-round-fixes.md) | — |
| 2026-12-05 | Audit | [Dependency Audit 05: service, container image and base OS lifecycle and advisories](audit/05-services-images-os.md) | — |
| 2026-12-05 | Audit | [Dependency Audit 07A service, driver and image declarations](audit/07a-service-driver-and-image-declarations.md) | — |
| 2026-12-05 | Audit | [Dependency Audit 07B image OS lifecycle and package findings](audit/07b-image-os-findings.md) | — |
| 2026-12-05 | Audit | **[Audit remediation facts](initiatives/audit-remediation-facts/index.md)** · [Documents](#audit-remediation-facts) | — |
| 2026-12-03 | Code Scan | **[Juice Shop review](initiatives/juice-shop-gaps/index.md)** · [Documents](#juice-shop-review) | — |
| 2026-12-01 | Project | [Documentation improvement](docs-improvement.md) | Merged (PR #64) |

## November 2026

| First recorded | Area | Initiative or individual document | Recorded state |
| --- | --- | --- | --- |
| 2026-11-28 | Audit | [Dependency Audit 01: npm and pnpm](audit/01-node.md) | — |
| 2026-11-28 | Audit | [Dependency Audit 02: Advisory enrichment](audit/02-enrichment.md) | — |
| 2026-11-28 | Audit | [Dependency Audit 03: Python (`pip-audit` and OSV-Scanner)](audit/03-python.md) | — |
| 2026-11-28 | Audit | [Dependency Audit 04: PHP (`composer audit`)](audit/04-php.md) | — |
| 2026-11-25 | Code Scan | **[Detection generalization](initiatives/detection-generalization/index.md)** · [Documents](#detection-generalization) | — |
| 2026-11-25 | Project | [Markdown and text diff linting](markdown-diff-linting.md) | Merged (PR #53) |
| 2026-11-24 | Code Scan | [Juice Shop and Next.js hardening 1 — existing analyzers on JavaScript and TypeScript](scan/juiceshop-nextjs-hardening-1.md) | Merged (PR #48) |
| 2026-11-24 | Code Scan | [Juice Shop and Next.js hardening 2 — scanner comparison on four samples](scan/juiceshop-nextjs-hardening-2.md) | Merged (PR #49) |
| 2026-11-24 | Code Scan | [Juice Shop and Next.js hardening 3 — misses, blocked records, reads and false positives](scan/juiceshop-nextjs-hardening-3.md) | Merged (PR #50). judged acceptance not met, six rows open |
| 2026-11-22 | Code Scan | [Symfony analyzers 1 — information exposure, mass assignment and the security-field census](scan/symfony-more-analyzers-1.md) | Merged (PR #42) |
| 2026-11-22 | Code Scan | [Symfony analyzers 2 — entry access rules and authorization](scan/symfony-more-analyzers-2.md) | Merged (PR #43) |
| 2026-11-22 | Code Scan | [Symfony analyzers 3 — account enumeration, recovery-secret delivery and weak password hashing](scan/symfony-more-analyzers-3.md) | Merged (PR #45) |
| 2026-11-22 | Code Scan | [Symfony analyzers 4 — configuration, SSRF through a shell URL client, and lane closure](scan/symfony-more-analyzers-4.md) | Merged (PR #46) |
| 2026-11-22 | Code Scan | [Symfony analyzers 5 — plain-PHP recall on the PHP sample](scan/symfony-more-analyzers-5.md) | Merged (PR #47) |
| 2026-11-22 | Code Scan | [Symfony application-security analyzers — stacked lane contract](scan/symfony-more-analyzers.md) | Branches 1 to 5 merged (PRs #42, #43, #45, #46, #47) |
| 2026-11-21 | Project | [Historical repository layout migration](repository-layout.md) | Merged (PR #37) |
| 2026-11-21 | Code Scan | [Prototype pollution walk start (module-level, local and inline walks)](scan/pollution-walk-start.md) | Merged (PR #36) |
| 2026-11-20 | Code Scan | [Command bypass support](scan/command-bypass-support.md) | Merged (PR #34) |
| 2026-11-20 | Code Scan | [Prototype pollution write shapes (exploration and tests)](scan/pollution-write-shapes.md) | — |
| 2026-11-20 | Code Scan | [Prototype pollution analyzer (CWE-1321)](scan/prototype-pollution.md) | — |
| 2026-11-19 | Code Scan | [False positives and Review noise](scan/accuracy-false-positive-noise.md) | Merged (PR #29) |
| 2026-11-19 | Code Scan | [Close findings gaps — Node.js Goof, DVWA and Python insecure app](scan/close-findings-gaps.md) | Merged (PR #31) |
| 2026-11-19 | Code Scan | [Judge evidence quality for low-confidence records](scan/judge-evidence-quality.md) | — |
| 2026-11-19 | Code Scan | [Judge request size reduction](scan/judge-request-size-reduction.md) | — |
| 2026-11-19 | Code Scan | [Model-assisted evidence resolution (proposal)](scan/model-assisted-evidence-resolution.md) | Merged (PR #30) |
| 2026-11-19 | Code Scan | [PHP Symfony support — Symfony websites as Code Scan targets](scan/php-symfony-support.md) | Merged (PR #39) |
| 2026-11-19 | Code Scan | [Unsafe deserialization analyzer (CWE-502)](scan/unsafe-deserialization.md) | Merged (PR #38). Lab scenarios and live evaluation open |
| 2026-11-18 | Code Scan | [Judge scan resume from saved decisions](scan/judge-scan-resume.md) | Deferred 2026-11-18, not implemented |
| 2026-11-18 | Code Scan | [Judge transient retry and token-based TPM estimate](scan/judge-transient-retry-and-token-estimate.md) | Merged (PR #27) |
| 2026-11-17 | Code Scan | **[Code Scan architecture](initiatives/scan-architecture/index.md)** · [Documents](#code-scan-architecture) | — |
| 2026-11-16 | Code Scan | [Analyzer protection and flow coverage](scan/analyzer-protection-and-flow-coverage.md) | Merged (PR #20) |
| 2026-11-16 | Code Scan | [Next.js phase 2 and code/redirect analyzers](scan/nextjs-phase-2-and-code-redirect.md) | Merged (PR #19) |
| 2026-11-16 | Code Scan | [Next.js support (N0–N5, partial N6)](scan/nextjs-support.md) | Merged (PR #18) |
| 2026-11-16 | Code Scan | [PHP support (DVWA MVP) — implementation contract](scan/php-support.md) | Merged (PR #23) |
| 2026-11-16 | Code Scan | [Practice accuracy and false-positive evaluation](scan/practice-accuracy-and-false-positive-evaluation.md) | Merged (PR #20, PR #21) |
| 2026-11-15 | Code Scan | [Analyzer Assessment Coverage — Contract](scan/analyzer-assessment-coverage.md) | Merged (PR #14) |
| 2026-11-15 | Code Scan | [Data-path slicing (S1) — measured proposal and deferral](scan/data-path-slicing.md) | Deferred, not implemented |
| 2026-11-15 | Code Scan | [Evidence relevance tier (S2/S5) — measured decision](scan/evidence-relevance-tier.md) | Measured and not adopted. not implemented |
| 2026-11-15 | Code Scan | [JavaScript conditional flow](scan/javascript-if-flow.md) | Merged (PR #14) |
| 2026-11-15 | Code Scan | [Shared Python input acquisition — implementation contract](scan/python-input-refactor.md) | Merged (PR #17) |
| 2026-11-14 | Code Scan | **[Shared analysis engine](initiatives/engine-hardening/index.md)** · [Documents](#shared-analysis-engine) | — |
| 2026-11-14 | Code Scan | [Decision-model request and rate limits](scan/decision-model-limits.md) | Implemented. Its request cap was removed by 70 |
| 2026-11-14 | Code Scan | [Shared Gemini Decisions provider](scan/gemini-decisions.md) | Implemented |
| 2026-11-14 | Code Scan | [Path Traversal Hardening](scan/path-traversal-hardening.md) | Implemented |
| 2026-11-14 | Code Scan | [Path Traversal Analyzer](scan/path-traversal.md) | Implemented |
| 2026-11-07 | Code Scan | [Command Injection Analyzer: request-to-process analysis](scan/command-injection.md) | Implemented |
| 2026-11-07 | Code Scan | [Node.js HTTP input facts and model-assisted discovery](scan/node-http-input-refactor.md) | Implemented |
| 2026-11-07 | Code Scan | [XSS hardening: report every known XSS as confirmed](scan/xss-hardening.md) | Implemented |
| 2026-11-05 | Code Scan | [Analysis pack MVP — SQL-first component migration](scan/analysis-pack-mvp.md) | Implemented |
| 2026-11-05 | Code Scan | [Analysis components 01 — NoSQL and input validation](scan/components-01-nosql-validation.md) | Implemented |
| 2026-11-05 | Code Scan | [Analysis components 02 — all XSS types and browser coverage](scan/components-02-xss.md) | Implemented |
| 2026-11-05 | Code Scan | [Analysis components 03 — outbound request observations](scan/components-03-outbound.md) | Implemented |
| 2026-11-03 | Code Scan | **[Common entry and dispatch](initiatives/common-entry-dispatch/index.md)** · [Documents](#common-entry-and-dispatch) | — |
| 2026-11-01 | Code Scan | [Human-readable scan reports](scan/human-readable-reports.md) | Implemented |
| 2026-11-01 | Code Scan | [Python support — implementation contract](scan/python-support.md) | Implemented |
| 2026-11-01 | Code Scan | [Sensitive-data logging (logger-leak)](scan/sensitive-data-logging.md) | Implemented |
| 2026-11-01 | Code Scan | [SQL and NoSQL injection judgment](scan/sql-nosql-judgment.md) | Implemented |
| 2026-11-01 | Code Scan | [XSS detection and reporting](scan/xss-response.md) | Implemented |

## October 2026

| First recorded | Area | Initiative or individual document | Recorded state |
| --- | --- | --- | --- |
| 2026-10-31 | Code Scan | [Route string validation — implementation contract](scan/route-string-validation.md) | Implemented |
| 2026-10-24 | Code Scan | [Tree-sitter route identification](scan/tree-sitter-route-identification-mvp.md) | Implemented |
| 2026-10-11 | Code Scan | [Phase 0 — Skeleton, fixture access, CI](scan/phase0-skeleton/README.md) | Historical foundation |

## Documents by initiative

- [Agent tooling](#agent-tooling) · [Audit HTML reports](#audit-html-reports) · [Audit output for agents](#audit-output-for-agents) · [Audit remediation facts](#audit-remediation-facts)
- [Audit review evidence](#audit-review-evidence) · [Code Scan architecture](#code-scan-architecture) · [Common entry and dispatch](#common-entry-and-dispatch) · [Declared facts](#declared-facts) · [Dependency remediation framework](#dependency-remediation-framework)
- [Detection generalization](#detection-generalization) · [Detection parity](#detection-parity) · [Java dependency support](#java-dependency-support) · [Juice Shop review](#juice-shop-review)
- [Remediation evidence](#remediation-evidence) · [Remediation reporting](#remediation-reporting) · [Remediation strategies](#remediation-strategies) · [Result outcomes](#result-outcomes)
- [Runtime lifecycle](#runtime-lifecycle) · [Scan review finding reduction](#scan-review-finding-reduction) · [Shared analysis engine](#shared-analysis-engine) · [Shared code in reports](#shared-code-in-reports) · [Source remediation workflow](#source-remediation-workflow)

### Agent tooling

- 2026-12-21 · [01 · Establish worktree identity and a trustworthy baseline](token-optomization-tools/01-baseline.md) · In review · PR #432
- 2026-12-21 · [01B · A six-task GPT Sol baseline](token-optomization-tools/01b-live-baselines.md) · In review · PR #438
- 2026-12-21 · [02 · Verify direct Go language-server navigation](token-optomization-tools/02-gopls.md) · In review · PR #440 · savings inconclusive
- 2026-12-21 · [02B · Direct Go lookups in agent sessions](token-optomization-tools/02b-go-routing.md) · 2/2 correct with direct gopls · savings unproven
- 2026-12-21 · [03 · Add persistent QMD keyword search in one checkout](token-optomization-tools/03-qmd.md) · Planned
- 2026-12-21 · [04 · Prioritize the active PR contract and standards](token-optomization-tools/04-active-work.md) · Planned
- 2026-12-21 · [05 · Validate three active worktrees and decide adoption](token-optomization-tools/05-rollout.md) · Planned
- 2026-12-21 · [06 · Conditional Graphicle experiment](token-optomization-tools/06-graphicle.md) · Conditional on 85.5
- 2026-12-21 · [Plan · Agent tooling implementation plan](token-optomization-tools/README.md)

### Audit HTML reports

- 2026-12-20 · [Audit 20 — Fresh bundle acceptance](audit/20-html-report/fresh-bundle-acceptance.md)
- 2026-12-20 · [Audit 20 verification](audit/20-html-report/verification.md)
- 2026-12-19 · [Plan · Audit 20 — Dependency Audit HTML reports](audit/20-html-report/README.md) · Draft for review after the shared project views

### Audit output for agents

- 2026-12-08 · [Audit 13.01 — Shared cache, one registry client and run timings](audit/13-agent-ready-output/01-shared-cache-and-timings.md)
- 2026-12-08 · [Audit 13.02 — Bundle slimming, stable IDs and published schemas](audit/13-agent-ready-output/02-bundle-slimming-and-schemas.md)
- 2026-12-08 · [Audit 13.03 — Per-dependency digest and detail records](audit/13-agent-ready-output/03-per-dependency-digest.md)
- 2026-12-08 · [Audit 13.04 — Usage evidence and the remove class](audit/13-agent-ready-output/04-usage-evidence-and-remove.md)
- 2026-12-08 · [Audit 13.05 — `audit query`](audit/13-agent-ready-output/05-audit-query.md)
- 2026-12-08 · [Audit 13.06 — Changed dependency tree projection](audit/13-agent-ready-output/06-changed-tree-projection.md)
- 2026-12-08 · [Audit 13.07 — Combined controller evaluation](audit/13-agent-ready-output/07-combined-controllers.md)
- 2026-12-08 · [Audit 13.08 — Controller-level routes for vendored copies](audit/13-agent-ready-output/08-vendored-copy-routes.md)
- 2026-12-08 · [Audit 13.09 — Decision-first HTML report and reduced summary](audit/13-agent-ready-output/09-decision-first-report.md)
- 2026-12-08 · [Plan · Audit 13 — Agent-ready audit output](audit/13-agent-ready-output/README.md)

### Audit remediation facts

- 2026-12-06 · [Audit 08 remediation facts (superseded draft)](audit/08-remediation-facts-draft.md) · Superseded
- 2026-12-05 · [Plan · Dependency Audit 08 remediation facts plan](audit/08-remediation-facts.md)
- 2026-12-05 · [Dependency Audit 08A run provenance and reporting totals](audit/08a-run-record-and-totals.md)
- 2026-12-05 · [Dependency Audit 08B installed copy evidence](audit/08b-installed-copies.md)
- 2026-12-05 · [Dependency Audit 08C candidate and coverage evidence](audit/08c-candidate-evidence.md)

### Audit remediation planner

- 2026-12-31 · [Audit remediation planner 04a — A query for the plan](initiatives/audit-remediation-planner/04a-plan-query.md) · Merged, [#1060](https://github.com/zazzcode/zazzles/pull/1060)
- 2026-12-31 · [Audit remediation planner 04 — The proposed text of the Agent's cards](initiatives/audit-remediation-planner/04-card-texts.md) · Approved by the owner on 2026-12-31, and the 14 passages that changed since on 2027-01-01. Not built
- 2026-12-30 · [Audit remediation planner 04b — The plan file and the work file](initiatives/audit-remediation-planner/04b-plan-and-work-files.md) · 04b-1 and 04b-1b are merged with [#1024](https://github.com/zazzcode/zazzles/pull/1024), [#1027](https://github.com/zazzcode/zazzles/pull/1027) on 2026-12-31. 04b-2, the Agent, is not started. The owner asked for it on 2026-12-30
- 2026-12-30 · [Audit remediation planner 15 — The audit report shows only findings](initiatives/audit-remediation-planner/15-report-with-findings-only.md) · Merged with [#1018](https://github.com/zazzcode/zazzles/pull/1018), [#1019](https://github.com/zazzcode/zazzles/pull/1019), [#1020](https://github.com/zazzcode/zazzles/pull/1020), [#1021](https://github.com/zazzcode/zazzles/pull/1021), [#1022](https://github.com/zazzcode/zazzles/pull/1022) on 2026-12-31. The owner asked for it on 2026-12-30
- 2026-12-30 · [Audit remediation planner 14 — Fixed releases that do not fit today](initiatives/audit-remediation-planner/14-fixed-releases-that-do-not-fit.md) · Merged, [#1011](https://github.com/zazzcode/zazzles/pull/1011)
- 2026-12-30 · [Audit remediation planner 09b — The list of pull requests in the page](initiatives/audit-remediation-planner/09b-pull-request-list.md) · Merged, [#1013](https://github.com/zazzcode/zazzles/pull/1013)
- 2026-12-30 · [Audit remediation planner 05 — Two documents, one plan](initiatives/audit-remediation-planner/05-two-documents.md) · 05a is merged with [#998](https://github.com/zazzcode/zazzles/pull/998) on 2026-12-30. 05b and 05c are not written
- 2026-12-29 · [Audit remediation planner 04 — The Agent works from the plan](initiatives/audit-remediation-planner/04-agent-reads-the-record.md) · Written again on 2026-12-31, not built. The owner approved its texts and test changes
- 2026-12-29 · [Audit remediation planner 13 — Python: one set of versions that fit together](initiatives/audit-remediation-planner/13-python-version-set.md) · 13-1, 13-2, 13-4 and 13-5 are merged with [#992](https://github.com/zazzcode/zazzles/pull/992), [#994](https://github.com/zazzcode/zazzles/pull/994), [#1000](https://github.com/zazzcode/zazzles/pull/1000), [#1002](https://github.com/zazzcode/zazzles/pull/1002) on 2026-12-30. 13-3, lockfiles, is not started
- 2026-12-29 · [Audit remediation planner 03f — Where Audit looks for the runtime version](initiatives/audit-remediation-planner/03f-runtime-sources.md) · 03f-0, 03f-1, 03f-4 and 03f-6 are merged with [#960](https://github.com/zazzcode/zazzles/pull/960), [#972](https://github.com/zazzcode/zazzles/pull/972), [#990](https://github.com/zazzcode/zazzles/pull/990), [#991](https://github.com/zazzcode/zazzles/pull/991) on 2026-12-29 and 2026-12-30. The rest is a draft
- 2026-12-29 · [Audit remediation planner 03c — One upgrade, one pull request](initiatives/audit-remediation-planner/03c-one-upgrade-one-request.md) · 03c-1 and 03c-2 are merged with [#993](https://github.com/zazzcode/zazzles/pull/993), [#999](https://github.com/zazzcode/zazzles/pull/999) on 2026-12-30. 03c-3, the shared runtime, is a draft. The owner approved the [mockup](initiatives/audit-remediation-planner/mockups/runtime-near-eol-maple-shop.html) on 2026-12-29
- 2026-12-29 · [Audit remediation planner 03d — The facts that the page is missing](initiatives/audit-remediation-planner/03d-audit-data.md) · Merged with [#952](https://github.com/zazzcode/zazzles/pull/952), [#958](https://github.com/zazzcode/zazzles/pull/958) on 2026-12-29
- 2026-12-29 · [Audit remediation planner 03e — Which audit run a plan belongs to](initiatives/audit-remediation-planner/03e-audit-run-identity.md) · Merged with [#954](https://github.com/zazzcode/zazzles/pull/954) on 2026-12-29
- 2026-12-29 · [Audit remediation planner 09a — The page after the work](initiatives/audit-remediation-planner/09a-page-after-the-work.md) · Merged with [#953](https://github.com/zazzcode/zazzles/pull/953) on 2026-12-29. The owner approved the pages of the product on that day
- 2026-12-29 · [Audit remediation planner 03b — The page in the owner's form](initiatives/audit-remediation-planner/03b-page-form.md) · Merged with [#951](https://github.com/zazzcode/zazzles/pull/951) on 2026-12-29
- 2026-12-28 · [Audit remediation planner 01 — The record of a plan, and its order](initiatives/audit-remediation-planner/01-plan-record-and-order.md) · Built; merged with [#890](https://github.com/zazzcode/zazzles/pull/890) on 2026-12-29. Decisions that block it confirmed by the owner on 2026-12-28
- 2026-12-28 · [Audit remediation planner 02 — The record in the bundle](initiatives/audit-remediation-planner/02-record-in-the-bundle.md) · Merged with [#903](https://github.com/zazzcode/zazzles/pull/903) on 2026-12-29
- 2026-12-28 · [Audit remediation planner 03 — The plan's page, stage 1](initiatives/audit-remediation-planner/03-page-stage-1.md) · Merged with [#928](https://github.com/zazzcode/zazzles/pull/928) on 2026-12-29. 03b replaced its form of the page
- 2026-12-28 · [Implementation plan](initiatives/audit-remediation-planner/implementation-plan.md) · A plan, merged; four review passes taken in
- 2026-12-28 · [What the plan must hold for Java](initiatives/audit-remediation-planner/java-requirements.md) · Requirements; no contract
- 2026-12-28 · [Dependency remediation: use cases and objectives](initiatives/audit-remediation-planner/use-cases-and-objectives.md) · Requirements and use cases; no contract
- 2026-12-27 · [Proposed outline of the series](initiatives/audit-remediation-planner/series-outline.md) · An outline; its order is replaced by the plan

### Audit review evidence

- 2026-12-12 · [Plan · Audit 18 — Reviewer evidence plan](audit/18-reviewer-evidence.md)
- 2026-12-12 · [Audit 18A — Run evidence companion](audit/18a-run-evidence.md)
- 2026-12-12 · [Audit 18B — Comparison evidence for a reviewer](audit/18b-comparison-evidence.md)

### Code Scan architecture

- 2026-11-18 · [Architecture phase 1 completion — Dynamic imports and summary witnesses](scan/architecture-phase-1-summary-completion.md)
- 2026-11-18 · [Architecture phase 3B — JavaScript/TypeScript and Python language packages](scan/architecture-phase-3-js-ts-python-package.md)
- 2026-11-17 · [Architecture phase 0 — Compatibility baseline](scan/architecture-phase-0-compatibility-baseline.md) · Merged
- 2026-11-17 · [Architecture phase 1 — Registration graph (superseded)](scan/architecture-phase-1-registration-graph.md) · Superseded by the source index
- 2026-11-17 · [Architecture phase 1 — Source index and callable summaries](scan/architecture-phase-1-source-index.md)
- 2026-11-17 · [Architecture phase 2 — Pipeline and concurrent language runners](scan/architecture-phase-2-pipeline-runners.md) · Merged (PR #25)
- 2026-11-17 · [Architecture phase 3A — PHP language package and behavior-named files](scan/architecture-phase-3-php-package.md)
- 2026-11-17 · [Architecture phase 4 — Parallel judge requests](scan/architecture-phase-4-parallel-judge.md) · Merged (PR #27)
- 2026-11-17 · [Architecture phase 5 — Measured recall gaps and first closure](scan/architecture-phase-5-accuracy-gaps.md) · Merged (PR #28)
- 2026-11-17 · [Architecture phase 6 — Symfony registration resolver](scan/architecture-phase-6-symfony.md) · Superseded by PHP Symfony support
- 2026-11-17 · [Architecture phase 7 — npm library corpus and direct-model baseline](scan/architecture-phase-7-npm-corpus.md) · Plan order 4 (waypoint W2)
- 2026-11-17 · [Architecture phase 8 — npm library mode with existing analyzers](scan/architecture-phase-8-npm-library-mode.md) · Starts after phase 7 (waypoint W4)
- 2026-11-17 · [Architecture phase 9 — Drupal registration resolver](scan/architecture-phase-9-drupal.md) · Planned
- 2026-11-17 · [Plan · Architecture update plan](scan/architecture-update-plan.md) · Plan for phases 0 to 9

### Code Scan remediation

- 2027-01-01 · [00 — One folder for the plans of both tools](initiatives/scan-remediation/00-plans-folder.md)
- 2026-12-31 · [Initiative](initiatives/scan-remediation/index.md) · [Implementation plan](initiatives/scan-remediation/implementation-plan.md) · [Mockups](initiatives/scan-remediation/mockups/README.md)
- 2026-12-31 · [01 — The plan](initiatives/scan-remediation/01-plan-record.md)
- 2026-12-31 · [02 — The work file and its commands](initiatives/scan-remediation/02-work-file-and-commands.md)
- 2026-12-31 · [03 — The page](initiatives/scan-remediation/03-plan-page.md)
- 2026-12-31 · [04 — Specification, yes, fix](initiatives/scan-remediation/04-specification-and-two-pull-requests.md)
- 2026-12-31 · [05 — Phases, new scans and decisions](initiatives/scan-remediation/05-phases-scans-and-decisions.md)
- 2026-12-31 · [06 — Strategy cards and starter files](initiatives/scan-remediation/06-strategy-cards-and-starter-files.md)
- 2026-12-31 · [07 — Trials](initiatives/scan-remediation/07-trials.md)

### Common entry and dispatch

- 2026-11-03 · [Shared entry and dispatch records — deliverable contract](scan/common-entry-dispatch-01-model.md)
- 2026-11-03 · [HTTP and browser consumer migration with saved-report compatibility — deliverable contract](scan/common-entry-dispatch-02-consumers-compatibility.md)
- 2026-11-03 · [Entry-specific reports and common selectors — deliverable contract](scan/common-entry-dispatch-03-reporting-selectors.md)
- 2026-11-03 · [Explicit browser event entries and callback dispatch — deliverable contract](scan/common-entry-dispatch-04-browser-events.md)
- 2026-11-03 · [Bounded dynamic HTTP registration and dispatch — deliverable contract](scan/common-entry-dispatch-05-dynamic-http.md)
- 2026-11-03 · [Node.js GraphQL resolver adapter — deliverable contract](scan/common-entry-dispatch-06-graphql.md)
- 2026-11-03 · [Node.js unary gRPC handler adapter — deliverable contract](scan/common-entry-dispatch-07-grpc.md)
- 2026-11-03 · [Cross-entry regression and behavior reports — deliverable contract](scan/common-entry-dispatch-08-acceptance.md)
- 2026-11-03 · [Plan · Common entry and dispatch — milestone specification index](scan/common-entry-dispatch.md)

### Declared facts

- 2027-01-01 · [Declared facts 83 — JavaScript and TypeScript logger options](initiatives/scan-declared-facts/83-js-log-options.md) · In review ([#1072](https://github.com/zazzcode/zazzles/pull/1072))
- 2027-01-01 · [Declared facts 84 — Morgan format names in JavaScript and TypeScript](initiatives/scan-declared-facts/84-morgan-formats.md) · In review ([#1073](https://github.com/zazzcode/zazzles/pull/1073))
- 2027-01-01 · [Declared facts 85 — Python decorators and base classes](initiatives/scan-declared-facts/85-python-class-names.md) · In review ([#1074](https://github.com/zazzcode/zazzles/pull/1074))
- 2027-01-01 · [Declared facts 86 — Python regular expression flags](initiatives/scan-declared-facts/86-python-regex-flags.md) · In review ([#1075](https://github.com/zazzcode/zazzles/pull/1075))
- 2027-01-01 · [Declared facts 87 — Request collection methods in JavaScript and TypeScript](initiatives/scan-declared-facts/87-js-web-collection-methods.md) · In review ([#1076](https://github.com/zazzcode/zazzles/pull/1076))
- 2027-01-01 · [Declared facts 88 — Awaited request reads in JavaScript and TypeScript](initiatives/scan-declared-facts/88-js-web-awaitables.md) · In review ([#1077](https://github.com/zazzcode/zazzles/pull/1077))
- 2027-01-01 · [Declared facts 89 — Upload field names in JavaScript and TypeScript](initiatives/scan-declared-facts/89-js-upload-fields.md) · In review ([#1078](https://github.com/zazzcode/zazzles/pull/1078))
- 2027-01-01 · [Declared facts 90 — Python HTTP client module roots](initiatives/scan-declared-facts/90-python-client-modules.md) · In review ([#1080](https://github.com/zazzcode/zazzles/pull/1080))
- 2027-01-01 · [Declared facts 91 — JavaScript and TypeScript collection writes](initiatives/scan-declared-facts/91-js-receiver-writes.md) · In review ([#1081](https://github.com/zazzcode/zazzles/pull/1081))
- 2027-01-01 · [Declared facts 92 — Python collection writes](initiatives/scan-declared-facts/92-python-receiver-writes.md) · In review ([#1082](https://github.com/zazzcode/zazzles/pull/1082))
- 2027-01-01 · [Declared facts 93 — JavaScript and TypeScript builtin objects](initiatives/scan-declared-facts/93-js-builtin-objects.md) · In review ([#1086](https://github.com/zazzcode/zazzles/pull/1086))
- 2027-01-01 · [Declared facts 94 — JavaScript and TypeScript summary globals](initiatives/scan-declared-facts/94-js-summary-globals.md) · In review ([#1087](https://github.com/zazzcode/zazzles/pull/1087))
- 2027-01-01 · [Declared facts 95 — JavaScript and TypeScript page globals](initiatives/scan-declared-facts/95-js-page-globals.md) · In review ([#1089](https://github.com/zazzcode/zazzles/pull/1089))
- 2027-01-01 · [Declared facts 96 — Python language roots](initiatives/scan-declared-facts/96-python-language-roots.md) · In review ([#1093](https://github.com/zazzcode/zazzles/pull/1093))
- 2027-01-01 · [Declared facts 97 — JavaScript and TypeScript path operations](initiatives/scan-declared-facts/97-js-path-operations.md) · In review ([#1096](https://github.com/zazzcode/zazzles/pull/1096))
- 2027-01-01 · [Declared facts 98 — PHP account sources](initiatives/scan-declared-facts/98-php-account-sources.md) · In review ([#1097](https://github.com/zazzcode/zazzles/pull/1097))
- 2027-01-01 · [Declared facts 99 — Qualified Python decoder names](initiatives/scan-declared-facts/99-python-qualified-decoders.md) · In review ([#1100](https://github.com/zazzcode/zazzles/pull/1100))
- 2026-12-31 · [Declared facts 59 — JavaScript and TypeScript callbacks](initiatives/scan-declared-facts/59-js-callbacks.md) · In review ([#1053](https://github.com/zazzcode/zazzles/pull/1053))
- 2026-12-31 · [Declared facts 60 — Java inherited method names](initiatives/scan-declared-facts/60-java-object-methods.md) · In review ([#1040](https://github.com/zazzcode/zazzles/pull/1040))
- 2026-12-31 · [Declared facts 61 — Java HTTP entries and their parameters](initiatives/scan-declared-facts/61-java-http.md) · In review ([#1041](https://github.com/zazzcode/zazzles/pull/1041))
- 2026-12-31 · [Declared facts 62 — Java logging method names](initiatives/scan-declared-facts/62-java-logging.md) · In review ([#1042](https://github.com/zazzcode/zazzles/pull/1042))
- 2026-12-31 · [Declared facts 63 — Java annotation elements](initiatives/scan-declared-facts/63-java-annotation-elements.md) · In review ([#1043](https://github.com/zazzcode/zazzles/pull/1043))
- 2026-12-31 · [Declared facts 64 — Java implicit type names](initiatives/scan-declared-facts/64-java-implicit-types.md) · In review ([#1044](https://github.com/zazzcode/zazzles/pull/1044))
- 2026-12-31 · [Declared facts 65 — Java interpreter names](initiatives/scan-declared-facts/65-java-interpreter-names.md) · In review ([#1045](https://github.com/zazzcode/zazzles/pull/1045))
- 2026-12-31 · [Declared facts 66 — PHP Doctrine fluent setters](initiatives/scan-declared-facts/66-php-doctrine-setters.md) · In review ([#1046](https://github.com/zazzcode/zazzles/pull/1046))
- 2026-12-31 · [Declared facts 67 — PHP Doctrine builder text and roots](initiatives/scan-declared-facts/67-php-doctrine-builder.md) · In review ([#1047](https://github.com/zazzcode/zazzles/pull/1047))
- 2026-12-31 · [Declared facts 68 — PHP Doctrine DBAL methods](initiatives/scan-declared-facts/68-php-doctrine-dbal.md) · In review ([#1048](https://github.com/zazzcode/zazzles/pull/1048))
- 2026-12-31 · [Declared facts 69 — PHP Doctrine ORM methods](initiatives/scan-declared-facts/69-php-doctrine-orm.md) · In review ([#1049](https://github.com/zazzcode/zazzles/pull/1049))
- 2026-12-31 · [Declared facts 70 — PHP Doctrine finders](initiatives/scan-declared-facts/70-php-doctrine-finders.md) · In review ([#1054](https://github.com/zazzcode/zazzles/pull/1054))
- 2026-12-31 · [Declared facts 71 — PHP Doctrine receivers and storage](initiatives/scan-declared-facts/71-php-doctrine-receivers.md) · In review ([#1055](https://github.com/zazzcode/zazzles/pull/1055))
- 2026-12-31 · [Declared facts 72 — PHP mail arguments](initiatives/scan-declared-facts/72-php-mail-arguments.md) · In review ([#1057](https://github.com/zazzcode/zazzles/pull/1057))
- 2026-12-31 · [Declared facts 73 — PHP invocation order](initiatives/scan-declared-facts/73-php-invocation-order.md) · In review ([#1058](https://github.com/zazzcode/zazzles/pull/1058))
- 2026-12-31 · [Declared facts 74 — Symfony request properties](initiatives/scan-declared-facts/74-symfony-properties.md) · Merged ([#1062](https://github.com/zazzcode/zazzles/pull/1062))
- 2026-12-31 · [Declared facts 75 — JavaScript and TypeScript logger methods](initiatives/scan-declared-facts/75-js-logger-methods.md) · Merged ([#1063](https://github.com/zazzcode/zazzles/pull/1063))
- 2026-12-31 · [Declared facts 76 — Python logger methods](initiatives/scan-declared-facts/76-python-logger-methods.md) · Merged ([#1064](https://github.com/zazzcode/zazzles/pull/1064))
- 2026-12-31 · [Declared facts 77 — Express registration verbs](initiatives/scan-declared-facts/77-express-verbs.md) · Merged ([#1065](https://github.com/zazzcode/zazzles/pull/1065))
- 2026-12-31 · [Declared facts 78 — Next.js method order](initiatives/scan-declared-facts/78-next-methods.md) · Merged ([#1066](https://github.com/zazzcode/zazzles/pull/1066))
- 2026-12-31 · [Declared facts 79 — Python HTTP verbs](initiatives/scan-declared-facts/79-python-http-verbs.md) · Merged ([#1067](https://github.com/zazzcode/zazzles/pull/1067))
- 2026-12-31 · [Declared facts 80 — Python route selectors](initiatives/scan-declared-facts/80-python-route-selectors.md) · Merged ([#1068](https://github.com/zazzcode/zazzles/pull/1068))
- 2026-12-31 · [Declared facts 81 — Python URL patterns and includes](initiatives/scan-declared-facts/81-python-url-patterns.md) · In review ([#1070](https://github.com/zazzcode/zazzles/pull/1070))
- 2026-12-31 · [Declared facts 82 — Python logging options](initiatives/scan-declared-facts/82-python-log-options.md) · In review ([#1071](https://github.com/zazzcode/zazzles/pull/1071))
- 2026-12-30 · [Declared facts 38 — JavaScript database package names](initiatives/scan-declared-facts/38-js-store-packages.md) · In review ([#977](https://github.com/zazzcode/zazzles/pull/977))
- 2026-12-30 · [Declared facts 39 — JavaScript Prisma method names](initiatives/scan-declared-facts/39-js-prisma-methods.md) · In review ([#978](https://github.com/zazzcode/zazzles/pull/978))
- 2026-12-30 · [Declared facts 40 — JavaScript model write names](initiatives/scan-declared-facts/40-js-model-writes.md) · In review ([#979](https://github.com/zazzcode/zazzles/pull/979))
- 2026-12-30 · [Declared facts 41 — JavaScript SQL method names](initiatives/scan-declared-facts/41-js-sql-methods.md) · In review ([#980](https://github.com/zazzcode/zazzles/pull/980))
- 2026-12-30 · [Declared facts 42 — Java servlet request methods](initiatives/scan-declared-facts/42-java-servlet-methods.md) · In review ([#981](https://github.com/zazzcode/zazzles/pull/981))
- 2026-12-30 · [Declared facts 43 — Java receiver names](initiatives/scan-declared-facts/43-java-receiver-names.md) · In review ([#982](https://github.com/zazzcode/zazzles/pull/982))
- 2026-12-30 · [Declared facts 44 — Java instance method names](initiatives/scan-declared-facts/44-java-instance-methods.md) · In review ([#983](https://github.com/zazzcode/zazzles/pull/983))
- 2026-12-30 · [Declared facts 45 — Java static binding names](initiatives/scan-declared-facts/45-java-static-bindings.md) · In review ([#984](https://github.com/zazzcode/zazzles/pull/984))
- 2026-12-30 · [Declared facts 46 — PHP string transform names](initiatives/scan-declared-facts/46-php-string-transforms.md) · In review ([#985](https://github.com/zazzcode/zazzles/pull/985))
- 2026-12-30 · [Declared facts 47 — PHP string calls with unknown effect](initiatives/scan-declared-facts/47-php-string-calls.md) · In review ([#986](https://github.com/zazzcode/zazzles/pull/986))
- 2026-12-30 · [Declared facts 48 — PHP file call names](initiatives/scan-declared-facts/48-php-file-calls.md) · In review ([#987](https://github.com/zazzcode/zazzles/pull/987))
- 2026-12-30 · [Declared facts 49 — PHP MySQLi function names](initiatives/scan-declared-facts/49-php-mysqli-calls.md) · In review ([#989](https://github.com/zazzcode/zazzles/pull/989))
- 2026-12-30 · [Declared facts 50 — PHP callback names](initiatives/scan-declared-facts/50-php-callbacks.md) · In review ([#1007](https://github.com/zazzcode/zazzles/pull/1007))
- 2026-12-30 · [Declared facts 51 — Symfony request, bag and upload method names](initiatives/scan-declared-facts/51-symfony-inputs.md) · In review ([#1009](https://github.com/zazzcode/zazzles/pull/1009))
- 2026-12-30 · [Declared facts 52 — Python final names for function selection](initiatives/scan-declared-facts/52-python-final-names.md) · Merged on 2026-12-30 ([#1010](https://github.com/zazzcode/zazzles/pull/1010))
- 2026-12-30 · [Declared facts 53 — Qualified Python framework calls](initiatives/scan-declared-facts/53-python-framework-calls.md) · In review ([#1016](https://github.com/zazzcode/zazzles/pull/1016))
- 2026-12-30 · [Declared facts 54 — Control flow and Python exit calls](initiatives/scan-declared-facts/54-control-flow.md) · In review ([#1017](https://github.com/zazzcode/zazzles/pull/1017))
- 2026-12-30 · [Declared facts 55 — JavaScript and TypeScript exit calls](initiatives/scan-declared-facts/55-js-exits.md) · In review ([#1028](https://github.com/zazzcode/zazzles/pull/1028))
- 2026-12-30 · [Declared facts 56 — PHP named exits](initiatives/scan-declared-facts/56-php-exits.md) · In review ([#1031](https://github.com/zazzcode/zazzles/pull/1031))
- 2026-12-30 · [Declared facts 57 — Python callbacks](initiatives/scan-declared-facts/57-python-callbacks.md) · In review ([#1033](https://github.com/zazzcode/zazzles/pull/1033))
- 2026-12-30 · [Declared facts 58 — JavaScript and TypeScript receiver reads](initiatives/scan-declared-facts/58-js-receiver-reads.md) · In review ([#1037](https://github.com/zazzcode/zazzles/pull/1037))
- 2026-12-29 · [Declared facts 26 — The output libraries and template engines of the JavaScript reader, as rows](initiatives/scan-declared-facts/26-js-output-libraries.md) · Merged on 2026-12-29 ([#931](https://github.com/zazzcode/zazzles/pull/931))
- 2026-12-29 · [Declared facts 28 — PHP process calls, output transforms and validators](initiatives/scan-declared-facts/28-php-builtins.md) · Merged on 2026-12-29 ([#956](https://github.com/zazzcode/zazzles/pull/956))
- 2026-12-29 · [Declared facts 29 — Python directory and archive calls](initiatives/scan-declared-facts/29-python-path-calls.md) · Merged on 2026-12-29 ([#961](https://github.com/zazzcode/zazzles/pull/961))
- 2026-12-29 · [Declared facts 30 — PHP array and file predicates](initiatives/scan-declared-facts/30-php-predicates.md) · Merged on 2026-12-29 ([#963](https://github.com/zazzcode/zazzles/pull/963))
- 2026-12-29 · [Declared facts 31 — Python client and redirect names](initiatives/scan-declared-facts/31-python-destinations.md) · Merged on 2026-12-29 ([#964](https://github.com/zazzcode/zazzles/pull/964))
- 2026-12-29 · [Declared facts 32 — Python path functions, constructors and methods](initiatives/scan-declared-facts/32-python-path-tables.md) · Merged on 2026-12-29 ([#967](https://github.com/zazzcode/zazzles/pull/967))
- 2026-12-29 · [Declared facts 33 — PHP numeric results](initiatives/scan-declared-facts/33-php-numeric-results.md) · In review ([#969](https://github.com/zazzcode/zazzles/pull/969))
- 2026-12-29 · [Declared facts 34 — PHP digest calls](initiatives/scan-declared-facts/34-php-digests.md) · In review ([#973](https://github.com/zazzcode/zazzles/pull/973))
- 2026-12-29 · [Declared facts 35 — PHP content effects](initiatives/scan-declared-facts/35-php-content-effects.md) · In review ([#974](https://github.com/zazzcode/zazzles/pull/974))
- 2026-12-29 · [Declared facts 36 — JavaScript independent results](initiatives/scan-declared-facts/36-js-independent-results.md) · In review ([#975](https://github.com/zazzcode/zazzles/pull/975))
- 2026-12-29 · [Declared facts 37 — JavaScript model finder names](initiatives/scan-declared-facts/37-js-model-finders.md) · In review ([#976](https://github.com/zazzcode/zazzles/pull/976))
- 2026-12-28 · [Declared facts 09 — The baseline, the census and the sample fixtures](initiatives/scan-declared-facts/09-findings-baseline.md) · Specified and reviewed in #894, not approved, not built
- 2026-12-28 · [Declared facts 20 — The first slice: the command calls of Python](initiatives/scan-declared-facts/20-python-command-calls.md) · Merged on 2026-12-29 ([#899](https://github.com/zazzcode/zazzles/pull/899)), after three review passes
- 2026-12-28 · [Declared facts 21 — The import and the version of a package, shown to the decision model](initiatives/scan-declared-facts/21-package-evidence-in-requests.md) · Specified and reviewed in #894, not approved, not built
- 2026-12-28 · [Declared facts 22 — The calls of `child_process` and `fs` of the JavaScript reader, as rows](initiatives/scan-declared-facts/22-js-module-operations.md) · Merged on 2026-12-29 ([#904](https://github.com/zazzcode/zazzles/pull/904))
- 2026-12-28 · [Implementation plan](initiatives/scan-declared-facts/implementation-plan.md) · A plan, the second of 2026-12-28. Reviewed in #894, not approved

### Dependency remediation framework

- 2026-12-13 · [Plan target-app refactors as review units](agent/framework-rebuild/review-units.md)
- 2026-12-12 · [00 Evidence inventory](agent/framework-rebuild/00-baseline.md)
- 2026-12-12 · [01 Lead state and policy](agent/framework-rebuild/01-state-and-policy.md)
- 2026-12-12 · [02 Run storage and control](agent/framework-rebuild/02-run-store.md)
- 2026-12-12 · [03 Audit intake and capability](agent/framework-rebuild/03-audit-intake.md)
- 2026-12-12 · [04 Strategy index and native trials](agent/framework-rebuild/04-strategy-and-trials.md)
- 2026-12-12 · [05 Refactor and behavior proof](agent/framework-rebuild/05-refactor-and-behavior.md)
- 2026-12-12 · [06 Execution and verification](agent/framework-rebuild/06-execution.md)
- 2026-12-12 · [07 Review and draft delivery](agent/framework-rebuild/07-delivery.md)
- 2026-12-12 · [08 Focused Lead skills](agent/framework-rebuild/08-skills.md)
- 2026-12-12 · [09 Installation and recovery](agent/framework-rebuild/09-installer.md)
- 2026-12-12 · [10 Lossless comparison and reporting](agent/framework-rebuild/10-audit-output.md)
- 2026-12-12 · [11 Source and ecosystem qualification](agent/framework-rebuild/11-source-coverage.md)
- 2026-12-12 · [12 Release verification](agent/framework-rebuild/12-release.md)
- 2026-12-12 · [Plan · Dependency remediation implementation contracts](agent/framework-rebuild/README.md)
- 2026-12-12 · [Acceptance and regression coverage](agent/framework-rebuild/acceptance.md)
- 2026-12-12 · [Application verification on the first sample set](agent/framework-rebuild/application-verification.md)
- 2026-12-12 · [Architecture and shared implementation contract](agent/framework-rebuild/architecture.md)
- 2026-12-12 · [Guard expected CI test counts](agent/framework-rebuild/ci-counts.md)
- 2026-12-12 · [Reconcile CI execution on a dependency draft](agent/framework-rebuild/ci-evidence.md)
- 2026-12-12 · [Python and PHP remediation implementation plan](agent/framework-rebuild/ecosystem-plan.md)
- 2026-12-12 · [Local remediation contract](agent/framework-rebuild/implementation.md)
- 2026-12-12 · [PHP and Composer remediation adapter](agent/framework-rebuild/php.md)
- 2026-12-12 · [Python remediation adapter](agent/framework-rebuild/python.md)
- 2026-12-12 · [Target directory layout and Git visibility](agent/framework-rebuild/target-layout.md)
- 2026-12-12 · [Target-owned refactor specifications](agent/framework-rebuild/target-specs.md)
- 2026-12-12 · [Native and targeted trial comparison](agent/framework-rebuild/trial-comparison.md)

### Detection generalization

- 2026-11-27 · [Detection generalization 22 — owner references and server-assigned keys in mass assignment](scan/detection-generalization/22-owner-reference-fields.md)
- 2026-11-27 · [Detection generalization 23 — what the source puts in a listed directory](scan/detection-generalization/23-listed-directory-references.md)
- 2026-11-26 · [Detection generalization 20 — a flow-wide reading limit does not withhold a SQL record](scan/detection-generalization/20-sql-flow-wide-limits.md)
- 2026-11-26 · [Detection generalization 21 — SQL records and judgment with no driver contract](scan/detection-generalization/21-sql-text-records.md)
- 2026-11-25 · [Detection generalization 00 — operation inventory experiment](scan/detection-generalization/00-operation-inventory.md)
- 2026-11-25 · [Detection generalization 01 — storage identity across module forms](scan/detection-generalization/01-storage-identity.md)
- 2026-11-25 · [Detection generalization 02 — handler checks as evidence](scan/detection-generalization/02-handler-checks.md)
- 2026-11-25 · [Detection generalization 03 — SQL calls without a contract](scan/detection-generalization/03-sql-calls.md)
- 2026-11-25 · [Detection generalization 04 — local middleware as evidence](scan/detection-generalization/04-middleware-checks.md)
- 2026-11-25 · [Detection generalization 05 — record selection through several steps](scan/detection-generalization/05-record-selection.md)
- 2026-11-25 · [Detection generalization 06 — ownership on create](scan/detection-generalization/06-create-ownership.md)
- 2026-11-25 · [Detection generalization 07 — response disclosure](scan/detection-generalization/07-response-disclosure.md)
- 2026-11-25 · [Detection generalization 08 — credential cookie settings](scan/detection-generalization/08-credential-cookies.md)
- 2026-11-25 · [Detection generalization 09 — credentialed cross-origin reads](scan/detection-generalization/09-cross-origin.md)
- 2026-11-25 · [Detection generalization 10 — proof of a credential change](scan/detection-generalization/10-credential-change.md)
- 2026-11-25 · [Detection generalization 11 — rejection that does not stop](scan/detection-generalization/11-rejection-without-stop.md)
- 2026-11-25 · [Detection generalization 12 — operation families on every HTTP entry](scan/detection-generalization/12-http-entries.md)
- 2026-11-25 · [Detection generalization 13 — storage calls without a contract](scan/detection-generalization/13-storage-calls.md)
- 2026-11-25 · [Detection generalization 17 — computed facts for PHP SQL operands](scan/detection-generalization/17-php-sql-facts.md)
- 2026-11-25 · [Detection generalization 19 — database package operations](scan/detection-generalization/19-database-package-operations.md)
- 2026-11-25 · [Detection generalization — series index](scan/detection-generalization/README.md)
- 2026-11-25 · [Detection generalization — series contract](scan/detection-generalization/contract.md)
- 2026-11-25 · [Plan · Detection generalization — delivery plan](scan/detection-generalization/delivery-plan.md)

### Detection parity

- 2026-12-15 · [Patterns that Code Scan misses or reports wrongly](scan/detection-parity/01-patterns.md)
- 2026-12-15 · [90 Final validation with the sample applications](scan/detection-parity/90-final-validation.md)
- 2026-12-15 · [Plan · Detection parity: one level of detection in JavaScript/TypeScript, Python and PHP](scan/detection-parity/README.md)
- 2026-12-15 · [Shared contract of the detection parity plan](scan/detection-parity/contract.md)
- 2026-12-15 · [Detection parity: inventory of what each language recognizes](scan/detection-parity/inventory.md)
- 2026-12-15 · [02 Parity table and record comparison](scan/detection-parity/package-1-following-code/02-parity-table.md)
- 2026-12-15 · [03 Work budget and two walks](scan/detection-parity/package-1-following-code/03-work-budget.md)
- 2026-12-15 · [04 Visible stops](scan/detection-parity/package-1-following-code/04-visible-stops.md)
- 2026-12-15 · [05 Values through choice statements](scan/detection-parity/package-1-following-code/05-branch-paths.md)
- 2026-12-15 · [06 Elements of collections, and functions as values](scan/detection-parity/package-1-following-code/06-functions-and-elements.md)
- 2026-12-15 · [07 Bindings, parts and objects](scan/detection-parity/package-1-following-code/07-bindings-and-objects.md)
- 2026-12-15 · [08 Standard functions of the language](scan/detection-parity/package-1-following-code/08-standard-operations.md)
- 2026-12-15 · [09 What a helper returns from code nobody models](scan/detection-parity/package-1-following-code/09-helper-results.md)
- 2026-12-15 · [11 A value picked from a fixed list](scan/detection-parity/package-1-following-code/11-fixed-choices.md)
- 2026-12-15 · [13 Handlers, wherever they are registered](scan/detection-parity/package-1-following-code/13-handler-registration.md)
- 2026-12-15 · [Package 1: following code](scan/detection-parity/package-1-following-code/README.md)
- 2026-12-15 · [12 An operation under any name](scan/detection-parity/package-2-records-and-access/12-operation-names.md)
- 2026-12-15 · [14 Which column a value meets in a SQL statement](scan/detection-parity/package-2-records-and-access/14-statement-columns.md)
- 2026-12-15 · [15 Operations on stored records](scan/detection-parity/package-2-records-and-access/15-record-operations.md)
- 2026-12-15 · [16 What runs before an operation, and who the caller is](scan/detection-parity/package-2-records-and-access/16-entry-access.md)
- 2026-12-15 · [17 Experiment: permission for a chosen record, and sensitive fields](scan/detection-parity/package-2-records-and-access/17-experiment-access-and-fields.md)
- 2026-12-15 · [18 Permission for a record that the request chooses](scan/detection-parity/package-2-records-and-access/18-record-access.md)
- 2026-12-15 · [29 Experiment: what does this package call do?](scan/detection-parity/package-2-records-and-access/29-experiment-package-operations.md)
- 2026-12-15 · [Package 2: records and access](scan/detection-parity/package-2-records-and-access/README.md)
- 2026-12-15 · [19 Which fields the request may write](scan/detection-parity/package-3-check-families/19-field-writes.md)
- 2026-12-15 · [20 How a password is stored](scan/detection-parity/package-3-check-families/20-credential-storage.md)
- 2026-12-15 · [21 Server state, errors and credential fields in a response](scan/detection-parity/package-3-check-families/21-state-exposure.md)
- 2026-12-15 · [22 Weak settings in code and deployment files](scan/detection-parity/package-3-check-families/22-settings.md)
- 2026-12-15 · [23 Document databases in Python and PHP](scan/detection-parity/package-3-check-families/23-document-databases.md)
- 2026-12-15 · [24 Answers that reveal an account, and weak recovery](scan/detection-parity/package-3-check-families/24-account-flows.md)
- 2026-12-15 · [25 The reply of another service as data](scan/detection-parity/package-3-check-families/25-service-replies.md)
- 2026-12-15 · [26 Functions that keep only the file name](scan/detection-parity/package-3-check-families/26-file-name-controls.md)
- 2026-12-15 · [28 Browser attributes, browser values and scripts in pages](scan/detection-parity/package-3-check-families/28-browser-values.md)
- 2026-12-15 · [Package 3: check families](scan/detection-parity/package-3-check-families/README.md)
- 2026-12-15 · [Code that names a framework, library or driver](scan/detection-parity/specific-code.md)
- 2026-12-15 · [Standalone fixes](scan/detection-parity/standalone-fixes.md)

### Java dependency support

- 2026-12-26 · [Audit 37g — The age of a Java fix target](audit/37-java/37g-maven-fix-target-age.md) · Merged ([#759](https://github.com/zazzcode/zazzles/pull/759))
- 2026-12-26 · [Audit 37h — The support state of a project's Java](audit/37-java/37h-java-runtime-support.md) · Slice 1 merged ([#803](https://github.com/zazzcode/zazzles/pull/803)); slices 2 and 3 specified
- 2026-12-26 · [Drafts of the Agent's Java texts](audit/38-java-remediation/agent-java-texts-draft.md) · Draft, not approved
- 2026-12-26 · [Open questions of the Java upgrade planner](audit/38-java-remediation/open-questions.md) · Draft
- 2026-12-26 · [Plan · Java upgrade planner](audit/38-java-remediation/planner-implementation-plan.md) · Draft record, not approved
- 2026-12-25 · [Audit 37a — One ecosystem table, and honest answers for an unknown ecosystem](audit/37-java/37a-ecosystem-table.md)
- 2026-12-25 · [Audit 37b — Resolve a `pom.xml` to a graph, as Maven does](audit/37-java/37b-maven-resolver.md)
- 2026-12-25 · [Audit 37c — A saved run can name an inventory that Audit wrote](audit/37-java/37c-saved-inventory.md)
- 2026-12-25 · [Audit 37d — `audit run` audits a Maven project](audit/37-java/37d-maven-findings.md)
- 2026-12-25 · [Audit 37e — Reports and guides say what Audit does for Maven, and what it does not yet](audit/37-java/37e-maven-presentation.md)
- 2026-12-25 · [Audit 37f — Audit a JVM project from an inventory that its own build wrote](audit/37-java/37f-supplied-inventory.md)
- 2026-12-25 · [Plan · Audit 37 · Dependency Audit for Java · Implementation plan](audit/37-java/README.md) · Slices 37a to 37g and slice 1 of 37h are merged. Paused on 2026-12-28
- 2026-12-25 · [Audit 38a — A Maven project has copies, from its inventory](audit/38-java-remediation/38a-maven-copies.md)
- 2026-12-25 · [Audit 38b — Where a version is written, and the project after a change](audit/38-java-remediation/38b-maven-trials.md)
- 2026-12-25 · [Audit 38c — Facts about the releases of a Maven package](audit/38-java-remediation/38c-maven-release-facts.md)
- 2026-12-25 · [Audit 38d — A plan row can be a change of a value in a manifest](audit/38-java-remediation/38d-manifest-change-rows.md)
- 2026-12-25 · [Audit 38e — `audit run --remediation-facts` plans the changes of a Maven project](audit/38-java-remediation/38e-maven-plan.md)
- 2026-12-25 · [Audit 38f — The Agent's `coverage` reads a Maven run](audit/38-java-remediation/38f-agent-reads-maven.md)
- 2026-12-25 · [Plan · Audit 38 · Dependency Audit for Java · Recommendations and the way to parity · Implementation plan](audit/38-java-remediation/README.md) · Slice 38f is merged, and parts of 38b with 37b. The rest is not built. Paused on 2026-12-28

### Juice Shop review

- 2026-12-03 · [Configured secrets in logs](scan/fix-juiceshop-gaps/01-configured-secret-logging.md)
- 2026-12-03 · [Outbound destination provenance and reporting](scan/fix-juiceshop-gaps/02-outbound-destination-reporting.md)
- 2026-12-03 · [Credential fields in eager-loaded response records](scan/fix-juiceshop-gaps/03-eager-loaded-response-disclosure.md)
- 2026-12-03 · [NoSQL operand typing](scan/fix-juiceshop-gaps/04-nosql-operand-typing.md)
- 2026-12-03 · [Path constraint propagation](scan/fix-juiceshop-gaps/05-path-constraint-propagation.md)
- 2026-12-03 · [Directory listing disclosure](scan/fix-juiceshop-gaps/06-directory-listing-disclosure.md)
- 2026-12-03 · [Rendered documentation content](scan/fix-juiceshop-gaps/07-rendered-document-content.md)
- 2026-12-03 · [Plan · Code Scan gaps surfaced by Daybreak](scan/fix-juiceshop-gaps/README.md) · Merged (PR #65)

### Remediation evidence

- 2026-12-15 · [08 — Recommendations follow the judgment](scan/remediation-evidence/08-advice-follows-judgment.md)
- 2026-12-14 · [01 — Work-item hand-off packet](scan/remediation-evidence/01-work-item-packet.md)
- 2026-12-14 · [02a — Operand positions: record, claim roles and comparison](scan/remediation-evidence/02a-operand-positions-record.md)
- 2026-12-14 · [02b — Operand positions: presentation, packet and guidance](scan/remediation-evidence/02b-operand-positions-presentation.md)
- 2026-12-14 · [03a — Protection-form catalog and drift tests](scan/remediation-evidence/03a-protection-catalog.md)
- 2026-12-14 · [03b — Protection forms per finding](scan/remediation-evidence/03b-protection-forms-per-finding.md)
- 2026-12-14 · [04 — Callers and comparable operations](scan/remediation-evidence/04-callers-and-siblings.md)
- 2026-12-14 · [05 — How the route is used](scan/remediation-evidence/05-route-usage.md)
- 2026-12-14 · [06 — Project inventory relevant to a repair](scan/remediation-evidence/06-repair-inventory.md)
- 2026-12-14 · [07a — Label a judgment incomplete on both sides correctly](scan/remediation-evidence/07a-judgment-incomplete-label.md)
- 2026-12-14 · [07b — Skip gate on the saved use](scan/remediation-evidence/07b-skip-gate.md)
- 2026-12-14 · [Plan · Remediation evidence: what a repair agent needs from a saved Code Scan](scan/remediation-evidence/README.md) · See module record

### Remediation reporting

- 2026-12-14 · [Retrieve a saved entry after a source edit](scan/remediation-reporting/entry-retrieval.md)
- 2026-12-14 · [Explain Code Scan evidence to reviewers and coding agents](scan/remediation-reporting/evidence-guide.md)
- 2026-12-14 · [Declared logging privacy checks](scan/remediation-reporting/logging-privacy-checks.md)
- 2026-12-14 · [Verify a selected entry during a repair](scan/remediation-reporting/scoped-verification.md)
- 2026-12-13 · [01 — Saved reports and the public reader](scan/remediation-reporting/01-saved-reports.md)
- 2026-12-13 · [02 — Bind a scan to its saved evidence](scan/remediation-reporting/02-run-manifest.md)
- 2026-12-13 · [03 — Record actual inputs and effective scope](scan/remediation-reporting/03-inputs-and-scope.md)
- 2026-12-13 · [04 — Coverage, claim identity and judgment accounting](scan/remediation-reporting/04-coverage-and-claims.md)
- 2026-12-13 · [05 — Review every caller in a report](scan/remediation-reporting/05-reviewer-view.md)
- 2026-12-13 · [06 — Read-only Code Scan intake for the Agent](scan/remediation-reporting/06-agent-intake.md)
- 2026-12-13 · [07 — Reconcile original claims across revisions](scan/remediation-reporting/07-revision-comparison.md)
- 2026-12-13 · [08 — Verify repairs by rescanning and keep regressions out](scan/remediation-reporting/08-rescan-verification.md)
- 2026-12-13 · [Plan · Code Scan reporting for remediation](scan/remediation-reporting/README.md)
- 2026-12-13 · [What transfers from Dependency Audit](scan/remediation-reporting/audit-review.md)
- 2026-12-13 · [Implementation launch and recovery](scan/remediation-reporting/overnight-prompt.md)

### Remediation strategies

- 2026-12-15 · [00 — Show the model's confidence](scan/remediation-strategies/00-model-confidence.md) · Merged (PR #225)
- 2026-12-15 · [01 — Strategy index](scan/remediation-strategies/01-strategy-index.md) · Merged (PR #225)
- 2026-12-15 · [02 — Strategy cards](scan/remediation-strategies/02-strategy-cards.md) · Merged (PR #235). No recorded result of the design test
- 2026-12-15 · [03 — Record reach question](scan/remediation-strategies/03-record-reach-question.md) · Experiment failed. not implemented
- 2026-12-15 · [04 — Attempt limit and owner review log](scan/remediation-strategies/04-attempt-limit-and-review-log.md) · Merged (PR #248)
- 2026-12-15 · [05 — What a question and an answer mean](scan/remediation-strategies/05-answer-meanings.md) · Merged (PR #225)
- 2026-12-15 · [06 — Shared code](scan/remediation-strategies/06-shared-code.md) · 06a merged (PR #225), 06b merged (PR #242). 06c not implemented
- 2026-12-15 · [Plan · Remediation strategies selected by the model's answer](scan/remediation-strategies/README.md) · Merged except 03, 06c and the design test

### Result outcomes

- 2026-12-19 · [Remediating Sensitive Data Exposure from a saved scan](agent/result-outcomes/01-installed-workflow.md) · Prerequisites in 350, workflow after checkpoint
- 2026-12-19 · [Plan · Result outcomes in the remediation framework](agent/result-outcomes/README.md)
- 2026-12-19 · [Plan · Code Scan result outcomes](scan/result-outcomes/README.md) · Planned

### Runtime lifecycle

- 2026-12-13 · [Audit 19H — Adaptive runtime target](audit/19h-adaptive-runtime-target.md)
- 2026-12-12 · [Plan · Audit 19 plan — runtime lifecycle and Python upgrade evaluation](audit/19-runtime-lifecycle-plan.md)
- 2026-12-12 · [Audit 19 — Runtime lifecycle and Python upgrade evaluation](audit/19-runtime-lifecycle.md)
- 2026-12-12 · [Audit 19A — Schedule provenance, status rules and replay identity](audit/19a-schedule-provenance.md)
- 2026-12-12 · [Audit 19B — Lifecycle discovery and capture](audit/19b-lifecycle-discovery.md)
- 2026-12-12 · [Audit 19C — Maintenance runtime rows](audit/19c-maintenance-rows.md)
- 2026-12-12 · [Audit 19D — Python projection](audit/19d-python-projection.md)
- 2026-12-12 · [Audit 19E — Baseline evidence, PHP visibility and ordering controls](audit/19e-php-visibility.md)
- 2026-12-12 · [Audit 19F — Lifecycle reporting, query and docs](audit/19f-lifecycle-reporting.md)
- 2026-12-12 · [Audit 19G — Agent integration](audit/19g-agent-integration.md)

### Scan review finding reduction

- 2026-12-28 · [Initiative](initiatives/scan-review-finding-reduction/index.md) · [Implementation plan](initiatives/scan-review-finding-reduction/implementation-plan.md) · Planned
- 2026-12-28 · [01 · A Review reason that does not contradict the saved answer](initiatives/scan-review-finding-reduction/01-render-reason.md) · Built, not merged ([PR #912](https://github.com/zazzcode/zazzles/pull/912))
- 2026-12-28 · [05 · A Review record says when it has no claim to assess](initiatives/scan-review-finding-reduction/05-observed-records.md) · Specified, reviewed, reworked to the small form (wording and measure only). Needs the owner's decision
- 2026-12-28 · [02 · An outbound call to a fixed address is Not applicable](initiatives/scan-review-finding-reduction/02-fixed-outbound-destination.md) · Alternative route, not recommended. Specified, not built
- 2026-12-28 · [03 · A JSON response is not an XSS claim by itself](initiatives/scan-review-finding-reduction/03-json-response.md) · Alternative route, not recommended. Specified, not built
- 2026-12-28 · [04 · A parameter that the framework fills is not a request field](initiatives/scan-review-finding-reduction/04-framework-parameters.md) · Alternative route, not recommended. Specified, not built
- Ordered by this initiative, specified elsewhere: [350 L](report-shared-code-middleware/350-log-configured-address.md), [issue 896](https://github.com/zazzcode/zazzles/issues/896), [issue 905](https://github.com/zazzcode/zazzles/issues/905) and [issue 906](https://github.com/zazzcode/zazzles/issues/906). The [initiative](initiatives/scan-review-finding-reduction/index.md#specifications) has their state

### Shared analysis engine

- 2026-11-15 · [Shared Node inputs and phase-2 file APIs (E4)](scan/shared-node-inputs-and-file-apis.md) · Merged (PR #15)
- 2026-11-15 · [Wire Bundle v7 and catalog synchronization](scan/wire-bundle-v7.md) · Merged (PR #14)
- 2026-11-14 · [Plan · Cross-Analyzer Engine Hardening — Milestone Specification Index & Slice 1 Contract](scan/analyzer-engine-hardening.md) · Implemented
- 2026-11-14 · [Shared AST Guard & Workspace Manifest Engine — Slice E2 Contract](scan/shared-guard-and-manifest-engine.md) · Implemented

### Shared code in reports

- 2026-12-22 · [06c · Candidates for the judge](report-shared-code-middleware/06c-judge-candidates.md) · In work
- 2026-12-22 · [14 · What a middleware function does, asked in two steps](report-shared-code-middleware/14-middleware-behavior.md) · Planned. After step 08
- 2026-12-22 · [465 · A packet site needs an operation](report-shared-code-middleware/465-packet-site-operation.md) · In work
- 2026-12-22 · [A route-group closure is no handler](report-shared-code-middleware/php-route-group-closure.md) · In work
- 2026-12-21 · [10 · Options of a call](report-shared-code-middleware/10-call-options.md) · Proposed. 10a sends no request. 10b has a paid check on the owner's word
- 2026-12-21 · [11 · Route checks: missing beside neighbours, or too weak for the route](report-shared-code-middleware/11-route-checks.md) · Proposed. One owner fork open. Paid check on the owner's word
- 2026-12-21 · [12 · Cross-site change](report-shared-code-middleware/12-cross-site-change.md) · Proposed. After 10a. Paid check on the owner's word
- 2026-12-21 · [13 · No limit on login attempts](report-shared-code-middleware/13-login-attempts.md) · Proposed. Built first after step 07. Paid check on the owner's word
- 2026-12-21 · [350 L · Logging a whole configured address](report-shared-code-middleware/350-log-configured-address.md) · Proposed. Paid check after step 07
- 2026-12-21 · [350 O · Ask who chooses the destination of an outbound request](report-shared-code-middleware/350-outbound-destination.md) · Proposed. Paid check after step 07
- 2026-12-21 · [350 H · A smaller report page](report-shared-code-middleware/350-page-size.md) · Proposed. No model request. Before the sample re-export
- 2026-12-21 · [350 M · One entry for each way to a route](report-shared-code-middleware/350-router-mount-identity.md) · Proposed. No model request
- 2026-12-21 · [363 · Each hold trigger once in a packet v2 response](report-shared-code-middleware/363-hold-triggers-once.md) · In work
- 2026-12-19 · [350 P · Count shared problems once and sequence all repairs](report-shared-code-middleware/350-repair-impact.md) · Planned after step 05
- 2026-12-19 · [350 · Six result columns and one saved answer for each check](report-shared-code-middleware/350-result-columns.md) · Planned after step 05
- 2026-12-18 · [352 · Readers accept this build's saved report only](report-shared-code-middleware/352-current-reports-only.md)
- 2026-12-17 · [07 · Registered functions on cards, routes and in the packet](report-shared-code-middleware/07-middleware-report.md)
- 2026-12-17 · [08 · Ask the decision model whether a registered function runs](report-shared-code-middleware/08-registration-question.md)
- 2026-12-16 · [00 · Measure elapsed time, memory and output size](report-shared-code-middleware/00-performance.md)
- 2026-12-16 · [01 · Show where settings in the scanned application apply](report-shared-code-middleware/01-app-wide-settings.md)
- 2026-12-16 · [02 · Record the function or method around an operation](report-shared-code-middleware/02-functions.md)
- 2026-12-16 · [03 · Shared cards, route links and totals](report-shared-code-middleware/03-shared-cards.md)
- 2026-12-16 · [04 · Save validated cards and group SARIF results](report-shared-code-middleware/04-saved-cards-and-sarif.md)
- 2026-12-16 · [05 · A compact repair packet with recorded context](report-shared-code-middleware/05-agent-packet.md)
- 2026-12-16 · [06 · Registered functions, collected without framework names](report-shared-code-middleware/06-middleware.md)
- 2026-12-16 · [09 · Missing security headers and deployment](report-shared-code-middleware/09-security-headers.md)
- 2026-12-16 · [Plan · Shared code in Code Scan results and reports](report-shared-code-middleware/README.md)
- 2026-12-16 · [Shared code in Code Scan results and reports · Detailed design](report-shared-code-middleware/design.md)
- 2026-12-16 · [What survives the trip from source to a repair packet?](report-shared-code-middleware/research-scan-data.md)

### Source remediation workflow

- 2026-12-15 · [01 — Inventory and placement](agent/source-remediation-workflow/01-inventory-and-placement.md)
- 2026-12-15 · [02 — The loop](agent/source-remediation-workflow/02-the-loop.md)
- 2026-12-15 · [03 — Team settings](agent/source-remediation-workflow/03-team-settings.md)
- 2026-12-15 · [04 — Flow page](agent/source-remediation-workflow/04-flow-page.md)
- 2026-12-15 · [05 — Automation, and comparing scans over time](agent/source-remediation-workflow/05-automation.md)
- 2026-12-15 · [Plan · Source remediation workflow and automation](agent/source-remediation-workflow/README.md) · See module record
