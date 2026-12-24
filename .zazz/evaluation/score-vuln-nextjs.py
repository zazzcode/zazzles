#!/usr/bin/env python3
"""Count what each scanner detects in vuln-nextjs at aeae20a.

    score-vuln-nextjs.py KEY.json

KEY.json is tests/expected-scanner-findings.json of the lab at that revision. The key names one
route file for each row and no line. The places are in vuln-nextjs-places-20261224.json, and the
Code Scan report is the published one in docs/samples/vuln-nextjs/.

A row is detected when a scanner reports its weakness in its route file and the reader called that
report real. Code Scan often reports the query in a shared file, once for each route that reaches it.
Such a record counts for its route: it detects a known row, and it is a false positive when the key
calls the route safe. No other scanner reported a database query in a shared file.
A false positive is a place where every claim of the scanner is false, or such a record on a safe route.
"""
import collections
import json
import os
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
SCANNERS = ['code_scan', 'semgrep', 'opengrep', 'bearer', 'codeql_out_of_the_box', 'codeql_tuned']
# The claims that name the weakness of a row, by the CWE of the row.
QUERY = ('NoSQL', 'Regular expression', 'Remote property', 'Incomplete escaping', 'Input from outside goes into Object')
CLAIMS = {'CWE-89': ('SQL',), 'CWE-79': ('Cross-site scripting',), 'CWE-95': ('Code',), 'CWE-22': ('Path',), 'CWE-78': ('OS command',),
          'CWE-918': ('Server-side',), 'CWE-601': ('Open redirect',), 'CWE-943': QUERY, 'CWE-915': QUERY, 'CWE-1004': ('Cookie',), 'CWE-614': ('Cookie',)}


def main():
    rows = [r for r in json.load(open(sys.argv[1]))['sources'] if r['scanner'] == 'SAST']
    known, safe = collections.defaultdict(list), {r['source'] for r in rows if not r['expectedFinding']}
    for r in rows:
        if r['expectedFinding']:
            known[r['source']].append(r)
    places = json.load(open(f'{HERE}/vuln-nextjs-places-20261224.json'))['places']
    detected, false = {s: set() for s in SCANNERS}, {s: [] for s in SCANNERS}
    for p in places:
        for s in SCANNERS:
            claims = [c for c in p['claims'] if s in c['reported_by']]
            if claims and all(c['verdict'] == 'false' for c in claims):
                false[s].append(p['place'])
            for c in claims:
                if c['verdict'] == 'real':
                    detected[s] |= {r['id'] for r in known[p['place'].rsplit(':', 1)[0]] if c['claim'].startswith(CLAIMS[r['cwe']])}
    own_file = len(detected['code_scan'])
    report = json.load(open(f'{HERE}/../../docs/samples/vuln-nextjs/findings.json'))
    uses, entries = {u['id']: u for u in report['uses']}, {e['id']: e for e in report['entries']}
    for f in report['findings']:
        use, route = uses[f['use_id']], entries[f['entry_id']]['instance_id'].split(':')[0]
        at = use['sink']['span']
        if f['status'] != 'confirmed_vulnerability' or use['kind'] != 'nosql_query_candidate' or at['file'] == route:
            continue
        detected['code_scan'] |= {r['id'] for r in known[route] if CLAIMS[r['cwe']] is QUERY}
        if route in safe:
            false['code_scan'].append(f"{at['file']}:{at['start_line']} from {route}")
    total = {r['id'] for v in known.values() for r in v}
    for s in SCANNERS:
        print(f'{s}: {len(detected[s])} of {len(total)}, false positives {len(false[s])}')
        print('  false:', ', '.join(false[s]) or 'none')
        names = total - detected[s] if s == 'code_scan' else detected[s]
        print('  missed:' if s == 'code_scan' else '  detected:', ', '.join(sorted(names)))
    print(f'Code Scan without the records in shared files: {own_file} of {len(total)}')


if __name__ == '__main__':
    main()
