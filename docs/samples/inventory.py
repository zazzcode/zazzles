#!/usr/bin/env python3
"""Render the public inventory previews offline from saved CycloneDX JSON."""
import argparse
from html import escape
import json
from pathlib import Path

APPS = {
    "juice-shop": ("juice-shop", "juice-shop/juice-shop"),
    "vuln-nextjs": ("vuln-nextjs", "zazzcode/vuln-nextjs"),
    "vuln-symfony": ("vuln-symfony", "zazzcode/vuln-symfony"),
    "ThreatByte": ("ThreatByte", "anotherik/ThreatByte"),
    "capital": ("capital", "Checkmarx/capital"),
    "Damn-Vulnerable-GraphQL-Application": ("Damn-Vulnerable-GraphQL-Application", "dolevf/Damn-Vulnerable-GraphQL-Application"),
    "vuln-yarn-berry": ("vuln-yarn-berry", "zazzcode/vuln-yarn-berry"),
    "vuln-yarn-classic": ("vuln-yarn-classic", "zazzcode/vuln-yarn-classic"),
    "vulnapp-python": ("vulnapp-python", "AquilaX-AI/vulnapp-python"),
    "vuln-django-play-plus": ("vuln-django-play-plus", "zazzcode/vuln-django-play-plus"),
    "DVWA": ("DVWA", "digininja/DVWA"),
}


def row(component):
    props = {p["name"]: p["value"] for p in component["properties"]}
    name = "/".join(filter(None, (component.get("group"), component["name"])))
    scope = props["zazzles:scope"]
    scope = {"prod": "Production", "dev": "Development"}.get(scope, scope)
    return (
        f'<tr><th scope="row">{escape(name)}<small>{escape(component["purl"])}</small></th>'
        f'<td>{escape(component["version"])}</td><td>{escape(scope)}</td>'
        f'<td>{escape(props["zazzles:source"])}</td></tr>'
    )


def render(folder, title, repo):
    bom = json.loads((folder / "sbom.cdx.json").read_text(encoding="utf-8"))
    revision = bom["metadata"]["component"]["version"]
    components = sorted(bom["components"], key=lambda c: c["purl"].casefold())
    rows = "\n".join(row(c) for c in components)
    audit = ('<a href="report.html">Open the separate Dependency Audit report</a>'
             if (folder / "report.html").is_file() else
             "No Dependency Audit findings or recommendations are published for this app.")
    gaps = []
    for prop in bom["metadata"]["properties"]:
        value = prop["value"]
        if prop["name"] != "zazzles:input" or " · captured · sha256 " in value:
            continue
        detail = escape(value.split(" · sha256 ")[0])
        if "marker_unbound" in value:
            detail += ". Audit could not determine whether every conditional requirement applies. Verify the Python environment and requested extras."
        gaps.append(f"<li>{detail}</li>")
    coverage = "<aside><strong>Coverage gap</strong><ul>" + "".join(gaps) + "</ul></aside>" if gaps else ""
    return f"""<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{escape(title)} · Component inventory · Zazzles</title>
<style>
*{{box-sizing:border-box}}
body{{margin:0;background:#f2f6f5;color:#192d39;font:16px/1.5 system-ui,sans-serif}}
main{{max-width:1120px;margin:auto;padding:2rem 4%;overflow-wrap:anywhere}}
a{{color:#105f51;font-weight:650;text-underline-offset:.18em}}
nav{{display:flex;justify-content:space-between;gap:1rem;flex-wrap:wrap}}
h1{{font-size:clamp(1.8rem,5vw,2.6rem);line-height:1.1;letter-spacing:-.04em;margin-bottom:.5rem}}
p{{max-width:76ch}}
aside{{background:#fff6e4;border-left:4px solid #a5611b;padding:1rem;margin:1.5rem 0}}
table{{width:100%;border-collapse:collapse;background:white;text-align:left;table-layout:fixed}}
thead{{color:white;background:#125f51}}
th,td{{padding:.8rem;border-bottom:1px solid #ceddda;vertical-align:top}}
th:first-child{{width:38%}}
th:last-child{{width:29%}}
small{{display:block;font-weight:400;color:#495f69}}
@media(max-width:650px){{
thead{{position:absolute;clip-path:inset(100%)}}
tr{{display:grid;grid-template-columns:1fr 1fr;border-bottom:1px solid #ceddda}}
th:first-child,td:last-child{{grid-column:1/-1;width:auto}}
td,th{{border:0;padding:.5rem 1rem}}
td:nth-child(2)::before{{content:"Version "}}
td:last-child::before{{content:"Source "}}
}}
@media print{{body{{background:white;font-size:10pt}}nav{{display:none}}tr{{break-inside:avoid}}thead{{color:inherit;background:white}}}}
</style>
</head>
<body>
<main>
<nav><a href="../../samples.html">← All sample reports</a><a href="sbom.cdx.json">CycloneDX JSON</a></nav>
<h1>{escape(title)}</h1>
<a href="https://github.com/{repo}">Project home</a> · <a href="https://github.com/{repo}/tree/{escape(revision)}">Revision {escape(revision[:7])}</a>
<aside><strong>Inventory only.</strong> These versions come from saved inputs. They do not establish what is deployed or which components are affected. {audit}</aside>{coverage}
<h2 id="components">{len(components):,} components</h2>
<p>Use your browser’s Find command to locate a package. A version can appear in more than one project or scope.</p>
<table aria-labelledby="components">
<thead><tr><th scope="col">Package and package URL</th><th scope="col">Version</th><th scope="col">Scope</th><th scope="col">Source</th></tr></thead>
<tbody>
{rows}
</tbody>
</table>
</main>
</body>
</html>
"""


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="compare without writing")
    args = parser.parse_args()
    root = Path(__file__).resolve().parent
    index = (root / "samples.html").read_text(encoding="utf-8")
    for key, (title, repo) in APPS.items():
        folder = root / "dependency-audit" / key
        page = folder / "inventory.html"
        data = render(folder, title, repo).encode("utf-8")
        if args.check:
            if b"marker_unbound" in (folder / "sbom.cdx.json").read_bytes() and b"Coverage gap" not in data:
                raise SystemExit(f"Missing marker coverage for {title}")
            if page.read_bytes() != data or page.relative_to(root).as_posix() not in index:
                raise SystemExit(f"Stale or unlinked inventory for {title}")
            if f'https://github.com/{repo}"' not in index:
                raise SystemExit(f"Missing project home for {title}")
        else:
            page.write_bytes(data)


if __name__ == "__main__":
    main()
