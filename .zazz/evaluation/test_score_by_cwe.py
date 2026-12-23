#!/usr/bin/env python3
"""Tests for score-by-cwe.py and score-owasp-benchmark.py. Run: python3 .zazz/evaluation/test_score_by_cwe.py"""
import importlib.util
import json
import pathlib
import subprocess
import sys
import tempfile
import unittest

HERE = pathlib.Path(__file__).parent
spec = importlib.util.spec_from_file_location('s', HERE / 'score-by-cwe.py')
s = importlib.util.module_from_spec(spec)
spec.loader.exec_module(s)


def row(id, cwe, line, real=True, source='views.py'):
    return {'id': id, 'role': 'main' if real else 'twin', 'cwe': cwe, 'source': source, 'line': line,
            'expectedFinding': real}


def found(rows, results):
    return {rows[i]['id'] for i in s.score(rows, results)}


class ScoreTest(unittest.TestCase):
    def test_line_window_and_covering_range(self):
        rows = [row('V', 'CWE-89', 20)]
        for start, end, hit in ((20, 20, True), (23, 23, True), (17, 17, True), (24, 24, False), (16, 16, False),
                                (5, 30, True), (5, 19, False)):
            self.assertEqual(found(rows, [s.result('r', 'views.py', start, end, {89})]) == {'V'}, hit, (start, end))

    def test_file_and_cwe_must_match(self):
        rows = [row('V', 'CWE-89', 20)]
        self.assertFalse(found(rows, [s.result('r', 'other.py', 20, 20, {89})]))
        self.assertFalse(found(rows, [s.result('r', 'views.py', 20, 20, {79})]))
        self.assertEqual(found(rows, [s.result('r', 'views.py', 20, 20, {564})]), {'V'})

    def test_a_result_belongs_to_the_nearest_row_and_a_safe_twin_counts(self):
        rows = [row('V', 'CWE-89', 20), row('T', 'CWE-89', 24, real=False)]
        self.assertEqual(found(rows, [s.result('r', 'views.py', 23, 23, {89})]), {'T'})
        self.assertEqual(found(rows, [s.result('r', 'views.py', 21, 21, {89})]), {'V'})
        self.assertEqual(found(rows, [s.result('r', 'views.py', 22, 22, {89})]), {'V', 'T'})

    def test_a_row_without_a_line_matches_on_file_and_cwe(self):
        self.assertEqual(found([row('V', 'CWE-614', None)], [s.result('r', 'views.py', 300, 300, {614})]), {'V'})

    def test_rule_correction_adds_the_cwe_and_class_map_fills_a_missing_one(self):
        self.assertIn(943, s.result('python.django-orm-dynamic-filter', 'a.py', 1, 1, {203})['cwes'])
        self.assertEqual(s.result('lang_sql_injection', 'a.py', 1, 1, set())['cwes'], {89})
        self.assertEqual(s.result('unknown-rule', 'a.py', 1, 1, set())['cwes'], set())

    def test_cwe_numbers(self):
        self.assertEqual(s.numbers(['CWE-089: SQL Injection', 'cwe-564']), {89, 564})
        self.assertEqual(s.numbers('79'), {79})
        self.assertEqual(s.numbers(None), set())


class LoadTest(unittest.TestCase):
    def test_sarif_path_is_decoded_and_cwe_tags_are_read(self):
        sarif = {'runs': [{'tool': {'driver': {'rules': [
            {'id': 'js/xss', 'properties': {'tags': ['security', 'external/cwe/cwe-079']}}]}},
            'results': [{'ruleId': 'js/xss', 'locations': [{'physicalLocation': {
                'artifactLocation': {'uri': 'app/products/%5Bid%5D/page.tsx'},
                'region': {'startLine': 11, 'endLine': 12}}}]},
                {'ruleId': 'js/xss'}]}]}
        with tempfile.TemporaryDirectory() as d:
            (pathlib.Path(d) / 'a.sarif').write_text(json.dumps(sarif))
            self.assertEqual(s.load('codeql', d, '/source/'), [
                {'rule': 'js/xss', 'file': 'app/products/[id]/page.tsx', 'line': 11, 'end': 12, 'cwes': {79}}])

    def test_semgrep_and_bearer_results(self):
        semgrep = {'results': [{'check_id': 'rules.python.sqli', 'path': '/tmp/x/source/app/a.py', 'start': {'line': 3},
                                'end': {'line': 4}, 'extra': {'metadata': {'cwe': ['CWE-89: SQL Injection']}}}]}
        bearer = {'high': [{'id': 'python_lang_weak_random', 'filename': 'app/a.py', 'line_number': 7,
                            'sink': {'end': 7}, 'cwe_ids': ['327']}], 'found_language': 'python'}
        with tempfile.TemporaryDirectory() as d:
            a, b = pathlib.Path(d) / 'semgrep.json', pathlib.Path(d) / 'bearer.json'
            a.write_text(json.dumps(semgrep))
            b.write_text(json.dumps(bearer))
            self.assertEqual(s.load('semgrep', str(a), '/source/'), [
                {'rule': 'sqli', 'file': 'app/a.py', 'line': 3, 'end': 4, 'cwes': {89}}])
            self.assertEqual(s.load('bearer', str(b), '/source/'), [
                {'rule': 'python_lang_weak_random', 'file': 'app/a.py', 'line': 7, 'end': 7, 'cwes': {327, 330}}])


class BenchmarkTest(unittest.TestCase):
    def test_rates_are_means_over_the_kinds_and_lines_are_not_compared(self):
        key = ('# test name, category, real vulnerability, cwe\n'
               'BenchmarkTest00001,sqli,true,89\nBenchmarkTest00002,sqli,true,89\nBenchmarkTest00003,sqli,false,89\n'
               'BenchmarkTest00004,xss,true,79\nBenchmarkTest00005,xss,false,79\n')

        def hit(case, cwe):
            return {'check_id': 'r', 'path': f'/x/source/testcode/{case}.py', 'start': {'line': 99}, 'end': {'line': 99},
                    'extra': {'metadata': {'cwe': [cwe]}}}
        results = {'results': [hit('BenchmarkTest00001', 'CWE-89'), hit('BenchmarkTest00001', 'CWE-89'),
                               hit('BenchmarkTest00003', 'CWE-564'), hit('BenchmarkTest00004', 'CWE-89'),
                               hit('BenchmarkTest00005', 'CWE-79')]}
        with tempfile.TemporaryDirectory() as d:
            d = pathlib.Path(d)
            (d / 'key.csv').write_text(key)
            (d / 'r.json').write_text(json.dumps(results))
            subprocess.run([sys.executable, '-B', str(HERE / 'score-owasp-benchmark.py'), str(d / 'key.csv'),
                            '--json', str(d / 'out.json'), f"tool={d / 'r.json'}"], check=True, capture_output=True)
            out = json.loads((d / 'out.json').read_text())['tool']
        self.assertEqual((out['detected'], out['false_positives']), (1, 2))
        self.assertEqual(out['kinds']['sqli'], {'real': 2, 'safe': 1, 'detected': 1, 'false_positives': 1})
        self.assertEqual(out['kinds']['xss'], {'real': 1, 'safe': 1, 'detected': 0, 'false_positives': 1})
        # sqli 50% and xss 0% detected, both 100% false positives: 25 - 100
        self.assertEqual((out['detection_rate'], out['false_positive_rate'], out['score']), (25.0, 100.0, -75.0))
        self.assertEqual(out['reported_cases'], ['BenchmarkTest00001', 'BenchmarkTest00003', 'BenchmarkTest00005'])


if __name__ == '__main__':
    unittest.main()
