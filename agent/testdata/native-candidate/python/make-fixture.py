"""Generate test-only wheels, pinned advisory response bytes, and a content manifest."""

import base64
import hashlib
import json
from pathlib import Path
import sys
from zipfile import ZIP_STORED, ZipFile, ZipInfo


def wheel(root, package, version):
    stem = package.replace("-", "_")
    info = f"{stem}-{version}.dist-info"
    paths = {
        f"{stem}/__init__.py": f'__version__ = "{version}"\n',
        f"{info}/METADATA": f"Metadata-Version: 2.1\nName: {package}\nVersion: {version}\nRequires-Python: >=3.12\n",
        f"{info}/WHEEL": "Wheel-Version: 1.0\nGenerator: synthetic-fixture\nRoot-Is-Purelib: true\nTag: py3-none-any\n",
    }
    entries = []
    with ZipFile(root / f"{stem}-{version}-py3-none-any.whl", "w", ZIP_STORED) as archive:
        for name, value in sorted(paths.items()):
            raw = value.encode()
            archive.writestr(ZipInfo(name), raw)
            checksum = base64.urlsafe_b64encode(hashlib.sha256(raw).digest()).decode().rstrip("=")
            entries.append(f"{name},sha256={checksum},{len(raw)}")
        entries.append(f"{info}/RECORD,,")
        archive.writestr(ZipInfo(f"{info}/RECORD"), "\n".join(entries) + "\n")


def write_json(path, data):
    path.write_text(json.dumps(data, sort_keys=True) + "\n", encoding="utf-8")


def main():
    root = Path(sys.argv[1])
    wheels, feed = root / "wheels", root / "feed"
    wheels.mkdir(parents=True)
    feed.mkdir()
    fixtures = (
        ("nc-fixture-py", "1.0.0", ["1.0.1"], "PYSEC-2025-1290"),
        ("nc-fixture-py", "1.0.1", [], None),
        ("nc-fixture-py-hold", "1.0.0", [], "PYSEC-2025-1291"),
    )
    for name, version, fixes, advisory in fixtures:
        wheel(wheels, name, version)
        vulnerabilities = [{"id": advisory, "aliases": [], "fixed_in": fixes,
                            "summary": "Invented finding in a synthetic fixture"}] if advisory else []
        write_json(feed / f"{name}-{version}.json", {"vulnerabilities": vulnerabilities})
    write_json(root / "corpus.json", {
        str(path.relative_to(root)): hashlib.sha256(path.read_bytes()).hexdigest()
        for path in sorted(root.rglob("*")) if path.is_file()
    })


if __name__ == "__main__":
    main()
