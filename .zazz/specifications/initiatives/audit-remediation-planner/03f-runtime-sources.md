# Audit remediation planner 03f — Where Audit looks for the runtime version

**Worktree / branch:** `audit-remediation-planner` · six branches, see [the slices](#the-slices) · **Base:** the branch before
each in the [implementation plan](implementation-plan.md)
**Feature:** [Audit remediation planner](index.md) · **Integration branch:** `stage`, merged by a person
**Drafted:** 2026-12-29 (model: Claude Opus 5.6) · **State:** 03f-0 is [built](#built-on-2026-12-29), and repaired after
one review. 03f-1 is [built](#built-03f-1-on-2026-12-29), repaired after its [first](#repaired-after-the-first-review) and its [second review](#repaired-after-the-second-review),
changed after its [third](#changed-after-the-third-review-one-question-about-images), and waits for the owner's word on
[one test and 26 saved files](#existing-tests-and-saved-outputs). 03f-4 is [built](#built-03f-4-on-2026-12-29), [repaired](#repaired-after-the-review-of-03f-4) after its first review, and waits for the
owner's word on the tests and files that its [first list](#existing-tests-and-saved-outputs) did not have. 03f-6 is [built](#built-03f-6-one-target) on the branch of 03f-4, not
reviewed, and waits for the same word. 03f-2 and 03f-5 are [built](#built-03f-2-on-2027-01-01) [together](#built-03f-5-on-2027-01-01), not reviewed and not yet seen by the
owner. 03f-3 is [built](#built-03f-3-on-2027-01-01), not reviewed, and waits for a word on [five tests](#existing-tests-and-saved-outputs) that its list did not have
**Belongs to:** the [improvements of Audit's data](implementation-plan.md#the-data-that-the-page-is-missing), after fact 5 of
[03d](03d-audit-data.md)

[Capability](#capability) · [Cause](#why-the-plan-says-not-known-today) · [The order](#the-order) · [Images](#which-image-belongs-to-a-project) ·
[Line or release](#a-line-and-an-exact-release) · [Saved data](#what-is-saved) · [Measured](#what-changes-measured) ·
[Two repairs](#what-a-release-needs-two-repairs) ·
[A runtime near its end](#a-runtime-near-its-end-of-life) · [Tests](#existing-tests-and-saved-outputs) · [Text of the guide](#the-text-of-the-user-guide) · [Slices](#the-slices) · [For the owner](#decisions-for-the-owner)

## Capability

Audit finds the Node, PHP or Python version of a project in a fixed order of places. The first place that states a usable version
wins. The result names the file. Every other place that names another version is listed beside it and changes nothing.

The owner, 2026-12-29: "we can look at the Dockerfile or image"; "there should be a hierarchy of where to look to determine
the runtime version, and we document the search hierarchy"; "and for each language it might be different".

| In | Not in |
|---|---|
| The order for Node, PHP and Python, one function for all | Java code. Its order is [written down for later](#the-order) |
| The runtime that recommendations, plan and page use | The rows of `findings.runtimes`. They stay apart as today. Only a setup step [without a version](#what-was-not-read) has a new row |
| Files that Audit reads today already | A new kind of file, a registry, a model, anything run from the target |

## Why the plan says "not known" today

Audit reads the image and does not use it. In capital the row for `frontend` is in the saved run: `frontend/dockerfile`,
`node:18.5.0-slim`, exact, the stage that runs. The lower-case name is no problem: `discover.go` compares names in lower case.
But `nodeBaseline` in `audit/cli/recommendation_runtime.go` reads only what `readNodeTarget` saved: exact pins and `engines.node`.
`phpBaseline` reads only the two Composer files, `pythonBaseline` only `.python-version`, the lock and `requires-python`.

**DVWA is another case.** Its only image is `php:8-apache`. That names no PHP line, because 8.1 and 8.5 are both "8". Its
`composer.json` has no `require.php`, its Compose file names an image of its own, and no workflow names PHP. The version stays not
known, and that is the right answer. A person can [measure it](#decisions-for-the-owner).

**Reasons of the old rule.** "Container files and CI do not change the binding" came with evaluator 10. Images were named beside
the floor "so a planner sees the difference". What stands behind it still holds, and this order keeps it:

| Reason | Where it is from | Kept by |
|---|---|---|
| A floor, a pin, an image and a CI version are different facts | [19](../../audit/19-runtime-lifecycle.md) | The result has one source and its kind. The rows stay apart |
| Never pick the newest declaration | 19 | The place decides, never the number |
| Never read a PHP minor from `php:8`, or a line from an Ubuntu image | 19 | Such an image states nothing |
| A measured release does not become the current one | [19e](../../audit/19e-php-visibility.md) | It does since 03f-3, by [decision 2](#decisions-for-the-owner). The reason of 19e is that a floor must never read as the running release. It never does |

## The order

| Place | What it proves | Why it stands there |
|---|---|---|
| 1. A measured release | What ran when somebody looked | A fact about the running system, given on purpose. Before [03f-3](#built-03f-3-on-2027-01-01) it was asked last |
| 2. A pin of the project | What the project says that it uses | One file, made for this question. It cannot belong to another application |
| 3. The images | What the application runs on, or is built with, in this repository | Real, but a repository can have several. So [all of them](#which-image-belongs-to-a-project) have to agree |
| 4. CI | What the tests run on | Can be there for a tool only |
| 5. A floor | The lowest version that the project promises to support | It says what is allowed and not what is used. So it is last |

**Files that are ahead of what runs.** When a pin, an image or CI states a newer version than the measured one, that version is merged
and not deployed yet. This is the normal state between a merge and the next deployment. So it comes before the measured release, and Audit
does not plan the same upgrade again, or one to an older line. A floor counts here too: a project that allows only newer versions does not
go back to the old one. When the measured release is the newer one, or the same, it counts.

**Known limit:** the first place that states a version wins, and a later one changes nothing. So an image that names a newer line sets no
lower limit for the target, and an image that still names the old line does not bring the upgrade back. The page lists both. Two
repairs were tried in review and dropped, because each broke other projects. [issue #1125](https://github.com/zazzcode/zazzles/issues/1125) says what a solution has to separate.

**Why a pin stands above an image:** it does today, and an image can be for another purpose. When the two name different lines, both
are shown, so a wrong pin is seen.

**Why a measured release did not stand first at once:** the Agent reads the floor and the measured release apart. Its state
`floor_only`, "raise the stale floor only", lives from that. To put it first changes the Agent too, so it is a slice of its own, 03f-3.

The order for each language is one table of data in `audit/internal/lifecycle/stated.go`: runtime, place, source name, and whether
parent directories count.

| Place | Node | PHP | Python | Java, later |
|---|---|---|---|---|
| 1 | `--runtime-evidence` | the same, and `--php-runtime-evidence` | `--runtime-evidence` | `--runtime-evidence` |
| 2 | `.node-version` and `.nvmrc`, here, then above | `config.platform.php`, else `platform-overrides` of the lock; then `.php-version`, here, then above | `.python-version`, here, then above; the Python that `Pipfile.lock` names | Gradle toolchain; `.java-version`, `.sdkmanrc`, `.tool-versions` |
| 3 | image `node` | image `php` | image `python` | [images of 37h](../../audit/37-java/37h-java-runtime-support.md) |
| 4 | `actions/setup-node` | `setup-php` | `actions/setup-python` | `actions/setup-java`, Azure Pipelines |
| 5 | `engines.node`, here, then above | `require.php` | `requires-python` | the compiler level: "a floor", as 37h says |

**Why the languages differ in place 2:** Composer obeys `config.platform.php` when it picks a release, so it comes before a file that
only a version manager reads. No package manager obeys `.nvmrc` or `.python-version`.

Rules, the same for every language:

1. **Usable** is an exact release or one line. `latest`, `lts/*`, `php:8`, `python:3`, a variable without a value and a range are not.
2. **Several files in one place** must name one line. When exactly one release is among them, it counts, else the line. When they
   name different lines, the place states nothing and the next one is asked. This holds for two pins of Node, for `.python-version`
   beside `Pipfile.lock`, and for several measured releases. Of measured releases of one line the lowest counts, not the line: each
   machine has exactly the release that was measured there, and an image tag gets the newest build. When pins name different lines, the floor
   is not asked, because the project uses one of those lines. No target is below the newest of them, unless the locked packages refuse each such line. When the newest
   pin is due, each of them is, and an upgrade is needed whichever file is right. Then the oldest pin counts, for the reason of the lowest
   measured release. Composer obeys its platform value, so there the other pins do not have to agree. The [images of one directory](#which-image-belongs-to-a-project) MUST all name
   a version, as the jobs of CI do. Else that place states nothing.
3. **CI** is one place. It states a version only when every job of the project names the same line. A matrix with 22, 24 and 26 names
   three, so CI states nothing. A job whose version is a variable that Audit does not read, such as `${{ env.NODE_VERSION }}`, could
   name any line, so CI states nothing then too. The same holds for a step with several versions and for one without a version that
   Audit can read. A matrix with one version is that version.
4. **A range is a floor**, also when it has an upper end: `22 - 26` says from 22.0.0. It never wins over a place that names one version.
5. `config.platform.php: false` ends the search with "not known", also when a release was measured.
6. **What was not read closes the order.** When something of a place was not read, that place and every later place that names a
   version state nothing. Only the floor is still asked. A version from an earlier place stays, so a measured release does too. This is one rule
   for every place and language. [What counts as not read](#what-was-not-read).
7. **Listed beside it:** each other declaration of the project that names another line, or that is not usable.

### What was not read

The lead decided rule 6 on 2026-12-29, after the first review of 03f-1. Before, an unread image file closed the images of its directory, an unread
workflow closed CI, and an unread version file closed nothing. So `.nvmrc` as a link beside `FROM node:24` gave Node 24, "supported", and a step
that needs Node 20 looked "enough". The reason for closing a place holds for each place: a version that was not read can be another one.

| Not read | Counts for | Saved as |
|---|---|---|
| `.node-version`, `.nvmrc`, `.php-version`, `.python-version`, `composer.json`, `Pipfile.lock`: a link, too large, or an error | The projects in its directory and below, unless a nearer directory states a version first | The limit `runtime_declaration_unreadable:<file>` |
| A Dockerfile or a Compose file: a link, too large, an error, several documents, a Dockerfile read in part. An image that can be any: the last part of its name is a variable or a local path, or it is no text. In Compose also a merge key that names no block or merges whole services, and a key that stands twice | The same, unless a nearer directory has an image of the runtime | The same |
| A workflow: the same causes, a YAML alias anywhere under `jobs`, or a job whose name cannot be saved | Every project | The same |
| A setup step without a version that Audit can read: no version input, a list, an alias | Every project of its runtime | A row with an empty text, the field `uses` and the kind `unsupported_syntax` |
| An image file or a workflow whose name cannot be saved, more than 100 unread names, a search or a list of rows that was cut | Images and CI of every project | `runtime_discovery_limit` or `runtime_declaration_cap` |

- **Links are not followed,** also not a link to a file that is read itself.
- **An alias under `jobs` is not followed.** It can stand for a step, a job, a version or an image. One question answers all of these: is there an
  alias? A list of the places where an alias matters would miss one. In a Compose file, blocks that services share are common. There Audit
  follows the alias or the merge key to the image, and reads it like any other.
- **The other locks close nothing.** `composer.lock` repeats the platform value of `composer.json`. `uv.lock`, `pylock.toml`, `poetry.lock` and
  `pdm.lock` repeat the range of `pyproject.toml`. They are often larger than the 1 MiB that Audit reads here, so a rule for them would take
  the version from many large projects.
- **Composer's platform value stays** beside an unread `.php-version`, also when it is only `8`. It was read, and Composer obeys it.
- **Not looked for,** and named in the guide: a pointer to something else, and a kind of declaration that Audit does not know. These are
  `COPY --from=<image>`, `Containerfile` and `Dockerfile-prod`, services of a CI job and `docker run`, a setup step inside a local composite
  action, a job that calls another workflow, `extends`, `include` and the settings of `build` in Compose except `args`, `.env`,
  `--build-arg` and Bake files, other setup actions and other CI systems, `.tool-versions` for these three languages, `mise.toml`, Volta,
  `runtime.txt`, dev containers, `RUN --mount=from=` and `docker://` steps. The run does not mention them.

## Which image belongs to a project

The owner, 2026-12-29, on one question about images in place of two: "Yes, simpler rule".

1. **Each file gives its answer.** A Dockerfile: its last stage when that is an image of the runtime, else its build stages. A Compose
   file: each service that runs a ready image is an answer. A service that Compose builds gives none, because its Dockerfile does.
2. **Only the nearest directory counts.** Start in the directory of the project and go up to the root. Take the first directory in which
   a file has an image of the runtime. The directories above it are not asked.
3. **All answers there MUST name the same line.** When one differs or names no version, the images state nothing, and
   [CI is asked next](#the-order). Each of them that does not name the line of the result is listed.
4. **What was not read** in that directory, or in a nearer one, [closes the order](#what-was-not-read).

**Why one question:** an image that runs in one file says nothing about what another file builds with. With two questions, `Dockerfile.dev` with
`node:24` hid that `Dockerfile` builds the page for production with `node:18`. The plan then said that Node 24 is enough.

**An image gives a version only when it is the official one:** its repository is the name of the runtime alone, or its path ends with
`library/` and that name, on any registry host. `shop/php:1.2.0` has a row without a version, because its tag can count the releases of
that image. So `host/team/node:18` states nothing. Not known is better than wrong.

**Compose can pass another value for an `ARG`** than its default. So the default gives no version when a Compose file of the repository
passes a build argument of that name with another value, or with one that is not known. The name decides, so `UID` costs no version. The
rule holds for each Dockerfile of the repository: the paths of a build depend on the file with which Compose starts, and that is not known.
When the arguments cannot be read, or a Compose file was not read, no default of an `ARG` counts for an image. The image keeps its default
in the table of platform images. Its declaration has the text of the file, `node:$V`, and no version.

| Case | Answer |
|---|---|
| `frontend/dockerfile` and a `Dockerfile` in the root | `frontend` gets its own |
| No file of its own | The nearest one above. juice-shop `frontend` gets `node:24` of the root, which builds it |
| A file below the project, such as `infrastructure/Dockerfile` in juice-shop | Not used, and listed. It is for something else there (Node 20, for Terraform) |
| Two files in one directory, `Dockerfile` and `Dockerfile.dev`, with different lines | States nothing |
| `Dockerfile` builds with `node:18` and serves with nginx. Beside it, `Dockerfile.dev` or a Compose service has `node:24` | States nothing. Both are listed, or one of them when a later place gives the line of the other |
| The same, and both name 24 | 24 |
| Several stages | The last one runs. `FROM base` has the image of the stage `base`, with its exact release |
| `node:18`, then `node:24`, in one file | 24, from the last stage. 18 is listed |
| `node:24`, then nginx or a distroless image | The build stage: 24 |
| `node:18` and `node:24`, then nginx, in one file | States nothing. The build stages name different lines |
| `node:24`, then `node:latest` or `shop/node:1` | States nothing. The image that runs names the runtime, and not its version |
| Compose `image: node:22` | 22. Each service with a ready image is an answer |
| The same image from a YAML alias or a merged block, `<<: *common` | The same. An image of another product there, such as Kafka, changes nothing |
| Compose `build:` | Not read. The Dockerfile is found by its place. An `image` beside it names the result, so it is no source |
| `ARG V=18`, `FROM node:$V` | 18, the default that the file states |
| The same, and Compose passes `V: 22` in `build.args` | States nothing. With `V: 18` it is 18. A number without quotes is its text when Compose writes it the same way: 8.4 is, 3.10 becomes 3.1 |
| Compose `build.target` | Not read. The last stage counts |
| `node:${V:-18}`, `node:${V-18}` | 18, the default that the file states |
| `FROM node:$V` without a default, `node:${V:?m}`, `node:${V:+18}`, `$R/node:18`, or `node:latest` | States nothing, also when another image of the directory names a version |
| A Dockerfile or Compose file in that directory, or in a nearer one, that was not read | States nothing, and [closes the order](#what-was-not-read) |
| `node:18@sha256:…` | 18. A digest without a tag states nothing |
| `host/node:18`, `host:5000/library/node:18`, `public.ecr.aws/docker/library/node:18` | 18 |
| An image of the organization, `host/team/node:18`, `ubuntu:24.04`, `gcr.io/distroless/…` | States nothing |
| `$IMAGE`, `${P}node:18` | The image can be any: the file [was not read](#what-was-not-read) |

No name of an image is added. `runtimeRepositories` in `containers.go` keeps its three entries.

## A line and an exact release

The kind is saved as today in `current_basis`: `exact`, `line`, `floor` or `unbound`.

| A step needs | `node:18.5.0` | `node:18`, `node:18-slim` or `.nvmrc` with `18` | `engines` `>=18` |
|---|---|---|---|
| `>=16` | Enough | Enough | Enough |
| `>=18.12.0` | **Not enough** | Enough | Not enough |
| `>=20` | Not enough | Not enough | Not enough |

**A line counts as its newest release**, because a new build with `node:18` gets that one. Audit does the same today when it judges
releases on the suggested line `26.x`. A floor counts as its lowest release, because every release above it is allowed.
The guide says that an image built long ago can have an older release.

**Python:** `runtimeStatus` in `digest/targets.go` accepts a Python line only when all of it is admitted. It cannot tell the line of a
file from the line of a floor. From now on the kind decides, for every language: `line` as its newest release, `floor` as before. No
existing test changes.

## What is saved

**An old run does not have to replay.** The owner, 2026-12-29: "we can completely replace old audit runs and do not need to maintain
any backward compatibility. Do what is best for optimizations and functionality moving forward".

**So the choice has no field of its own in `raw/run.json`.** A replay asks the order again. It reads the rows and limits of
`runtime_lifecycle` in the run, and never the target. For that, every fact that the order needs MUST be in the run. Four were
missing, and 03f-1 saves them:

| Fact | Saved as |
|---|---|
| The image behind `FROM base`. The row had only the word `base` and the line | `resolves_to` of the row: `node:20.19.2-bookworm` |
| The version behind `${{ matrix.node }}`, when the matrix has one | `resolves_to` of the row: `22.1.0` |
| Which Dockerfile, Compose file or workflow was not read. Before, only a count without a name | The limit `runtime_declaration_unreadable:<file>` that exists, up to 100 names, then `runtime_discovery_limit` |
| A setup step without a version. Before, it was not there | A row of the setup action with an empty text |

- **Checked on reading.** `resolves_to` MUST give the kind and the line of its row. For an image it is made again from the
  images of the run. Else the run is refused.
- **A run of an older build** whose result differs is refused, with the advice to run the audit again. It never gets another plan
  without a word. In practice that is every older run in which a version was found, because its record has no `stated_by`.
- **The evaluator stays 14 in 03f-1.** 03f-4 raises it once for both slices.
- `ingest --raw --reevaluate` asks the order on the rows of an older run. Such a run has no `resolves_to`. Its row of `FROM base` gives
  the line and not the exact release, and the validation of the run refuses it, so a new audit is the way.

In `remediation.json` the runtime gets one object:

```json
"stated_by": {"file": "frontend/dockerfile", "text": "node:18.5.0-slim", "place": "image", "others": []}
```

- **Written whenever a version was found,** so that each result names its file. A measured release has no `file`.
- **Left out** when no version was found: then no declaration states it, and the rows are in `findings.runtimes`. Also left out for a
  Composer platform value that is only a major version, such as `8`. Composer obeys it, and its row names no line.
- `others` has file, text and place of each declaration [listed beside it](#the-order), at most 10, and `others_more` counts the rest.
- `current`, `current_basis` and `current_status` keep their meaning. `current_source` keeps the words of today for the project's own
  pin and floor, such as `pin` and `engines`. For another declaration it is the file, or `measured:<environment>`.

**What it does to the evaluation** follows from the rules of today. A version that is out of support or ends soon is judged on the
suggested line, as an unknown one is today. A supported version is judged on itself.

**The warning "Node floor"** speaks of the version that the project declares. It keeps reading pin and floor, also when an image wins.
In the trial it was lost for juice-shop `frontend`; the build MUST keep it.

## What changes, measured

A throwaway build of the whole order replayed nine saved runs with `--reevaluate`, with and without the order, without a network.

| Project | Today | With the order | Source | Steps not known, before and after |
|---|---|---|---|---|
| capital `frontend` | Not known | Node 18.5.0, out of support | `frontend/dockerfile` | **53 of 75 → 0**: 70 enough, 5 need a newer Node |
| capital | Not known | Python 3.9.10, out of support | `Dockerfile` | No ordered plan |
| ThreatByte | Not known | Python 3.13.3, supported | `Dockerfile` | No ordered plan |
| Damn-Vulnerable-GraphQL-Application | Not known | Python 3.10, out of support | `Dockerfile` | No ordered plan |
| juice-shop | Node 22.0.0, ends soon (floor) | **Node 24, supported** | `Dockerfile` | 0 → 0 |
| juice-shop `frontend` | Node 22.0.0, ends soon (floor) | **Node 24, supported** | `Dockerfile` | 0 → 0 |
| vuln-nextjs | Node 24.0.0 (floor) | Node 24 | `.github/workflows/ci.yml` | 0 → 0 |
| vuln-yarn-berry, vuln-yarn-classic | Node 24.0.0 (floor) | Node 24 | `.nvmrc` | 0 → 0 |
| vuln-symfony | PHP 8.1.0 (floor) | The same | `composer.json` | 2 → 2, [repair 1](#what-a-release-needs-two-repairs) gives 0 |
| DVWA | Not known | The same | — | 1 → 1 |

(03d counts 52 of 74 in capital `frontend`. The present tree gives one step more.)

- **Recommendations, steps, their order, copies and counts are the same in all ten projects.** In capital the evaluation runs on Node
  26 before and after. In juice-shop it runs on 24 instead of 26 and finds the same.
- **The five steps of capital** are the forced versions of `css-what`, `domutils` (both `>=20.19.0`), `serialize-javascript`
  (`>=20.0.0`), `webpack-dev-middleware` and `webpack-dev-server` (`>= 18.12.0`).

### juice-shop needs no new Node

The owner, 2026-12-29: "Node 26 is not required since node 24LTS is good for over a year". Today the plan raises Node to 26, because
`engines` says `22 - 26` and Audit takes 22.0.0 from it. This is what the saved run has for both projects:

| Place | Declaration | Answer |
|---|---|---|
| 2 | None | — |
| 3 | `gcr.io/distroless/nodejs24-debian13` runs it | States nothing, as [the table of images](#which-image-belongs-to-a-project) says |
| 3 | `node:24` builds in the same `Dockerfile`, bound to the root directly and to `frontend` from above | **24. The search ends** |
| 4 | `ci.yml` and `release.yml`: a matrix of 22, 24 and 26, and a variable. `lint-fixer.yml`: 22 | Not asked. Alone it would state nothing. Without rule 3 the 22 of `lint-fixer.yml` could win |
| 5 | `engines.node` `22 - 26` | Not asked |

**No new reader is needed.** The rows of places 3 to 5 are in `raw/run.json` today, with source, file, kind and binding. The value of
`NODE_DEFAULT_VERSION`, 24, stays unread.

Measured: both projects have Node 24, supported until 2028-04-30. All 36 and all 12 steps are "enough", with `sanitize-html` 2.19.0
(`>=22.12.0`) and `vite` 8.4.6 (`^20.19.0 || >=22.12.0`). The page says "Stays on Node 24." and has no pull request for the runtime,
needed or optional: 16 → 14 and 8 → 7 planned pull requests. The record keeps `26.x` as the suggested line. That is information and
makes no step.

**The page** says for capital: "Stays on Node 18.x, whose support ended on 2025-04-30." for Phase 1, and the raise stands where
[03c](implementation-plan.md#the-specifications) puts it. "Which Node version the project uses today is not known." is gone. That needs no change of the page. The second
slice adds the source, in the Runtime row and under "Warnings requiring attention":

| Constant in `words.go` | Statement |
|---|---|
| `runtimeFrom` | "%s %s, from %s." As in "Node 18.5.0, from `frontend/dockerfile`." |
| `runtimeOthers` | "Not used, and different: %s." As in "`node:20.19.2-bookworm` in `infrastructure/Dockerfile`" |
| `runtimeNotUsable` | "%s names %s, which is no exact version line." As in "`Dockerfile` names `php:8-apache`, …", when it is not known which version runs |
| `runtimeLowest` | "%s %s is the lowest version that %s allows. Which one runs is not known." As in "Node 18.0.0 is the lowest version that `package.json` allows. …" |
| `runtimeFilesDiffer` | "These files name different versions, and Audit takes none of them: %s." As in "`3.11` in `.python-version` and `3.12` in `Pipfile.lock`" |

`digest.md` gets the file in its run condition: "Runtime: `node` `18.5.0` (eol), from `frontend/dockerfile`; …".

### Built: 03f-2 on 2027-01-01

By Claude Opus 5.6. The implementer decided these points. **The owner has not seen them yet.**

- **Where each sentence stands.** The Runtime row has `runtimeFrom`, or `runtimeNotUsable` for the first file. "Warnings requiring
  attention" has these for every file, and `runtimeOthers`. A card is short, and juice-shop has nine other declarations. With two phases
  only the first card names the source, because Phase 2 begins where Phase 1 ends. Each option of a fork names it.
- **The row names the source also beside an upgrade:** "Node 18.x → 24.x, needed by … Node 18.5.0, from `frontend/dockerfile`."
- **What the record has:** `support[].stated_by` with `file`, `version`, `others` and `others_more`. `version` is left out when it says no
  more than the line. The declared text and the place of the chosen declaration stay in `remediation.json`: the page shows neither.
- **Why a version is not known:** `remediation.json` has no `stated_by` then. So the record gets `support[].not_usable` from the saved
  declarations of the project. It has only those that Audit read and that name no line: a name such as `latest` or `php:8-apache`, and a range
  without a lower bound. A variable or a text that Audit cannot read is not listed, because it can name an exact version.
- **Two more sentences,** for cases that the table above does not have: "Node 22.4.1, from a measured release." when no file states it, and
  "`20.1.0` (measured)" in the list of others.
- **The reader refuses** a file outside the audited folder, more than ten others, `stated_by` without a line of today, and `not_usable`
  beside one that is no lower bound. Like its neighbor `declared_in`, no name or text is cut. Characters that do not print are taken out.
- **The number of the record rises from 6 to 7,** against the draft of this contract. The same saved evidence now gives other bytes, and
  [the rule](../../../../audit/testdata/remediation-plan/README.md#the-bytes-under-a-number) raises it also for an optional field.
  `TestPlanBytesChangeOnlyWithAlgorithm` fails otherwise. An installed tool of the older number says that the record has other rules.

**After review pass 1, on 2027-01-02.** The owner has not seen these points either.

- **"Not used, and different" has only what does not fit the version of today.** A file with one or more version lines is listed when today's
  line is not among them. A range is listed when it allows neither the release of today nor, when only the line is known, its first and its newest
  release, by the comparison that Audit already has for each runtime. A range that Audit cannot compare proves nothing and is left out. The list comes from
  the saved declarations, because `others` in `remediation.json` is cut at ten and has no kind.
- **A declaration without a single version is left out** when the version of today is known: nothing follows from it. When it is not known which version
  runs, it stands there with `runtimeNotUsable`, because a version written there helps.
- **A lower bound is no version of today.** `support[].lower_bound` says so. The page then has `runtimeLowest` in place of `runtimeFrom`, and
  "the project allows" in the reason. It does not say "recommended", "Stays on Node 18.x" or "easier maintenance". The step says what to do first. The planned upgrade stays.
- **Version files that disagree are named,** in `support[].version_files`, when no version of today is known. In this slice Python always has that case, and
  Node only without a range: with one, Node and PHP fall back to the lower bound until 03f-3.
- **Until 03f-3 a measured release does not win over the lowest allowed version.** The advice to measure helps only with that slice, so the two belong into one release.
- **After review pass 2:** `judged_on.is_today` is `not_known` when only the lowest allowed version is known, and the page calls that line
  "the lowest version that the project allows". A release with two numbers, such as `20.11`, is no whole line: `>=20.19.0` does not allow it.
- **Until 03f-3 a range without a lowest version,** such as `*` or `<8.3`, gives PHP and Python the oldest version that Audit knows. 03f-3 repairs it
  where the version is chosen, because it changes the result and not only the page.

**Measured** on the seven saved records, the five written by hand, verademo and the ten published samples: 22 of 23 pages are the same byte
for byte, apart from the hash of the record. `python-eol-plan` is written again from its bundle and now names `.python-version`.

## Existing tests and saved outputs

Tried with throwaway builds on `audit`, `agent` and `internal`. The two repairs were also
tried together.

**03f-1 waits for the owner.** Its record has `stated_by` whenever a version was found, so saved runs of older builds do not replay.
No test and no file was changed for it. The list, measured on the built slice. With these 26 files and the one assertion changed in
a scratch folder, the tests named here pass:

| Saved run or test | Why | Smallest change |
|---|---|---|
| `audit/testdata/agent-intake/`: `node-floor`, `node-floor-observed`, `node-ordering`, `python-eol-plan`. In each `findings.json`, `remediation.json`, `raw/run.json`, `digest.md` | `stated_by`, the hash of `remediation.json` in two files, and ", from `file`" in the digest. In `audit/cli`, `TestAgentIntakeBundlesCurrent` and `TestLifecycleLegacyBundles` read them. In `agent/internal/intake`, `TestIntakePythonProjectionLayers`, `TestIntakeAudit19RecommendationsBundle`, `TestIntakeMovedEvaluationLayers`, `TestRuntimeLayerBasis` and `TestIntakeRuntimeTargetAndFallback` | Write the 16 files again with `TestAgentIntakeBundlesCurrent -update`. No test changes |
| `audit/testdata/remediation-plan/ThreatByte`: the same four files, and `expected/3/ThreatByte.json` | Its Python is now 3.13.3 from `Dockerfile`. `TestPlanOnRealBundles`, `TestLifecycleLegacyBundles` and, once the run is new, `TestPlanBytesChangeOnlyWithAlgorithm` read them | Evaluate the saved run again with this build, delete the expected file, then `-update`. The rules of the plan do not change, so its number stays |
| `audit/testdata/remediation-plan/node-ordering`: the same four files, and `expected/3/node-ordering.json` | It is a copy of the one above. In the expected file only the hash of the audit changes. `TestLifecycleLegacyBundles` and `TestPlanBytesChangeOnlyWithAlgorithm` read them | Copy the four files, then as above |
| `TestRuntimeTargetViewsKeepBoundEvaluation` in `runtime_target_test.go`, one assertion | The digest names the file after "(supported)" | Expect ", from `.nvmrc`" there |

With `stated_by` only for a place that Audit did not use before, only `ThreatByte` changes. That was tried and not taken: the page
needs the file for every version, 03f-4 changes these runs anyway, and an older run would then replay for some projects and
not for others.

**03f-2,** measured on the built slice. The owner was away and let the lead decide.

| Test or saved output | Was | Now | Why |
|---|---|---|---|
| `expected/7/` in `audit/testdata/remediation-plan/`, three files | — | New. Each differs from `expected/6/` by `algorithm` and by `stated_by` or `not_usable`, and DVWA also by `facts_sha256` | The number rises. The older folders stay |
| The seven records in `internal/planpage/testdata/records/`, `work/verademo.json` | `"algorithm":6` | `"algorithm":7`. `python-eol-plan.json` also has `stated_by`, written by `TestSampleRecords -update` | The same |
| `plan_sha256` in the three `work/*.work.json` | The hash of the plan file | The new hash | Their [README](../../../../internal/planpage/testdata/work/README.md) says so |
| `query_plan_test.go`, the case "future version" | `"algorithm":7` | `"algorithm":8` | 7 is no future number any more |
| `TestSchemaAndReaderAgreeOnTheEdges` | A runtime without `stated_by` | With one, and twelve files that name another line | It tries each edge of the schema, and `others_more` has one |
| `supportedText`, `runtimeRowText`, `dice.support` and `rareSentences` in the tests of `internal/planpage` | — | Tell the new sentences too | They compute each page a second time |

**03f-0, repair 1: no test and no saved output that runs without the sample bundles changes.** `TestJointRawReplay`, `TestReportCommand`
and `TestAuditReportViewParity`, which failed in a trial, pass. With `AUDIT_PLAN_BUNDLES`, `TestPlanOnSavedBundles` and
`TestRuntimeOfTheStepsOfSavedBundles` fail for vuln-symfony, because its saved run is from an older build. They need a new run of
vuln-symfony outside of Git, and the second one its number in `audit/cli/release_need_test.go` changed from 2 to 0.

**03f-0, repair 2** changes one word, `met_by_current` to `unknown`, in 13 rows of seven saved files. Their made-up projects say
"enough" and have no evidence, which is the defect. No `digest.md` changes.

| Saved file, `audit/testdata/digest/…/dependencies.jsonl` | Test in `audit/internal/digest` that reads it |
|---|---|
| `two-controllers` | `TestDigestTwoControllersSharedChild`, `TestDigestMarkdownGolden/two-controllers` |
| `partial-unknown` | `TestDigestMarkdownGolden/partial-unknown` |
| `joint` | `TestDigestJointRows` |
| `remove-unused` | `TestDigestRemoveUnused` |
| `vendored` | `TestDigestVendoredRoutes` |
| `workspace-members-whole-plan`, `workspace-members-selected-plan` | `TestMemberSelectionRows` |

To give the made-up projects evidence instead was tried too. Two of the seven files still changed, so it is not simpler.

**03f-3 changes these,** measured on the built slice. The list was decided by the lead on 2027-01-01, not yet seen by the owner:

| Test or saved output | Was | Now |
|---|---|---|
| `audit/cli/runtime_baseline_test.go`, `TestRuntimeCurrentBasis`, row `node floor observed` | 18.0.0, floor | 22.11.0, exact |
| The same, row `python observed` | 3.9.18, exact | 3.12.7, exact |
| `audit/testdata/agent-intake/node-floor-observed/`, five of its 11 files, written again by `TestAgentIntakeBundlesCurrent`: `remediation.json`, `dependencies.jsonl`, `digest.md`, `findings.json`, `raw/run.json` | Node 18.0.0 from the floor, and an upgrade to 26 | Node 24.11.1, measured, and no upgrade. In the last two files only hashes and sizes change |
| `agent/internal/intake/lifecycle_test.go`, the two rows that read this run | `floor_only` and `required`, on `floor` | The same states, on `exact` |
| `audit/cli/python_projection_test.go`, `TestPythonCurrentBinding`, row `local and lock conflict` | Not known | Not changed after all: a floor does not count beside pins that disagree |

`TestRequiresMovesPythonConflict` was on this list and did not change either: its project has no other place.

**Five more changed.** They hold the old order themselves, and this list did not have them. Decided by the lead on 2027-01-01, not yet seen by the
owner:

| Test in `audit/internal/lifecycle/stated_test.go` | Held | Holds now |
|---|---|---|
| `TestStatedOrder` | The measured release is there in each step and never wins. `Pipfile.lock` names 3.12 beside a `.python-version` with 3.13, which wins | The same steps, with the same measured release. It is older than each file, so it wins only over the floor. The lock names 3.13, and the last `.python-version` 3.13.2, because pins that disagree state nothing now |
| `TestStatedOrderIsTheGuides` | `measured` is the last place, in two lists | The first one |
| `TestStatedGapClosesTheOrder` | The measured release counts only without a floor | It counts beside each gap, with and without a floor. The gaps are asked without it, with the answers of today |
| `TestStatedMeasured`, row `two of one line` | 8.3, the line | 8.3.4, the lowest |
| `TestVersionFilesThatDisagree` in `audit/cli/runtime_sources_test.go`, the first two rows | 18.0.0, the floor, beside `.nvmrc` and `.node-version` with 22 and 24 | Not known |

**03f-4 changes tests of the target,** because a line near its end now goes to the smallest line and not to the newest. In the trial, on
top of 03f-1 and with 6 months, these failed, all in `audit/cli`:

| Group | Tests |
|---|---|
| Target | `TestRuntimeTargetNode`, `TestRuntimeTargetPHP`, `TestRuntimeTargetNodeManifestImpact`, `TestRuntimeTargetLinkedNodeDependency`, `TestRuntimeTargetMeetsLockedMinimum`, `TestRuntimeTargetStepsDown`, `TestRuntimeTargetPythonStepDown`, `TestRuntimeTargetViews`, `TestRuntimeTargetFallbackProjectionViews`, `TestRuntimeTargetReplay/previously_recorded_bundle/python-eol-plan` |
| Python on the target line | `TestPythonProjectionPlan`, `TestPythonProjectionMarkers`, `TestPythonProjectionEffectiveMarkerEdges`, `TestPythonProjectionConstraintEvidence`, `TestPythonProjectionPartialProvider`, `TestPythonProjectionRecordsNewlyReachedEvidence`, `TestRequiresMoves` |
| Others | `TestPHPRuntimeConflictImpact`, `TestRuntimePrerequisiteLinks/composer_pin`, `TestRuntimeReportLabelsProjectionBlockers`, `TestRuntimeScheduleReplayIdentity`, `TestRuntimeOrderingUnchanged` (`node-ordering`, `vuln-symfony`) |
| Saved runs, `TestAgentIntakeBundlesCurrent` | `node-ordering` and `python-eol-plan`: `raw/run.json`, `findings.json`, `remediation.json`, `digest.md`, and `dependencies.jsonl` of `node-ordering`. `node-floor` and `node-floor-observed`: `raw/run.json` only |

This is what the trial had: the target and the saved number. It did not have the removed upgrade for an unknown version, the new words
in the reports, or the next line for a step. So the list can grow, and the implementer shows the whole list to the owner first.

**It did grow.** Measured on the built slice, in a scratch folder in which all tests pass. Nothing of it is changed in the repository.
Beside the tests and runs above, these change too:

| Why | Tests | Saved files |
|---|---|---|
| The evaluator is 15. Each earlier raise changed the same places | `currentEvaluator` in `audit/internal/schema/schema_test.go`; `TestReevaluateMigrationIntoNewFolder`; in `agent/internal/intake` `TestInspectEvaluatorFallbackEvidence`, `TestIntakeEvaluatorRecovery`, `TestIntakeNewerEvaluator` | Three of `compare/golden`; `runtime/ordering/python-eol-plan.base.json`; `runtime/pre19/copier-refs.json`; `remediation-plan/DVWA` with its expected file |
| Every run has `runtime_upgrade` | None | `golden/vuln-nextjs.run.json`; `raw/run.json` of the three Maven runs of the Agent |
| No upgrade for a version that is not known | `TestLinkPrerequisiteCases`, the four rows "unbound" of `TestRuntimePrerequisiteLinks`, `TestQueryDecisionSet`; in the Agent `TestPartialRecommendationPlan`, `TestIntakeAudit19RecommendationsBundle` | `recommendations/bundle`; the 12 files of `query/two-controllers`; `node-floor-unbound` and `php-unbound` in `runtime/ordering` |
| The smallest line, no fallback, the new limits | `TestBuildBaselineMovePolicy`, `TestBaselineExplainsUnavailableDestination`, `TestComposerRuntimeBaselineEvaluatesOnRecommendedAndReplays`, `TestPHPRuntimeDisabledVisible`, `TestRuntimeImpactCurrentLine`, `TestRuntimeTargetPythonSameLine`, `TestRuntimeTargetEmptyShape`, `TestRuntimeTargetViewsKeepBoundEvaluation` (a second assertion), `TestPythonWheelNote`; in the Agent `TestIntakePythonProjectionLayers`, `TestRuntimeLayerBasis`, `TestIntakeRuntimeTargetAndFallback` | `php-conflict` in `runtime/ordering`; `dependencies.jsonl` of `node-floor` and `node-floor-observed` |
| The upgrade without a vulnerable package | `TestRuntimeFirstScreenWithoutActionsFitsBudget`, row `eol-node`: one action, the upgrade | None. The sentence on the upgrade is in four `digest.md` that are on the list |
| The page and the plan are drawn from `python-eol-plan` | One row of `TestRuntimeStandsWhereTheRecordSays`; the table of words in `TestDraftSchemaHasTheFieldsOfTheTypes` | `python-eol-plan` in `plansteps/testdata` (two files) and in `planpage/testdata/records` |

More tests are red until those files are written again, and need no change themselves: those that read a saved run of evaluator 14.
`TestRequiresMoves` of the first list stays as it is. The two `README.md` beside the saved runs name the new targets and the number.

**The repairs of 03f-4** change `TestRuntimeTargetPythonSameLine`, where the plan has three updates and not one, one more number in
`TestRuntimeFirstScreenWithoutActionsFitsBudget`, and one sentence in the `digest.md` of the four runs in `agent-intake`.

**03f-6 waits for the owner.** Measured the same way, on top of 03f-4:

| Why | Tests | Saved files |
|---|---|---|
| The rule and its fallback are gone | In `freshness`: `TestRuntimeTargetPolicy` is removed, `TestRuntimeTargetByEndOfLife` has its cases; `TestRuntimeTargetNeverPrereleaseOrCurrent`, `TestRuntimeScheduleStatusAndRecommendation`, `TestRecommendedRuntimeFromFloorAndOrder`, `TestRecommendedRuntimePrecision`, `TestRuntimeScheduleSnapshotLines` ask the new rule. In `audit/cli`: `TestLineNeverMovesToItself` is removed for the same reason; `TestImpactOfALine`, `TestBuildBaselineMovePolicy`, `TestBaselineExplainsUnavailableDestination`, `TestRuntimeTargetNode`, `TestRuntimeTargetMeetsLockedMinimum`, `TestRuntimeTargetPythonStepDown`, `TestRuntimeTargetReplay`, `TestRuntimeTargetReplayWithoutDestination`, `TestRuntimeTargetEmptyShape`, `TestRuntimeTargetComputesImpactOnce` | None |
| A row names no line | `TestDeriveRules`, `TestLifecycleProvenance`, `TestRuntimeTargetViews`, `TestRuntimeLifecycleParity`, `TestRuntimeReportDisclosureAndCaps`, `TestSavedRuntimeFindingsRequireSafeDisplayText` (three rows), `TestRuntimeRowsBlockersAndMissingEvidence`, `TestSummaryRuntimeAttentionRows`, and one word in `java_test.go` of `lifecycle` | Five `golden/*.findings.json` with the page and the summaries of two, the three files of `enrich/`, the two pages of `maven/golden`, and the eight `report.html` of `docs/samples/dependency-audit`, drawn again by `TestAuditPlanningGallery -update` |
| `audit-lifecycle-2` | `TestRuntimeTargetHistoricalEnrichReplay`; `TestGoldensValidate`, where the runs of evaluator 11 are read as such | `findings.json` and `raw/run.json` of the four runs in `agent-intake`, of `recommendations/bundle` and of the three in `remediation-plan` (there `digest.md` too); three of `compare/golden`; `golden/vuln-nextjs.run.json` |
| The digest had an older sentence for old runs | None | `digest.md` of `two-controllers`, `partial-unknown` and the two `workspace-members` in `digest/`: "targets assume" becomes "target" |
| The plan reads no fallback | `TestBesideOfTheRuntime`, `TestRandomProjectsAreCountedTwice`, `TestSchemaAndReaderAgreeOnTheEdges` | `rows.jsonl` of `capital` and `juice-shop` in `plansteps/testdata`, without the two fields |

**03f-5,** measured on the built slice. The owner was away and let the lead decide.

| Test or saved output | Was | Now | Why |
|---|---|---|---|
| `TestRuntimeStandsWhereTheRecordSays`, the row `python-eol-plan` | "It comes early …", "needed by zz-tool and zz-web." | "recommended Support of Python 3.9.x ended on 2025-10-31." before it, "because support of Python 3.9.x ended on 2025-10-31. zz-tool and zz-web need it too." | Its upgrade is due |
| `TestEndOfLifeSentenceOnTwoDates` | Digest and report | The page too | Row 19 |
| `TestQueryFromThePlansFolder`, the row "a plan of other rules" | The message has "algorithm" | It has "Run Audit again and save the new plan: the progress stays", ends with "the version that saved it", and `fix` is "audit run, and audit plan save with that new run" | The old advice was no way out |
| `TestSchemaAndReaderAgreeOnTheEdges` | — | `upgrade_months` is there | It tries each edge |
| `notesOf`, `tradeOf`, `runtimeWorkText`, `whyNoUpgrade`, `dice.runtime`, `dice.support` and `rareSentences` in the tests of `internal/planpage` | — | Tell the new sentences too | They compute each page a second time |
| `TestAuditPlanningGallery`, `TestAuditPlanningGalleryAfterTheWork`, `TestSchemaOfTheWork`, `publishedPlan` and `planFiles` in `audit/cli` | Read the published plan as it is | Read it under today's number. Every other check stays | The number is 7 since 03f-2, and the plans cannot be made again here |
| `remediation-plan.html` of vuln-symfony, capital and Damn-Vulnerable-GraphQL-Application in `docs/samples/dependency-audit/` | Without the reason | With the tag, the reason and the newest line, written by `TestAuditPlanningGallery -update` | Their upgrades are due |

The tests that held the word "Optional" changed
[with 03c-1](03c-one-upgrade-one-request.md#existing-tests-and-saved-outputs-that-change).

When any other test or saved output must change, the implementer stops and lists it.

## What a release needs: two repairs

This part does not need the order. It is a slice of its own, 03f-0, and comes first. Found in the review of 03d-2 and checked here.

**One rule:** what a release needs of the runtime comes from the release evidence of a recommendation, else from the saved inputs of
the registry of the project. "Read, and it asks for nothing" and "not read" are two answers. Only the first one means "enough".

| | Repair 1: the need is saved and not used | Repair 2: "enough" without evidence |
|---|---|---|
| Seen before | vuln-symfony said "not known" for `egulias/email-validator` 4.0.6 and `symfony/polyfill-intl-idn` v1.43.0 | In no sample. It can happen when a registry did not answer |
| Cause | Both steps were made when Audit put the recommendations together (`recommendation_reconcile.go`), which writes no `release_evidence`. `linkPrerequisites` looks only there | `targetFacts` in `digest/targets.go` gives `runtimeStatus` an empty need both for "asks for nothing" and for "not read" |
| Evidence | `raw/remediation-inputs.json.gz`, under `registries`: `php >=8.1` and `>=7.2`. PHP 8.1.0 is enough for both | `runtimeStatus` answers `met_by_current` for an empty need |
| Change | `linkPrerequisites` asks the evidence, then the saved inputs through `CandidateSnapshot.Package`, which knows the registry of each ecosystem | `targetFacts` keeps whether the need was read. When it was not, the status is `unknown`, a word that exists |
| Also | `candidateFacts` in `digest_output.go` reads `Packages` and not `Registries`. It MUST give the digest both, with the key that `CandidateKey` makes. Else repair 2 calls a saved Python or PHP need "not read" | The step then says that the need of the release is not known, with the reason that exists |

**Measured** with both repairs: vuln-symfony 2 → 0 steps not known, all 23 enough. DVWA, capital, juice-shop, vuln-nextjs and
ThreatByte stay the same.

**An old run does not have to replay.** The owner, 2026-12-29: "we can completely replace old audit runs and do not need to maintain
any backward compatibility". So the saved inputs are always asked, and `raw/run.json` gets no field for it. A new run replays to its
own bytes. Repair 1 changes `prerequisite` in `remediation.json`, which a replay compares. When the plan of an older build differs, the
replay stops with exit 3: "remediation evidence does not match the audit inputs. … Run the audit again with this build." An old run
whose plan is the same still replays.

**The number of the evaluator stays 14 in this slice.** What that leaves open: repair 2 and the repair of aliases change only
`dependencies.jsonl` and the page's plan. A replay does not compare these two, it makes them new. So an old run with a need that was
not read, or with an alias, replays without a message, and "enough" can become "not known" or "needs a newer runtime". None of the
nine saved runs has such a row. A new number would stop every old run.

The sentence in [03d](03d-audit-data.md) that the run saved no requirement for the two releases was wrong. 03d-2 corrected it already.

### Built on 2026-12-29

Model: Claude Opus 5.6. The table above holds. What the build found and decided:

- **Evidence without a need is checked too.** Audit takes a release whose `engines` it cannot read, such as an old list
  `["node >= 0.6"]`, for one that asks for nothing, and its evidence looks the same. The saved inputs keep the difference. So they
  are asked whenever the evidence states no need. When they say "not read", the answer is `unknown`.
- **An empty list is not always "asks for nothing".** For PyPI and Packagist, Audit saves an empty list also for a release that it
  could not use. `RuntimeNeed` in `freshness/candidate_registries.go` decides for the plan and the digest, beside the reasons that
  Audit saves. A release that is ineligible, or whose eligibility is unknown, was not read. Each reason for unknown dependencies
  has one of three answers in a table: read; read only when the entry of the runtime is there; not read. A reason without an entry
  is "not read". A saved run with such a reason is refused, as before.
- **An alias** such as `"wrap": "npm:real@1.0.0"` installs `real`. The digest looked for the facts of `wrap`, which can be another
  package. The evidence, the saved need, the publish date, the deprecation and the link to the source now come from the package that
  the lockfile names there. That holds for npm, pnpm and Yarn.
- **`audit enrich` without `--remediation-facts`** drops the saved inputs, and with them the plan's links. Such a run validates and
  replays. A later `enrich` with the flag asks the registries and the saved inputs again.
- **No request.** In a new run only packages that the run has looked up already are asked.
- **Python** has no links: its current actions were judged on the current environment.
- **Limit: a conflict with PHP.** A Packagist release can state `"conflict": {"php": "<8.4"}`. Audit saves only that the release has
  a conflict it cannot use. Without an entry for PHP under `require` the need is "not read". With one, that entry is the need, and
  the conflict is not seen. To see it, the reader would have to save it. None of the 35,376 releases in the local cache of Packagist
  answers has such a conflict.
- Composer and Python projects have no rows in `dependencies.jsonl` yet. For them repair 2 is proven on made-up projects only.

New runs of six samples. "Before" is the build before this slice, on the same saved answers:

| Sample | Steps not known, before and after | `remediation.json` |
|---|---|---|
| vuln-symfony | **2 of 23 → 0** | Two actions lose their link to the new PHP |
| DVWA | 1 of 1 → 1 | The same |
| capital `frontend` | 53 of 75 → 53 | The same |
| juice-shop, `frontend` | 0 of 36, 0 of 12 → the same | The same |
| vuln-nextjs | 0 of 7 → 0 | The same |
| ThreatByte | No ordered plan | The same |

`dependencies.jsonl` is the same in all six. Of the nine saved runs of 03d-2, eight replay to the same `remediation.json` as saved and
to the same `dependencies.jsonl` as with the build before. The replay of vuln-symfony stops with the message above. With
`--reevaluate` only vuln-symfony changes, 2 → 0.

### Built: 03f-1 on 2026-12-29

By Claude Opus 5.6. What was decided while building, beyond [what is saved](#what-is-saved):

- **The project's own exact pin and its floor keep the value of today.** Composer takes a platform value `8.1` for the release
  8.1.0, and a row in the run keeps only the line of a floor.
- **The image of a CI job** (`container:`) counts as CI.
- **PHP extensions** with the version of the declared PHP move with PHP to the stated version.
- **The warnings "Node floor" and "Python floor"** speak of the pin or the floor of the project, never of an image.
- **What was not read** closes its place and each later one. Without that the plan would take another version as if it were the only one.
  [The rule](#what-was-not-read) is of the repair.
- **A byte order mark** at the start of a Dockerfile is skipped, as Docker does.
- `python_current_conflict` ended the search until 03f-3. The limit itself stays.

### Repaired after the first review

By Claude Opus 5.6, on 2026-12-29. The review found three ordinary inputs that gave a wrong version, a file that vanished and two
missing tests. It also asked what several images of one role mean.

| Finding | Before | Now |
|---|---|---|
| Several versions in one step, one on each line ([#828](https://github.com/zazzcode/zazzles/issues/828)) | `3.9` and `3.10` became the release `3.93.10`, and CI stated it | They stay apart: `3.9 3.10`. That names no single version, so CI states nothing, also when both are of one line. It is the rule that Java had. The branch on Java in `readSetupSteps` is gone, and Java's rows are the same |
| A setup step without a readable version | It vanished, and the version of another job won | It has a row, or its workflow is named as not read in full |
| An unread version file | The next place won | [One rule](#what-was-not-read). It replaces the two special cases of `ask` and the record of gaps. `Stated` says which place was closed. Then `statedRuntime` keeps no pin that stands beside an unread file, and takes the floor |
| An image file or a workflow whose name has a colon | It vanished | `runtime_discovery_limit` |
| Recommendations for PHP on the stated version | No test | `TestRecommendationsOnTheStatedPHP` |
| The name of the file in the report | No test | `TestReportNamesTheFile` |
| `node:$V` or `node:latest` beside `node:22`, of the same role | 22 | Nothing |
| `.nvmrc` with `22.1.0` beside `.node-version` with `24`. Found by the builder, repaired by the lead | 22.1.0, although the place states nothing | The next place, else the floor. `statedRuntime` keeps a pin only when its place states it. Composer's platform value stays. After `runtime_declaration_cap` a pin whose row is missing gives the floor |

**Measured again** on the nine samples, with new runs: version, kind, file and place are the same as in the table of [what changes](#what-changes-measured), and
no declaration came or went. DVWA has the only unread file. Its `Dockerfile` ends with a line that goes on (`\`). It names `php:8-apache` and
its workflows name no PHP, so the version stays not known.

**No other test and no other saved file changes.** In the tests of this slice only the helper `capturedAt` changed: it now refuses a link
and a large file, as Audit does.

### Repaired after the second review

By Claude Opus 5.6, on 2026-12-29. Two reviews found the same kind of gap: something that names a runtime was dropped, and the next place
gave a version. So this repair has one rule and no patch for each finding. **Whatever names a runtime, or is a place that can name one,
leaves a declaration or a limit.** A declaration that names no single version states nothing.

| Question | Where it is answered |
|---|---|
| What are the name, the tag and the digest of an image? `${…}` is one piece, with every colon and at sign in it | `SplitImage` in `platform/discover.go`, for all callers |
| Does the text say which image it is? If not, the image can be any, and the file counts as not read | `ImageName` and `unresolvedImage`, the one path for Dockerfile, Compose and the image of a CI job |
| Is it the official image of the runtime? | `officialImage` in `lifecycle/containers.go` |
| Does Compose build the image, or take it from a merged block? | `composeServices` in `platform/discover_yaml.go` |

| Finding | Before | Now |
|---|---|---|
| `shop/php:1.2.0` | PHP 1.2.0 | A row without a version |
| `image: shop/node:20.1.0` beside `build: .` | Node 20.1.0 | No source. The Dockerfile counts |
| `node:${V:?set it}` | It vanished, and another image won | A row without a version |
| Two images that disagree, or `node:latest`, after an earlier stage `node:22` | 22, from the earlier stage | Nothing from the images |
| A workflow with the name `docker-compose.yml` | Read as Compose, and its steps vanished | The folder decides first |
| `include: ${{ … }}` beside a matrix with one version | That version | CI states nothing |
| `Actions/Setup-Node` | It vanished | Read. GitHub ignores the case |
| `pdm.lock` with several lines | The first target | Nothing, when they differ |
| `<<: *common` in a service, without an image | The place was closed | It closes only when it is no block. Until the [third review](#changed-after-the-third-review-one-question-about-images) also when the merged block had an image and there was no `build` |
| Found by the builder: `${IMAGE}`, a key that stands twice, a job whose name cannot be saved, `FROM` in a form that Audit does not know | It vanished | The file counts as not read |
| Found by the builder: `ARG V=18`, then `ARG V=$X` | 18 | No version. The earlier default does not hold any more |
| Found by the builder: `engines.node` that is no text | It vanished | `runtime_declaration_unreadable:package.json` |

**Decided by the lead after this repair,** and built:

| Case | Before | Now |
|---|---|---|
| `web/.nvmrc` with `lts/*`, or empty, below a `.nvmrc` with `18.19.0` | `web` uses 18.19.0 | The nearest directory with a version file governs, one rule for the three languages: `ask` in `stated.go`. `TestNodePinWalkFollowsBinding` of `stage` wants the row of the pin above, so it stays in the run |
| `ARG V=18`, and Compose passes `V: 22` | 18 | No version from this image: `readArguments` in `platform/discover_yaml.go` and `passes` in `discover_docker.go`. Dockerfiles are read after the walk, when the arguments of all Compose files are known |
| `public.ecr.aws/docker/library/node:18` | No version | 18 |

**The tests** are one table of forms, run for the three languages: `stated_forms_test.go`. Each form stands alone and beside a file that
names another version. Full runs that replay are in `runtime_sources_test.go`.

**Measured again** on the nine samples, with new runs of the old and the new code: every declaration, image, version, kind, file and place is
the same.

### Changed after the third review: one question about images

By Claude Opus 5.6, on 2026-12-29. Three reviews found the same kind of fault: an image of one role hid another image of the other role in the
same directory. By the [stop rule](../../../standards/design-principles.md#4-nothing-fragile) the approach changed, and no form was added.

| Finding | Before | Now |
|---|---|---|
| `Dockerfile` builds with `node:18` and serves with nginx, `Dockerfile.dev` or a Compose service has `node:24` | 24, and a step that needs Node 20 was "enough" | Nothing from the images. [One question](#which-image-belongs-to-a-project), decided by the owner. The places `image_runs` and `image_builds` are one, `image` |
| A shared Compose block with the image of another product | The place was closed | The image is read like any other, also behind an alias. It is in the table of platform images too |
| `PHP_VERSION: 8.4` without quotes in Compose `args` | It could be any version | It is `8.4`. The value counts when the number, written again, is the same text: `passArgument` in `platform/discover_yaml.go` |
| A run with more than 2,000 rows of images, and images that Compose builds | Its own replay was refused | It replays. An image of Compose that no saved row names is left out when the rows are made again: `containerDeclarations` in `validate.go`. The run needs no new field |
| `<<<` in a `RUN` line | The Dockerfile was not read in full | It is no heredoc |
| A version of 300 digits in a matrix | The run ended without a plan | The row has its line only |
| A local path as the name of an image | The run was refused by its own check | The file counts as not read |

**Kept:** the build arguments of all Compose files of the repository count for each Dockerfile. That errs on the safe side: an argument of the same
name for another product, or one Compose file that cannot be read, takes the version from an image whose version is an `ARG`. An `include` that repeats the value of a matrix also
still counts as another value.

**Not solved by this rule:** only the nearest directory is asked. With `node:24` in `app/compose.yaml` and a production `Dockerfile` with
`node:18` in the root, `app` has 24, and 18 is listed.

**The tests:** `TestImagesOfADirectory` for the three languages, and full runs that replay in `TestImagesOfADirectoryInARun`.

**Measured again** on the nine samples, with new runs: every declaration, limit, image, version, kind and file is the same.

## A runtime near its end of life

**EOL, end of life:** the day after which the runtime gets no security fixes.

The owner, 2026-12-29: "if EOL in 3 months is the setting, we do not force it in the plan till then"; "remember we run this every night so
once upgraded we are good"; "maybe that is the one best plan"; "that is why we need the setting and maybe defautl is 6".

### The rule

One plan and one rule for every runtime. It compares dates and never the name of a runtime. "The limit" is the setting, 6 months.

| # | Case | The plan |
|---:|---|---|
| 1 | The EOL of today's line is later than the limit | No upgrade of the runtime, also no optional one. Exception as today: a step needs a newer line. Then the upgrade is there for that step |
| 2 | The EOL is within the limit, or has passed | The upgrade is a normal step with a pull request of its own. The owner merges or closes it like every other one |
| 3 | The version is not known, or its line has no date and the publisher does not say that it ended | No upgrade. The page says what is not known |

**Where it stands:** right after the updates and on top of them, before the major upgrades and the forced versions. Its pull request is
ready only when all tests of the application pass on the new version. The owner, 2026-12-29: "I think as a rule we want to bump the
runtime earlier and verify all tests still pass". [03c](implementation-plan.md#the-specifications) owns this order and the labels.

**The target** is the smallest supported line above today's whose EOL is later than the limit and which the locked packages accept.

- When a copy stays open there only because its fixed release needs a newer line, Audit tries the next line. It takes the smallest
  line that clears the most.
- When no line has an EOL later than the limit, the target is the newest supported line, and only if its EOL is later than today's. Else
  there is no upgrade, and the page says that no line has longer support.

**The audit of the next night does not ask again.** A line is due when its EOL is within the limit, and a target must be beyond it. So the
new line is not due. In the case of the newest line, no other line has a later EOL.

"Supported" stays as today: released, not ended, and for Node a line with long-term support.

### What it gives

On 2026-12-29, with the order of 03f-1 and 6 months, measured on the saved runs:

| Project | Today's line | Upgrade in the plan | Before |
|---|---|---|---|
| capital `frontend` | Node 18, ended 2025-04-30 | **24.x**, for 5 forced versions too | 26.x |
| vuln-symfony | PHP 8.1, ended 2025-12-31 | **8.3.x**, no step needs it. 8.2 ends in two days | 8.6.x, "Optional" |
| capital, Damn-Vulnerable-GraphQL-Application | Python 3.9 and 3.10, ended | 3.11.x as the target. No ordered plan yet | 3.15.x |
| juice-shop, both; vuln-nextjs | Node 24, until 2028-04-30 | None | 26.x in juice-shop |
| DVWA | Not known | None. By the rule, not tried | 8.6.x, "Optional" |

- **Audit judges the releases on the target** (`evaluated`), so the counts are for Node 24 and not for 26. In these samples steps, planned
  pull requests and cleared copies are the same as on the newest line.
- **Node 22** ends on 2027-04-30, four months away. A project on it gets the upgrade to 24.x today. juice-shop without 03f-1 shows it.
- **Node 24** ends on 2028-04-30. From 2027-10-30 on, an audit plans the upgrade to 26.
- **A date can move the target from one night to the next.** PHP 8.3 is the target until 2027-06-30, then 8.4.

On paper, for runtimes with other support periods:

| Runtime | With 6 months |
|---|---|
| Each line has a year of support and a new one comes every half year, as for Go | On the day of a new line, the one before has six months left: one upgrade for each release, about twice a year. On the newest line there is none, also when the next one comes late |
| The same with a limit of 12 | No line is ever beyond the limit. The newest is the target from an older line, and from the newest there is none. So no nightly request |
| Long support, and packages that drop old lines early, as for Python | An upgrade once in some years. A step that needs a newer line brings it earlier, by the exception |

Audit does not cover Go, and this contract does not add it.

### The setting

In the target's `.zazzles/settings.yaml`, which Audit reads today for `reports.default_view`:

```yaml
version: 1
runtime:
  upgrade_months_before_eol: 6
```

- **One number.** It is the limit for today's line and the support that the target must have beyond it. Two numbers could make a target
  that is due on its first night.
- **A whole number from 1 to 24.** Above 24 most lines never qualify. An ended line is always due, so there is no value for "never".
  Without the file or the key it is 6.
- **An invalid value stops the audit,** as an invalid file does today. The message names the key and the range.
- `plainValues` in `internal/sensitivefields/read.go` refuses every number but `version: 1`. `Decode` MUST accept a plain whole number
  for the keys that its caller names, `version` and `upgrade_months_before_eol`, and for no other. The lists of sensitive fields, which
  `parse` reads, keep the strict rule.
- **An older tool stops at the new key,** both Audit ("invalid .zazzles/settings.yaml …") and the installed Agent ("invalid or missing
  .zazzles/settings.yaml logging policy"). So update both before adding it.
  [saved-audits.md](../../../../docs/audit/guides/saved-audits.md) warns of that for `reports`, and gets the same words for `runtime`.

### What is saved for it

`raw/run.json` gets `"runtime_upgrade": {"months_before_eol": 6}` in every run. The number comes from the settings of the target, so it
MUST be saved. [Old runs](#what-is-saved) need no protection.

- **A replay** takes the number from there and never reads the target.
- `--reevaluate` keeps a saved number and takes 6 when there is none. Another number needs a new audit.
- The evaluator becomes 15, once for 03f-1 and 03f-4. A run of another number is refused without `--reevaluate`.

In `remediation.json`:

| Field | Now |
|---|---|
| `recommended`, `recommended_eol` | The target of the rule. The Agent, the digest and the plan read it already |
| `recommended_reason` | The new word `enough_support`, or `newest_maintained` when no line is beyond the limit |
| `fallback` | Not written. Its twelve months are fixed, so it is not the source of the target |
| `newest` | Optional: the newest supported line and its EOL, when it is not the target |
| `upgrade` | `ended`, `within_limit`, `needed_by_step` or absent. The plan makes the pull request only when it is there |

The record of the plan gets the optional `line_eol`, `target_eol`, `newest` and `upgrade` in its entry of the runtime. Its number stays.

### What the page and the reports say

**The step** is a normal numbered step with the marks "recommended" and "Decision required". For Node 22, in the words of the approved mockup
and of [03c](03c-one-upgrade-one-request.md) D-4:

| Place | Text |
|---|---|
| Card | "Node 22.x → 24.x, because support of Node 22.x ends on 2027-04-30." Then, when a step waits for it: "sanitize-html needs it too." |
| Step | "Support of Node 22.x ends on 2027-04-30, in 4 months." When it has ended: "Support of Node 18.x ended on 2025-04-30." |
| Trade | "Your builds and servers then run on Node 24.x. All tests of the application run on it first. No merge if they fail." |
| Merge | "Node 24.x gets security fixes until 2028-04-30." And, when the newest line is another one: "Node 26.x gets them until 2029-04-30." |
| Close without merging | "you stay on Node 22.x, without security fixes after 2027-04-30." Then what happens to the pull requests that stand on it, in the words of 03c, and how many fixes are lost, from the credits of the record |

**Between a year and the limit** the reports warn and the plan has no upgrade. "ending" keeps its meaning, less than a year, in every report,
also with another setting. The page (under "Warnings requiring attention") and `digest.md` then say the following, for a line that ends
on 2027-10-31. `report.html` has the first sentence only, because it leaves the plan to the page:

> Python 3.11 gets security fixes until 2027-10-31. The plan has no upgrade yet. Audit adds it 6 months before that day.

`findings.runtimes` keeps its rows, with the status and the end of each line. Since [03f-6](#built-03f-6-one-target) a row names no line to move to.

**"Optional" has no case left.** An upgrade is planned because of its date or because of a step. [03c-1](03c-one-upgrade-one-request.md) took the word
away, because an upgrade with a number cannot be optional. An older record can still have an upgrade that no step needs. Its box has a number too, and says "Nothing is stacked on it, so you
can close it alone."

### Built: 03f-5 on 2027-01-01

By Claude Opus 5.6. The implementer decided these points. **The owner has not seen them yet.**

- **The words** are those of the approved mockup and of 03c D-4, which came after the first draft of the table above. The table now has them.
- **An upgrade is due** when the record says `ended` or `within_limit`. Only then the page has the tag, the reason in the card and the months.
  One that only a step needs keeps "needed by …". A record without `upgrade` keeps its page.
- **The months** are whole calendar months from the time at which the run looked, in UTC. They follow the rule of 03f-4: an end that is known by its month
  counts from its first day, and a shorter month ends with its last day. Under one month, after the end and without a time, no number stands there.
- **The tag goes away** when the pull request is merged or closed, as "Decision required" does.
- **Between a year and the limit** the record gets the optional `support[].upgrade_months`. Only Audit knows the setting, and the page reads the
  record alone. `UpgradeWaits` decides it for the digest and the record, and `NoUpgradeYet` writes the sentence for both. Both ask it about the baseline of `BesideSet`, which has the order that a set of versions for the pins gives.
- **`support[].fallback` stays.** Without it the older sample records lose their line "Another supported line", and that has nothing to do with the two dates.
- **No mockup is drawn again.** Of the three, no record says why its runtime changes, so their pages are the same byte for byte.
- **The ten published plans keep the number 6.** Only the saved runs can make them again, and those are not published. So
  `TestAuditPlanningGallery` reads each one under today's number, in memory, and compares the page under the hash of the published file. Seven
  pages are the same byte for byte. Three have the new texts. The next new sample runs bring the new number.

### Rejected

- **"Upgrade" and "Stay" side by side, or a second stack for "Stay".** The owner chose one plan. In capital and vuln-symfony the second
  side had no pull request of its own.
- **A value for each runtime.** Six months also fits a runtime with a year of support. Nobody needs more yet.
- **The newest line as the target.** It asks for more change than the date does.

### The text of the guide for the setting

Below [the order](#the-text-of-the-user-guide) in `docs/audit/guides/maintenance.md`:

> **When Audit plans an upgrade of the runtime**
>
> EOL, end of life, is the day after which a runtime gets no security fixes. Audit puts an upgrade of Node, PHP or Python into the plan
> 6 months before that day, and when the day has passed. The target is the smallest supported version line with more than 6
> months left. After you upgrade, the next audits do not ask again until that line comes near its own EOL.
>
> A fix can need a newer runtime earlier. Then the upgrade is in the plan for that fix.
>
> To change the 6 months, add this to `.zazzles/settings.yaml` in your project:
>
> ```yaml
> version: 1
> runtime:
>   upgrade_months_before_eol: 3
> ```
>
> Use a whole number from 1 to 24. Update all installed Zazzles tools first: an older one stops at a setting that it does not know.
> A saved run keeps its number, so a report that you build again does not change.
>
> The reports warn a year before the EOL, whatever you set here.

### Built: 03f-4 on 2026-12-29

By Claude Opus 5.6, on `planner-runtime-eol`. The rule is `Target` in `audit/internal/freshness/runtime_target.go`. What was decided while
building:

- **A target is saved also when no upgrade is planned.** Only `upgrade` says that the plan has one.
- **The locked packages refuse each line with enough support.** The target is then the newest of them, as before, with
  `no_compatible_maintained_line`, or `recommended_below_locked_minimum` when a package needs a newer line than that. The Agent treats
  the two as before. `every_maintained_line_excluded` is not written any more: it said the same.
- **At most three lines** are evaluated for one project, for every runtime. The limit `projection_lines_bounded` says when more were left.
- **A version that is not known.** Audit still judges the releases on the target, and moves to a larger line for a step. The actions that
  need that line have `current_runtime_unknown` and no prerequisite, because the plan has no action to name. The Agent keeps them
  dependent.
- **Python needs a bound version for the exception.** Audit knows that a Python fix needs a newer line only when the lockfile binds one
  version, as `==3.12.4` does. Without that, a Python with enough support gets no upgrade for a fix. That is as before.
  Since [13-3](13-python-version-set.md#d-7--one-evaluation-for-the-steps-and-the-counts) a known version of the project is enough.
- **A sentence more** in the reports: "No supported version line has longer support, so the plan has no upgrade."
- **The Agent refused the key `reports`,** which Audit reads since it exists. It now accepts `reports` and `runtime`, with the one list of
  keys that Audit has.
- **Left for later:** the reading and showing of `fallback` in runs of older builds. New runs never have it. 03f-6 took it out.

**Measured** on the nine samples, with new runs before and after on one cache: the table of [what it gives](#what-it-gives) holds. DVWA
goes to 8.4.x, because a fix needs `>=8.4.1`, and loses its runtime pull request. In every other project the steps, the planned pull requests,
the cleared copies and those left open are the same. Each new run replays to its own bytes, and each run of evaluator 14 is refused.

### Repaired after the review of 03f-4

- **The upgrade needs no vulnerable package.** Before, only a project with a recommendation had a plan. A project with a due runtime and
  nothing else to plan now gets a plan with the upgrade alone, and its pull request after the one of the tests. That includes a project
  whose vulnerable packages have no fix. `planUpgradeAlone` does it for every runtime.
- **A project whose plan cannot name each open package,** as capital `.` with its pinned Python packages, or one that was not audited,
  gets no such plan: a plan that names only the runtime would read as the whole. Saved is: no `upgrade`, the target as before, and the limit
  `upgrade_without_order`. The reports then say: "Python 3.9 has had no security fixes since 2025-10-31. The plan has no step for the
  upgrade to 3.11.x, because Audit found no order for the updates of this project."
- **No report is silent about an ended runtime.** With the upgrade in the plan, the same place says "The plan has the upgrade to 24.x."
- **A Python line that is not due is projected on itself,** whether it ends within a year or later. So the plan keeps the updates in
  order. Before the slice a line with more than a year of support had no ordered plan, and now it has one when a lockfile gives
  recommendations. Pinned packages still have none. 13-3 took this projection out: the first check now knows the version.
- **`projection_lines_bounded`** comes from one function for all runtimes.
- **Only two keys take a number** in the settings.

### Repaired after the second review of 03f-4

- **A Python line that is not due has its updates in the plan.** The projection on today's line found them and the code then dropped them,
  because it kept only updates of a newer line. PyPI releases that state `Requires-Python` are judged only there, so most plans were empty.
  They are now steps like those of an ended line, without the upgrade and with no basis `projected`. The special path is gone.
- **An upgrade alone is a plan only when the plan names each vulnerable package that stays open, or none is open.** `planUpgradeAlone` asked
  whether Audit had found a release. Pinned packages without a fix, with a private index or with a registry that was down looked like
  "nothing to update". It now compares the vulnerable packages with `remaining`. A lockfile of Node, PHP or Python gives that list, pinned
  packages do not. The step table asks the same.
- **An npm lockfile of version 1** and each other lockfile of Node that Audit does not read: the project had no baseline at all, so no view
  named an ended runtime. It now has one when it was audited. npm gives no version for a vulnerable package of such a lockfile, so that
  project is "not audited", and the reports say so in place of the runtime. Such a file states no `engines`, so the report says "Runtime
  impact could not be read from the lockfile".

### Known after the third review of 03f-4

- **The counts of a Python that is not due can be wrong.** The steps come from the projection on today's line. `covered`, `remaining`,
  `cleared` and the severity at the end come from a check without a known version. So the page can say "Fixes 0 of 2" and "is blocked" beside
  a right step. With `requires-python = "==3.12.4"` in the lockfile the counts are right.
- **Two releases for one package.** Today's result and the projection can choose different ones. The record then has no plan, with the
  reason `plan_not_placed`. It needs a later release that states no `Requires-Python`, and no real project is known to meet it.
- **Both are repaired with [13-3](13-python-version-set.md#d-7--one-evaluation-for-the-steps-and-the-counts)** on 2027-01-01.
- **An ended Node whose only vulnerable package is an extraneous entry of the lockfile** gets no upgrade. The digest says that Audit found no
  order, and the record says `nothing_affected`.

### Built: 03f-6, one target

By Claude Opus 5.6, on 2026-12-29. After 03f-4 the rows of `findings.runtimes` still suggested a line by the old rule, the newest one,
with a fallback of twelve months. One report named Node 26 in one table and 24 in another.

- **A row suggests nothing any more,** for every runtime. It has the status and the end. The rows know neither the locked packages nor the
  projection, so a second answer there could always differ from the target of the recommendations. Only the runtime baseline in
  `remediation.json` names a target.
- **The old rule is gone:** `Choose`, `Recommend`, the fallback, its twelve months and its limits, and the views of all that in runs
  of older builds.
- **The algorithm of the rows is `audit-lifecycle-2`.** A bundle with the older number is refused with the advice `--reevaluate`, and that
  derives its rows again. The pages of the gallery are drawn from saved JSON with the old fields, which that reader ignores.
- **Old runs are not supported,** by the owner's decision. Query, compare and report check a saved run against the schema, and a row with
  the old fields breaks it. The message then says, from one function (`otherBuild`): "Another build of Audit made this run: run the
  audit again, or use audit ingest --raw with --reevaluate."
- **`report.html` names the target of the baseline only.** Its table of checks called the version on which the packages were judged a
  target: today's version of a Python project, or of a runtime that is not due.
- **Left:** the plan's record keeps `support[].fallback`, always null, and the page its line "Another supported line". The field
  is required there. [03f-5](#built-03f-5-on-2027-01-01) kept it too.

Without `--remediation-facts` no report names a line to move to.

### Built: 03f-3 on 2027-01-01

By Claude Opus 5.6. The implementer decided these points. **The owner has not seen them yet.**

- **Pins that disagree.** The rule is that all files of one place name one line. Composer's platform value is the only exception, as
  [data in the table](#language-specific-conditionals). For Python the nearest `.python-version` is compared with the lock, also when it stands in a directory above.
  Node compares only files of one directory. That difference is older than this slice.
- **PHP that the project turned off** stays not known beside a measured release, as [rule 5](#the-order) says.
- **The digest says** ", from a measured release", with the words of the page. Before, it named no source there. The page needed no change.
- **The Agent.** Audit plans no upgrade when a measured release has enough support. So `floor_only` can no longer come from a planned upgrade.
  It now follows from two facts: the measured release is today's version, and the project's own floor is `eol`. An `eol` version file still gives
  `required`. The card then names the line of the measured release as the target, and not `runtime.recommended`. Else the Agent would upgrade
  an application for which Audit plans nothing.
- **The evaluator stays 16 and the plan's `algorithm` 7.** 16 is in no release yet, and
  [the rule](../../../../docs/contributing.md#is-it-a-rule-and-which-layer) asks for one raise before the next one. The plan reads the same
  evidence by the same rules. A run of evaluator 16 from before this slice, with a measured release or with pins that disagree, is refused with the advice to run the audit again.
- **After the first review:** [files that are ahead of what runs](#the-order), the lowest of several measured releases, and no floor beside
  pins that disagree. The review showed a target below the version files, and an upgrade that was merged already. The state of the Agent is then `none`.
- **A range without a lowest version states nothing.** `*`, `<8.3` and `!=3.10.*` allow version 0 too. PHP and Python then got the oldest
  version that Audit knows, such as 5.3.0, and with it an upgrade and its reason. Node said already that the version is not known. Found by the
  second review of 03f-2, and repaired here because it changes what the plan is made for. The evaluator stays 16 for the reason above.
- **The card stops at the measured line only while its support is long enough.** It compares the end of support with the months of the setting. The
  limit `upgrade_without_order` alone does not say that an upgrade is needed: Audit sets it a year before the end.
- **After the third review, one simple rule.** The second and the third review found more forms of one problem: what does a file in another place say
  about the target, and about the upgrade? The repair after the second one asked every file of the project. It moved a target to a PHP that no file
  names and that the locked packages refuse, and it brought a merged upgrade back. The
  [stop rule](../../../standards/design-principles.md#4-nothing-fragile) asks for another approach then. So that repair is gone. What is left: the newer one of what
  runs and what the files state counts. Only pins that disagree are compared with each other. [issue #1125](https://github.com/zazzcode/zazzles/issues/1125) has the limit.
- **Known: Composer and a measured PHP.** Audit judges the steps on the measured release. Composer still obeys `config.platform.php`. With 8.1.27
  there and 8.4.2 measured, a step to a release that needs `^8.2` reads as possible, and Composer refuses it until the value is raised. The guide
  and the card say so, and the page lists the value under "Not used, and different". [Decision 9](#decisions-for-the-owner).

## The text of the user guide

This section goes into `docs/audit/guides/maintenance.md`, below "Check runtime support".

> **Where Audit looks for the runtime version**
>
> A plan depends on the Node, PHP or Python that you use today. Audit looks in these places, from top to bottom. The first one that
> names a version wins. The report and the plan name the file.
>
> | | Place | Node | PHP | Python |
> |---|---|---|---|---|
> | 1 | A version that you measured | `--runtime-evidence` | `--runtime-evidence`, `--php-runtime-evidence` | `--runtime-evidence` |
> | 2 | A version file or setting | `.node-version`, `.nvmrc` | `config.platform.php` in `composer.json`, `platform-overrides` in `composer.lock`, then `.php-version` | `.python-version`, `Pipfile.lock` |
> | 3 | The images in your Dockerfiles and Compose files | `node:…` | `php:…` | `python:…` |
> | 4 | GitHub Actions | `actions/setup-node` | `setup-php` | `actions/setup-python` |
> | 5 | The lowest version that you support | `engines.node` | `require.php` | `requires-python` |
>
> - **Your project's directory comes first.** For version files, images and `engines.node`, Audit then looks in the directories
>   above it. An image in a directory below the project is listed and not used.
> - **An exact version is best.** `node:18.5.0` is compared as it is. `node:18` counts as the newest Node 18, because a new build
>   gets that one. If your image is old, build it again or name the exact version.
> - **Some names say too little:** `latest`, `lts/*`, `php:8`, `python:3`, an image of your own such as `shop/node:18`. Audit goes on
>   to the next place. Only the official image counts: `node:18`, also from another registry, as in `registry.example/node:18`.
> - **Two files in one place that disagree** say nothing. Audit goes on to the next place. An example is a `Dockerfile` that builds with
>   `node:18` beside a `Dockerfile.dev` with `node:24`. Of one Dockerfile the last stage counts, and the earlier ones when the last one is
>   something else, such as nginx.
> - **A file that Audit cannot read stops the search,** because it can name any version. Examples are a `.nvmrc` that is a link, a
>   Dockerfile that is too large, an image that is only a variable, and a setup step without a version. Audit then uses only the lowest version that you support, or
>   the one that you measured. The run names the file.
> - **Another place names another version?** Audit lists it beside the result. It never mixes two places.
> - **Nothing found?** The plan says that the version is not known. Name it in a version file, or measure it on your server and pass
>   it with `--runtime-evidence`.

Until 03f-3 the measured version stood last in this table. The guide as built also says that a record gets old, what two measured lines do,
and that Composer obeys `config.platform.php`.

`docs/audit/reference/rules/runtime.md`: "Runtime floor" becomes "The runtime of a project", with [the order](#the-order), its seven
rules, [the table of images](#which-image-belongs-to-a-project) and [the table of lines](#a-line-and-an-exact-release). The sentences
"Container files and CI do not change the binding" and "The binding never uses the Node version a CI step sets" go, and with 03f-3 "Neither
changes the binding". The column for Java goes into the same page, marked "not built". `lifecycle.md` gets a link and no second table.

## Language-specific conditionals

No code compares the name of a language to choose a place. The table has one row for each runtime and place.

| Place in the code | Why it depends on the language |
|---|---|
| The table of the order | Data. The files have different names, and Composer obeys its platform setting. The rule that reads the table is one. `files` names the files that close a place. They follow from what each package manager writes, see [what was not read](#what-was-not-read) |
| `obeyed` in the table of the order (03f-3) | Data, and any language can set it. All files of one place have to name one line, unless the package manager obeys one of them. Only Composer does, so only its two rows have the word. Python has no word of its own: it follows the rule |
| `hasOrder` in `stated.go`, asked by `setupSteps` and `notRead` | No name of a language is compared. It asks whether the table has the runtime. Java has no order yet, so a step without a version gives Java no row and its rows stay as they are. With an order for Java it gives one |
| `runtime != "node"` in `versionFiles`, older than this slice | It keeps rows and decides no version. For Node the table of runtimes also shows the exact pin above a file such as `lts/*`, as `TestNodePinWalkFollowsBinding` of `stage` wants. The version comes from the nearest directory for every language, see [the second repair](#repaired-after-the-second-review) |
| `declared.source == "platform"` in `statedRuntime` | Only Composer has a platform value. It is no version file: Composer obeys it, also when it is only `8` and names no line. The rule for every other pin is that an unread file beside it takes it away |
| `nodeFloor` and `declaredPythonFloor` in `recommendation_runtime.go` | A pin hides the floor in the saved value of today, so each language reads its floor from its own declaration. The rule that uses the floor is one |
| The kind `disabled` and the limit `platform_check_disabled` in `stated.go` | No name of a language is compared. Only Composer can turn its PHP version or its check off, so only its rows have these words. The first ends the search, also when a release was measured: Composer then installs nothing that needs a PHP version. The second says nothing about the version, so the row still counts |
| `containerTag` in `containers.go`, unchanged | `node:18` names a line, `php:8` and `python:3` do not. The publishers number their lines so |
| `nodeBaseline`, `phpBaseline`, `pythonBaseline`, existing | They read the pins and floors of today. Each asks the same function, `statedRuntime`, for the other places. `phpBaseline` then reads Composer's packages again on that PHP, because extensions have PHP's version. When the two pins of Python disagree, `pythonBaseline` asks that function for the places after them, and keeps the limit beside it |
| `declaredNode`, `declaredPython` in `runtime_notes.go` | The two warnings exist for Node and Python only, as before. Each reads the declared pin or floor of its language |
| `CandidateKey` in `freshness`, over the existing `RegistryCandidateKey` | Python and PHP names are saved with their registry, npm names without. The new lookups go through it and compare no name themselves. A name that no registry reader takes has no key, so it is never read as an npm package. The table of ecosystems gives the name that the registry uses (`composer` for `php`) |
| `prerequisiteMatch` in `recommendation_runtime_evidence.go` (03f-0), a table in place of the `switch` that was there | Data: Node and PHP requirements are written differently, so each has its own matcher. Python has no entry, as before: its current actions were judged on the current environment. The rule that reads the table is one |
| `statedNeed` in `digest/targets.go` (03f-0) | It asks for a key and not for a language. PyPI's need is saved under the marker variable that the evaluator binds, `python_full_version`. No other registry has that key |
| `dependencyReasons` and `runtimeSelectors` in `freshness/candidate_registries.go` (03f-0) | Data: the words of the saved inputs, and the two names under which a registry keeps the need of the runtime. The same word means the same for every registry. npm saves no such word |
| The rule for the EOL, `Target` | None. It compares dates and lines from the schedule |
| `supported` in `runtime_target.go`, existing, taken out of `Choose` | Node publishes lines that never get long-term support, and only its schedule has that date |
| `javaRow` in `lifecycle/derive.go` (03f-6), existing | It adds the vendor and the sources of a Java line. The other half of the condition is gone: a Java row had no suggestion, and now no row has one |
| `nodeBaseline`, `phpBaseline`, `pythonBaseline`, a new argument for the line of a step | No new condition. Python gives the rule no locked packages, because its projection judges them, as before |
| `evaluateOnRuntime` for Node and PHP, `projectPython` for Python | The existing split: Python is judged on a projected environment beside today's, because its markers change the graph. Both have the same limit of lines and ask `needsNewerLine`, which compares no name |
| `planUpgradeAlone`, `noteUntriedLines` in `recommendation_runtime.go` | None. They read the vulnerable packages, the plan and the number of lines |
| `NodeEcosystem` in `deriveCopies` of `copy_evidence.go` | Beside the two cases that are there: a Node project has a graph of its lockfile or none, and Python and Composer have graphs of their own. The case without a graph gives only the baseline, by the function that all use |
| `runtimeLabels` in `runtime_notes.go` | Data: how the reports write the three names |
| The Python branch of `runtimeStatus`, existing | A Python specifier needs its own reader. The kind of the value now decides for every language |

With the same declarations, places and schedule, another label of the runtime gives the same choice.

## The slices

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks |
|---|---|---|---:|---|---|
| 03f-0 | `planner-release-requirements` | `planner-audit-data-record` (03d-1) | 22 (built), 1 mirror, 7 fixtures | 03d-2; decision 5 | vuln-symfony has no step that is not known; a new run replays |
| 03f-1 | `planner-runtime-sources` | 03f-0 | 38 (built), 3 mirrors | 03f-0; decision 1; the owner's word for [the list](#existing-tests-and-saved-outputs) | The table of [what changes](#what-changes-measured); a new run replays to its own bytes |
| 03f-2 | `planner-runtime-sources-page` | 03f-1, or the last slice that changed the record | 14, 1 mirror | 03f-1, 03d-1 | The page names the file |
| 03f-4 | `planner-runtime-eol` | 03f-1 | 28, 3 mirrors, 4 saved runs | 03f-1; decisions 6 and 7 | The table of [what it gives](#what-it-gives); a new run replays to its own bytes |
| 03f-5 | `planner-runtime-eol-page` | 03f-4, after 03f-2 | 15, 3 mockups | 03c, 03f-2, 03f-4; the owner has seen a mockup | The step has both dates |
| 03f-6 | `planner-runtime-eol`, a commit of its own | 03f-4 | 27, 3 mirrors | 03f-4; the owner's word for [the list](#existing-tests-and-saved-outputs) | No view names two lines for one project |
| 03f-3 | `runtime-measured-first` | 03f-1, in fact after 13-3 | 25 (built), 1 mirror, 6 fixtures | 03f-1; decisions 2 and 3; the owner's word for the card | Audit and the Agent agree on a measured release |

03f-0 is useful alone. `stage` is correct after 03f-1 alone: the plan uses the version, and the page does not name its file yet.

| Slice | Files |
|---|---|
| 03f-0 | `audit/cli/`: `recommendation_runtime.go`, `recommendation_runtime_evidence.go`, `candidate_evidence.go`, `digest_output.go` · `audit/internal/digest/targets.go`, `records.go`, `input.go`, `classes.go`, `project.go` · `audit/internal/freshness/candidate_registries.go` · the schema of `remediation` (one description) and its copy · new tests `release_requirement_test.go` in `audit/cli`, `target_unread_test.go` and `target_alias_test.go` in `digest`, `runtime_need_test.go` in `freshness` · the seven saved files of repair 2 · `docs/audit/reference/`: `records.md`, `candidate-data.md`, `rules/runtime.md` · this contract, 03d, the index, the plan |
| 03f-1 | `audit/internal/lifecycle/`: `stated.go` (new), `lifecycle.go`, `containers.go`, `normalize.go`, `sources.go`, `validate.go` · `audit/internal/platform/`: `discover.go`, `discover_docker.go`, `discover_yaml.go` · `audit/internal/model/runtimes.go` · `audit/internal/parse/composer/`: `runtime.go`, `copy_graph.go` · `audit/cli/`: `recommendation_runtime_stated.go` (new), `recommendation_runtime.go`, `recommendation_runtime_evidence.go`, `recommendation_inputs.go`, `runtime_notes.go`, `runtimes.go` · `audit/internal/facts/candidate_types.go` · `audit/internal/digest/targets.go`, `header.go` · `audit/internal/report/recommendations.go` · the schemas of the findings, `runtime-lifecycle` and `remediation`, with their copies in `docs/audit/schema/` · new tests `stated_test.go` and `stated_forms_test.go` in `lifecycle`, `runtime_sources_test.go` in `audit/cli`, `line_need_test.go` in `audit/cli` and `digest` · `docs/audit/`: `guides/maintenance.md`, `reference/rules/runtime.md`, `reference/rules/lifecycle.md`, `how-it-works.md`, `reference/candidate-data.md`, `findings-schema.md` · this contract, the index, the plan, one row of [37h](../../audit/37-java/37h-java-runtime-support.md#8-where-shared-code-branches-on-java) |
| 03f-2 | `internal/remediationplan/beside.go`, `record.go` (the number) · the schema of the plan, its copy and its draft · `audit/internal/plansteps/beside.go`, `found.go` · `audit/internal/lifecycle/stated.go` · `internal/planpage/words.go`, `decide.go`, `path.go`, `warnings.go` · new tests `stated_by_test.go` in `remediationplan` and `plansteps`, `runtime_source_test.go` in `planpage`, `runtime_page_test.go` in `audit/cli` · the files of [the list](#existing-tests-and-saved-outputs) · `docs/audit/guides/remediation-plan.md`, `maintenance.md`, `reference/records.md` · this contract |
| 03f-4 | `internal/projectsettings/settings.go`, its test · `internal/sensitivefields/read.go`, its test · `audit/internal/freshness/runtime_target.go` · `audit/cli/`: `run.go`, `ingest.go`, `manifest.go`, `recommendation_runtime.go`, `recommendation_runtime_evidence.go`, `recommendation_python_projection.go`, `recommendation_inputs.go`, `copy_evidence.go`, `candidate_evidence.go`, `digest_output.go`, `query_release.go`, `runtime_notes.go` · `audit/internal/facts/candidate_types.go`, `recommendation_types.go` (a comment) · `internal/remediationplan/record.go`, `check.go`, `build.go` · `audit/internal/plansteps/`: `plansteps.go`, `actions.go`, `beside.go` · `audit/internal/platform/discover_docker.go` (a point of the review of 03f-1) · `agent/internal/codescan/logging_policy.go`, `agent/internal/intake/recommendations.go` · the schemas of `run`, `remediation` and the plan, with their copies · new tests `runtime_eol_test.go` in `freshness` and `audit/cli`, `runtime_test.go` in `projectsettings`, `runtime_upgrade_test.go` in `plansteps`, `logging_settings_test.go` and `layers_test.go` in the Agent, `runtime_without_steps_test.go` in `audit/cli` · `docs/audit/`: `guides/maintenance.md`, `guides/saved-audits.md`, `how-it-works.md`, `query.md`, `reference/`: `rules/runtime.md`, `rules/reasons.md`, `candidate-data.md`, `manifest.md`, `records.md` · `docs/agent/`: `how-it-works.md`, `running-a-remediation.md` · this contract, the index, the plan. After the owner's word `agent/assets/remediate/references/runtimes.md` |
| 03f-5 | `internal/planpage/`: `words.go`, `decide.go`, `path.go`, `view.go`, `warnings.go`, `page.html` · `internal/remediationplan/beside.go`, `next_line.go` · the schema of the plan, its copy and its draft · `audit/internal/plansteps/beside.go`, `found.go` · `audit/cli/plan_output.go`, `runtime_notes.go` · new tests `runtime_eol_test.go` in `planpage`, `upgrade_later_test.go` in `plansteps` · the files of [the list](#existing-tests-and-saved-outputs) · the standard of the page · `docs/audit/guides/remediation-plan.md`, `how-it-works.md`, `reference/records.md`, the README of the samples · this contract, 03c |
| 03f-6 | `audit/internal/`: `freshness/runtime_target.go`, `runtime_schedule.go`, `lifecycle/derive.go`, `lifecycle.go`, `model/runtimes.go`, `remediation.go`, `facts/candidate_types.go`, `digest/header.go`, `markdown.go`, `project.go`, `records.go`, `types.go`, `report/json.go`, `runtime_checks.go`, `runtimes.go`, `report.html`, `results.html`, `report.css`, `plansteps/beside.go`, `schema/validate.go` · `audit/cli/`: `recommendation_runtime.go`, `recommendation_runtime_evidence.go`, `recommendation_runtime_stated.go`, `recommendation_report.go`, `runtime_schedules.go`, `runtimes.go`, `manifest.go`, `enrich.go`, `query.go`, `query_release.go`, `query_runtime.go` · `agent/internal/intake/recommendations.go` · the schemas of the findings, `remediation` and `dependency`, with their copies · new test `runtime_one_target_test.go` in `audit/cli` · `README.md`, `docs/contributing.md`, `docs/audit/`: `findings-schema.md`, `how-it-works.md`, `query.md`, `rules.md`, `guides/maintenance.md`, `guides/saved-audits.md`, `reference/`: `candidate-data.md`, `records.md`, `rules/lifecycle.md`, `rules/reasons.md` · this contract. After the owner's word `agent/assets/remediate/references/runtimes.md` |
| 03f-3 | `stated.go`, `recommendation_runtime.go`, `recommendation_runtime_stated.go`, `digest/header.go` · the files of [the list](#existing-tests-and-saved-outputs) · `agent/internal/intake/lifecycle.go` · `agent/assets/remediate/references/runtimes.md` · the schema of `remediation` (two descriptions) and its copy · new tests `stated_measured_test.go` in `lifecycle`, `runtime_measured_test.go` in `audit/cli`, `lifecycle_measured_test.go` in the Agent · `docs/audit/`: `guides/maintenance.md`, `how-it-works.md`, `reference/rules/runtime.md`, `reference/candidate-data.md` · `docs/agent/`: `how-it-works.md`, `running-a-remediation.md` · the README of the runtime fixtures · this contract, the index |

- **The number of the plan's record rises once,** to 7, for 03f-2 and 03f-5 together. [Why](#built-03f-2-on-2027-01-01).
- **03f-3 and 03f-4** both change `recommendation_runtime.go` and the Agent's `runtimes.md`: one after the other, in either order. 03f-4
  first gives the owner more.
- **One after the other:** 03f-0 and 03f-1 share `recommendation_runtime.go` and `targets.go`, so one follows the other. In 03f-1 the function with its table, the digest and the guide share no file. The binding comes after the function.
  03f-1 shares no file with 03d-1 except `plansteps`, which it does not touch. 03f-2 and 03d-1 both change `beside.go`, the schema and
  `words.go`: one after the other.

## The five questions

1. **Pattern:** one fact is stated in several files of different worth.
2. **Rule and cases:** a fixed order, first usable answer wins, the source is named. An exact image and no pin (capital); a floor beside
   an image of a newer line (juice-shop); images that name too little (DVWA).
3. **Every language:** yes. `lifecycle` owns the rule and its table. No new reader.
4. **Simplest version:** an image only where nothing else is stated. It gives the same 53 answers in capital. Lost would be
   juice-shop, whose plan raises Node for a floor that nobody runs, and an order that a person can read in one table.
5. **Failure:** a wrong choice is seen, because the file and every different version stand beside the result. A place that says too little
   is passed over, and in the end the answer is "not known".

## Acceptance

| # | Slice | Criterion | Evidence |
|---:|---|---|---|
| 0 | 03f-0 | A need in the saved inputs is used for npm, pnpm, Yarn, Python and PHP. A release that was not read is `unknown`, one that asks for nothing is `met_by_current`. A new run replays to its own bytes. A run of an older build whose plan differs is refused with the advice to run the audit again | The new tests, with one table for all registries; replays of the samples |
| 1 | 03f-1 | Each place wins over all below it, for Node, PHP and Python. A measured release counts when no file states a version | `stated_test.go`: one table, each place added from the bottom up |
| 2 | 03f-1 | Each row of [the table of images](#which-image-belongs-to-a-project) gives its answer | The same test and `stated_forms_test.go`, on made-up Dockerfiles and Compose files read by the real discovery |
| 3 | 03f-1 | Two files in one place that disagree, a matrix of several lines, a CI variable, several versions in a step, a step without a version, `php:8` and `latest` state nothing | The same test, for the three languages |
| 3a | 03f-1 | [What was not read](#what-was-not-read) closes its place and each later one, and leaves an earlier version, the floor and a measured release | The same test, for the three languages, and full runs that replay in `runtime_sources_test.go` |
| 4 | 03f-1 | Another label of the runtime gives the same choice | A test that swaps the label with the same rows and table |
| 5 | 03f-1 | Each cell of [the table of lines](#a-line-and-an-exact-release), for the three languages | `line_need_test.go` |
| 6 | 03f-1 | Everything that the order needs is in the run. A run of an older build whose result differs is refused, with the advice to run the audit again | `runtime_sources_test.go`; plain replays of the nine saved runs |
| 7 | 03f-1 | A new run replays to the same bytes, for each place and language. A run in which a row is missing, or `resolves_to` is missing or changed, is refused | `runtime_sources_test.go`; replays of the new runs |
| 8 | 03f-1 | The nine saved runs give the table of [what changes](#what-changes-measured) | Replays with `--reevaluate` |
| 8a | 03f-1 | [juice-shop](#juice-shop-needs-no-new-node): both projects have Node 24 from `Dockerfile`, status `supported`, every step `met`, no runtime action in the plan and no runtime pull request on the page, needed or optional | The replay, and a made-up project with a range, a build image, a distroless image, a matrix, a variable and one job with 22 |
| 9 | 03f-1 | The warning "Node floor" of juice-shop `frontend` is still there | The same replay, and a made-up project |
| 10 | 03f-1 | The guide has the order, and it is the one of the code | A test compares the table of the reference page with the table in `stated.go` |
| 11 | 03f-2 | The page names version and file, each different version, and an unusable name. An old record gives the same page | `runtime_source_test.go`, `stated_by_test.go`, and whole runs in `runtime_page_test.go`, for the three runtimes; the saved records compared |
| 12 | 03f-0, 03f-1, 03f-2, 03f-5 | No existing test and no saved output changes, except the seven files of repair 2 and [the lists of 03f-1, 03f-2 and 03f-5](#existing-tests-and-saved-outputs) | The diff, read by the reviewer |
| 13 | 03f-3 | A measured release wins over each other place. Only when the files state a newer version do they come before it. Of several of one line the lowest counts. Two that name different lines state nothing, and so do two pins, unless all have ended. Then no floor is asked, and no target that the locked packages accept is below the newest pin. Only [the list](#existing-tests-and-saved-outputs) changes | `stated_measured_test.go`, `runtime_measured_test.go` and `lifecycle_measured_test.go`, each for the three runtimes, and the diff |
| 14 | 03f-4 | Each case of [the rule](#the-rule) and of the target, for an EOL one day before, on and after the limit, ended, without a date and with only a month | `runtime_eol_test.go`: one table on a made-up schedule |
| 15 | 03f-4 | The same dates under another runtime's name give the same answer. A runtime with a year of support gets one upgrade for each release and none on its newest line | The same test, over two made-up years of nightly audits |
| 16 | 03f-4 | After the upgrade, the audit of the next night plans none | The same test |
| 17 | 03f-4 | 1, 6 and 24 are read. 0, 25, "6", 6.5 and an unknown key stop the audit. No file and no key give 6 | `runtime_test.go` in `projectsettings`, and `logging_settings_test.go` for the Agent |
| 18 | 03f-4 | A replay without the target gives the same plan. A run of evaluator 14 is refused without `--reevaluate` | Replay tests; the nine saved runs |
| 19 | 03f-4, 03f-5 | Between a year and the limit the reports and the page have the sentence, and the plan has no upgrade unless a step needs it | `TestEndOfLifeSentenceOnTwoDates`: a made-up run, on two dates. `upgrade_later_test.go`, and `TestThePageSaysWhenAuditAddsTheUpgrade` for the three runtimes. `TestThePageAndTheDigestSayWhenTheUpgradeComes`: the same sentence in both, beside a set and with another number of months |
| 19a | 03f-4 | A due runtime is in the plan, the record and the reports without a vulnerable package, and beside those that stay open. When the plan cannot name them, the reports name the date, the target and the reason | `runtime_without_steps_test.go`, for the three runtimes, with replays |
| 19b | 03f-4 | A Python that is not due has the same updates as an ended one, without the upgrade. More than three lines are never left without a word | The same file |
| 20 | 03f-5 | The step has both marks, both dates, and what follows for the pull requests on it. No "Optional" on any page | `runtime_eol_test.go` in `planpage`, for the three runtimes; a search in the pages of all samples |
| 21 | 03f-6 | No view names two lines for one project. A bundle of the older algorithm is refused, `--reevaluate` reads it, and the message says both | `runtime_one_target_test.go`, for the three runtimes, with an upgrade, without one and with one for a step; the nine saved runs |

**Stop and ask** when another existing test or saved output has to change, when a new run does not replay to its own bytes, or when a step of a
sample moves in a way that [the table](#what-changes-measured) does not have.

## Decisions for the owner

| # | Decision | Recommendation |
|---:|---|---|
| 1 | Does an image, or CI, count more than a floor such as `engines`? | Yes. A floor says what is allowed. It takes the raise of Node out of juice-shop's plan |
| 2 | Does a release that you measured count first (03f-3)? It changes two test rows, one saved run of 11 files and the Agent's card | **Yes,** decided by the lead on 2027-01-01, not yet seen by the owner. It is the best proof |
| 3 | Does Python go on to the next place when `.python-version` and `Pipfile.lock` disagree, as Node does (03f-3)? It changes one test row | **Yes,** decided by the lead on 2027-01-01, not yet seen by the owner. One rule for all. Not on to the floor, for Node too: a project whose version files name 24 and 26 does not use 18 |
| 4 | May Audit ask the registry which PHP is in `php:8-apache`? | No. It gives the version of today's image, not of the one that runs, and needs the network |
| 5 | May repair 2 (03f-0) change one word in [seven saved files](#existing-tests-and-saved-outputs) of made-up projects? | **Yes,** the owner on 2026-12-29: "Yes, update them" |
| 6 | Is [the rule for the EOL](#the-rule) right, with 6 months and one number? | **Decided** by the owner on 2026-12-29: "the setting's default should be 6 months. That works for all languages" |
| 7 | May 03f-4 change [22 tests, four saved runs](#existing-tests-and-saved-outputs) and the text of the Agent's card on the target? | **Yes for the tests and the runs,** the owner on 2026-12-29: "Yes, update them". Another test needs a new word: [the list grew](#existing-tests-and-saved-outputs). The text of the card was decided by the lead on 2027-01-01, not yet seen by the owner: the six cards name the smallest line with enough support, and no fallback |
| 8 | May 03f-3 change [five more tests](#existing-tests-and-saved-outputs) that hold the old order themselves? | **Yes,** decided by the lead on 2027-01-01, not yet seen by the owner. No order with the measured release first can pass them |
| 9 | Should Audit keep judging Composer's packages on `config.platform.php` when another PHP was measured? | No for now: one rule for every language. The alternative never names a step that Composer refuses, and hides the fixes that the running PHP allows |
