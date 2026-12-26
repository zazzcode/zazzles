# Audit 38f — The Agent's `coverage` reads a Maven run

[Plan](README.md) · **Branch:** `audit-38f-agent-reads-maven`, on `stage` with
[37d](../37-java/37d-maven-findings.md) merged. It is a sibling of the stack 38a to 38e and needs nothing of it.
**Size:** 28 counted files, 10 of them specification pages of the lane, plus three fixture bundles. The first estimate was 9; the change log says what grew. **Evaluator change:** none. No model is called.

## 0. Capability

`remediate coverage REPOSITORY REVISION BUNDLE` on a repository with a Maven project lists that project. It
replays the run, compares each Maven file that the run read with the file of the commit, and names each vulnerable
package with its advisories. It says that Audit has no recommendations for Maven yet, so planning is held, with
that reason. `remediate inventory` on a repository with Maven projects only says where to go instead.

**Why we need this.** The owner's goal is that `audit run` on the Java samples writes reports and bundles for
the remediation Agent. Phase 1 writes them. The Agent, run on such a bundle on 2026-12-26 with binaries built
from the tree of 37d, does this:

| Command, on verademo's bundle | Answer today |
|---|---|
| `remediate inventory` | An error: "Git revision has no supported locked npm, pnpm or Yarn project" |
| `remediate coverage`, the run made on a `git archive` copy | An error: "replayed Audit capture does not match the requested Git revision". Such a run records no revision |
| `remediate coverage`, the run made on a clone | Exit 0. The run replays. The answer has **no project and no input**, the reason "no recognized committed Python or Composer inputs", and `recommendations_available` false. The 33 vulnerable packages are in no list |
| `remediate coverage --require-recommendations` | Exit 2, with the same answer |

The third row is the gap. An answer without a project reads as "nothing here". This slice makes the Agent say
what is there.

**What a user of the Agent can do with a Maven project after this slice.** Run Audit on a checkout or a clone
of the commit, then `remediate coverage`. The Agent checks that the bundle belongs to that commit, and that
every Maven file of the repository that the run read is the committed one: each module, and each local parent. It names a file that differs, and lists the vulnerable packages with their advisories. A
person or a coding agent can read that list, the report and `findings.json`, and work on the findings by hand.
The Agent does not plan, order or check that work: it has no recommendations for Maven, its texts have no card
for Maven, `audit compare` decides nothing for Maven versions yet, and the signed workflow (`inventory`,
`inspect`, `init`, `check`) does not take a Maven project. That comes with 38a to 38e and
[phases 3 and 4](README.md#later-phases).

## 1. Required reading

- [Plan](README.md): [what the remediation Agent needs](README.md#what-the-remediation-agent-needs), D-29, and
  the [rules](README.md#rules-for-the-implementing-session).
- [37c](../37-java/37c-saved-inventory.md), section 4: the inventory, its modules, `manifest` and
  `manifest_sha256`. [37d](../37-java/37d-maven-findings.md), section 4: passes, outcomes, limits.
- [How the Agent works](../../../../docs/agent/how-it-works.md): what `coverage` promises and what it does not.
- Code to trace, on the tree of 37d, in `agent/internal/intake`: `ReadCoverage` and `diagnosticsForProject` in
  `source_diagnostic.go`; `reconcileComposer`, `composerProjectDiagnostic`, `bindComposerSource` and
  `composerPassDiagnostic` in `source_composer.go`, the model for this slice; `bindPythonDeclarations` in
  `source_python.go`, which reads a declared raw file of the bundle; `addDiagnosticInput`,
  `holdDiagnosticInput` and `orderedDiagnosticInputs`; `projectRun` and `replay` in `capture.go`;
  `recommendations` and `evidence` in `recommendations.go`; `expectedProjects` and `addScope` in `intake.go`;
  the error of `inventory.go`.
- The test to follow: `TestReadOnlyComposerCoverage` in `agent/cli/composer_coverage_test.go`.
- `runProbe` in `audit/cli/maven_test.go`: how a Maven run is made offline. Its registry is given through a
  field of `audit.Env` that is not exported, so a test of the Agent cannot make a Maven run itself.

## 2. Invariants

- **A Maven bundle is never taken for clean or complete when it is not.** A Maven project of the run is in the
  answer of `coverage`, with every library that has an advisory. Its recommendation evidence is never
  `available` in this slice, so `recommendations_available` is false and `--require-recommendations` exits 2.
- **A `pom.xml` is bound by its bytes.** A module counts as bound only when the SHA-256 that the inventory
  holds for its `pom.xml` equals the SHA-256 of the committed blob at that path in the requested revision. A
  project counts as bound only when every module of its inventory is, and every path of the inventory's list `files`.
- **One list, bound by its state alone.** Audit writes down every path of the target that it read or looked for, at the
  place where it reads. The Agent compares that list with the commit and does not ask what a path was for: `read` needs the same
  digest, `absent` needs a commit with nothing there, and everything else is held. So a new kind of file in Audit needs
  no new code here. The `osv-scanner.toml` that the scanner used is the committed one, and a committed one was used; the
  function that binds the sources of a Python pass does this.
- **The border of trust.** The digests protect against damage and mix-ups, not against somebody who writes a new
  bundle: nothing signs a bundle on this way.
- **A supplied inventory is never bound.** Only the level `resolved` can be: nothing connects another one with the
  commit.
- **Nothing is left out without a word.** A committed `pom.xml` that no Maven project of the run names is
  listed as an input that is held, and planning is held for the whole answer. One below a directory named
  `target` is named in the reasons and holds nothing. One in a directory that the diagnostic skips for every
  ecosystem, such as `build` or `vendor`, is not named; the guide says so. A Maven project of the run whose files are not in the commit is listed as
  not expected.
- **Nothing is executed.** The Agent reads the Git objects of the revision and the files of the bundle, and
  replays with the Audit it is built with, as today. It runs no Maven, no scanner and no script, and reads no
  file of a working tree.
- **The signed way is untouched.** `inspect`, `objective`, `outcome`, `init` and `check` give the same answers
  for every request as before. No Maven project can be qualified there.
- The answers of `coverage` for Python and Composer projects keep their bytes for a repository without a
  `pom.xml`.
- No text under `agent/assets/` changes. Those texts need the owner's approval.

## 3. Scope

| Files | New or modified | Change |
|---|---|---|
| `agent/internal/intake/source_maven.go` | New | `reconcileMaven`: the inputs, the binding of each module, the pass, the project of the answer |
| `agent/internal/intake/source_maven_test.go` | New | Section 5, on the fixture |
| `agent/internal/intake/source_diagnostic.go` | Modified | The call after Python and Composer; the sentence that names the ecosystems; the message for a run without a revision |
| `agent/internal/intake/capture.go` | Modified | `projectRun` reads the `inventory` reference of a project |
| `agent/internal/intake/inventory.go` | Modified | The error for a revision without a Node project names `coverage` when the revision holds a `pom.xml` |
| `agent/cli/coverage_maven_test.go` | New | The exit codes of the command, and the message of `inventory` |
| `audit/cli/maven_agent_fixture_test.go` | New | Makes the probe run on a commit, checks that the run records the revision, and writes the fixture when asked |
| `docs/agent/how-it-works.md` | Modified | What `coverage` does for a Maven project, what it does not, and how the run must be made |
| `docs/audit/guides/saved-audits.md` | Modified | One sentence: a run that the Agent shall read is made on a checkout or a clone, because an archive copy has no revision |
| `agent/internal/intake/testdata/maven-probe-run/` | New fixture | The saved probe run, made on a commit |
| `agent/internal/intake/testdata/maven-parents-run/` | New fixture | A saved run of a project whose parents are no modules, with a module that has no file and an `osv-scanner.toml` |
| `agent/internal/intake/testdata/maven-projects-run/` | New fixture | A saved run of two projects, of which a commit can make one |
| `agent/internal/intake/samepath.go` | New | Whether the commit holds something at a path, also in another case or Unicode form |
| `agent/internal/intake/source_composer.go` | Modified | The function that describes a pass serves both ecosystems |
| `agent/internal/intake/source_python.go` | Modified | The function that binds the files of a pass serves both ecosystems |
| `internal/mavenprobe/mavenprobe.go` | New | Commits the repositories of the fixtures, for tests only |
| `internal/mavenlayout/mavenlayout.go` and its test | New | `BelowTarget`, asked by Audit and by the Agent |
| `audit/internal/parse/mavenproject/discover.go`, `audit/internal/run/maven.go` | Modified | They ask `BelowTarget` there |
| `audit/cli/safety_test.go` | Modified | `internal/mavenlayout` is on the list of packages that Audit may import |
| `.zazz/architecture/README.md` | Modified | One row for `internal/mavenlayout` |
| This specification | New | |

**Out of scope:** recommendations for Maven and their place in the Agent's answer; `maven` in the list of
ecosystems whose recommendations are read; the rule for a project without runtime rows; the texts and the
Maven card; `inspect` and the signed workflow; a repository with a Node project beside a Maven project on the
signed way; `audit compare`, `discover`, `relations` and `trials` for Maven; `dependencies.jsonl` and `audit
query summary`, which change with [38a](38a-maven-copies.md).

## 4. Decisions

### The way in

**Decision (D-29, for the owner to confirm).** A Maven project enters the Agent through `coverage`, the way
that Python and Composer have, and not through `inventory` and `inspect`.

**Why.** The signed way pins, for each project, the SHA-256 of a committed lockfile (`expectedProjects`: "requires
a pinned lock SHA-256"), and every later step checks it. A Maven project has no lockfile. Its inventory is
written by Audit and is in no commit, so no Git object can stand for it. `coverage` binds committed inputs to
the saved run without a lockfile, as it does for Python requirements. It also promises less: its answer is
never `qualified`, and it says so. That is the honest level for a project whose versions Audit resolved itself.

**Rejected.**

- The inventory's digest as the "lock" digest of the signed way: it would sign a file that nobody committed.
- The digest of the root `pom.xml` in that place: the versions of a Maven project follow from every `pom.xml`
  of the project, from parents and from Maven Central, not from one file.
- A third way of its own: more to build, and nothing that `coverage` does not give.
- Waiting for phase 4: the owner's goal names bundles for the Agent now.

### What each command does, before and after

"Before" was run with binaries of the tree of 37d on 2026-12-26: on verademo, and on a small repository with an
npm project in `web` and a Maven project in `svc`. "After" is this slice.

**A repository with Maven projects only.**

| Command | Before | After |
|---|---|---|
| `inventory` | Error: no supported locked npm, pnpm or Yarn project | The same error, with one more sentence when the revision holds a `pom.xml`: Maven projects are read with `remediate coverage` |
| `coverage`, the run records no revision | Error: the capture does not match the requested revision | Error that says why: the run records no Git revision; Audit records it only when `--target` is the root of a checkout or a clone whose Git directory it can read |
| `coverage`, the run was made on that revision | Exit 0. No project, no input, the reason "no recognized committed Python or Composer inputs" | Exit 0. The project `maven:<dir>`, its `pom.xml` files as inputs, its pass, its libraries with advisories, and recommendation evidence `unsupported` |
| `coverage --require-recommendations` | Exit 2 | Exit 2, now with the project and the reason in the answer |
| `inspect`, with a request written by hand that names the Maven project and a made-up lock digest | Not qualified: `ecosystem "maven" has no qualified installed-copy intake`, `installed copy evidence is unavailable`; evidence `unsupported`; the libraries are in the strategy part | The same |
| `inspect`, the same request without a lock digest | Error: the project requires a pinned lock SHA-256 | The same |
| Capture and replay behind them | The declared files of the bundle are copied and checked, the inventory among them; the Agent's own Audit runs `query validate` and `ingest --raw` and compares the findings. It passes for a Maven bundle | The same. In addition the inventory is read for the paths and digests of its modules |

**A repository with a Node project beside a Maven project.**

| Command | Before | After |
|---|---|---|
| `inventory` | Lists the Node project. The `pom.xml` is not looked at | The same |
| `inspect`, with that request | The Node project's rows are qualified. The result is not: "unexpected project maven:svc" and "unexpected findings project maven:svc", for each scope. So `objective`, `outcome`, `init` and `check` refuse | The same. See below |
| `inspect`, the run made with `--ecosystems npm` | The same reasons: the run still records the Maven project, as excluded | The same |
| `coverage` | Exit 0. No project and no input: Node is not on this way, and Maven is not listed | The project `maven:svc` as above. The Node project is not listed, as before |

- **The mixed repository on the signed way is not changed, and that is a decision for the owner.** Before
  phase 1, Audit recorded the same directory as an unsupported `jvm` project. A bundle that an earlier build
  of Audit made of the small repository gives the same answer of `inspect`, with "unexpected project jvm:svc".
  So phase 1 did not bring this hold, and it did not lift it. Lifting it means that the signed way accepts a project that it
  cannot pin, which touches what a signature says. It belongs to phase 4, with the owner's word.

### The answer for a Maven project

- **Inputs.** Every committed file named `pom.xml` is an input of the kind `manifest`, outside the directories
  that the diagnostic skips and outside a directory named `target`, where Audit's discovery starts no project
  either. Both ask one function, `BelowTarget` in `internal/mavenlayout`. For each Maven project of the run, the modules of its inventory give the files
  that the run read: the path of each `manifest` and its `manifest_sha256`. Its list `files` gives the
  others, all as inputs of the kind `included_source`, which is a label for the reader:

  | State | Bound when | Else the reason |
  |---|---|---|
  | `read` | The committed blob has the digest | As for a Composer input |
  | `absent` | The commit has nothing at the path, and no directory of it is a link, a file or a submodule. Paths are compared without letter case and Unicode form, because a disk can do so. The path is then no input: there is nothing to show | "the run found nothing here, and the commit holds something at `<path>`", or "holds `<path>`, which some disks can take for the same path or for a directory of it" |
  | `unreadable`, or any other word | Never | "the run could not read this place, for example because of a link, so nothing can be compared with the commit" |

  With `files_not_named` above zero nothing is bound, and a reason of the answer gives the number. The `osv-scanner.toml` beside the root is one of the
  kind `scanner_config`; the row that Python's part made for it is taken over, so that the file has one row. A file that the inventory names is bound when the committed blob has that digest; otherwise it is held with the reason that Composer inputs
  have, "raw Audit source SHA-256 differs from the committed blob". A committed `pom.xml` that no project names, in its modules or its list,
  stays held with no project, `recommendations_available` is false, and the diagnostic's reasons say that a committed `pom.xml` is in no Maven
  project of the run. Why not the Agent's own discovery of Maven projects: it would repeat Audit's rules for
  modules, and the two could disagree without a sign. The files of the commit and the files of the run are
  compared instead.
- **All Maven projects are bound together or not at all.** A project's own list does not show which project it
  belongs to: another `pom.xml` can list its file as a module, and then it has other packages and another scanner configuration. A pass has bound
  sources only when every Maven input of the answer is bound, no committed `pom.xml` is outside every project, no
  project is held as a whole, because it has no inventory or a supplied one, and no project has `files_not_named`. This is enough. A project starts at a `pom.xml` that no file lists, and Audit and the Agent
  have the same rule for the files that can start one. When every start of the commit is in the run, and every file and
  every absent place of the run is as in the commit, then the same files list the same modules, so the projects are
  the same. It costs that one held file or one failed project unbinds every Maven project of the repository. Planning is held for Maven
  in any case. The reason of each pass names every cause: files that are not matched, projects without an inventory or
  with a supplied one, and projects with a path that could not be saved. What the project's own list has comes first. The
  same function decides whether the projects are bound, so no pass is held without a cause.
- **The inventory is read through its declared digest,** as Python's declarations are: the reference of the
  project in `raw/run.json` gives the path and the SHA-256. Of a module, `manifest`, `manifest_sha256` and
  whether it has a package are read; of `files`, the path, the state and the digest; and `files_not_named`. The replay has validated the whole file before.
- **A supplied inventory** (a level other than `resolved`) gives no digest that counts. Its modules, and the
  `pom.xml` of each directory that the run names when it names no manifest, are inputs that are held, with the
  reason that the inventory was supplied. The pass is held with the same reason.
- **Too many files.** Past 1,024 Maven files, the limit of diagnostic inputs, none is listed or bound. The
  projects and their observations stay in the answer, a reason names the limit, and planning is held. The rows
  of a Python or Composer project beside them stay as they are.
- **Expected.** A Maven project of the run is expected when at least one file of its inventory is in the
  commit. One that has no inventory, because it failed before one was written, is listed with its outcome and
  reason; the `pom.xml` of each module that the run names is an input that is held, with the reason that the run holds no
  inventory for the project.
- **The pass.** A Maven project has one pass, with the scope `all`, also in a run with the scope `prod`: the
  scanner runs once and Audit sorts the packages. The pass is `audited` under the rules that a Composer pass
  has: the capture is a run, the pass has no reason, its exit code is 0 or 1, its input is among the project's
  inputs, and the sources are bound. The exit code 128 counts too when the inventory holds no
  package, as in a parent project: OSV-Scanner found nothing to read, and Audit takes that as clean. Node's
  passes have the same exception. Otherwise it is `failed` or `held` with the reason.
- **Observations** are the libraries of the replayed findings that have advisories, by the code that exists.
  Why this matters: `dependencies.jsonl` of a Maven run is empty and `audit query summary` counts no affected
  copy, with `complete` false, until 38a. The findings are the only place that holds what is wrong, and the
  answer of `coverage` repeats them.
- **Recommendations: a planning hold with a true reason.** The evidence of a Maven project is what the code
  gives today for an ecosystem outside its list: the status `unsupported`, the recovery `review_capability`,
  the reason `unsupported_assessment`, and `capture_or_inputs_incomplete` when the project is not bound or not
  audited. `recommendations_available` is then false for the whole answer. This slice changes nothing there.
  Why not "available with no recommendations": that is what a clean project looks like.
- **A cost of that rule, stated.** A repository with a Python or Composer project beside a Maven project
  passed `--require-recommendations` before, because the Maven project was not seen. It exits 2 after this
  slice, also when the Maven project has no finding: its evidence is `unsupported` either way. The answer
  names the project and the reason, and the evidence of the other projects is unchanged in it.
- **No general sentence about Maven's resolution.** The run's own limits, which the answer repeats, say what
  was not read for this project. The guide says what holds for every project.
- **The sentence about inputs** keeps its words: "no recognized committed Python or Composer inputs".

### The two messages

- **A run without a revision.** `coverage` compares the revision that the run records with the one that was
  asked for. A run made on an archive copy records none, and the message of today reads as if the bundle
  belonged to another commit. When the run records no revision at all, the message says so and names the way
  out. Audit reads the revision from the `.git` of its target; the message names the condition, the root of a
  checkout or a clone whose Git directory Audit can read, and three causes: a subdirectory of a clone, a clone
  in the reftable format, and an archive copy.
- **`inventory` on a revision with a `pom.xml` and no Node project** keeps its sentence and adds where a Maven
  project is read.

### The fixture

A test of the Agent cannot make a Maven run: the registry of an offline run is given through a field of
`audit.Env` that only tests of `audit/cli` can set. So the bundle is saved once.

- `TestMavenRunOnACommit` in `audit/cli` copies the probe project into a new Git repository, commits it with a
  fixed author, committer, date and message, and makes the probe run on it with the saved documents and the
  saved scanner output. It asserts that the run records the commit as its revision and that each module's
  `manifest_sha256` is the digest of the committed file.
- With `ZAZZLES_UPDATE_AGENT_MAVEN_FIXTURE=1` the same test writes the bundle to
  `agent/internal/intake/testdata/maven-probe-run/`. `TestMavenRunWithParentsOnACommit` writes a second one,
  `maven-parents-run/`, the same way, and `TestMavenRunWithProjectsOnACommit` a third, `maven-projects-run/`. These three are the goldens that this slice adds. Without the
  variable the test compares the files it would write with the saved ones.
- The tests of the Agent build the same repository from the same files with the same fixed values, check that
  its commit is the revision of the fixture, and run on it.

## 5. Acceptance criteria

Tests are in `agent/internal/intake` unless a package is named. "The fixture" is the saved probe run and the
repository that the test builds for it: a root and the modules `app` and `lib`.

1. `ReadCoverage` on the fixture lists one project, `maven:.`: expected, outcome `audited`, the tool and its
   version, one pass with the scope `all`, the status `audited`, the exit code 1 and bound sources. The inputs
   are the three `pom.xml` files, each bound, with the digest of the committed blob. `TestMavenCoverage`.
2. The observations of that project are the libraries of the fixture's findings that have advisories: the ten
   vulnerable packages of the probe, each with its advisory IDs. `TestMavenCoverage`.
3. The recommendation evidence of the project has the status `unsupported` and the reason
   `unsupported_assessment`. `recommendations_available` is false, and `qualified` is false. The reasons of the
   diagnostic do not hold the sentence that no input was recognized. `TestMavenCoverageHoldsPlanning`.
4. Binding, one row each, on a copy of the repository that is committed again. `TestMavenBinding`:
   - one byte of `app/pom.xml` changed: that input is held with the reason that the digest differs, the pass
     is `held` and not bound, and the evidence has `capture_or_inputs_incomplete`;
   - `lib/pom.xml` removed from the commit: that input is held as absent from the committed tree;
   - a fourth `pom.xml` committed in a new directory: it is an input that is held, with no project, the
     reasons of the diagnostic name it, and the pass is not bound;
   - all three files removed: the project is listed as not expected.
5. A saved run whose Maven project failed before an inventory was written, made by editing a copy of the
   fixture: the project is listed with its outcome and reason, it has no pass, and the committed `pom.xml` of
   its directory is held with the reason that the run holds no inventory. `TestMavenCoverageWithoutInventory`.
6. A bundle whose inventory has another digest than `raw/run.json` declares is refused with the file named,
   as a declared file with a wrong digest is today. `TestMavenCoverageRefusesAnotherInventory`.
7. The command, `TestMavenCoverageCommand` in `agent/cli`: `coverage` on the fixture exits 0 and prints the
   answer of criterion 1; with `--require-recommendations` it exits 2 and prints the same answer; on a copy of
   the fixture whose run records no revision it exits 1 with the message that names the root of a checkout or a clone;
   `inventory` on the fixture's repository exits 1 with the sentence of today and the one that names
   `coverage`.
8. The signed way is untouched, `TestInspectStillRefusesMaven` in `agent/cli`: `inspect` with a request that
   names `maven:.` and a made-up lock digest gives the reasons of the table of section 4 and qualifies
   nothing; without a lock digest it returns the error about the pinned lock.
9. A repository with a Composer project and the probe beside it, with a bundle that holds both, made as
   `TestReadOnlyComposerCoverage` makes its bundle and with the Maven project taken from the fixture:
   `coverage` lists both projects, the Composer project's rows are those that the test of today expects, and
   `recommendations_available` is false. If one bundle cannot hold both without a live Maven run, the test
   asserts the same on two answers and the pull request says so. `TestComposerBesideMaven` in `agent/cli`.
10. The existing tests of `agent/` pass unchanged, and their golden answers keep their bytes.
    `go test ./agent/... -count=1`.
11. `TestMavenRunOnACommit` in `audit/cli` passes without the variable, and the commit that the Agent's tests
    build has the revision of the fixture.
12. `docs/agent/how-it-works.md` says what `coverage` does for a Maven project, that planning is held, that
    `findings.json` and the observations are the place to read, and that the run is made on a checkout or a
    clone. The documentation tests pass. No file under `agent/assets/` is in the diff.
13. **Live, once, for the lead, recorded in the pull request:** for verademo, WebGoat and BenchmarkJava: a
    clone of the sample, `audit run` on the clone, `remediate coverage` with the clone's revision. Each answer
    lists the Maven project as expected, with every `pom.xml` bound and the pass `audited`; the observations
    are 33, 3 and 15 packages; `--require-recommendations` exits 2. Then `git archive` of the same revision
    into an empty directory, `audit run` there, and `coverage`: the message about the missing revision.

## 6. Test strategy

- One fixture, made by the code of phase 1 and saved once. The Agent's tests never ask a registry and never
  run a scanner.
- Criterion 4 changes the commit, not the bundle. That is the direction in which a real mistake goes: the run
  is of another state of the files than the commit.
- Criteria 3 and 7 are the proof of the first invariant. They fail when a Maven project can pass as planned.
- Criterion 8 and criterion 10 are the proof that the signed way and the other ecosystems are untouched.
- Not tested: a Maven bundle with recommendations. None exists before 38e.

## 7. Execution sequence

**First failing test:** `TestMavenCoverage`: the fixture's answer lists `maven:.`. It fails with an answer
that has no project.

1. `TestMavenRunOnACommit`, and the fixture.
2. The `inventory` reference on the Agent's run type, and the reader of the modules.
3. `reconcileMaven`: inputs, binding, the pass, the project. Criteria 1 to 6.
4. The two messages and the sentence about inputs. Criterion 7.
5. Criteria 8 to 10.
6. The two guides.
7. The live check.

## 8. Halt conditions

- The commit of the fixture cannot be made the same on another computer with fixed values. Then the fixture
  needs another way to meet its repository; stop and say what differs.
- The Agent's replay of the fixture fails. It passed for verademo's bundle with the binaries of 37d; a failure
  is a finding against phase 1.
- A golden answer of Node, Python or Composer would change.
- Listing the Maven project needs a change to `recommendations.go`, to `inspect`, or to a text under
  `agent/assets/`.
- The slice passes about 15 counted files. It is then no longer the smallest slice; say what grew. (It did: see the
  change log.)

## 9. Definition of done

- [ ] Criteria 1 to 13 pass, and the gates of the [plan](README.md#rules-for-the-implementing-session).
- [ ] The pull request shows the answer of `coverage` for the fixture and the table of criterion 13, and
      names D-29 as the choice that the owner confirms by merging.
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

**Written on 2026-12-26,** after review pass 1 of the plan asked what the Agent needs. The "before" columns of
section 4 were run, not read: `inventory`, `coverage` and `inspect` of a binary built from the tree of 37d, on
a run of verademo made on a clone, on one made on an archive copy, and on a small repository with an npm and a
Maven project. No code of this slice exists.

**Built on 2026-12-26.** Where the code differs from the text above:

- **The sentence for an answer without any input keeps its words,** "no recognized committed Python or Composer
  inputs". The new words would have changed the answers of repositories without a Maven project.
- **A project without an inventory:** the `pom.xml` of each module that the run names is held, not only the one
  of its directory. Otherwise the answer would say of the other files that no project of the run names them.
- **The function that describes a Composer pass serves Maven too.** `source_composer.go` changed for that; the
  sentences for Composer are the same.

- **The probe's commit is made by one test package,** `internal/mavenprobe`, for the three packages that need it.
- **The fixture holds the evidence of the run,** without the reports and the clock, so that a change of a report
  does not touch it.
- `TestMavenCoverageWithoutFindings` is added: a Maven project without a finding is held too.

**Review pass 1, fixed on 2026-12-26.** Sections 0, 2, 4 and 5 above say how it is now.

| Finding | Change | Test |
|---|---|---|
| The strict check exits 0 when the run names no project for a committed `pom.xml` | Planning is held. A `pom.xml` below `target` is no such file, by the function that Audit's discovery uses | `TestComposerBesideMavenThatTheRunMissed`, `TestComposerBesideMaven`, `TestMavenBinding` |
| A local parent with another file name decides versions and appears nowhere | Audit saves such files in the inventory's `files` (37c), and the Agent binds them | `TestMavenBindsTheOtherFiles` |
| A project without a package reads as a failed scan | Exit code 128 is accepted when the inventory holds no package, by the rule that Node has | `TestMavenCoverageWithoutPackages` |
| More than 1,024 `pom.xml` files give no answer | The other projects keep their rows; a reason names the limit | `TestComposerBesideManyMavenFiles` |
| The message for a run without a revision gives wrong advice | It names the condition and three causes, and so do the two guides | `TestMavenCoverageCommand` |
| The sentence about Maven's resolution was in every answer | Removed | `TestMavenCoverageHoldsPlanning` |

The fixture was made again, because the resolver and the wording of the limits changed in 37d.

**Review pass 2, fixed on 2026-12-26.** The sections above say how it is now.

| Finding | Change | Test |
|---|---|---|
| An uncommitted `osv-scanner.toml` hides an advisory, and the answer says bound | Audit saves the file (37d), and the Agent binds it by the function that Python has. A committed one that the run did not use holds too | `TestMavenParents`, `TestMavenScannerConfigThatTheRunMissed`, `TestMavenScannerConfigBesidePython` |
| A committed local parent that the run did not use is not noticed | Audit saves the places where a parent was looked for (37c), and the Agent binds them | `TestMavenParents` |
| An inventory without manifests, or of another level, gives untrue reasons, or is bound | It is never bound, and the reason says that it was supplied | `TestMavenSuppliedInventory` |
| A `pom.xml` below `target` is left out without a word | One reason names it, without a hold | `TestMavenBinding`, `TestComposerBesideMaven` |
| The guide promises a local BOM that is no module | Corrected here, in the guide and in the reference of the run manifest | None: text |
| The scope table misses files | Completed | None: text |
| The limit was tested at 1,101 files only, and `files` with an edited run only | Tests at 1,024 and 1,025; a second fixture from a real run | `TestComposerBesideManyMavenFiles`, `TestMavenRunWithParentsOnACommit`, `TestMavenParents` |

**Review pass 3, fixed on 2026-12-26.** Three passes had each found one more file that decided the run and was not
bound: a parent with another name; a parent that was not taken, and the scanner's configuration; a module without a file.
So the approach changed, as the stop rule asks, and no field for modules was added.

| Finding | Change | Test |
|---|---|---|
| A module that only a profile lists and that was missing at the run is not compared, when it is in a skipped directory, below `target` or has another file name | Audit writes one list of every path that it read or looked for, with a state (37c, 37d). The Agent binds it by the state. The list `passed`, its input kind and its rules are gone | `TestMavenStates`, `TestMavenParents`, `TestMavenRunWithParentsOnACommit` |
| A parent behind a link is reported as absent | The state `unreadable` is held, and Audit has a limit for it (37d) | `TestMavenStates` |
| A path with a colon is left out and then bound | `files_not_named` holds | `TestMavenStates` |
| An edited inventory with a new digest is bound | Stated: the border of trust | `TestMavenEditedInventory` |
| The guide's sentence about listed places is not exact | Written again | None: text |
| This page has old statements about its size and its goldens | Corrected | None: text |

**What grew, and why.** The first estimate was 9 counted files. The reviews added: the function that Audit and the Agent
share (`internal/mavenlayout`, two files, with the two callers in Audit, the import list and the architecture page), the
test package that commits the two projects, the shared functions of Composer and Python, a second fixture, and a
sentence in Audit's guide. The specifications of the lane 38 came with the branch. The slice stays one, because each part is needed for the answer
"bound" to be true.

**Review pass 4, fixed on 2026-12-26.**

| Finding | Change | Test |
|---|---|---|
| A project is bound although the commit makes it a module of another one | All Maven projects of a repository are bound together or not at all | `TestMavenProjectsAreBoundTogether` |
| On a disk that ignores case, an absent path is bound although the commit has it in another case or Unicode form | Paths are compared in a folded form. The standard library does not normalize Unicode, and a module for it is no part of this slice, so characters outside ASCII are compared as one sign when a path has a letter with its accent apart. A path can then be held for a file with another name. Not covered: letters that a disk takes for two others, such as "ß" for "ss" | `TestCommittedPathOnOtherDisks`, `TestMavenStates` |
| Three changes of the binding that no test noticed | A path with a line break, a file two levels above an absent path, and a submodule | `TestMavenStates` |
| `files_not_read` and the Agent's reason for `unreadable` named causes that can be wrong | Both say that the place could not be read (37d) | `TestMavenStates` |
| A committed directory `osv-scanner.toml` has two rows | One | `TestMavenScannerConfigThatTheRunMissed` |
| The guide does not name `sources_bound` | It does | None: text |

The binding needed a third fixture, with two projects, and one more file.

**Review pass 5, on the fix of pass 4 only, fixed on 2026-12-26.** It found the rule right, and four things that the
answer or the guide said wrongly.

| Finding | Change | Test |
|---|---|---|
| The reason of an unbound pass can name nothing, and can leave out the project's own file | The reason lists the causes by kind, and the binding asks the same function. A file is a project's own when its list has it | `TestMavenReasonNamesTheCause`, `TestMavenProjectsAreBoundTogether` |
| The guide does not say that one failed project unbinds all others | It does, with the usual cases and the cost | None: text |
| Characters with a second code point are a gap too, and the guide states none | The guide states both gaps. The pair is found when it differs in letter case only, as for the Kelvin sign | None: text |
| "In a submodule" is true only for one that is checked out | Corrected | None: text |
