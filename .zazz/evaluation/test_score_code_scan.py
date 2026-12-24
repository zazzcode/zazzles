"""Tests of score-code-scan.py: which row a record belongs to, and why a row is missed."""
import importlib.util
import json
import os
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
_spec = importlib.util.spec_from_file_location('scorer', os.path.join(HERE, 'score-code-scan.py'))
scorer = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(scorer)


def record(kind, line, status='confirmed', file='a.py', end=None, entry='', path=(), sent=True):
    return {'file': file, 'line': line, 'end': end or line, 'class': kind, 'status': status, 'entry': entry, 'path': list(path), 'sent': sent}


def row(kind, line, cwe=None, name='A-1', file='a.py'):
    return {'id': name, 'known': True, 'class': kind, 'cwe': cwe, 'at': [(file, line)]}


class Match(unittest.TestCase):
    def test_distance_counts_from_the_whole_call(self):
        self.assertEqual(scorer.distance(row('sql', 12), record('sql', 10, end=14)), 0)
        self.assertEqual(scorer.distance(row('sql', 7), record('sql', 10)), 3)

    def test_another_file_never_matches_and_a_row_without_a_line_matches_its_file(self):
        self.assertIsNone(scorer.distance(row('sql', 10, file='b.py'), record('sql', 10)))
        self.assertEqual(scorer.distance(row('sql', None), record('sql', 90)), 0)

    def test_the_kind_must_agree(self):
        self.assertTrue(scorer.fits(row('sql', 1), record('sql', 1)))
        self.assertFalse(scorer.fits(row('sql', 1), record('xss', 1)))

    def test_a_key_with_cwes_accepts_related_ones(self):
        self.assertTrue(scorer.fits(row('argument-injection', 1, 'CWE-88', 'CMD-002/main'), record('command', 1)))
        self.assertFalse(scorer.fits(row('stored-xss', 1, 'CWE-79', 'HTML-001/main'), record('sql', 1)))

    def test_rows_on_one_line_are_told_apart_by_the_route(self):
        users = row('mass-assignment', 529, name='JS-MASS-01', file='server.ts')
        self.assertTrue(scorer.fits(users, record('mass-assignment', 529, entry='POST /api/Users')))
        self.assertFalse(scorer.fits(users, record('mass-assignment', 529, entry='POST /api/Feedbacks')))


class Cause(unittest.TestCase):
    def test_the_records_decide_before_the_list_of_checks(self):
        sql = row('sql', 5, 'CWE-89')
        app = 'vulnapp-python'
        self.assertEqual(scorer.cause(app, sql, [], [record('sql', 40)]), 'confirmed at the call')
        self.assertEqual(scorer.cause(app, sql, [record('sql', 5, 'review')], []), 'recorded, not confirmed')
        self.assertEqual(scorer.cause(app, sql, [record('sql', 5, 'review', sent=False)], []), 'recorded, never sent')
        self.assertEqual(scorer.cause(app, sql, [], []), 'check, but no record')
        self.assertEqual(scorer.cause(app, row('authorization', 5, 'CWE-862'), [], []), 'no check for the kind')

    def test_the_language_decides_whether_there_is_a_check(self):
        self.assertTrue(scorer.has_check('dvwa', row('authorization', 5)))
        self.assertFalse(scorer.has_check('juice-shop', row('recovery', 5)))


class SavedResult(unittest.TestCase):
    def test_counts_agree_with_the_saved_lists(self):
        with open(os.path.join(HERE, 'code-scan-found-20261223.json')) as f:
            saved = json.load(f)
        for app, r in saved.items():
            self.assertEqual(r['known'], len(r['detected_rows']) + len(r['missed_rows']), app)
            self.assertEqual(r['detected'], len(r['detected_rows']), app)
            self.assertEqual(r['false_positives'], sum(p['verdict'] == 'false' for p in r['places']), app)
            self.assertFalse([p for p in r['places'] if p['verdict'] == 'false' and p['detects']], app)


if __name__ == '__main__':
    unittest.main()
