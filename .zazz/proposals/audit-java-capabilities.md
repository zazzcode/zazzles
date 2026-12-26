# Dependency Audit for Java: every capability, and how the Go code calls the tools

[Proposal](audit-java.md) · [Results of step 0](../evaluation/audit-java-step-0.md) · [Research and learnings](../learnings/audit-java/README.md)

**Draft for the owner · 2026-12-25 · Dependency Audit.** This page belongs to the
[proposal](audit-java.md) and is not approved or built. It holds the two parts that a specification works from: the
table of capabilities and the places in the code.

## Every capability: tool or our own code

**Tool** = an existing tool or Google library does the work. **Shared** = Audit code that needs no Java knowledge,
sometimes after a list is opened. **Ours** = new Go code with Java knowledge. Lines are rough, without tests.

| Capability | Maven | Gradle | Where it comes from | Ours, about | Step |
|---|---|---|---|---|---|
| Discovery, `--ecosystems`, modules as members | Yes | Projects only | Ours: read `<modules>`; Gradle members come from the inventory | 250 | 2, 4 |
| `--member` | Yes | With input C | Shared. Ours: selection reads the graph before the audit runs, so a Maven project is resolved first | 80 | 3 |
| Detection, production and development scope | Yes | Yes | Tool: OSV-Scanner. Ours: write the inventory, read the result, scope from the graph | 500 | 2, 4 |
| Resolved versions | Resolved in Audit, or exact with input C | Exact with input B or C | Tool: Google's resolver, the CycloneDX plugins. Ours: registry client and glue, saved documents, the two readers | 1,000 | 2, 4 |
| Coverage statuses and limits | Yes | Yes | Shared, after the status and lockfile-name lists are opened and the inventory reference exists | 250 | 1 |
| Advisory detail: OSV, NVD, KEV, EPSS | Yes | Yes | Shared. Ours: Maven fix ranges. NVD cannot match a Maven package by name, so it adds scores by CVE only | 120 | 2 |
| Fix target, last affected version | Yes | Yes | Tool: `deps.dev/util/semver` for the order. Ours: the policy around it | 150 | 2 |
| Copies, paths, `remediation.json`, `query copy` and `why` | Yes | With input C | Shared, after its Node-only gates are opened | 250 | 3 |
| `evidence.json`, `audit compare` | Yes | Yes | Shared, after its gates. Ours: the consistency check compares each version with its declared range and must skip Maven's soft versions | 250 | 3 |
| Candidates and trials | Yes | Targets and move kinds | Ours: the candidate source, the trial evaluator on Google's resolver, the four moves | 1,800 | 5, 7 |
| Consolidated plan, edit targets | Yes | Move kinds only | Ours: the plan from trials, the edit target in the record | 900 | 6 |
| Overrides | Managed versions | Constraints, named only | Ours: read the managed table and where each entry comes from | 300 | 5 |
| Digest rows, `dependencies.jsonl` | Yes | Yes, without forecast | Shared, after the gate. Ours: the placement rule and the edit steps | 400 | 6 |
| Release age, young dependencies | Yes | Yes | Shared, after six Node-only gates. Ours: the publish date, and the check on a trial graph. Maven and Gradle have no project setting for it | 250 | 6 |
| Package freshness | Dates and newer releases | The same | Shared. Ours: the registry answers. Maven has no deprecation mark; relocation stands in | 150 | 8 |
| Support dates of direct dependencies | Yes | Yes | Shared. Data: the snapshot has 57 products and none from Maven. Spring Boot, Spring Framework and Tomcat have public schedules | Data | 8 |
| Publishers' own advisories | Yes | Yes | Shared. Ours: the repository address from the POM's `scm` element | 60 | 8 |
| Abandoned packages | As relocation | As relocation | See package freshness | in 8 | 8 |
| Runtime lifecycle rows, target and fallback | Yes | Yes | Ours: where the Java level is declared, and a schedule. [Open question](audit-java.md#open-questions-for-the-owner) on which schedule | 400 | 8 |
| Which Java a candidate release needs | A stated limit, then exact | The same | A POM does not state it. The class files do. Step 9 reads them from the archive | in 9 | 9 |
| Database and image declarations, OS findings | Yes | Yes | Shared as it stands | 0 | — |
| MongoDB driver compatibility | Yes | Yes | Data: the Java driver's compatibility table | Data | 8 |
| Usage scan | Yes | Yes | Ours: `import` lines of Java and Kotlin files, and which Java packages a JAR holds, read from its file list | 500 | 9 |
| Vendored copies, `--inspect-artifacts` | Shaded and fat JARs | The same | Ours: list archives. Shares the archive reader of input D | 400 | 9 |
| Archive input (JAR, WAR, EAR) | Yes | Yes | Ours: list the archive and name each JAR, by its metadata or by its hash at deps.dev. Tool: OSV-Scanner on the inventory | in 9 | 9 |
| Lock drift | Not applicable: no lockfile | Lockfile against input C | Ours, small | 80 | 4 |
| Lockfile generation prompt | Not applicable | Hint only | Writing a Gradle lockfile runs the build | 0 | — |
| Python projection, pins that must move | Not applicable | Not applicable | Python only | 0 | — |
| SBOM | Yes | Yes | Shared. Ours: the name check rejects `:` today | 40 | 2 |
| Replay, ingest, `enrich`, `query`, `--fail-on`, SARIF, HTML, `summary.md` | Yes | Yes | Shared, after closed lists are opened | 150 | 1, 2 |
| `audit tools` | Yes | Yes | Ours: one line | 20 | 2 |
| Agent intake | Yes | Yes | Ours: recognise the Java inputs. Closed lists in the Agent, and its rule for the lockfile digest | 250 | 10 |

In total about 8,600 lines of our own Go, without tests. The recommendations are the largest part, about 3,600
lines. For comparison, the recommendation code of the existing ecosystems is more than 10,000 lines, and it is not
replaced.
What we do **not** write: a Maven model, a Maven resolver, a version order, an advisory matcher, an inventory
writer for builds.

## How the Go code calls the tools

### OSV-Scanner

One command for every input, on a private copy in a scratch directory outside the target:

```text
osv-scanner scan source --lockfile <scratch>/bom.cdx.json --format json --all-packages --no-resolve
```

The environment is the isolated one of today's Python lockfile run: `HOME` and the cache directories point at the
scratch directory. The invocation is new code. Today's function writes one named lockfile and adds `--no-resolve`
itself, and its callers treat every OSV-Scanner project that is not Yarn as Python. A project's `osv-scanner.toml`
is copied beside the input and gets a limit, as for Yarn.

### Google's libraries

```go
import (
    "deps.dev/util/maven"         // Project, MergeParent, MergeProfiles, Interpolate, ProcessDependencies
    "deps.dev/util/resolve"       // Client, Graph, VersionKey
    resolver "deps.dev/util/resolve/maven"
    "deps.dev/util/semver"        // semver.Maven: order and ranges
)
```

Audit implements the four questions of `resolve.Client` (does this version exist, which versions exist, what does
it require, which versions match) over its own HTTP client. That client reads Maven Central only, through Audit's
shared cache, and saves every document it read. A replay answers the same four questions from the saved documents.
The repositories a `pom.xml` names are counted in a limit and never contacted.

The glue does six things that step 0 showed are needed, and that OSV-Scanner's own glue does not do:

1. It gives the modules of the build to the client, so that a module finds its sibling and its parent.
2. It activates the profiles of each parent POM before the child inherits, with the Java version the project
   declares.
3. It replaces a requirement on a relocated package by one on its new coordinates.
4. It keeps a package that Maven Central does not hold in the graph, without dependencies, and names it. Only the
   answer "not found" counts; a timeout fails the run.
5. It computes each package's scope from the graph by Maven's rule.
6. It counts a profile condition that the library cannot read, and goes on.

### The deps.dev API

Two plain HTTPS requests, with no gRPC: the releases of a package with their dates, and the package for the SHA-1 of
a JAR file. Both go through the shared cache and are saved with the run.

### Packages

| Path | New or changed | What it does |
|---|---|---|
| `audit/internal/run/detect.go` | Changed | Java build files make a `maven` or `gradle` project. A `target/` directory beside a `pom.xml` is skipped |
| `audit/internal/run/java.go` | New | The snapshot, the tool check and the invocation |
| `audit/internal/parse/maven/` | New | The registry client, the resolution, and the graph. Wraps Google's libraries |
| `audit/internal/parse/gradle/` | New | Reads `gradle.lockfile`: coordinate, version, configurations |
| `audit/internal/parse/cyclonedx/` | New | Reads a CycloneDX JSON inventory into a graph, and writes the file for OSV-Scanner |
| `audit/internal/parse/osvscanner/maven.go` | New | Reads the Maven records of the output. The readers today accept PyPI and npm only, and one result per file |
| `audit/internal/model/` | Changed | The ecosystems, the Maven version policy, the evidence level of a project |
| `audit/cli/java.go` | New | `runJava`, the flags, replay |
| `audit/cli/run.go`, `manifest.go`, `ingest.go` | Changed | The dispatch by ecosystem, the saved passes and their validation |
| `audit/cli/copy_evidence.go`, `query_copies.go`, `member_selection.go`, `compare.go`, `compare_capture.go`, `internal/evidence/`, `internal/compare/` | Changed | The places that admit only Node today, for copies, evidence and comparison. 32 files test for a Node ecosystem; the specification of each step lists its own |
| `audit/cli/digest_output.go`, `recommendation_release_age.go`, `internal/digest/`, `internal/report/release_age.go` | Changed | The same for digest rows and release age |
| `audit/internal/facts/` | Changed and new | The trial evaluator for Maven, and the edit target in the recommendation record |
| `audit/internal/freshness/` | Changed | The Maven candidate source: releases, requirements, dates |
| `audit/internal/enrich/osv.go`, `aliases.go`, `fix.go` | Changed | Maven fix ranges. Today a version that is not three numbers loses its fix |
| `audit/internal/sbom/cyclonedx.go` | Changed | Names with `:`, and the inventory of each input |
| `audit/internal/report/`, `digest/` | Changed | Labels, the evidence level, the notes. No new layout |
| `audit/internal/lifecycle/`, `support/`, `publisher/`, `platform/`, `usage/` | Changed | Steps 8 and 9 |
| `audit/schema/`, `docs/audit/schema/` | Changed | The new values |
| `agent/internal/intake/` | New and changed | `source_java.go`, and the closed lists, among them `recommendations.go`, `coverage.go`, `source_diagnostic.go` and `inventory.go`. The inventory skips a file that it does not list without a word, so a `pom.xml` beside a Node project passes unseen today. The specification of step 10 lists them all, with the lockfile digest rule |
| `docs/audit/` | Changed | Java in how it works, the rules, tool setup and network activity |

### What is saved in the run

Two things do not fit how a run is saved today, and both need a schema change.

- **The lockfile.** A saved project must name a lockfile of the target, with a fixed file name, and copies, digest,
  usage and support dates read it. A Maven project has none, and an inventory from a build is not committed. So a
  project gets a separate **inventory** reference: its source (`resolved`, `lockfile`, `build`, `archive`), its level
  and its digest. `Lockfile` stays for `gradle.lockfile`. The Agent expects the digest of a committed lockfile; its
  rule for a Java project is part of step 10.
- **The registry documents.** A replay loads only the files that `raw/run.json` declares, and the Agent copies only
  declared files. So the documents are one declared, compressed archive per project, closed after the last trial, as
  `raw/remediation-inputs.json.gz` is today. The sizes measured, 2.0 to 7.0 MB before compression, are far below the
  limits.

### Wrong defaults to remove first

At least nine places take an unknown ecosystem for npm, or for Python, and give an answer instead of an error: the version
policy, the range matcher of `audit compare`, the advisory lookup of candidates, the registry key, the name rules of
publisher advisories and others. One counts an unknown ecosystem as covered. Step 1 makes each of them fail for an
ecosystem it does not know. Without it, Java would get wrong answers that look right.

### What a failed resolution looks like

A package that Maven Central does not hold is an error on its node in the graph. The project is then `failed` with
its records kept, as Python, PHP and Yarn projects are today, and the reason names the packages. Audit has no status
for "incomplete". `--offline` keeps its meaning: it concerns advisory detail. Input A needs Maven Central or the
shared cache, as the detectors need their registries today.

