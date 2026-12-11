# Native candidate qualification fixtures

These cases use invented packages and advisory metadata. They exercise real package
managers and the public Audit CLI with no external network route. Keep the fetched
tools and generated OCI images outside the tracked fixture tree.

## Prepare the pinned inputs

Use Docker with Linux arm64 execution, Python 3, OpenSSL, Git and the repository's
Go toolchain with its module cache populated. Provision the artifacts separately
from the trial. Make the three base images in the [Node](node/Dockerfile),
[Python](python/Dockerfile) and [Composer](composer/Dockerfile) Dockerfiles
available locally by their exact manifest digests.

- Put the official Node archive and the exact npm registry tarballs for `npm`,
  `pnpm`, and `@pnpm/exe.linux-arm64` in `ARTIFACTS/node`. The expected names
  and SHA-256 digests are in [Node SHA256SUMS](node/SHA256SUMS).
- Put the binary wheels for CPython 3.12 on Linux arm64 in
  `ARTIFACTS/python/wheels`. The [wheel manifest](python/tools.txt) pins every
  version and hash. During acquisition, use PyPI and the compatible
  `manylinux_2_28_aarch64` platform with `pip download --only-binary=:all:
  --require-hashes` and the manifest.
- Put Composer 2.11.4 in `ARTIFACTS/php/composer.phar`. The Composer Dockerfile
  checks its SHA-256 digest before any invocation.

## Build and test offline

Run from the repository root. Use an unused output directory for each build.
The builder verifies the local bases and pinned artifacts, generates and hashes
the synthetic corpora, builds the host and Linux Audit binaries, and captures
the npm fixture on a new synthetic Git parent. Each image build and the capture
run have networking disabled.

```sh
fixtures=agent/testdata/native-candidate
sh "$fixtures/build.sh" "$artifacts" "$out"
export ZAZZLES_AUDIT_BIN="$out/audit"
export ZAZZLES_NATIVE_TEST_IMAGE=sha256:f3690d9da7fcdea20facb2f14f08cbd0f6e442164d8b4bae44f11e850597b48f
export ZAZZLES_NATIVE_NODE_IMAGE="$(cat "$out/node-image-id")"
export ZAZZLES_NATIVE_PYTHON_IMAGE="$(cat "$out/python-image-id")"
export ZAZZLES_NATIVE_PHP_IMAGE="$(cat "$out/composer-image-id")"
export ZAZZLES_NATIVE_NPM_IMAGE="$ZAZZLES_NATIVE_NODE_IMAGE"
export ZAZZLES_NATIVE_NPM_EVIDENCE="$out/npm-capsule"
export ZAZZLES_NATIVE_WORKFLOW_VERIFY=1
export ZAZZLES_NATIVE_DISPATCH_VERIFY=1
go test -race ./agent/internal/nativecandidate ./agent/install \
  -run 'Test(Candidate|Native|OCI|InstalledCandidate|Python)' -count=1 -v
```

Set `artifacts` and `out` to absolute paths before running the commands. The
builder keeps the capture bundles, private CA and synthetic Git target under
`out`. Keep that directory outside tracked files.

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

The scripts emit private Audit evidence and check the expected changes and
retained findings. The Go tests check the returned comparison IDs through the
OCI executor. The exact-apply fixture copies the matched npm target and evidence
into fresh scratch for each run. The installed verification flag runs a fresh
offline install and Audit on the applied bytes, followed by the installed
Framework 12 comparison and an unpatched negative control.
The dispatch flag runs both npm attempts through `propose --materialize-target`
and checks the fresh result and its replay. Use the freshly built Node image for
this test because it contains the fixed supervisor entry point.

## Retained trial handoff

An isolation supervisor can hand verified trial output to
`native-candidate propose --request FILE --out DIR --trials FILE`.
Keep the trial file in a dedicated directory separate from the request's input
snapshot, baseline bundle and result. Pass the independently trusted manifest
digest in `ZAZZLES_NATIVE_TRIALS_SHA256` for proposal and inspection.

The strict JSON manifest uses `schema: zazzles.native.trials/v1`, the canonical
`request_id`, the exact Git `parent_tree`, and an `attempts` array in scheduled
order. Each entry contains its zero-based `slot`, `execution_sha256` and
`after_assessment_time`. For slot 0 the directory holds these files.

- `trial-0/execution.json` carries the `zazzles.native.execution/v1` receipt with
  the actual command, exit, corpus, image, pin, Audit sides and ordered changes.
- `trial-0/after/` holds the complete Audit bundle for the materialized bytes.
- `trial-0/postimages/0` holds the first exact replacement. Further slots and
  replacements use their corresponding numeric indexes.

The exact npm test uses the captured bulk and targeted invocations on the same
preimage. Both produced the same postimage, so both cite the same after capture.
The test checks stable rank, rejects a tampered relocated result, and applies one
retrieved candidate. A result's rank supplies planning evidence. Exact apply
also requires the independently approved item and trusted execution digests.

## Run the pinned npm fixture from a request

With the single-root synthetic npm request and its frozen Audit baseline, set
`ZAZZLES_NATIVE_OCI_IMAGE_ID` to the approved Node image ID. The clean fixture
checkout must match the request's Git parent and preimages. Run the public
helper with the trusted Audit path.

```sh
native-candidate propose --request "$request" --out "$result" --materialize-target "$target"
```

The supervisor executes scheduled attempts in independent local OCI trials,
captures Audit against the actual postimages, and exports only declared changes.
The frozen declaration for this profile already carries the corresponding
response receipts. Record the returned `trials_sha256` as the operator's
manifest anchor for later inspection. Other package-manager profiles use the
retained trial handoff until their drivers are connected.
