# Native candidate qualification fixtures

These cases use invented packages and advisory metadata. They exercise real package
managers and the public Audit CLI with no external network route. Keep the fetched
tools and generated OCI images outside the tracked fixture tree.

Build the cases on Linux arm64. Provision the package-manager artifacts during a
separate acquisition step, record their digests and build with networking disabled.
Use the `make-fixture.py` scripts to generate the frozen package catalogs, archives
and corpus hashes. Include the matching Linux Audit binary in each fixture image.

| Image input | In-container entry point | Cases |
| --- | --- | --- |
| Node 24.21.0, npm 12.2.0, pnpm 12.23.0 | `node /opt/fixture/qualify.mjs` with `registry.mjs`, the generated registry and the generated npm locks in `/opt/fixture` | npm preview and bulk for v2/v3, npm named update, pnpm two-document workspace, release-age preservation and a held peer-detector case |
| Python 3.12.12, pip 25.3, pip-audit 2.10.1, pip-tools 7.5.2 | `python /opt/fixture/qualify.py` with the generated wheels and feed plus `fixture-server.py` | Handwritten pin-file fix, generated hashed pin-file fix, observed Linux interpreter and independent Audits |
| PHP 8.6.0, Composer 2.11.4 | `php /opt/fixture/qualify.php` with generated manifests, locks and the frozen file-only Composer repository | A patched named update plus residual dev advisory, static Symfony maintained-line update, platform and scope preservation |

Keep each image read-only and run as an unprivileged user with disposable scratch.
The Python image trusts only its test certificate for the PyPI fixture, which is
mapped to loopback inside the namespace. The fixture TLS key stays private to its
synthetic image. The Node image sets `/tmp` to the disposable trial directory for
the pnpm store lock. The PHP wrapper supplies the immutable file-only repository
configuration to real Composer and its Audit scratch invocations.

Set `ZAZZLES_NATIVE_NODE_IMAGE`, `ZAZZLES_NATIVE_PYTHON_IMAGE`, and
`ZAZZLES_NATIVE_PHP_IMAGE` to the corresponding local immutable image IDs. Run
the named native recipe tests with the existing OCI executor. The scripts emit
the private audit evidence and assert their scenario ledgers before the tests
check the returned comparison IDs. Provide the matched npm capture and image
separately as `ZAZZLES_NATIVE_NPM_EVIDENCE` and `ZAZZLES_NATIVE_NPM_IMAGE` for
the exact-apply fixture.
