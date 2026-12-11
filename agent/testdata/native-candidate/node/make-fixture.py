"""Generate the frozen Node fixture from invented packages and advisories."""

import base64
import gzip
import hashlib
import io
import json
from pathlib import Path
import sys
import tarfile


REGISTRY = "http://127.0.0.1:18765"
VERSIONS = {
    "nc-fixture-alpha": ("1.0.0", "1.0.1"),
    "nc-fixture-hold": ("1.0.0",),
    "nc-fixture-peer": ("1.0.0",),
}


def write_json(path, value):
    path.write_text(json.dumps(value, sort_keys=True, indent=2) + "\n", encoding="utf-8")


def distribution(pack, version):
    manifest = {"name": pack, "version": version}
    if pack == "nc-fixture-peer":
        manifest["peerDependencies"] = {"nc-fixture-alpha": "^1.0.0"}
    contents = json.dumps(manifest, sort_keys=True).encode()
    archive = io.BytesIO()
    with tarfile.open(fileobj=archive, mode="w", format=tarfile.USTAR_FORMAT) as data:
        entry = tarfile.TarInfo("package/package.json")
        entry.size = len(contents)
        entry.mode = 0o644
        data.addfile(entry, io.BytesIO(contents))
    return manifest, gzip.compress(archive.getvalue(), mtime=0)


def make_registry(root):
    registry = root / "registry"
    registry.mkdir()
    baseline = {}
    for pack, versions in VERSIONS.items():
        folder = registry / pack
        folder.mkdir()
        releases = {}
        for version in versions:
            manifest, artifact = distribution(pack, version)
            filename = f"{pack}-{version}.tgz"
            (folder / filename).write_bytes(artifact)
            dist = {
                "tarball": f"{REGISTRY}/{pack}/-/{filename}",
                "shasum": hashlib.sha1(artifact).hexdigest(),
                "integrity": "sha512-" + base64.b64encode(hashlib.sha512(artifact).digest()).decode(),
            }
            releases[version] = {**manifest, "dist": dist}
            if version == "1.0.0":
                baseline[pack] = {"version": version, "resolved": dist["tarball"], "integrity": dist["integrity"]}
        write_json(folder / "metadata.json", {
            "name": pack, "dist-tags": {"latest": versions[-1]}, "versions": releases,
            "time": {version: f"2025-01-0{index + 1}T00:00:00.000Z" for index, version in enumerate(versions)},
        })
    write_json(registry / "advisories.json", {
        "nc-fixture-peer": None,
        "pnpm": None,
        "nc-fixture-alpha": {
            "id": 1001, "url": "https://github.com/advisories/GHSA-aaaa-aaaa-aaaa",
            "title": "Synthetic high finding with an in-range fix", "severity": "high",
            "vulnerable_versions": "<1.0.1",
        },
        "nc-fixture-hold": {
            "id": 1002, "url": "https://github.com/advisories/GHSA-bbbb-bbbb-bbbb",
            "title": "Synthetic development finding without a fixed version", "severity": "critical",
            "vulnerable_versions": "*",
        },
    })
    return baseline


def make_npm(root, baseline):
    manifest = {
        "name": "native-node-fixture", "version": "1.0.0", "private": True,
        "dependencies": {"nc-fixture-alpha": "^1.0.0"},
        "devDependencies": {"nc-fixture-hold": "1.0.0"},
    }
    names = [*manifest["dependencies"], *manifest["devDependencies"]]
    baseline = {key: baseline[key] for key in names}
    files = {f"node_modules/{name}": entry for name, entry in baseline.items()}
    files["node_modules/nc-fixture-hold"]["dev"] = True
    for version in (2, 3):
        project = root / f"npm-v{version}"
        project.mkdir()
        write_json(project / "package.json", manifest)
        (project / ".npmrc").write_text(f"registry={REGISTRY}/\nmin-release-age=1\n", encoding="utf-8")
        lock = {
            "name": manifest["name"], "version": manifest["version"], "lockfileVersion": version,
            "requires": True,
            "packages": {"": {key: value for key, value in manifest.items() if key != "private"}, **files},
        }
        if version == 2:
            lock["dependencies"] = baseline
        write_json(project / "package-lock.json", lock)


def main():
    root = Path(sys.argv[1])
    root.mkdir()
    make_npm(root, make_registry(root))
    registry = root / "registry"
    files = {str(path.relative_to(registry)): hashlib.sha256(path.read_bytes()).hexdigest()
             for path in registry.rglob("*") if path.is_file()}
    write_json(registry / "corpus.json", files)


if __name__ == "__main__":
    main()
