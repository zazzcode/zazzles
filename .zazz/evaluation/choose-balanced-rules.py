#!/usr/bin/env python3
"""Choose which rules to switch off, so that a scanner reports fewer false positives.

Reads only files of this repository: the reviewed verdicts, the answer keys, the found
lists and the saved results of the runs of 2026-12-22. Results in test files are left
out first (TESTS). Then one rule for every scanner:

  switch a rule off when it is false at MIN places or more, and at more than
  RATIO times as many places as it is real, over the seven applications.

A known weakness stays detected while at least one rule that detected it is left on.
A place is a false positive when every rule left there is false. "held out" chooses the
rules on six applications and counts on the seventh, for each application in turn. It
shows what the choice is worth on code that did not take part in it.

  choose-balanced-rules.py [--ratio 2] [--min 3] [--json FILE | --check FILE]
"""
import argparse
import collections
import glob
import importlib.util
import json
import os
import re

HERE = os.path.dirname(os.path.abspath(__file__))
SAMPLES = os.path.join(HERE, '../../docs/samples')
APPS = ['juice-shop', 'oss-oopssec-store', 'dvwa', 'vuln-symfony', 'capital', 'vulnapp-python', 'vuln-django-play-plus']
TOOLS = ['semgrep_ce_wide', 'opengrep_wide', 'bearer_extended', 'codeql', 'codeql_tuned']
LAB = 'vuln-django-play-plus'
TESTS = re.compile(r'(^|/)(tests?|__tests__|cypress|e2e|testing)/|\.(spec|test)\.[a-z]+$|(^|/)test_[^/]*\.py$|_test\.py$|(^|/)conftest\.py$')
# What a scanner has to understand to find a weakness. Everything not listed is 'other': settings, secrets, login, exposure, logs, business rules.
GROUPS = {
    'input': {'sql', 'nosql', 'xss', 'command', 'path', 'ssrf', 'code', 'redirect', 'deserialization', 'upload', 'pollution', 'xxe',
              22, 78, 79, 88, 89, 95, 117, 134, 434, 502, 601, 611, 918, 943, 1236, 1333, 1336},
    'access': {'authorization', 'mass-assignment', 639, 862, 863, 915},
}
_spec = importlib.util.spec_from_file_location('by_cwe', os.path.join(HERE, 'score-by-cwe.py'))
by_cwe = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(by_cwe)
matcher = by_cwe.matcher


def read(name):
    with open(os.path.join(HERE, name)) as f:
        return json.load(f)


def split(text):
    path, _, line = text.rpartition(':')
    return (path, int(line) or None) if path and line.isdigit() else (text, None)


def places_of(row):
    """Anchors of a row in the two Python keys."""
    for name in ('locations', 'places', 'anchors', 'location'):
        if name in row:
            values = row[name] if isinstance(row[name], list) else [row[name]]
            return [split(v) if isinstance(v, str) else (v['file'], v.get('line')) for v in values]
    return [(row['file'], row.get('line'))]


def load_rows():
    """{(app, id): (weakness class or CWE number, anchors)}"""
    rows = {(c['app'], c['id']): (matcher.KIND_CLASS.get(c.get('kind')), matcher.anchors(c))
            for c in read('recall-gap-inventory/cases.json')['cases'] if c['app'] in APPS}
    for r in read('juice-shop-comparison-rows.json')['rows']:
        rows['juice-shop', r['id']] = (r['class'], [split(x) for x in r['anchors']])
    # Decided by hand in javascript-php-samples-found-20261222.json: the results start outside the usual three lines.
    rows['juice-shop', 'JS-SECRET-01'] = ('secret', [('lib/insecurity.ts', 21), ('lib/insecurity.ts', 54)])
    rows['juice-shop', 'JS-NOSQL-01'] = ('nosql', [('routes/showProductReviews.ts', 31), ('routes/showProductReviews.ts', 36)])
    rows['juice-shop', 'JS-XSS-07'] = ('xss', [('routes/userProfile.ts', 34), ('routes/userProfile.ts', 101)])
    for app in ('capital', 'vulnapp-python'):
        for part in read(f'{app}-key.json').values():
            for r in part if isinstance(part, list) else []:
                if isinstance(r, dict) and 'id' in r:
                    rows[app, r['id']] = (r.get('class'), places_of(r))
    return rows


def group(kind):
    return next((name for name, kinds in GROUPS.items() if kind in kinds), 'other')


def known_groups():
    """({(app, id): group} without the lab, known rows of each group with the lab)"""
    rows = {(c['app'], c['id']): group(matcher.KIND_CLASS.get(c.get('kind'), c.get('kind')))
            for c in read('recall-gap-inventory/cases.json')['cases'] if c['app'] in APPS and c['expect'] == 'positive'}
    rows.update({('juice-shop', r['id']): group(r['class']) for r in read('juice-shop-comparison-rows.json')['rows']})
    rows['juice-shop', 'JS-SECRET-01'] = 'other'
    for app in ('capital', 'vulnapp-python'):
        for part in read(f'{app}-key.json').values():
            for r in part if isinstance(part, list) else []:
                if isinstance(r, dict) and 'id' in r and '-S' not in r['id']:  # -S rows are safe code
                    g = group(r.get('class'))  # a class in no group is decided by the CWE, as for the lab
                    rows[app, r['id']] = group(int(r['cwe'][4:])) if g == 'other' and r.get('cwe') else g
    n = collections.Counter(rows.values())
    for cwe, count in read('django-lab-found-20261222.json')['known_by_cwe'].items():
        n[group(int(cwe))] += count
    return rows, n


def by_group(data, off):
    """Known and detected rows of each group. CodeQL out of the box keeps all rules, as published."""
    rows, known = known_groups()
    out = {g: {'known': known[g], **{t: 0 for t in TOOLS}, 'any': 0} for g in (*GROUPS, 'other')}
    found = collections.defaultdict(set)
    for (app, tool, i), rules in data.detections.items():
        if tool == 'codeql' or rules - off[tool]:
            found[app, i].add(tool)
    for (app, i), tools in found.items():
        g = out[group(int(i.split('/')[2][4:])) if app == LAB else rows[app, i]]
        g['any'] += 1
        for tool in tools:
            g[tool] += 1
    return out


def load_found(rows):
    """{(app, tool): ids}; adds the rows of the lab, whose labels hold CWE and place."""
    found = collections.defaultdict(set)
    for name in ('javascript-php-samples', 'python-samples'):
        for app, d in read(f'{name}-found-20261222.json')['apps'].items():
            for row, tools in d['found'].items():
                for tool in tools:
                    found[app, tool].add(row)
    codeql = read('codeql-found-20261222.json')
    for app in ('juice-shop', 'oss-oopssec-store'):
        found[app, 'codeql'] |= set(codeql[app]['found'])
        found[app, 'codeql_tuned'] |= set(codeql[app]['found']) | set(codeql[app]['found_tuned'])
    for tool, d in read('django-lab-found-20261222.json')['tools'].items():
        for label in d['found']:
            _, _, cwe, place = label.split('/', 3)
            rows[LAB, label] = (int(cwe[4:]), [split(place)])
            found[LAB, tool].add(label)
    return found


class Data:
    def __init__(self, tests=False):
        review = read('false-positive-review-20261222.json')
        self.verdict, self.reported, self.key_row, near = {}, {}, set(), collections.defaultdict(list)
        for app in APPS:
            for p in review['apps'][app]:
                path, line = split(p['place'])
                if TESTS.search(path) and not tests:
                    continue
                k = (app, path, line)
                self.verdict[k] = {r: v['verdict'] for v in p['verdicts'] for r in v['rules']}
                self.reported[k] = p['reported_by']
                near[app, path].append(k)
                if p.get('key_row'):
                    self.key_row.add(k)
        cwes = collections.defaultdict(set)
        for file in glob.glob(f'{SAMPLES}/*/*/20261222-*/results.json'):
            with open(file) as f:
                for r in json.load(f)['results']:
                    cwes[r['rule'].split('.')[-1]] |= by_cwe.numbers(r.get('cwe'))
        rows = load_rows()
        self.detections = {}
        for (app, tool), ids in load_found(rows).items():
            for i in ids:
                kind, anchors = rows[app, i]
                here = [(r, self.verdict[k][r]) for path, line in anchors for k in near[app, path]
                        if line is None or abs(k[2] - line) <= 3 for r in self.reported[k].get(tool, [])]
                fits = (lambda r: cwes[r] & by_cwe.ACCEPT[kind]) if isinstance(kind, int) else (lambda r: matcher.rule_class(r) == kind)
                # Prefer a rule of the right kind that is real there; some rows were matched on less.
                for rules in ([r for r, v in here if v == 'real' and fits(r)], [r for r, v in here if v == 'real'], [r for r, _ in here]):
                    if rules:
                        self.detections[app, tool, i] = set(rules)
                        break
                else:
                    raise SystemExit(f'no rule for {app} {tool} {i}')

    def rules(self, tool, apps):
        c = collections.defaultdict(collections.Counter)
        for k, tools in self.reported.items():
            if k[0] in apps:
                for r in tools.get(tool, []):
                    c[r][self.verdict[k][r]] += 1
        return c

    def drop(self, tool, apps, ratio, least):
        return {r for r, c in self.rules(tool, apps).items() if c['false'] >= least and c['false'] > ratio * c['real']}

    def count(self, tool, app, off):
        """(detected, false positives, other real places, true but harmless places)"""
        detected = sum(1 for (a, t, _), rules in self.detections.items() if (a, t) == (app, tool) and rules - off)
        n = collections.Counter()
        for k, tools in self.reported.items():
            left = [self.verdict[k][r] for r in tools.get(tool, []) if r not in off] if k[0] == app else []
            if left:
                false = set(left) == {'false'}
                n['real' if 'real' in left or false and k in self.key_row else 'false' if false else 'harmless'] += 1
        return detected, n['false'], n['real'], n['harmless']


def total(cells):
    return [sum(c[i] for c in cells.values()) for i in range(4)]


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument('--ratio', type=float, default=2)
    p.add_argument('--min', type=int, default=3)
    p.add_argument('--json')
    p.add_argument('--check')
    a = p.parse_args()
    data, everything = Data(), Data(tests=True)
    out = {'about': f'Rules switched off for the balanced setups, written by choose-balanced-rules.py: false at {a.min} places or more, and at more '
                    f'than {a.ratio:g} times as many places as real. Results in test files are left out, except under all_rules. Cells are [detected, false positives, real places, true but harmless places]; '
                    'real places include those of the detections. codeql is listed for information only: its published column is GitHub\'s own setup, unchanged.',
           'tools': {}}
    dropped = {}
    for tool in TOOLS:
        off = dropped[tool] = data.drop(tool, APPS, a.ratio, a.min)
        stats = data.rules(tool, APPS)
        wide = {app: everything.count(tool, app, set()) for app in APPS}
        no_tests = {app: data.count(tool, app, set()) for app in APPS}
        balanced = {app: data.count(tool, app, off) for app in APPS}
        held = {app: data.count(tool, app, data.drop(tool, [b for b in APPS if b != app], a.ratio, a.min)) for app in APPS}
        lost = sorted(f'{app}: {i}' for (app, t, i), rules in data.detections.items() if t == tool and not rules - off)
        out['tools'][tool] = {
            'switched_off': {r: {v: stats[r][v] for v in ('false', 'real', 'practice')} for r in sorted(off, key=lambda r: (-stats[r]['false'], r))},
            'detections_lost': lost, 'all_rules': wide, 'without_tests': no_tests, 'balanced': balanced, 'held_out': held}
        print(f'\n{tool}: {len(off)} rules off')
        for name, cells in (('all rules', wide), ('no tests', no_tests), ('balanced', balanced), ('held out', held)):
            t = total(cells)
            print(f'  {name:10}', ' '.join(f'{cells[x][0]} ({cells[x][1]})'.rjust(9) for x in APPS), f'| {t[0]} ({t[1]}), real {t[2]}, harmless {t[3]}')
        print('  lost:', ', '.join(lost) or 'none')
    out['by_group'] = by_group(data, dropped)
    print('\nknown and detected by what has to be understood, balanced:')
    for g, cells in out['by_group'].items():
        print(f'  {g:7}', cells)
    text = json.dumps(out, indent=1) + '\n'
    if a.json:
        with open(a.json, 'w') as f:
            f.write(text)
    if a.check:
        with open(a.check) as f:
            same = f.read() == text
        print('\ncheck:', 'same' if same else 'DIFFERENT')
        raise SystemExit(not same)


if __name__ == '__main__':
    main()
