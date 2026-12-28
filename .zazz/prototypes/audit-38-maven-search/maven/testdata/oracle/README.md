# What real Maven says

Each `*.json.gz` here is a set of projects with the documents of their registry and the trees that
real Maven printed for every module. `TestMavenAgrees` resolves every module offline and compares
the whole tree: the place of each dependency, its version, its file and its scope.

| Set | What it holds |
|---|---|
| `named` | The cases of the reviews of 2026-12-25, one arrangement each, five real projects, and a parent at a path that is used, absent or another project |
| `random` | `generate.py` with the seeds 1 to 10 |
| `dense` | The seeds 1000 to 1009: 14 packages, every feature |
| `inherit` | The seeds 2000 to 2007: modules that inherit from two parents |
| `pins` | A module below management with a scope and an exclusion, and the three shapes of an entry that a value must name by its file |
| `invalid` | Thirty POMs of packages, of which Maven calls eighteen invalid |
| `files` | Files of a project that Maven builds or refuses: encodings, marks, misspelt and repeated elements, wrong values |
| `shapes` | Twenty projects of several modules: imports, parents and ranges inside the project |
| `package-forms` | 254 forms of the POM of a package, from the review of 2026-12-26, with what Maven says of each |
| `file-forms` | 311 forms of a project's own file, from the same review |
| `attributes` | Four real POMs that use Maven's `child.*` attributes, each as a project's own file |
| `exact` | One version in brackets, such as `[1.0]`, with and without a list of versions |
| `parent-paths` | A `relativePath` in 21 forms: a file, a directory, absent, another project, with a backslash |
| `package-forms-2` | 169 forms of the POM of a package, from the last review: encodings, names that are no ASCII, elements with a prefix, relocations, system paths |
| `file-forms-2` | The same 169 forms as a project's own file |
| `package-forms-3` | 17 forms of the POM of a package: a part twice in `activation`, `profiles`, `dependencyManagement` and `exclusions`, `~` in an id, `${pom.basedir}` |
| `unread` | 19 files of a project: a dependency in a misspelt list, in a wrong place or inside another one, and the dependencies and the configuration of a plugin |
| `package-forms-4` | 250 forms of the POM of a package, from the pass after the last review: eleven texts and names that are no ASCII in twelve encodings, elements with a prefix, content that Maven's model keeps as written, declarations at wrong places |
| `file-forms-3` | The same 250 forms as a project's own file |
| `members` | 30 projects: a parent that is a member and does not lie at its `relativePath`, as it stands and with the parent in the local repository; an import and a parent in brackets; a `relativePath` with an accent in three encodings |
| `lost-version` | A real parent that manages a declaration, and its later release that does not: the project, the parent raised, and the version written into the declaration |

A set is one gzip of a JSON object. `registry` maps the path of a document to its text, and
`registry_binary` maps the path of a document that is no UTF-8 text, such as a POM in UTF-16 or
Latin-1, to its bytes in base64. `cases` maps a name to:

| Field | Content |
|---|---|
| `files`, `binary` | The files of the project; those that are no UTF-8 text in base64 |
| `trees` | For each module's file, Maven's tree: a node is a list that starts with `group:artifact:extension:classifier:version:scope` and goes on with its children |
| `failed` | The files of the modules for which Maven failed |
| `members` | The files of the modules that Maven built, failed for or skipped: the project as Maven saw it. A parent that is no module is found by its path only. An older set has none, and every file is a member |
| `invalid` | The packages whose POM Maven called invalid in its run, as `group:artifact:version` |
| `stated` | For a module where the resolver differs from Maven on purpose, the exact kinds of what it says about itself |
| `reads` | For each module of `stated`, the tree that the resolver gave when the set was saved |

A file with neither a tree nor a failure is none that Maven was asked about.

**What can be stated.** The kinds of limit that say a graph can differ; `missing`; and two words of the test
itself. `reads_what_maven_refuses`: Maven failed for the module and the resolver reads it, because the resolver
does not judge whether Maven builds a project. `keeps_what_maven_drops`: Maven called the POM of a package
invalid by a rule that the resolver does not judge, so the package keeps its dependencies. The test compares
the kinds and the tree of `reads`, so a stated difference cannot become another one.

**What can never be stated.** The resolver fails where Maven builds. The resolver calls the POM of a package
invalid and Maven's tree holds dependencies below that package.

## To make a set again

Maven runs offline in the image of the Java plan's step 0, with a local repository that holds its
plugins. Nothing here uses the network.

```sh
python3 generate.py FOLDER 1 2 3            # the projects, and the POMs of their packages
./run-maven.sh FOLDER REPOSITORY            # Maven's trees, to FOLDER/out
go test ./maven -run TestMavenFolder -oracle FOLDER -repository REPOSITORY -save NAME
```

The last command compares before it saves, and saves nothing when a module differs. `-cases REGEX` takes only
the cases of that name, and `-leave-out REGEX` leaves cases out: a form that the specification states as not
read cannot be saved, because the test never accepts a module for which the resolver fails and Maven builds.

When the resolver changes what it says about itself, `go test ./maven -run TestMavenAgrees -restate` writes
`stated` and `reads` of every set anew and logs each module that changed. Read that log: it is the review of the
change. A module that fails in a direction that can never be stated is not written. The trees are
those of `maven-dependency-plugin:3.11.0:tree -DoutputType=json` under Maven 3.9.12.
