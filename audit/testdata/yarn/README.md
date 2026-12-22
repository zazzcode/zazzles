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
| `v1-resolutions` | Yarn 1.22.22, with root `resolutions` for `ms` and `mkdirp/minimist` | `node-fetch` removed from `package.json` after install, and `is-number` added without installing, so one declaration is drift and `node-fetch` stays locked with no root |
| `v1-workspaces` | Yarn 1.22.22 at the root with `workspaces: ["packages/*"]`; `packages/b/yarn.lock` by Yarn 1.22.22 in a scratch copy of `packages/b` alone | None. `packages/b` declares `resolutions`, which Yarn ignores in a member |
| `berry-workspaces` | Yarn 4.19.0, metadata 10, with members `packages/*` and `packages/a/sub` and a `.yarnrc.yml` that turns scripts and telemetry off | None |
| `berry-resolutions` | Yarn 4.19.0 from the `v1-resolutions` manifest, with the same `.yarnrc.yml` | The same two edits as `v1-resolutions`; the root workspace entry still lists `node-fetch` |
| `berry-protocols` | Yarn 4.19.0, metadata 10, with the same `.yarnrc.yml`, root `resolutions` for `ms`, a `file:`, a `link:` and a `portal:` dependency on local folders, and project patches of `left-pad` and `minimist`. The local folders and patch files stayed in the scratch directory; `portal-pkg` depends on `once` | The base entry `left-pad@npm:1.3.0` removed, so its patch has no base; `debug`'s resolution given `::__archiveUrl=` on a private host; a git entry for `is-number` (`#commit=`, illustrative checksum) added to the lockfile, the root workspace entry and `package.json`, so Yarn did not clone a repository or run its scripts |
| `berry-two-parents` | Yarn 4.19.0, metadata 10, scripts and telemetry off, with members `packages/a` (`a`) and `packages/b` (`@scope/b`) that each declare `shared: link:../../shared` and a project patch of `minimist`; Yarn wrote one key per member, bound by its locator. The `shared` folder and the patch file stayed in the scratch directory | None to `yarn.lock`; the manifests were reformatted |
| `v1-local` | Written by hand in the form Yarn 1.22 writes, for [Audit 23](../../../.zazz/specifications/audit/23-yarn-local-deps.md) | Invented `zz-` names and `.test` hosts: `file:` directories in `vendor/` and `tools/` (the second a development root), a `link:`, a `file:` tarball, a `file:../` path, a `git+https` entry with a commit and a URL tarball, each with the registry packages it records |
| `berry-local` | Written by hand in the form Yarn 4.19 writes (metadata 10), for Audit 23 | The same names, with `portal:`, a `file:` nested in the `file:` package and bound to its locator, an absolute `link:`, a `portal:../` path, `exec:`, and an `https` git entry with `#commit=` |
| `v1-parent-path` | Yarn 1.22.22 offline, with the cache folder beside the project (`--cache-folder ../cache`, hence the `file:../cache/v6/…` spelling of the nested path; the reader does not use it), for [#436](https://github.com/zazzcode/zazzles/issues/436), with members `packages/a` and `packages/b` that both declare `zz-shared: file:../shared`, a `zz-util: file:../util` in the shared package and, in `packages/a`, a `file:../../../outside` path that leaves the project | The registry entry each local package records added in the same form; the folder outside the project stayed in the scratch directory |

`berry-basic` holds an alias and a scoped alias, an optional dependency in `dependenciesMeta`, an
optional peer, `conditions` with `libc=`, and the built-in `resolve` patch.

`all.json` was captured with OSV-Scanner 2.7.1 (OSV-SCALIBR 0.5.3):

```text
osv-scanner scan source --no-resolve --all-packages --format json --lockfile yarn.lock
```

on a scratch copy of each lockfile, and trimmed as
[the OSV-Scanner fixtures](../osv-scanner/README.md) are: the absolute source path becomes
`yarn.lock`, and advisory details, references, credits, dates and `database_specific` are
omitted. The three Berry lockfiles give the same rows, so `berry-basic` has one `all.json`.
Each new capture was compared with the reader before it was kept: every registry copy has a
row. The `v1-sources` output lists the git dependency as a `GIT` row named by its repository URL with its
commit, and the non-registry tarball as an `npm` row. The `berry-protocols` output has a row for
each registry copy, for the git entry (`GIT`) and for the `file:`, `link:` and `portal:` packages;
its `expected.json` also holds the copy graph's edges and limits. The `all.json` of `v1-local`,
`berry-local` and `v1-parent-path` was written by hand in the same trimmed form, with no advisory: one `npm` row per
registry copy and per local, `file:` tarball or URL package, and a `GIT` row for the git entry. The `berry-two-parents` output
lists `minimist` and one row for `shared`, though `yarn.lock` holds two `shared` keys.
