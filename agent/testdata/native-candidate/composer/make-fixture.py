"""Create a local Composer repository containing only synthetic metadata."""

import hashlib
import json
from pathlib import Path
import sys


def save(path, data):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(data, indent=2, sort_keys=True) + "\n", encoding="utf-8")


def make_repo(root):
    repo = root / "repository"
    versions = {
        "acme/lib": ["1.1.0", "1.2.0"],
        "acme/devtool": ["2.0.0"],
        "symfony/http-foundation": ["7.4.0", "7.4.1", "8.0.0"],
    }
    save(repo / "packages.json", {
        "packages": {}, "available-packages": list(versions),
        "metadata-url": "file:///opt/fixture/repository/p2/%package%.json",
        "security-advisories": {"metadata": True},
    })
    for number, (name, releases) in enumerate(versions.items(), start=1):
        packages = [
            {"name": name, "version": version, "version_normalized": version + ".0",
             "type": "metapackage", "require": {"php": ">=8.1", "ext-json": "*"}}
            for version in releases
        ]
        advisory_id = f"PKSA-aaaa-aaaa-aaa{number}"
        save(repo / "p2" / f"{name}.json", {
            "packages": {name: packages},
            "security-advisories": [{
                "advisoryId": advisory_id, "packageName": name,
                "affectedVersions": "<" + releases[1] if len(releases) > 1 else "*",
                "title": "Synthetic Composer fixture advisory",
                "sources": [{"name": "Fixture", "remoteId": advisory_id}],
                "reportedAt": "2025-01-01T00:00:00Z", "severity": "high",
            }],
        })
        save(repo / "p2" / f"{name}~dev.json", {"packages": {name: []}})
    save(root / "config.json", {"repositories": [
        {"type": "composer", "url": "file:///opt/fixture/repository"}, {"packagist.org": False},
    ]})
    save(root / "corpus.json", {
        str(path.relative_to(repo)): hashlib.sha256(path.read_bytes()).hexdigest()
        for path in sorted(repo.rglob("*.json"))
    })


def main():
    root = Path(sys.argv[1])
    root.mkdir()
    make_repo(root)
    for label, packages in (("composer", {"acme/lib": "^1.0"}), ("symfony", {"symfony/http-foundation": "7.4.*"})):
        save(root / label / "composer.json", {
            "name": f"nc-fixture/{label}", "version": "1.0.0",
            "require": {**packages, "php": ">=8.1", "ext-json": "*"},
            "require-dev": {"acme/devtool": "^2.0"},
        })
        # Existing installed versions preceded the advisories in this fixture.
        # Keep the susceptible development package locked for the named trial.
        name = next(iter(packages))
        base = json.loads((root / "repository" / "p2" / f"{name}.json").read_bytes())
        dev = json.loads((root / "repository/p2/acme/devtool.json").read_bytes())
        selected = [base["packages"][name][0], dev["packages"]["acme/devtool"][0]]
        for package in selected:
            del package["version_normalized"]
        save(root / label / "composer.lock", {
            "packages": selected[:1],
            "packages-dev": selected[1:],
            "stability-flags": [], "prefer-stable": False, "prefer-lowest": False,
            "minimum-stability": "stable", "aliases": [],
            "platform": {"php": ">=8.1", "ext-json": "*"}, "platform-dev": [],
        })



if __name__ == "__main__":
    main()
