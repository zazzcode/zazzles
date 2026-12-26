# What real Maven says

Each `*.json.gz` here is a set of projects with the documents of their registry and the trees that
real Maven printed for every module. `TestMavenAgrees` resolves every module offline and compares
the whole tree: the place of each dependency, its version, its file and its scope.

| Set | Projects | What it holds |
|---|---|---|
| `named` | 141 | The cases of the reviews of 2026-12-25, one arrangement each, and five real ones |
| `random` | 10 of 121 modules | `generate.py` with the seeds 1 to 10 |
| `dense` | 10 of 121 modules | The seeds 1000 to 1009: 14 packages, every feature |
| `inherit` | 8 of 122 modules | The seeds 2000 to 2007: modules that inherit from two parents |
| `pins` | 3 of 3 modules | A module below management with a scope and an exclusion, without a pin, with pins of a version only, and with pins that keep both |

A set is one gzip of a JSON object. `registry` maps the path of a document to its text. `cases` maps
a name to `files` (the POMs of the project), `trees` (for each module's file, Maven's tree: a node
is a list that starts with `group:artifact:extension:classifier:version:scope` and goes on with its
children) and `stated` (for a module where the resolver differs from Maven on purpose, the kinds of
limit with which it says so). A module without a tree is one for which Maven failed.

## To make a set again

Maven runs offline in the image of the Java plan's step 0, with a local repository that holds its
plugins. Nothing here uses the network.

```sh
python3 generate.py FOLDER 1 2 3            # the projects, and the POMs of their packages
./run-maven.sh FOLDER REPOSITORY            # Maven's trees, to FOLDER/out
go test ./maven -run TestMavenFolder -oracle FOLDER -repository REPOSITORY -save NAME
```

The last command compares before it saves, and saves nothing when a module differs. The trees are
those of `maven-dependency-plugin:3.11.0:tree -DoutputType=json` under Maven 3.9.12.
