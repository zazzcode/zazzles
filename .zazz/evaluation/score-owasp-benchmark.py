#!/usr/bin/env python3
"""Score scanner results on OWASP BenchmarkPython the way OWASP's own scorecards do.

Every test case is one file with one possible weakness. A case is reported when a
result has the case name in its file name and its rule states a CWE that ACCEPT
lists for the case. Lines are not compared. For each kind of weakness:

  detection rate      = reported real cases / real cases
  false positive rate = reported safe cases / safe cases

The score of a scanner is the mean over the kinds of the first minus the second.
OWASP's BenchmarkUtils compares with one CWE for each kind and has exceptions for
each tool. ACCEPT gives every tool the same close relatives instead. It was written
before any result was read. RULE_CWE of score-by-cwe.py applies here too.

  score-owasp-benchmark.py expectedresults-0.1.csv [--json FILE] NAME=RESULTS...
"""
import argparse
import collections
import csv
import importlib.util
import json
import os
import re

ACCEPT = {
    22: {22, 23, 35, 36, 73}, 78: {77, 78, 88}, 79: {79, 80, 83, 116}, 89: {89, 564, 943}, 90: {90},
    94: {94, 95, 96}, 328: {327, 328, 759, 760, 916}, 330: {330, 331, 335, 338}, 501: {501}, 502: {502},
    601: {601}, 611: {611, 776, 827}, 614: {311, 319, 614}, 643: {91, 643},
}
_spec = importlib.util.spec_from_file_location(
    'by_cwe', os.path.join(os.path.dirname(os.path.abspath(__file__)), 'score-by-cwe.py'))
by_cwe = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(by_cwe)


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument('key')
    p.add_argument('tools', nargs='+')
    p.add_argument('--root', default='/source/')
    p.add_argument('--json')
    p.add_argument('--near', action='store_true', help='count results on missed real cases that state another CWE')
    a = p.parse_args()
    with open(a.key) as f:
        cases = {r[0]: (r[1], r[2] == 'true', int(r[3])) for r in csv.reader(f) if r and not r[0].startswith('#')}
    kinds = sorted({k for k, _, _ in cases.values()})
    size = collections.Counter((k, real) for k, real, _ in cases.values())
    saved = {}
    for spec in a.tools:
        name, path = spec.split('=', 1)
        results = by_cwe.load(name, path, a.root)
        reported, other = set(), collections.defaultdict(collections.Counter)
        for r in results:
            m = re.search(r'BenchmarkTest\d+', r['file'])
            if not m or m[0] not in cases:
                continue
            if r['cwes'] & ACCEPT[cases[m[0]][2]]:
                reported.add(m[0])
            else:
                other[m[0]][f"{r['rule']} {sorted(r['cwes'])}"] += 1
        count = collections.Counter(cases[c][:2] for c in reported)
        table = {k: {'real': size[k, True], 'safe': size[k, False], 'detected': count[k, True],
                     'false_positives': count[k, False]} for k in kinds}
        tpr = {k: v['detected'] / v['real'] for k, v in table.items()}
        fpr = {k: v['false_positives'] / v['safe'] for k, v in table.items()}
        mean = lambda d: 100 * sum(d.values()) / len(d)
        tp, fp = (sum(v[x] for v in table.values()) for x in ('detected', 'false_positives'))
        saved[name] = {'results': len(results), 'places': len({(r['file'], r['line']) for r in results}),
                       'detected': tp, 'false_positives': fp, 'detection_rate': round(mean(tpr), 1),
                       'false_positive_rate': round(mean(fpr), 1), 'score': round(mean(tpr) - mean(fpr), 1),
                       'kinds': table, 'reported_cases': sorted(reported)}
        print(f"{name}: results {len(results)}, detected {tp}/{sum(v['real'] for v in table.values())}, "
              f"false positives {fp}/{sum(v['safe'] for v in table.values())}, mean by kind "
              f"{mean(tpr):.1f}% - {mean(fpr):.1f}% = {mean(tpr) - mean(fpr):.1f}")
        print('   ' + ', '.join(f"{k} {v['detected']}/{v['real']} ({v['false_positives']}/{v['safe']})" for k, v in table.items()))
        if a.near:
            for k in kinds:
                c = collections.Counter(x for t, rs in other.items() if cases[t][0] == k and cases[t][1]
                                        and t not in reported for x in rs)
                print('   near', k, c.most_common(5))
    if a.json:
        json.dump(saved, open(a.json, 'w'), indent=1)


if __name__ == '__main__':
    main()
