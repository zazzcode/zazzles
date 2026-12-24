"""Tests of score-code-scan.py: which row a record belongs to, and why a row is missed."""
import importlib.util
import json
import os
import tempfile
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


class Nearest(unittest.TestCase):
    def test_three_lines_count_and_four_do_not(self):
        self.assertEqual(scorer.nearest([row('sql', 13)], record('sql', 10)), [0])
        self.assertEqual(scorer.nearest([row('sql', 14)], record('sql', 10)), [])

    def test_a_nearer_safe_row_takes_the_record(self):
        twin = dict(row('sql', 11), known=False)
        self.assertEqual(scorer.nearest([row('sql', 13), twin], record('sql', 10)), [1])

    def test_rows_at_the_same_distance_share_it(self):
        self.assertEqual(scorer.nearest([row('sql', 9), row('sql', 11)], record('sql', 10)), [0, 1])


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

    def test_cors_has_no_check(self):
        self.assertTrue(scorer.has_check('juice-shop', row('configuration', 5)))
        self.assertFalse(scorer.has_check('juice-shop', row('configuration', 5, name='JS-X-CONF-05')))


class Judge(unittest.TestCase):
    def verdict(self, detects=(), safe=(), saved=(), read=()):
        return scorer.judge(set(detects), set(safe), *[[{'verdict': v, 'reason': '', 'proof': ''} for v in x] for x in (saved, read)])[0]

    def test_the_key_comes_first(self):
        self.assertEqual(self.verdict(detects=['A-1'], safe=['A-2'], read=['false']), 'real')
        self.assertEqual(self.verdict(safe=['A-2'], saved=['real'], read=['real']), 'false')

    def test_a_saved_real_counts_before_the_new_reading(self):
        self.assertEqual(self.verdict(saved=['false', 'real'], read=['practice']), 'real')
        self.assertEqual(self.verdict(saved=['false'], read=['practice', 'real']), 'real')
        self.assertEqual(self.verdict(saved=['false', 'practice']), 'practice')
        self.assertEqual(self.verdict(), 'none')


class Input(unittest.TestCase):
    def test_spans_leave_out_the_context(self):
        at = lambda n: {'file': 'a.py', 'start_line': n, 'end_line': n}
        use = {'sink': {'span': at(1)}, 'dependencies': [{'span': at(2)}], 'context': [{'span': at(3)}], 'middleware': [{'span': at(4)}], 'assessment': {'at': at(5)}}
        self.assertEqual([x[1] for x in scorer.spans(use)], [1, 2])

    def test_records_read_the_status_and_whether_it_was_sent(self):
        use = {'id': 'u', 'kind': 'sql_query_candidate', 'sink': {'span': {'file': 'a.py', 'start_line': 4, 'end_line': 6}}, 'assessment': {'status': 'completed'}}
        report = {'uses': [use], 'entries': [{'id': 'e', 'name': 'GET /a'}], 'findings': [{'use_id': 'u', 'entry_id': 'e', 'status': 'needs_evidence'}]}
        with tempfile.TemporaryDirectory() as d:
            path = os.path.join(d, 'findings.json')
            with open(path, 'w') as f:
                json.dump(report, f)
            r, = scorer.records(path)
        self.assertEqual((r['class'], r['status'], r['entry'], r['line'], r['end'], r['sent']), ('sql', 'review', 'GET /a', 4, 6, True))

    def test_the_stored_guestbook_has_the_line_where_it_is_printed(self):
        at, = [r['at'] for r in scorer.key('dvwa', '') if r['id'] == 'XSSS-001']
        self.assertEqual([line for _, line in at], [388])

    def test_the_keys_have_the_published_sizes(self):
        sizes = {'juice-shop': 75, 'oss-oopssec-store': 13, 'dvwa': 11, 'vuln-symfony': 30, 'vulnapp-python': 55, 'capital': 21, 'ThreatByte': 5}
        for app, known in sizes.items():
            self.assertEqual(sum(r['known'] for r in scorer.key(app, '')), known, app)


class SavedResult(unittest.TestCase):
    def test_counts_agree_with_the_saved_lists(self):
        saved = {}
        for day in ('20261223', '20261224'):
            with open(os.path.join(HERE, f'code-scan-found-{day}.json')) as f:
                saved |= json.load(f)
        self.assertEqual(len(saved), 9)
        for app, r in saved.items():
            self.assertEqual(r['known'], len(r['detected_rows']) + len(r['missed_rows']), app)
            self.assertEqual(r['detected'], len(r['detected_rows']), app)
            self.assertEqual(r['false_positives'], sum(p['verdict'] == 'false' for p in r['places']), app)
            self.assertFalse([p for p in r['places'] if p['verdict'] == 'false' and p['detects']], app)


if __name__ == '__main__':
    unittest.main()
