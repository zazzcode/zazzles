# Package managers

Find the project's files in this table and open only its card. The common order
of work is in the [dependency loop](../dependencies.md) and the
[upgrade strategy](../strategy.md). The card states what differs for its
manager.

| Files in the project | Card | Runtime | Status |
|---|---|---|---|
| `package-lock.json` | [npm](npm.md) | Node.js | Verified workflow |
| `pnpm-lock.yaml` | [pnpm](pnpm.md) | Node.js | Verified workflow |
| `yarn.lock` | [Yarn](yarn.md) | Node.js | Yarn 1 and Yarn 4 that `inspect` admits; others are held |
| `uv.lock`, `poetry.lock`, `Pipfile.lock`, `pdm.lock`, `pylock.toml`, requirements files | [Python](python.md) | Python | Supervised trials only |
| `composer.lock` | [Composer](composer.md) | PHP | Supervised trials only |
| `symfony.lock` | [Symfony](symfony.md), with Composer | PHP | Supervised trials only |

[Supervised trials only](supervised-trials.md) means: do the work and open the drafts
as usual, but the result cannot be signed.

No card for the project's manager means that its dependency work is on hold.
Report that. Never borrow another manager's commands.
