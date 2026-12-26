# Maven test data

`inventory-bundle/` is a saved run written by hand: one Maven project with a root and two modules,
five packages, one inventory and one OSV-Scanner pass without a finding. The packages do not exist,
and each `manifest_sha256` is the digest of a placeholder text, not of a real `pom.xml`.

`probe/all.json` is what OSV-Scanner 2.7.1 answered on 2026-12-25 for the packages of the probe in
`audit/internal/parse/maven/testdata/probe`. To make it again, run `osv-scanner scan source --lockfile
bom.cdx.json --format json --all-packages --no-resolve` on the document that `mavenproject.ScannerInput`
writes, and replace the path of the machine by `bom.cdx.json`.

`probe/releases.json` holds the versions that Maven Central listed on 2026-12-25 for the packages of the probe
that have an advisory, from the `maven-metadata.xml` of each.

`supplied/` holds inventories for `--java-inventory`. `small.json` is written by hand. `gradle.json` is a
part of the file that `cyclonedx-gradle-plugin` 3.6.1 wrote for VulnerableApp (Gradle 8.5): twelve of its
110 components, with the edges between them and the mark of each. What needs `jackson-bom` is not among them. `gradle-scan.json` is what OSV-Scanner 2.7.1 answered for these
twelve, with `bom.cdx.json` as the path.

`golden/` holds the three reports of two runs: `probe` for the probe project, `supplied` for `gradle.json`. After a
wanted change, run `go test ./audit/cli -run TestMavenReportsGolden -update` and read the difference.

`ranges.json` holds affected ranges with the answer for one version. The scanner's reader, the report and
the advisory detail read the same rows, so that they agree.
