# Container OS package evidence

[Dependency Audit](README.md) · [Findings schema](findings-schema.md)

Use an existing Trivy SchemaVersion 2 report to add operating system package
evidence to an audit. Audit discovers image declarations in Dockerfiles, Compose,
supported CI jobs and package scripts, independently of application language.

1. [Run Audit](README.md#first-steps) without `--image-report` to inventory declarations.
   In `findings.json`, find the image under `platform.images`. Copy its `id` and
   normalized `repository`.
2. Prepare `binding.json` using the [fields below](#binding-fields). The binding
   identifies the declaration and points to the report and original OCI files.
3. Run again with the same `TARGET` and a fresh output folder. Pass the binding
   file to `--image-report`. Repeat the flag for additional bindings.

```bash
./bin/audit run --target "$TARGET" --out ./audit-images --no-input \
  --image-report ./binding.json
```

## Binding fields

Place the binding, Trivy report and OCI evidence under the same directory. Use relative paths
within that directory for the report, manifest and index files. Audit reads bounded regular files
and rejects symlinks and path traversal. A run can read up to 64 bindings. Limits per file are
16 KiB for a binding, 16 MiB for a Trivy report, 1 MiB for a manifest and 2 MiB for an index.

| Key | Value |
| --- | --- |
| `image_id` | ID of the inventoried declaration. Supply a binding for each declaration association you want to establish. |
| `repository` | Normalized image repository from the inventory, such as `docker.io/library/debian`. |
| `manifest_digest` | SHA-256 digest of the concrete image manifest, including the `sha256:` prefix. |
| `platform` | OCI operating system and architecture, with variant when applicable, such as `linux/amd64` or `linux/arm/v7`. |
| `report` | Relative path to the Trivy JSON export. |
| `report_sha256` | Bare SHA-256 hex digest of the report bytes. |
| `scanner_version` | Version of the Trivy scanner that produced the report. |
| `scanned_at` | Scan timestamp in RFC 3339 format. |
| `database_updated_at` | Optional advisory database update timestamp in RFC 3339 format. Omission leaves database age unknown. |
| `complete` | Producer's assertion that the OS vulnerability scan completed with the package inventory and without filters. Use `false` for partial scans. |
| `manifest` | Relative path to the original concrete image manifest bytes. |
| `index` | Relative path to the original image index bytes when proving an index-to-child association. |

Supply the original manifest bytes or the index that contains the concrete manifest descriptor.
An index used to resolve a declared or reported index digest must hash to that digest. The child
descriptor must match both the manifest digest and OCI platform. Preserve the original JSON bytes
when saving manifests, indexes and scanner exports so the hashes still match. Audit checks the
applicable repository digest and platform metadata reported by Trivy.
[OCI image index ↗](https://github.com/opencontainers/image-spec/blob/main/image-index.md)

## Interpreting results

- A tag supplies a declaration. Observation of the OS distribution and release requires matching
  evidence. A dated lifecycle assessment can be available from an explicit distro release tag.
- A complete, matching Debian or Alpine result with package inventory can report zero findings.
  Missing reports, invalid associations, unsupported distributions and partial scans carry explicit
  coverage information. A release outside the lifecycle table has unknown lifecycle status.
  An incomplete scan can still supply validated positive findings.
- OS findings retain distro revisions and advisory sources. Coverage and lifecycle are separate.
  Vendor backports can change the fixed revision while leaving the upstream version unchanged.
  [Debian security FAQ ↗](https://www.debian.org/security/faq) ·
  [Trivy OS package sources ↗](https://trivy.dev/docs/latest/scanner/vulnerability/#os-packages)
- Audit counts each manifest digest and platform once and retains its verified declaration
  associations. Reuse the same report bytes and scan metadata when binding that image to several
  declarations. Supply one consistent scan snapshot per subject in a run. Conflicting snapshots
  produce a coverage issue. Application dependency counts and CI failure gates use their existing
  inputs.
- Audit records the caller-supplied association and checks its consistency. Use a report producer
  you trust. Offline replay uses the captured normalized evidence and hashes. Trivy image config,
  environment values, image history and unrelated results are excluded from that evidence.
