import json
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch
import retry as r


class RetryTests(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.root = Path(folder.name).resolve()
        self.d = self.root/'case'
        src = self.d/'src/sympy'
        src.mkdir(parents=True)
        self.path = 'sympy/example.py'
        self.file = src/'example.py'
        self.file.write_text('same\nsame\nx = 1\n')
        self.pack = '=== sympy/example.py ===\nsame\n'
        (self.d/'packs').write_text(json.dumps(dict(m1=self.pack,m2=self.pack)))
        (self.d/'issue').write_text('example')

    def edit(self, old, path=None):
        return json.dumps(dict(path=path or self.path,old=old,new='x = 2'))

    def test_gate(self):
        for val in ('', 'x = 1', 'x = 2', 9):
            self.assertIsNone(r.correction(self.d,self.pack,self.edit(val)))
        for ans in ('bad', self.edit('abc','../issue'),self.edit('abc','sympy/tests/a.py')):
            self.assertIsNone(r.correction(self.d,self.pack,ans))
        self.assertIsNone(r.correction(self.d,'',self.edit('missing')))
        self.assertEqual(r.correction(self.d,self.pack,self.edit('same'))[1],'ambiguous')
        self.assertEqual(r.correction(self.d,self.pack,self.edit('x=1'))[1],'absent')
        self.file.unlink()
        self.file.symlink_to(self.d/'issue')
        self.assertIsNone(r.correction(self.d,self.pack,self.edit('missing')))

    def test_bounded(self):
        text='hello\n'*1500+'xyz = 1\n'+'end\n'*1300
        block=r.excerpt(text,'xyz=1')
        self.assertIn('xyz = 1',block)
        self.assertLessEqual(len(block),4800)

    def test_single_retry(self):
        with patch.object(r.c,'ROOT',self.root), patch.object(r,'request',return_value=self.edit('missing')) as req:
            for arm in r.ARMS:
                r.run(('case',arm))
            self.assertEqual(req.call_count,4)
            self.assertIn('x = 1',req.call_args.args[0])
            r.score('case')
            self.assertEqual(self.file.read_text(),'same\nsame\nx = 1\n')

    def test_no_retry_on_unique(self):
        with patch.object(r.c,'ROOT',self.root), patch.object(r,'request',return_value=self.edit('x = 1')) as req:
            r.run(('case','m1'))
            self.assertEqual(req.call_count,1)
