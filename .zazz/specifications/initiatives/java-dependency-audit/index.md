# Java dependency support

[Specification history](../../index.md#java-dependency-support) · Audit · First plan 2026-12-25

First establish the Maven inventory and reporting in Audit 37. Audit 38 uses that evidence to plan dependency changes. The original phase plans own their sequences and checks.

**Plans** · [Audit 37 · Dependency Audit for Java · Implementation plan](../../audit/37-java/README.md) (2026-12-25) · [Audit 38 · Dependency Audit for Java · Recommendations and the way to parity · Implementation plan](../../audit/38-java-remediation/README.md) (2026-12-25)

See the [proposal](../../../proposals/audit-java.md) and [step 0 results](../../../evaluation/audit-java-step-0.md) for the decisions behind the plans.

## Paused on 2026-12-28

**The owner paused this initiative on 2026-12-28. Release 1.0.0 ships no Java support.** Nothing here is assigned.
This section says where the work stands and where to start again. A session that resumes reads it first, and then
checks each state against `stage`, because it is a record of one day.

### What is on `stage`

| Part | State | Where |
|---|---|---|
| A Maven project is audited: its packages, scopes, paths, advisories and a fix target for each | Built and merged | [37a to 37e](../../audit/37-java/README.md) |
| A Gradle or Maven project is audited from an inventory that its build wrote | Built and merged | [37f](../../audit/37-java/37f-supplied-inventory.md) |
| The age of a Java fix target | Built and merged ([#759](https://github.com/zazzcode/zazzles/pull/759)) | [37g](../../audit/37-java/37g-maven-fix-target-age.md) |
| The Java line of a project and what OpenJDK does with it. The vendor of the build is reported as not read | Slice 1 of three built and merged ([#803](https://github.com/zazzcode/zazzles/pull/803)) | [37h](../../audit/37-java/37h-java-runtime-support.md) |
| The Agent's `coverage` reads a Maven run and holds the planning | Built and merged ([#719](https://github.com/zazzcode/zazzles/pull/719)) | [38f](../../audit/38-java-remediation/38f-agent-reads-maven.md) |
| The user guide for Java | Merged, one page | [`docs/audit/java.md`](../../../../docs/audit/java.md) |

A check of 2026-12-27 on `stage` gave a complete report for three Java samples. It has no tracked record. The numbers
equal those of the [step 0 results](../../../evaluation/audit-java-step-0.md), which name each sample's commit. Each
report says that no step-by-step plan exists for Maven.

| Sample | Advisories | Vulnerable package versions |
|---|---:|---:|
| verademo | 162 | 33 |
| BenchmarkJava | 48 | 15 |
| WebGoat | 38 | 3 |

### What is not built

| Part | State | Where to start |
|---|---|---|
| The vendor of a project's Java build, and the image's own record from its registry | Specified, not built | 37h, slices 2 and 3. The request to a registry is off by default, and only the option `--image-records` turns it on |
| Upgrade steps for a Maven project: copies, trials, release facts, rows that change a value, the plan | Specified in part, not built | [Audit 38](../../audit/38-java-remediation/README.md), with the [draft plan of 2026-12-26](../../audit/38-java-remediation/planner-implementation-plan.md), whose first section says what holds |
| The search for the upgrade steps of a Maven project | A prototype outside the repository, not tracked: `<container>/_test-findings/audit-38-prototype/38-proto/`. The plan of the verademo mockup and the measured rules come from it | The Java proposal, [what exists and what it has shown](../../../proposals/audit-java-remediation-plan.md#what-exists-and-what-it-has-shown). **It exists on one machine.** Whether to keep it on a branch is open with the owner |
| The remediation plan and its page for a Java project | Not built, on purpose | The [planner series](../audit-remediation-planner/index.md) builds them for the other ecosystems. [What the plan must hold for Java](../audit-remediation-planner/java-requirements.md) says how a Java plan joins |
| The Agent's texts for Java | [Drafts](../../audit/38-java-remediation/agent-java-texts-draft.md), not approved | They need the owner's approval before any of them is installed |
| A Gradle project without an inventory from its build | Not specified | The [proposal](../../../proposals/audit-java.md) |
| User pages for Java as a set: an entry page, a guide, the rules of Maven and of Gradle, a record of the decisions | A draft outside the repository, not tracked and not checked against `stage`: `<container>/_test-findings/audit-java-paused-2026-12-28/java-entry-page/`, with the session's handoffs and run log beside it | Write them from the merged specifications when the work resumes. The draft is a help, not a source |

### Open issues and pull requests

| Number | What it is |
|---|---|
| [#827](https://github.com/zazzcode/zazzles/issues/827) | Work out a Maven project's Java level for each Java version, so that JDK profiles do not leave it open |
| [#828](https://github.com/zazzcode/zazzles/issues/828) | A setup step with several versions on separate lines merges them into one text |
| [#830](https://github.com/zazzcode/zazzles/issues/830) | A measured release does not end the Agent's state `unverified` for a project without a baseline. A design question for the owner |
| [#845](https://github.com/zazzcode/zazzles/issues/845) | "The target is the lowest release that clears the other advisories" can be untrue for a CVE with two records |
| [#704](https://github.com/zazzcode/zazzles/pull/704) | A draft pull request with the plan and specifications of Audit 38. Which of its pages hold beside those on `stage` is open |

### Open with the owner

- **What release 1.0.0 does with the Java code that is on `stage`.** Audit runs for a Maven project today, and the
  guides say so. The release can keep it and call it a preview, hide it, or leave it out. Not decided.
- The default size above which a migration is reported and not prepared.
- Criterion 5 of the [owner's decisions](../../agent/owner-decisions.md) asks for passes with Gradle, but Audit makes
  no plan for Gradle, and a draft text of the Agent holds a Gradle project. Which gives way is open
  ([open questions](../../audit/38-java-remediation/open-questions.md)). It decides when that specification can be
  called complete, also for the other ecosystems.
- Whether the prototype of the Maven search is kept on a branch.
- Issue #830.

### Where to start again

1. Read this section, then [37h](../../audit/37-java/37h-java-runtime-support.md) and the first section of the
   [draft plan](../../audit/38-java-remediation/planner-implementation-plan.md).
2. Run Audit on the three samples from the current `stage` and compare the totals above. A difference is the first
   thing to explain. Advisory data changes, so it can come from the sources and not from the code.
3. Build slice 2 of 37h, then slice 3. Take issues #827 and #828 with them, because they change the same reader.
4. Then the upgrade steps of a Maven project. By then the planner series has a record for a plan: write the Java
   search so that it gives rows of that record, and not a record of its own.

## Documents by date

| First recorded | Document |
| --- | --- |
| 2026-12-26 | [Audit 37g — The age of a Java fix target](../../audit/37-java/37g-maven-fix-target-age.md) · Merged ([#759](https://github.com/zazzcode/zazzles/pull/759)) |
| 2026-12-26 | [Audit 37h — The support state of a project's Java](../../audit/37-java/37h-java-runtime-support.md) |
| 2026-12-26 | [Drafts of the Agent's Java texts](../../audit/38-java-remediation/agent-java-texts-draft.md) · Draft, not approved |
| 2026-12-26 | [Open questions of the Java upgrade planner](../../audit/38-java-remediation/open-questions.md) · Draft |
| 2026-12-26 | [Plan · Java upgrade planner](../../audit/38-java-remediation/planner-implementation-plan.md) · Draft record, not approved |
| 2026-12-25 | [Audit 37a — One ecosystem table, and honest answers for an unknown ecosystem](../../audit/37-java/37a-ecosystem-table.md) |
| 2026-12-25 | [Audit 37b — Resolve a `pom.xml` to a graph, as Maven does](../../audit/37-java/37b-maven-resolver.md) |
| 2026-12-25 | [Audit 37c — A saved run can name an inventory that Audit wrote](../../audit/37-java/37c-saved-inventory.md) |
| 2026-12-25 | [Audit 37d — `audit run` audits a Maven project](../../audit/37-java/37d-maven-findings.md) |
| 2026-12-25 | [Audit 37e — Reports and guides say what Audit does for Maven, and what it does not yet](../../audit/37-java/37e-maven-presentation.md) |
| 2026-12-25 | [Audit 37f — Audit a JVM project from an inventory that its own build wrote](../../audit/37-java/37f-supplied-inventory.md) |
| 2026-12-25 | [Audit 38a — A Maven project has copies, from its inventory](../../audit/38-java-remediation/38a-maven-copies.md) |
| 2026-12-25 | [Audit 38b — Where a version is written, and the project after a change](../../audit/38-java-remediation/38b-maven-trials.md) |
| 2026-12-25 | [Audit 38c — Facts about the releases of a Maven package](../../audit/38-java-remediation/38c-maven-release-facts.md) |
| 2026-12-25 | [Audit 38d — A plan row can be a change of a value in a manifest](../../audit/38-java-remediation/38d-manifest-change-rows.md) |
| 2026-12-25 | [Audit 38e — `audit run --remediation-facts` plans the changes of a Maven project](../../audit/38-java-remediation/38e-maven-plan.md) |
| 2026-12-25 | [Audit 38f — The Agent's `coverage` reads a Maven run](../../audit/38-java-remediation/38f-agent-reads-maven.md) |
