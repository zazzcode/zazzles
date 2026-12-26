# Can the program get from one line to another? Checked with small programs

`parse.PageMaps.Reaches` ([page_reach.go](../../../scan/internal/parse/page_reach.go)) decides whether a value that is set before a page is shown can arrive at that page. A wrong "no" hides a weakness. This check writes small programs, runs each one on all its ways, and compares.

```sh
D=$(mktemp -d)
python3 .zazz/evaluation/page-reach/programs.py write $D          # needs node, php and python3; about a minute
for l in js php py; do ZAZZLES_PAGE_REACH=$D go test -count=1 -run '^TestPageReach$' ./scan/internal/lang$l; done
python3 .zazz/evaluation/page-reach/programs.py compare $D        # fails when a value arrives and is held
```

| Part | What it does |
| --- | --- |
| `programs.py` | Writes every program with one compound statement and up to two lines in each block, alone, in a loop and with jumps to an outer place. It adds random programs that are nested up to five deep (`write <folder> <count> <seed>`) |
| `run.js`, `run.php`, `run.py` | Run each program on all its ways: every condition is once true and once false, and the line with the value and any other call can fail. They note whether the value arrives |
| `reachtest` in `scan/internal/parse` | Asks `Reaches` about each program |

**For a new language:** write its form of each line and statement in `programs.py`, a runner, and a `TestPageReach`. First list, from the grammar and not from memory, every node that can hold a statement or end an error. Python's `with` was missed because the runner had only one that lets errors through.

**What it does not write:** two values or two page calls, `goto`, three arms in a row, a `try` with `except`, `else` and `finally` together, functions inside a function, syntax that only TypeScript has. The tests `TestValueSetEarlier` of each language have rows for most of them.
A way with more than nine decisions is cut off, so "does not arrive" is not proven for a program that has one. "Arrives" is always proven.
