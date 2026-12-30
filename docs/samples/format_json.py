#!/usr/bin/env python3
"""Generate standalone readable views without rewriting digest-bound Audit evidence."""
import argparse
from hashlib import sha256
from html import escape
import json
from pathlib import Path

from inventory import APPS


def page(title, label, filename, data, plan):
    text = json.dumps(json.loads(data), indent=2, ensure_ascii=False, allow_nan=False)
    link = '<a href="remediation-plan.html">Remediation Plan</a>' if plan else ""
    return f"""<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'">
<title>{escape(title)} · {label} JSON</title>
<style>
:root{{color-scheme:light dark;--bg:#f2f6f5;--paper:#fff;--text:#192d39;--link:#125f51;--line:#cddcda}}
@media(prefers-color-scheme:dark){{:root{{--bg:#10191e;--paper:#16262d;--text:#ecf4f5;--link:#8bdeca;--line:#384f58}}}}
body{{background:var(--bg);color:var(--text);margin:0;font:16px/1.5 system-ui,sans-serif}}
main{{max-width:1200px;margin:auto;padding:1.5rem 4%;overflow-wrap:anywhere}}
nav{{display:flex;flex-wrap:wrap;gap:.6rem 1.4rem}}
a{{color:var(--link);font-weight:650;text-underline-offset:.18em}}
h1{{font-size:clamp(1.5rem,4vw,2rem);line-height:1.2;margin-bottom:.5rem}}
pre{{background:var(--paper);padding:1rem;border:1px solid var(--line);border-radius:.6rem;white-space:pre-wrap;font:14px/1.6 ui-monospace,monospace}}
</style>
</head>
<body>
<main>
<nav><a href="../../samples.html">← Samples</a><a href="report.html">Audit report</a>{link}
<a href="findings.json.html">Findings</a><a href="remediation.json.html">Recommendations</a>
<a href="{filename}" download>Download original {filename}</a></nav>
<h1>{escape(title)} · {label}</h1>
<small>Original file SHA-256 <code>{sha256(data).hexdigest()}</code></small>
<pre>{escape(text, quote=False)}</pre>
</main>
</body>
</html>
""".encode("utf-8")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="compare without writing")
    args = parser.parse_args()
    root = Path(__file__).resolve().parent
    index = (root / "samples.html").read_text(encoding="utf-8")
    for key, (title, _) in APPS.items():
        folder = root / "dependency-audit" / key
        findings = (folder / "findings.json").read_bytes()
        companion = (folder / "remediation.json").read_bytes()
        plan = (folder / "remediation-plan.html").is_file()
        if plan and (folder / "remediation-plan.html").relative_to(root).as_posix() not in index:
            raise SystemExit(f"Unlinked remediation plan for {title}")
        if json.loads(findings)["remediation"]["sha256"] != sha256(companion).hexdigest():
            raise SystemExit(f"Companion mismatch for {title}")
        for name, label, data in (("findings.json", "Findings", findings),
                                  ("remediation.json", "Recommendations", companion)):
            dest = folder / (name + ".html")
            html = page(title, label, name, data, plan)
            if args.check:
                if dest.read_bytes() != html or dest.relative_to(root).as_posix() not in index:
                    raise SystemExit(f"Stale or unlinked view for {dest}")
            else:
                dest.write_bytes(html)


if __name__ == "__main__":
    main()
