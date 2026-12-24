"""Write the saved copies of the scanner runs of 2026-12-22 and 2026-12-24 from the raw output.

    python3 .zazz/evaluation/write-sample-copies.py RAW_ROOT [--check]

RAW_ROOT holds one folder for each application, with the run folders named in SCANNERS.
Each copy is docs/samples/<application>/<folder>/results.json and metadata.json. A copy
keeps the rule, severity, CWE and place of a result. It leaves out messages and source text.
--check writes nothing. It exits 1 when a saved file differs from what the raw output gives.
"""
import collections
import hashlib
import json
import pathlib
import sys
import urllib.parse

# application: (revision, folder name of the scanned checkout)
APPS = {
    'juice-shop': ('f189f521266f42c6bd05884468292000cee852ed', 'juice-shop'),
    'oss-oopssec-store': ('2d530ef3c0e668022c93fd2c03b52eef4691a6c3', 'oss-oopssec-store'),
    'vuln-symfony': ('086f81f941501bd1170b249e01107ba99beb2962', 'vuln-symfony'),
    'dvwa': ('a1978a2fed195acd093010af6395f86a281537ca', 'DVWA'),
    'capital': ('70c0bfd93d83b266f8e85fb7b21509718b657ac0', 'capital'),
    'vulnapp-python': ('700c477dd9ce5997a1e891dfc112487ae5027a57', 'vulnapp-python'),
    'vuln-django-play-plus': ('70ea2995ae4769b014f699d011e0c97520bc84ca', 'source'),
    'benchmark-python': ('f1291485808b66e20ddb6b01b10dc71b3df8c8ba', 'source'),
}
# Applications that got these scanners on 2026-12-24, with the balanced rules only.
ADDED = {
    'vuln-nextjs': ('f5d47de3b684f532141b8b4127060189c236dfd6', 'vuln-nextjs'),
    'ThreatByte': ('ede28f27e7e5061866a67b19b6088df4dd11c569', 'ThreatByte'),
}
PHP = {'dvwa', 'vuln-symfony'}
SCANNED_SOURCE = {
    'vuln-django-play-plus': 'export made with scripts/export_scan_source.py, committed as '
                             'fc14de3b95b5d6ea3bc16bdad909b0066c3aaf3c',
}
EXCLUDES = ('; excludes node_modules, vendor, .github, dist, build, var, .next, test-results, *.min.js, '
            'frontend/src/assets/private/three.js')
RULES = ('1592 community security rules: Semgrep public registry (https://semgrep.dev/c/r/all, 2026-12-22) plus '
         'elttam 24426856, kondukto-io e5d44652, patched-codes 1118d798 and gitlab sast-rules 33f1b38c')
TESTS = ('; also excludes tests: test, tests, __tests__, cypress, e2e, testing, *.spec.*, *.test.*, test_*.py, *_test.py, '
         'conftest.py')
BALANCED = (', without the 37 rules (32 names) switched off in .zazz/evaluation/balanced-rules-20261223.json: 1555 rules; '
            'SHA-256 of the rule file: ')
NOTE = ('Curated copy: rule, severity, CWE and place only, with paths relative to the sample root. Rule messages and '
        'source excerpts are left out. Raw output, with SARIF, is under <TEST_FINDINGS>/{app}/{run}/.')
CODEQL_NOTE = 'Curated copy: rule, severity, CWE and place only. Raw SARIF is under <TEST_FINDINGS>/{app}/'
CODEQL_REPO = '; run on GitHub in https://github.com/zazzcode/codeql-{app}'

# folder of the copy: how it was made. `runs` lists run folders, and the first that exists is used. `setups` lists (label, run folder), and all are combined.
SCANNERS = {
    'semgrep/20261222-wide-rules-01': {
        'tool': 'Semgrep Community Edition', 'version': '1.183.0',
        'rules': RULES + '; snapshot semgrep-rules/20261222-wide',
        'options': '--oss-only --metrics=off --x-ignore-semgrepignore-files --timeout 30 --timeout-threshold 0 '
                   '--max-target-bytes 0' + EXCLUDES,
        'runs': ['semgrep-20261222-2-wide']},
    'opengrep/20261222-wide-rules-01': {
        'tool': 'OpenGrep', 'version': '2.2.0',
        'rules': RULES + ', with taint_interfile set on all 203 taint rules; snapshot '
                         'semgrep-rules/20261222-wide-interfile',
        'options': '--taint-intrafile --enable-interfile --x-ignore-semgrepignore-files --timeout 30 '
                   '--max-target-bytes 0' + EXCLUDES,
        'runs': ['opengrep-20261222-4-wide-interfile']},
    'bearer/20261222-extended-rules-01': {
        'tool': 'Bearer CLI', 'version': 'source build a7a87529a12af1eb2afaa7864dc043b6ab8d9c4e',
        'rules': 'Bearer/bearer-rules 82c335f781a61a6d8b052394f84fd1d93edec467 with 5 files added and 18 changed for '
                 'the comparison (SHA-256 of the rules SHA256SUMS: '
                 '81eb5f73a6e73b3c6a0427f9982343eee8c479347ef106ee0f78e577b76f6f45); default rules disabled',
        'options': 'sast scanner, --skip-test=false --skip-git-ignore --ignore-git --force' + EXCLUDES,
        'runs': ['bearer-20261222-3-extended', 'bearer-20261222-1-extended']},
    'codeql/20261222-security-extended-01': {
        'rules': 'GitHub code scanning default setup, security-extended suite',
        'options': 'default setup, default threat model, no path exclusions' + CODEQL_REPO,
        'setups': [(None, 'codeql-20261222-1')],
        'note': CODEQL_NOTE + 'codeql-20261222-1/.'},
    'codeql/20261222-tuned-01': {
        'rules': 'GitHubSecurityLab/CodeQL-Community-Packs at 7e4deb801728aa1e22ff411811640e1f610d86da: '
                 'configs/synthetics.yml, and the audit suite of each language (pack 0.9.2)',
        'options': 'local threat model; synthetics.yml leaves out test folders' + CODEQL_REPO,
        'setups': [('synthetics', 'codeql-20261222-2-tuned'), ('audit', 'codeql-20261222-3-audit')],
        'note': CODEQL_NOTE + 'codeql-20261222-2-tuned/ and codeql-20261222-3-audit/.'},
}
WIDE = {tool: SCANNERS[f'{tool}/20261222-{name}-rules-01'] for tool, name in (('semgrep', 'wide'), ('opengrep', 'wide'), ('bearer', 'extended'))}
ADDED_SCANNERS = {
    'semgrep/20261224-balanced-rules-01': WIDE['semgrep'] | {
        'rules': RULES + BALANCED + 'e7b5257e5a1893e358329765e6bb3f6a2ec95aee0c77d47deef64d14ee49d9ac',
        'options': WIDE['semgrep']['options'] + TESTS, 'date': '2026-12-24', 'runs': ['semgrep-20261224-balanced']},
    'opengrep/20261224-balanced-rules-01': WIDE['opengrep'] | {
        'rules': RULES + BALANCED + '1d7eec7fb3a3f76cca4bfed0084eedf22322fa98b20350a5082e58dfce16f5ca, with taint_interfile set on '
                 'its 190 taint rules',
        'options': WIDE['opengrep']['options'] + TESTS, 'date': '2026-12-24', 'runs': ['opengrep-20261224-balanced']},
    'bearer/20261224-balanced-rules-01': WIDE['bearer'] | {
        'rules': WIDE['bearer']['rules'] + '; without the 11 rules switched off in .zazz/evaluation/balanced-rules-20261223.json',
        'options': WIDE['bearer']['options'] + TESTS, 'date': '2026-12-24', 'runs': ['bearer-20261224-balanced']},
}


def codeql(repository, runs):
    """The two CodeQL setups of 2026-12-22, run again on 2026-12-24 in another repository."""
    where, names = f'; run on GitHub in https://github.com/zazzcode/{repository}', [f'codeql-20261224-{r}' for r in runs]
    plain, tuned = SCANNERS['codeql/20261222-security-extended-01'], SCANNERS['codeql/20261222-tuned-01']
    return {
        'codeql/20261224-security-extended-01': plain | {
            'options': 'default setup, default threat model, no path exclusions' + where, 'date': '2026-12-24',
            'setups': [(None, names[0])], 'note': CODEQL_NOTE + f'{names[0]}/.'},
        'codeql/20261224-tuned-01': tuned | {
            'options': 'local threat model; synthetics.yml leaves out test folders' + where, 'date': '2026-12-24',
            'setups': [('synthetics', names[1]), ('audit', names[2])], 'note': CODEQL_NOTE + f'{names[1]}/ and {names[2]}/.'}}


# Later runs of 2026-12-24: the current vuln-nextjs with every scanner, and CodeQL on ThreatByte.
LATER = {
    'vuln-nextjs': (('aeae20a12b7fd100f96c43a4cdd86e374bec613c', 'vuln-nextjs-main'), {
        f'{tool}/20261224-balanced-rules-02': ADDED_SCANNERS[f'{tool}/20261224-balanced-rules-01'] | {
            'runs': [f'{tool}-20261224-main-balanced']} for tool in ('semgrep', 'opengrep', 'bearer')}
        | codeql('vuln-nextjs, branch codeql-comparison-main', ('main-1', 'main-2-tuned', 'main-3-audit'))),
    'ThreatByte': (ADDED['ThreatByte'], codeql('ThreatByte, branch codeql-comparison', ('1', '2-tuned', '3-audit'))),
}


def relative(path, checkout):
    if not path.startswith('/'):
        return path
    return path.split(f'/{checkout}/', 1)[1]


def bearer_rows(data, checkout):
    for severity, found in data.items():
        for x in found:
            yield {'rule': x['id'], 'severity': severity, 'path': relative(x['filename'], checkout),
                   'line': x['line_number'], 'end_line': x['sink']['end'],
                   'cwe': ['CWE-' + c for c in x['cwe_ids']]}


def semgrep_rows(data, checkout):
    for x in data['results']:
        cwe = x['extra']['metadata'].get('cwe') or []
        cwe = [cwe] if isinstance(cwe, str) else cwe
        yield {'rule': x['check_id'].split('.', 2)[-1], 'severity': x['extra']['severity'],
               'path': relative(x['path'], checkout), 'line': x['start']['line'], 'end_line': x['end']['line'],
               'cwe': [c.split(':')[0] for c in cwe]}


def codeql_rows(run, setup):
    rules = {q['id']: q for part in [run['tool']['driver']] + run['tool'].get('extensions', [])
             for q in part.get('rules', [])}
    for x in run['results']:
        if not x.get('locations'):
            continue
        rule = rules.get(x['ruleId'], {})
        properties = rule.get('properties', {})
        place = x['locations'][0]['physicalLocation']
        region = place.get('region', {'startLine': 1})
        row = {'rule': x['ruleId']}
        if setup:
            row['setup'] = setup
        row.update({
            'severity': properties.get('security-severity') or rule.get('defaultConfiguration', {}).get('level'),
            # SARIF gives a URI, so a path such as app/products/[id]/page.tsx arrives percent-encoded.
            'path': urllib.parse.unquote(place['artifactLocation']['uri']), 'line': region['startLine'],
            'end_line': region.get('endLine', region['startLine']),
            'cwe': ['CWE-' + str(int(t.split('cwe-')[-1])) for t in properties.get('tags', []) if 'cwe-' in t]})
        yield row


def build(root, app, folder):
    """Return the two files of one copy as text."""
    pin, later = LATER.get(app, (None, {}))
    spec = (SCANNERS | ADDED_SCANNERS | later)[folder]
    revision, checkout = pin if folder in later else (APPS | ADDED)[app]
    meta = {'tool': spec.get('tool', 'CodeQL')}
    raw, rows, errors = hashlib.sha256(), [], None
    if 'setups' in spec:
        versions = set()
        for setup, run in spec['setups']:
            files = sorted((root / app / run).rglob('*.sarif'), key=str)
            if not files:
                raise SystemExit(f'no SARIF in {app}/{run}')
            for file in files:
                text = file.read_bytes()
                raw.update(text)
                for part in json.loads(text)['runs']:
                    versions.add(part['tool']['driver'].get('semanticVersion'))
                    rows += codeql_rows(part, setup)
        meta['version'], note = '/'.join(sorted(filter(None, versions))), spec['note'].format(app=app)
    else:
        run = next((r for r in spec['runs'] if (root / app / r).is_dir()), None)
        if not run:
            raise SystemExit(f'no run of {spec["tool"]} for {app}')
        text = (root / app / run / 'results.json').read_bytes()
        raw.update(text)
        data = json.loads(text)
        if folder.startswith('bearer/'):
            rows = list(bearer_rows(data, checkout))
        else:
            rows, errors = list(semgrep_rows(data, checkout)), len(data['errors'])
        meta['version'], note = spec['version'], NOTE.format(app=app, run=run)
    rows.sort(key=lambda x: (x['path'], x['line'], x['rule']))
    results = '{"results": [\n' + ',\n'.join(json.dumps(x) for x in rows) + '\n]}\n'
    meta.update({'rules': spec['rules'], 'options': spec['options'].format(app=app), 'date': spec.get('date', '2026-12-22'),
                 'target_revision': revision, 'results': len(rows),
                 'distinct_locations': len({(x['path'], x['line']) for x in rows})})
    if errors is not None:
        meta['error_records'] = errors
    names = collections.Counter(x['rule'].split('.')[-1] for x in rows)
    meta.update({'results_sha256': hashlib.sha256(results.encode()).hexdigest(),
                 'raw_results_sha256': raw.hexdigest(),
                 'by_rule': dict(sorted(names.items(), key=lambda k: (-k[1], k[0]))), 'note': note})
    if app in SCANNED_SOURCE:
        meta['scanned_source'] = SCANNED_SOURCE[app]
    return {'results.json': results, 'metadata.json': json.dumps(meta, indent=2) + '\n'}


def main(argv):
    check = '--check' in argv
    paths = [a for a in argv if a != '--check']
    if len(paths) != 1:
        raise SystemExit(__doc__)
    root, samples = pathlib.Path(paths[0]), pathlib.Path(__file__).resolve().parents[2] / 'docs' / 'samples'
    files = different = 0
    copies = [(app, folder) for app in APPS for folder in SCANNERS if not (app in PHP and folder.startswith('codeql/'))]
    copies += [(app, folder) for app in ADDED for folder in ADDED_SCANNERS]
    copies += [(app, folder) for app, (_, later) in LATER.items() for folder in later]
    for app, folder in copies:
        for name, text in build(root, app, folder).items():
            target = samples / app / folder / name
            files += 1
            if check:
                if not target.is_file() or target.read_text() != text:
                    different += 1
                    print('differs:', target.relative_to(samples))
            else:
                target.parent.mkdir(parents=True, exist_ok=True)
                target.write_text(text)
    print(f'{files} files, {different} different' if check else f'{files} files written')
    return 1 if different else 0


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
