#!/usr/bin/env python3
"""Score saved Code Scan reports against the answer keys of the scanner comparison.

  score-code-scan.py RUNS SOURCES PLACES.json OUT.json [APPLICATION...]

RUNS holds <application>/**/findings.json of one judged run, SOURCES the scanned
folders (the keys of vuln-django-play-plus and vuln-nextjs are inside theirs).
Without a name it scores the six applications of 2026-12-23. The counting
rules are those of comparison-results.md: same file, same class of weakness, and
within three lines when the row has a line. A record belongs to the nearest row,
a safe one included. Rows that share one line are told apart by the entry. Only a
Confirmed record detects a row or can be a false positive. A place that detects no
row is false when the key lists it as safe. Otherwise a "real" for the same kind in
the review of the other scanners' places (false-positive-review-*.json) counts, then
PLACES (code-scan-place-review-*.json), then any other verdict of that review.
The distance counts from the whole call, not only from its first line. For the runs
of 2026-12-23 both give the same rows.
"""
import collections
import glob
import importlib.util
import json
import os
import re
import sys

HERE = os.path.dirname(os.path.abspath(__file__))


def module(name, file):
    spec = importlib.util.spec_from_file_location(name, os.path.join(HERE, file))
    m = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(m)
    return m


matcher, cwe = module('matcher', 'match-scanner-results.py'), module('cwe', 'score-by-cwe.py')
CONFIRMED = {'confirmed_vulnerability', 'confirmed_data_exposure'}
APPS = ['juice-shop', 'oss-oopssec-store', 'dvwa', 'vuln-symfony', 'vulnapp-python', 'vuln-django-play-plus']
CLASS_CWE = {'authorization': 862, 'enumeration': 204, 'recovery': 640, 'upload': 434, 'weak-hash': 916, 'exposure': 200,
             'logging': 532, 'pollution': 1321, 'redirect': 601, 'deserialization': 502, 'mass-assignment': 915, 'ssrf': 918,
             'path': 22, 'command': 78, 'xss': 79, 'sql': 89, 'nosql': 943}
CONFIG_CWES = {489, 614, 942, 1004, 1021, 1188, 311, 319}
PYTHON = {'vulnapp-python', 'vuln-django-play-plus', 'capital', 'ThreatByte'}
PYTHON_CWES = {22, 78, 79, 88, 89, 95, 434, 502, 532, 601, 918, 1336}
ORDER = ['real', 'practice', 'false']
READ = 'read'
# Generated routes of Juice Shop share server.ts:529: the entry tells the rows apart.
ENTRY = {'JS-MASS-01': 'POST /api/Users', 'JS-AUTHZ-01': 'PUT /api/Products', 'JS-AUTHZ-04': 'PUT /api/Hints',
         'JS-MASS-02': 'POST /api/Feedbacks', 'JS-MASS-03': 'POST /api/Complaints', 'JS-MASS-04': 'POST /api/Recycles',
         'JS-MASS-05': 'POST /api/PrivacyRequests', 'JS-MASS-06': 'POST /api/SecurityAnswers',
         'JS-X-AUTHZ-07': 'DELETE /api/Feedbacks', 'JS-X-AUTHZ-08': 'DELETE /api/BasketItems'}


# The key gives no line for the stored guestbook. The shared page prints it here, as counted for OpenGrep.
LINE = {'XSSS-001': 388}
# Kinds with a check whose check leaves this form out, by the page of the kind.
NO_CHECK = {'JS-X-CONF-05'}  # CORS
LONG = 40  # a longer range is a whole function or file, and says nothing about one of its lines


def split(anchor):
    file, _, line = str(anchor).rpartition(':')
    return (file, int(line)) if line.isdigit() else (str(anchor), None)


def key(app, sources):
    if app == 'vuln-django-play-plus':
        d = json.load(open(f'{sources}/{app}/tests/expected-scanner-findings.json'))
        return [{'id': f"{r['id']}/{r['role']}", 'known': bool(r['expectedFinding']), 'cwe': r['cwe'], 'class': r['class'],
                 'at': [(r['source'], r.get('line'))], 'what': r.get('symbol')} for r in d['sources']
                if r['scanner'] == 'SAST']
    if app in ('vulnapp-python', 'capital'):
        d = json.load(open(f'{HERE}/{app}-key.json'))
        return [{'id': r['id'], 'known': g == 'rows', 'class': r['class'], 'cwe': r.get('cwe'), 'at': [split(a) for a in r['anchors']],
                 'what': r.get('what') or r.get('why_safe')} for g in ('rows', 'safe_controls') for r in d[g]]
    if app == 'vuln-nextjs':  # one row for each file, without a line
        d = json.load(open(f'{sources}/{app}/tests/expected-scanner-findings.json'))
        names = {n: c for c, n in CLASS_CWE.items()} | {95: 'code'}
        return [{'id': r['id'], 'known': r['expectedFinding'], 'class': names[cwe.numbers(r['cwe']).pop()], 'cwe': r['cwe'],
                 'at': [(r['source'], None)], 'what': r['cwe']} for r in d['sources'] if r['scanner'] == 'SAST']
    if app == 'ThreatByte':
        d = json.load(open(f'{HERE}/../../docs/samples/ThreatByte/cases.json'))
        known, safe = {'construction', 'raw_xss', 'candidate'}, {'bound', 'encoded'}
        return [{'id': r['id'], 'known': r['expect'] in known, 'class': matcher.KIND_CLASS[r['kind']], 'cwe': f"CWE-{CLASS_CWE[matcher.KIND_CLASS[r['kind']]]}",
                 'at': [(r['file'], r['line'])], 'what': r['kind']} for r in d['cases'] if r['expect'] in known | safe]
    out = []
    for r in json.load(open(f'{HERE}/recall-gap-inventory/cases.json'))['cases']:
        if r['app'] == app and r.get('kind') and r['expect'] in matcher.POSITIVE | matcher.SAFE:
            out.append({'id': r['id'], 'known': r['expect'] in matcher.POSITIVE, 'class': matcher.KIND_CLASS.get(r['kind'], '?'),
                        'at': [(f, LINE.get(r['id'], line)) for f, line in matcher.anchors(r)], 'what': r['kind']})
    if app == 'juice-shop':
        for r in json.load(open(f'{HERE}/juice-shop-comparison-rows.json'))['rows']:
            out.append({'id': r['id'], 'known': True, 'class': r['class'], 'at': [split(a) for a in r['anchors']], 'what': r['what']})
        if not any(r['id'] == 'JS-SECRET-01' for r in out):
            out.append({'id': 'JS-SECRET-01', 'known': True, 'class': 'secret', 'at': [('lib/insecurity.ts', 21), ('lib/insecurity.ts', 54)], 'what': 'private key in the source'})
    return out


def spans(node):
    """Every source range that a record holds, without the context sent along with it."""
    if isinstance(node, dict):
        if 'file' in node and 'start_line' in node:
            yield node['file'], node['start_line'], node['end_line']
        for k, x in node.items():
            if k not in ('context', 'middleware', 'assessment'):
                yield from spans(x)
    elif isinstance(node, list):
        for x in node:
            yield from spans(x)


def records(path):
    d = json.load(open(path))
    uses, entries = {u['id']: u for u in d['uses']}, {e['id']: e for e in d['entries']}
    for f in d['findings']:
        u = uses[f['use_id']]
        s = u['sink']['span']
        status = 'confirmed' if f['status'] in CONFIRMED else 'review' if f['status'].startswith('needs_') else \
            'protected' if f['status'].startswith('protected') else f['status']
        yield {'file': s['file'], 'line': s['start_line'], 'end': s['end_line'], 'class': matcher.KIND_CLASS.get(u['kind'], u['kind']),
               'status': status, 'entry': (entries.get(f['entry_id']) or {}).get('name', ''), 'path': list(spans(u)),
               'sent': (u.get('assessment') or {}).get('status') == 'completed'}


def fits(row, r):
    if row.get('cwe') and row['id'].count('/'):  # the key with a CWE for each row
        n = cwe.numbers(row['cwe']).pop()
        if r['class'] == 'configuration':
            return n in CONFIG_CWES
        want = {'code': {95, 1336}}.get(r['class'], {CLASS_CWE.get(r['class'])})
        return bool(want & cwe.ACCEPT.get(n, {n}))
    same = row['class'] == r['class'] or {row['class'], r['class']} <= {'code', 'ssti', 'template-injection'}
    return same and (row['id'] not in ENTRY or r['entry'].startswith(ENTRY[row['id']]))


def distance(row, r):
    best = None
    for file, line in row['at']:
        if file != r['file']:
            continue
        d = 0 if line is None or r['line'] <= line <= r['end'] else abs(r['line'] - line)
        best = d if best is None else min(best, d)
    return best


def has_check(app, row):
    """Code Scan has a check for the kind in the language (docs/scan/detection-capabilities.md)."""
    if row['id'] in NO_CHECK:
        return False
    if app in PYTHON:
        return cwe.numbers(row['cwe']).pop() in PYTHON_CWES
    return row['class'] in set(CLASS_CWE) - {'recovery'} | {'configuration', 'code'}


def cause(app, row, own, path):
    """Why a known row is not detected: from the records at its line, else from those whose path crosses it."""
    if any(r['status'] == 'confirmed' for r in path):
        return 'confirmed at the call'
    if own or path:
        return 'recorded, not confirmed' if any(r['sent'] for r in own or path) else 'recorded, never sent'
    return 'check, but no record' if has_check(app, row) else 'no check for the kind'


def nearest(rows, r):
    """The rows that a record belongs to: the nearest within three lines, a safe one included."""
    near = [(distance(w, r), i) for i, w in enumerate(rows) if fits(w, r)]
    near = [(d, i) for d, i in near if d is not None and d <= 3]
    return [i for d, i in near if d == min(near)[0]]


def judge(detects, safe, saved, read):
    """The verdict of a confirmed place, its basis, and the reading that gave it.

    A place at a safe row is false even when another kind of claim there is real. No place
    of the runs of 2026-12-23 is affected; such a place needs a decision by hand.
    """
    if detects:
        return 'real', 'key', {'reason': 'In the answer key.', 'proof': ''}
    if safe:
        return 'false', 'key', {'reason': 'The answer key lists it as safe.', 'proof': ''}
    before = 'review 2026-12-22'
    for verdicts, basis, kinds in ((saved, before, ['real']), (read, READ, ORDER), (saved, before, ORDER)):
        for kind in kinds:
            for v in verdicts:
                if v['verdict'] == kind:
                    return kind, basis, v
    return 'none', '', {'reason': '', 'proof': ''}


def main():
    runs, sources, places_file, out = sys.argv[1:5]
    day = re.sub(r'.*(\d{4})(\d\d)(\d\d).*', r'read \1-\2-\3', os.path.basename(places_file))
    saved, read = collections.defaultdict(list), collections.defaultdict(list)
    for app, items in json.load(open(f'{HERE}/false-positive-review-20261222.json'))['apps'].items():
        for v in items:
            for x in v['verdicts']:
                for rule in x['rules']:
                    saved[app, v['place'], matcher.rule_class(rule)].append(x)
    for v in json.load(open(places_file))['claims']:
        read[v['app'], v['place']].append(v)
    result = {}
    for app in sys.argv[5:] or APPS:
        rows, recs = key(app, sources), list(records(sorted(glob.glob(f'{runs}/{app}/**/findings.json', recursive=True))[-1]))
        hit, places = collections.defaultdict(list), collections.defaultdict(lambda: {'records': 0, 'classes': set(), 'detects': set(), 'safe': set()})
        for r in recs:
            own = nearest(rows, r)
            for i in own:
                hit[i].append(r)
            if r['status'] == 'confirmed':
                p = places[f"{r['file']}:{r['line']}"]
                p['records'] += 1
                p['classes'].add(r['class'])
                p['detects'] |= {rows[i]['id'] for i in own if rows[i]['known']}
                p['safe'] |= {rows[i]['id'] for i in own if not rows[i]['known']}
        detected, missed = [], []
        for i, w in enumerate(rows):
            if not w['known']:
                continue
            at = [f'{f}:{line or 0}' for f, line in w['at']]
            if any(r['status'] == 'confirmed' for r in hit[i]):
                detected.append({'id': w['id'], 'at': at})
                continue
            path = [r for r in recs if fits(w, r) and any(f == a and line and b <= line <= e and e - b < LONG for f, line in w['at'] for a, b, e in r['path'])]
            missed.append({'id': w['id'], 'at': at, 'cause': cause(app, w, hit[i], path),
                           'recorded_at': sorted({f"{r['file']}:{r['line']} {r['status']}" for r in hit[i] or path})})
        listed = []
        for p, x in sorted(places.items()):
            verdict, basis, why = judge(x['detects'], x['safe'], [v for c in sorted(x['classes']) for v in saved[app, p, c]], read[app, p])
            listed.append({'place': p, 'classes': sorted(x['classes']), 'records': x['records'], 'verdict': verdict, 'basis': day if basis == READ else basis,
                           'detects': sorted(x['detects']), 'reason': why['reason'], 'proof': why['proof']})
        n = collections.Counter(p['verdict'] for p in listed)
        assert not n['none'], [p for p in listed if p['verdict'] == 'none']
        result[app] = {'known': len(detected) + len(missed), 'detected': len(detected), 'false_positives': n['false'],
                       'places_confirmed': len(listed), 'places_real': n['real'], 'places_practice': n['practice'],
                       'records': collections.Counter(r['status'] for r in recs), 'missed_by_cause': collections.Counter(m['cause'] for m in missed),
                       'detected_rows': detected, 'missed_rows': missed, 'places': listed}
        print(app, {k: (dict(v) if isinstance(v, dict) else v) for k, v in result[app].items() if not isinstance(v, list)})
    with open(out, 'w') as f:
        json.dump(result, f, indent=1, ensure_ascii=False)
        f.write('\n')


if __name__ == '__main__':
    main()
