# SPDX-License-Identifier: GPL-3.0-or-later
"""Offline checks for the species evidence import."""
import csv
import json
import runpy
import tempfile
import unittest
from pathlib import Path

script = runpy.run_path(str(Path(__file__).resolve().parents[1] / 'gather-bugs.py'))


class EvidenceTest(unittest.TestCase):
    def test_single_month(self):
        for value in ['2016-02-29', '2015-09-02/05', '2010-03-18/03-20',
                      '1997-04-08/1997-04-12']:
            self.assertTrue(script['one_month'](value), value)
        for value in ['', '2019-02-29', '2014-05-10/09', '2014-05-31/06-01',
                      '2014-05-31/2015-05-31', 'unknown']:
            self.assertFalse(script['one_month'](value), value)

    def test_time_and_identity(self):
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder)
            # Synthetic inputs exercise the parser only.
            source = dict(col='A', taxon='Q1', parent='Q2', name='Example',
                          country='CAN', observation='sample', date='2000-01-01',
                          hour='01-01-2000', habitat='', group='Insecta')
            rows = [source, source, dict(source, taxon='Q3', hour='09:12')]
            (path / 'candidates.jsonl').write_text(''.join(json.dumps(r) + '\n' for r in rows))
            script['write_table'](path)
            with (path / 'evidence.tsv').open() as f:
                table = list(csv.DictReader(f, delimiter='\t'))
            self.assertEqual([r['time'] for r in table], ['', '09:12'])
            self.assertFalse(any(r['common'] or r['habitat'] for r in table))


if __name__ == '__main__':
    unittest.main()
