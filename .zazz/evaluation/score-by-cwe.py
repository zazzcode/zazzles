#!/usr/bin/env python3
"""Score scanner results against an answer key that gives a CWE for each row.

Used for vuln-django-play-plus, whose key has 201 weaknesses and 98 safe twins of
46 CWEs. The counting rules are those of comparison-results.md, with the weakness
class taken from the CWE that the scanner's own rule states:

- same file, and a CWE that ACCEPT lists for the row's CWE;
- the result starts within three lines of the row's line, or its range covers it;
- a result belongs to the nearest row it fits, a safe twin included. Rows at the
  same distance share it;
- a row without a line matches on file and CWE.

A rule that states no CWE gets one from the class map of match-scanner-results.py.
ACCEPT was written from the key alone, before any result on this application was read.
RULE_CWE was added afterwards.

  score-by-cwe.py KEY [--decisions FILE] NAME=RESULTS...

RESULTS is a Semgrep or OpenGrep results.json, a Bearer results.json (NAME starts
with bearer) or a directory with SARIF files.
"""
import argparse
import collections
import glob
import importlib.util
import json
import os
import re
import urllib.parse

ACCESS = {284, 285, 306, 639, 862, 863}
QUERY = {89, 564, 943}
ACCEPT = {
    22: {22, 23, 35, 36, 73, 98}, 78: {77, 78, 88}, 88: {77, 78, 88}, 79: {79, 80, 83, 116},
    89: QUERY, 943: QUERY, 95: {94, 95, 96, 1336}, 1336: {94, 95, 96, 1336}, 134: {94, 134, 1336},
    117: {93, 117}, 200: {200}, 204: {203, 204}, 208: {203, 208}, 209: {200, 209, 210, 211},
    250: {250, 269}, 256: {256, 257, 312, 522}, 307: {307, 799}, 330: {330, 331, 335, 338},
    345: {345, 347, 565}, 565: {345, 565, 784}, 352: {352}, 362: {362, 366, 367}, 384: {384},
    434: {434}, 488: {200, 488, 668}, 489: {11, 215, 489}, 497: {200, 497}, 502: {502},
    532: {532, 1295}, 601: {601}, 611: {611, 776, 827}, 613: {613}, 614: {311, 319, 614},
    639: ACCESS, 862: ACCESS, 863: ACCESS, 640: {640}, 798: {259, 321, 798}, 915: {915},
    916: {327, 328, 759, 760, 916}, 918: {918}, 942: {183, 346, 942}, 1004: {1004}, 1021: {451, 1021},
    1188: {276, 665, 1188}, 1236: {1236}, 1333: {185, 400, 730, 1333},
}
# Rules whose stated CWE is not the weakness that their message describes. Added after
# the first scoring, by rule and not by place, so they also count at safe twins.
RULE_CWE = [
    ('django-orm-dynamic', 943), ('tainted-sql-string', 89), ('non-literal-import', 95),
    ('secret-in-build-arg', 798), ('python_lang_weak_random', 330), ('python_django_debug_mode_enabled', 489),
    ('python_lang_regex_using_user_input', 1333), ('python_django_template_injection', 1336),
    ('py/template-injection', 1336), ('githubsecuritylab/mass-assignment', 915),
]
CLASS_CWE = {
    'nosql': 943, 'sql': 89, 'xss': 79, 'command': 78, 'path': 22, 'ssrf': 918, 'code': 95, 'redirect': 601,
    'deserialization': 502, 'mass-assignment': 915, 'weak-hash': 328, 'exposure': 200, 'logging': 532,
}
_spec = importlib.util.spec_from_file_location(
    'matcher', os.path.join(os.path.dirname(os.path.abspath(__file__)), 'match-scanner-results.py'))
matcher = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(matcher)


def numbers(values):
    values = [values] if isinstance(values, (str, int)) else values or []
    return {int(m) for v in values for m in re.findall(r'(?:cwe-)?0*(\d+)', str(v).lower().split(':')[0])[:1]}


def result(rule, path, start, end, cwes):
    cwes = cwes | {cwe for part, cwe in RULE_CWE if part in rule}
    if not cwes:
        fallback = CLASS_CWE.get(matcher.rule_class(rule))
        cwes = {fallback} if fallback else set()
    return {'rule': rule, 'file': path, 'line': start, 'end': max(start, end or start), 'cwes': cwes}


def load(name, path, root):
    strip = lambda p: p.split(root, 1)[-1].lstrip('/')
    out = []
    if os.path.isdir(path):
        for file in sorted(glob.glob(path + '/**/*.sarif', recursive=True)):
            for run in json.load(open(file))['runs']:
                tags = {}
                for part in [run['tool']['driver']] + run['tool'].get('extensions', []):
                    for q in part.get('rules', []):
                        tags[q['id']] = [t.split('/')[-1] for t in q.get('properties', {}).get('tags', []) if 'cwe-' in t]
                for x in run['results']:
                    if x.get('locations'):
                        place = x['locations'][0]['physicalLocation']
                        region = place.get('region', {})
                        start = region.get('startLine', 1)
                        # SARIF gives a URI: decode it, or a file such as app/[id]/page.tsx never matches a key row.
                        out.append(result(x['ruleId'], urllib.parse.unquote(place['artifactLocation']['uri']), start,
                                          region.get('endLine'), numbers(tags.get(x['ruleId']))))
        return out
    data = json.load(open(path))
    if name.startswith('bearer'):
        for items in data.values():
            for x in items if isinstance(items, list) else []:
                sink = x.get('sink') or {}
                out.append(result(x['id'], strip(x['full_filename'] if root in x.get('full_filename', '') else x['filename']),
                                  x['line_number'], sink.get('end'), numbers(x.get('cwe_ids'))))
        return out
    for x in data['results']:
        out.append(result(x['check_id'].split('.')[-1], strip(x['path']), x['start']['line'], x['end']['line'],
                          numbers(x['extra'].get('metadata', {}).get('cwe'))))
    return out


def gap(row, r):
    """Line distance when the result is close enough to the row, else None."""
    if not row['line']:
        return 0
    if r['line'] <= row['line'] <= r['end']:
        return 0
    d = abs(r['line'] - row['line'])
    return d if d <= 3 else None


def score(rows, results):
    cells = collections.defaultdict(list)
    for r in results:
        near = [(gap(row, r), i) for i, row in enumerate(rows)
                if row['source'] == r['file'] and r['cwes'] & ACCEPT[numbers(row['cwe']).pop()]]
        near = [(d, i) for d, i in near if d is not None]
        for d, i in near:
            if d == min(near)[0]:
                cells[i].append(r)
    return cells


def label(row):
    return f"{row['id']}/{row['role']}/{row['cwe']}/{row['source']}:{row['line'] or 0}"


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument('key')
    p.add_argument('tools', nargs='+')
    p.add_argument('--root', default='/source/', help='path part that ends the scanned folder')
    p.add_argument('--decisions', help='JSON: {tool: {"found": {label: reason}, "not": {label: reason}}}')
    p.add_argument('--near', action='store_true', help='also print results at a missed row that state another CWE')
    p.add_argument('--json', help='write the rows that each tool matched')
    a = p.parse_args()
    rows = [r for r in json.load(open(a.key))['sources'] if r['scanner'] == 'SAST']
    decisions = json.load(open(a.decisions)) if a.decisions else {}
    saved = {}
    for spec in a.tools:
        name, path = spec.split('=', 1)
        results = load(name, path, a.root)
        cells = score(rows, results)
        hit = {label(rows[i]) for i in cells}
        hit = (hit | set(decisions.get(name, {}).get('found', {}))) - set(decisions.get(name, {}).get('not', {}))
        good = [r for r in rows if r['expectedFinding']]
        twins = [r for r in rows if not r['expectedFinding']]
        found = [r for r in good if label(r) in hit]
        flagged = [r for r in twins if label(r) in hit]
        origin = collections.Counter(r['origin'] for r in found)
        print(f"{name}: results {len(results)}, places {len({(r['file'], r['line']) for r in results})}, "
              f"found {len(found)}/{len(good)} (extension {origin['extension']}, upstream {origin['upstream']}), "
              f"twins flagged {len(flagged)}/{len(twins)}")
        saved[name] = {'found': sorted(map(label, found)), 'twins_flagged': sorted(map(label, flagged))}
        if a.near:
            for i, row in enumerate(rows):
                if row['expectedFinding'] and label(row) not in hit and row['line']:
                    other = sorted({(r['rule'], r['line'], tuple(sorted(r['cwes']))) for r in results
                                    if r['file'] == row['source'] and gap(row, r) is not None})
                    if other:
                        print('  near', label(row), row['class'], other[:5])
            for i, rs in cells.items():
                wide = [r for r in rs if r['end'] - r['line'] > 10 and abs(r['line'] - (rows[i]['line'] or 0)) > 3]
                if wide and len(wide) == len(rs):
                    print('  only by a long range', label(rows[i]), [(r['rule'], r['line'], r['end']) for r in wide[:3]])
    if a.json:
        json.dump(saved, open(a.json, 'w'), indent=1)


if __name__ == '__main__':
    main()
