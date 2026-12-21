# Yarn fixtures

Fixtures for [Dependency Audit 06 (Yarn)](../../../.zazz/specifications/audit/06-yarn.md). Each
folder holds a synthetic `package.json`, its `yarn.lock`, the trimmed OSV-Scanner output
`all.json` and, where scope is tested, `expected.json`: the scope, directness, public flag and
shortest paths of every registry copy for `--scope all`.

Lockfiles were written by real Yarn from the synthetic manifests, outside the repository, with
small public npm packages. No package script ran: Yarn 1.22.22 ran with `--ignore-scripts` and
Yarn 4.19.0 with `--mode=update-lockfile`, which skips the link step.

| Folder | Written by | Hand edits |
| --- | --- | --- |
| `v1-basic` | Yarn 1.22.22 | `supports-color` was installed and then removed from `package.json`, so it and `has-flag` stay locked with no root reaching them, as an installed peer does |
| `v1-npm-written` | `v1-basic` rewritten in the form npm writes a `yarn.lock` | Every specifier, field name, value and block pair quoted, fields sorted, block names bare, tarballs on `registry.npmjs.org` without Yarn's `#hash` |
| `v1-sources` | `v1-basic`, hand-edited | `is-number` resolved on a private host; `inherits` with no `resolved`, as an offline mirror writes it; a `git+ssh` entry whose specifier has a second `@`; a tarball URL that is not of registry shape. `package.json` declares the last two |
| `berry-basic` | Yarn 4.19.0, which writes `__metadata.version: 10` | `supports-color` removed from `package.json` and from the workspace entry, as in `v1-basic`; `is-number`'s resolution given `::__archiveUrl=` on a private host |
| `berry-basic/yarn-metadata-8.lock` | Yarn 4.19.0 with `YARN_LOCKFILE_VERSION_OVERRIDE=8`; the body is byte-identical to the metadata 10 file | The same two edits |
| `berry-basic/yarn-metadata-6.lock` | The metadata 10 file edited to the form Yarn 3 writes | `cacheKey: 8`, checksums without the `10c0/` prefix, dependency ranges without the default `npm:` protocol (aliases keep it), and the built-in patch written `~builtin<compat/resolve>` with Yarn 3's descriptor |

`berry-basic` holds an alias and a scoped alias, an optional dependency in `dependenciesMeta`, an
optional peer, `conditions` with `libc=`, and the built-in `resolve` patch.

`all.json` was captured with OSV-Scanner 2.7.1 (OSV-SCALIBR 0.5.3):

```text
osv-scanner scan source --no-resolve --all-packages --format json --lockfile yarn.lock
```

on a scratch copy of each lockfile, and trimmed as
[the OSV-Scanner fixtures](../osv-scanner/README.md) are: the absolute source path becomes
`yarn.lock`, and advisory details, references, credits, dates and `database_specific` are
omitted. The three Berry lockfiles give the same rows, so `berry-basic` has one `all.json`. The
`v1-sources` output lists the git dependency as a `GIT` row named by its repository URL with its
commit, and the non-registry tarball as an `npm` row.
