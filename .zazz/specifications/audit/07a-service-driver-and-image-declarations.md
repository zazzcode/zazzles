# Dependency Audit 07A service, driver and image declarations

Draft, 2026-12-05. Second review unit in the agreed
[audit improvement plan](08-remediation-facts.md#platform-follow-on-and-pr-sequence).

## 0. Capability

Report the versions the repository declares for database servers and container images, the
database driver versions recorded in its lockfiles, and documented server and runtime
compatibility for the locked drivers and audit candidates. Start with MongoDB across Node.js
JavaScript and TypeScript, Python, PHP and Symfony. Use the same service and image discovery
for all stacks, and a common driver record and comparison interface backed by per-driver data.

## 1. Required reading

- [Audit design](../../architecture/sca-design.md#repository-walk-and-project-model),
  [08A report contract](08a-run-record-and-totals.md#4-decisions) and
  [08B copy evidence](08b-installed-copies.md#4-decisions).
- [MongoDB lifecycle schedules](https://www.mongodb.com/legal/support-policy/lifecycles),
  [client compatibility tables](https://www.mongodb.com/docs/drivers/compatibility/),
  [driver upgrade guide](https://www.mongodb.com/docs/drivers/node/current/reference/upgrade/) and
  [server upgrade paths](https://www.mongodb.com/docs/mongodb-versions/).
- [PyMongo upgrade guide](https://www.mongodb.com/docs/languages/python/pymongo-driver/current/reference/upgrade/),
  [MongoDB PHP driver structure](https://www.mongodb.com/docs/languages/php/),
  [PHP extension and library compatibility](https://www.mongodb.com/docs/drivers/compatibility/?driver-language=php),
  [Composer platform configuration](https://getcomposer.org/doc/06-config.md#platform) and
  [Doctrine MongoDB bundle installation](https://www.doctrine-project.org/projects/doctrine-mongodb-bundle/en/current/installation.html).
- [Audit standards and verification](08a-run-record-and-totals.md#1-required-reading).
  Reuse the existing Node lifecycle and lockfile inventory evidence where relevant.

## 2. Invariants

1. Read declarations statically. Record file, line, environment, and whether the version is
   literal, a repository default, or unresolved. Keep local, CI and deployment evidence distinct.
2. Keep driver age, deprecation, known vulnerabilities, vendor support, and driver/server
   compatibility as independent facts. Absence of a compatibility row yields unknown.
3. Treat every result as evidence about declarations and locked dependencies. Confirmed runtime
   and deployment behavior, connection selection and application compatibility need their own
   evidence. Keep secrets out of findings and saved inputs.
4. Use dated, versioned tables and deterministic code. Keep platform counts and gating separate
   from dependency advisory totals. Preserve replay evidence.

## 3. Scope and review shape

Add declaration readers, compatibility rules and embedded data under `audit/internal/platform/`.
Integrate through `audit/cli/` and `audit/internal/{model,report}/`, using fictional fixtures
under `audit/testdata/platform/`. Document supported declarations and statuses under
`docs/audit/` and `.zazz/architecture/sca-design.md`. This slice delivers the MongoDB
compatibility adapters in the matrix below. Base OS and OS package advisories are covered by 07B.
Server probing, shell execution and image pulls are outside this slice.

Use the pinned Go TOML decoder only for bounded static Python lockfile inventory. This keeps
Python parsing aligned with actual TOML field and string semantics across the supported formats.

## 4. Decisions

- **Discovery.** Read Compose image declarations, Dockerfile `FROM` stages, GitHub Actions job
  and service containers, and static image references in supported CI and package-script Docker
  commands. Recognize literal `docker run` commands in CI steps, including Travis. Parse
  supported syntax as text. Variables and complex shell constructs that cannot be resolved
  from declared defaults carry reasons. Preserve each declaration separately. Image discovery
  runs even with no recognized language manifest, and scans mixed-language repositories once
  before associating declarations to project and environment evidence.
- **Driver evidence.** Read known driver package names from locked inputs independently of
  the advisory results. Reuse the Node/npm and pnpm inventories. Read the Python lock or exact
  pin evidence and extend Composer lockfile reading to include only the relevant package and
  platform constraints. These paths still work when the advisory scanner is unavailable.
  Use available package evidence for age and deprecation.
  Report unsupported or end-of-life status only with vendor lifecycle evidence for that driver.
  Older releases with no support policy entry have unknown support. Compare locked and
  proposed versions with the declared server and the relevant Node.js, Python or PHP
  runtime using separate compatibility results. Preserve documented full support, partial
  support, incompatibility and unknown, including untested table entries as unknown.
  A same-product declaration is a possible association unless configuration ties it to
  the audited project. Describe the basis in the report.
- **Versions and upgrade paths.** Start with sourced MongoDB server release lines and driver
  compatibility, including mid-major changes. Record which release is declared, its lifecycle
  and date checked, and which applicable table row supports or excludes a proposed pair. Where
  vendor documentation supports an upgrade sequence, show dated intermediate server and
  driver constraints. Leave choices and application tests to the remediation workflow.
- **Image interface.** Emit image declarations with a stable identity based on source location
  and context, normalized image reference and any declared tag, digest and platform. Keep
  build, final, and service roles. Distinguish external image references from stage aliases and
  `scratch`. Mark mutable tags and unresolved references explicitly. This inventory is 07B's
  input, with no dependency on image advisory data.

### Driver coverage

| Stack | Required evidence and interpretation |
| --- | --- |
| Node.js JavaScript and TypeScript | Read npm and pnpm locks for direct and transitive `mongodb`. Use the locked package, the declared Node.js runtime and the MongoDB Node.js driver table. Use one adapter for JavaScript and TypeScript, regardless of source extension. |
| Python | Read `pymongo` from `uv.lock`, `poetry.lock`, `Pipfile.lock`, `pdm.lock`, `pylock.toml`, or validated exact-pinned requirements. Preserve versions, scope and marker evidence when available. Compare against the PyMongo server and Python runtime tables. An unpinned requirement gives an unknown locked version. Preserve a valid declared range only when a bounded parser can extract it. |
| PHP | Get `mongodb/mongodb` from `composer.lock` and capture the library's PHP and `ext-mongodb` constraints. Report library and native extension versions separately, using the standalone evidence input below for concrete extension versions. |
| Symfony | Reuse the PHP driver adapter. Identify `doctrine/mongodb-odm` and `doctrine/mongodb-odm-bundle` as wrappers. Read static connection declarations in `config/packages/doctrine_mongodb.yaml` or `.yml` and their supported environment-specific counterparts. Associate a literal MongoDB hostname with a uniquely matching Compose service in the same project and environment. Keep only the derived service association. Leave unresolved placeholders or ambiguous matches unknown. |

Preserve distinct driver evidence by project, ecosystem, database product, package, version,
input, scope and marker context where known. Use repository-relative evidence references. In a
mixed repository, keep a project's candidate and compatibility rows separate from other projects
sharing the database product. Use explicit coverage reasons for unlisted driver families and
unsupported or unresolved inputs.

### PHP runtime and extension evidence

An optional repeatable `--php-runtime-evidence <file>` on `audit run` accepts a bounded JSON
record identifying the repository-relative PHP project and the target environment. It can carry
an exact PHP runtime version and an exact `ext-mongodb` version. Label these as caller-supplied
facts for that project and environment. Reject malformed versions, unknown project selectors and
conflicting records. Save the hash and validated projection for offline replay. The input works
in 07A independently of image reports.

The locked Composer library version and its PHP and extension requirements are lock evidence.
Composer platform overrides are declared solver inputs. A matching runtime record supplies a
concrete version for vendor-table and requirement checks. With no matching exact extension
version, emit unknown for extension compatibility and retain any separately provable library,
server or runtime result. A wrapper row never supplies a native extension version. A supplied
version can identify a native driver even when the project has no locked MongoDB library.

## 5. Implementation rules

Apply [08A §5](08a-run-record-and-totals.md#5-implementation-rules). Store only evidence needed
to replay results. Record the digest and verification date of the dated tables with each run.
Use bounded regular-file reads and project-relative resolution for discovered declarations.
Persist an allowlisted projection of Docker, Compose and Symfony evidence, omitting secrets and
source snippets from files and diagnostics. Choose supported vendor editions and a staleness
policy before greenlight.

## 6. Acceptance criteria

| ID | Passing behavior | Verification |
| --- | --- | --- |
| AC-1 | A fixture declares different MongoDB versions for CI and local Compose. Both retain provenance. A helper uses a floating tag and is reported as unresolved. A current documented line is the supported control. | `TestServiceDeclarations` |
| AC-2 | An old locked driver is observed even without a package advisory. A candidate whose compatibility table excludes the declared CI server is explicitly marked incompatible for that pair. Unknown driver lifecycle stays unknown and a covered positive pair stays distinct from application compatibility. | `TestDriverCompatibility` |
| AC-3 | Multi-stage Dockerfiles and CI service images retain stage roles, literal platform data, tags and digests. Stage aliases, scratch, and an unresolved base are identified. | `TestImageDeclarations` |
| AC-4 | Replay with captured evidence reproduces the platform rows and matching report and summary counts. Dependency finding totals and exit status match the same audit with platform inputs absent. | `TestPlatformDeclarationReplay` |
| AC-5 | JavaScript/npm, TypeScript/pnpm, Python, PHP and Symfony fixtures each surface clean locked drivers even when the advisory scanner is unavailable. Each supported Python lock format and exact pinned requirements retains available versions and scope. Marker alternatives are kept separate and unpinned requirements retain an unknown locked version. Verify a documented compatible or incompatible pair for each runtime family. | `TestDriverCoverageByStack` |
| AC-6 | A mixed repository preserves each project's driver and candidate evidence and each source declaration of a shared image. Running the CLI on a container-only repository with no package tool installed still inventories images. Source escapes and symlinks cannot add declarations. A Symfony fixture resolves a same-project Compose service and leaves a placeholder unresolved. Connection secrets stay out of stderr and the published bundle, including replay evidence. | `TestMixedPlatformCoverage` |
| AC-7 | A Composer platform override and a Symfony wrapper alone leave the native extension version unknown. Standalone supplied compatible and incompatible extension versions yield the corresponding vendor-table or requirement result only in their target environment. Replay recovers the same result without the evidence file. | `TestPHPExtensionEvidence` |

## 7. Test strategy

Begin with fictional repositories and pinned vendor table rows. Include the pilot's important
shape, a CI image declared in a `run:` step, a transitive driver and a proposed newer driver that
cannot support that CI server. Use table-driven fixtures for Python's lock formats and exact
requirements. Pair a Composer library constraint with a caller-supplied native extension version
and a Symfony configuration case with literal and environment-variable service references.
Include per-stack and mixed-repository image declarations. Check explicit provenance for each
result. No test contacts a server.

## 8. TDD and execution sequence

Start with `TestServiceDeclarations`, define a `Declaration` record with source location and
environment, and implement bounded discovery. Add clean-driver inventory adapters and lifecycle
and compatibility tests. Integrate PHP runtime evidence, image declarations, raw replay and
report rendering.

## 9. Definition of done

Named acceptance checks and [08A verification](08a-run-record-and-totals.md#9-definition-of-done)
pass. The PR includes the static declaration example and the documented driver/server mismatch.

## 10. Open questions

Use the official MongoDB Server lifecycle table for the recognized release lines and its
documented compatibility matrices. Unknown editions and unverified pairs retain unknown status.
Show old locked releases in the report when publication evidence is at least 365 days old.
Use source-backed lifecycle and publisher statuses independently of this age signal.

## 11. Run log protocol

Use the `07A` section of the shared [run log](08a-run-record-and-totals.md#11-run-log-protocol).

## 12. Agent implementation prompt

> After the 07A scope is agreed and implementation is authorized, work in `audit-improvments`
> and follow the approved branch plan. Start with the declared-server fixture, verify the vendor
> rows, then prove static image discovery and replay. Record this slice's evidence in the shared log.

## 13. Implementation and review change log

- 2026-12-05. Independent spec review clarified clean-driver inventory, PHP extension evidence,
  and CLI acceptance across the agreed language and framework coverage.
- 2026-12-05. Independent implementation review confirmed safe Composer references, bounded
  lockfile identity checks, heredoc filtering and sanitized Python marker evidence. Runtime
  findings label declared repository defaults separately from caller-supplied versions.
