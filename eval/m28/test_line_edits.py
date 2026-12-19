import hashlib
import json
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import line_edits as le


class LineTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.d = Path(tmp.name).resolve()
        self.repo = self.d/'src'
        self.path = 'sympy/x.py'
        self.src = self.repo/self.path
        self.src.parent.mkdir(parents=True)
        self.data = 'same\r\nhidden\r\nsame\r\nπ'.encode()
        self.src.write_bytes(self.data)
        self.manifest = {'Spans':{self.path:[[1,1],[3,4]]},
                         'Digests':{self.path:hashlib.sha256(self.data).hexdigest()}}
        self.base = dict(path=self.path,start=3,end=3,new='other')

    def edit(self, **kw):
        return le.patch(self.repo,self.manifest,json.dumps(self.base|kw))[2]

    def test_repeat_and_crlf(self):
        self.assertEqual(self.edit(), 'same\r\nhidden\r\nother\r\nπ'.encode())
        self.assertEqual(self.edit(new='x\ny\n'), 'same\r\nhidden\r\nx\r\ny\r\nπ'.encode())

    def test_delete_and_eof(self):
        self.assertEqual(self.edit(new=''), 'same\r\nhidden\r\nπ'.encode())
        self.assertEqual(self.edit(end=4,new='end\n'),b'same\r\nhidden\r\nend')

    def test_hidden_and_bad_ranges(self):
        for a,b in [(1,3),(2,2),(0,1),(-1,1),(4,3),(3,5),(True,1),(3,3.0)]:
            with self.assertRaises(ValueError):
                self.edit(start=a,end=b)

    def test_path_and_schema(self):
        for v in ['../x.py','/etc/passwd','sympy/tests/x.py','sympy/conftest.py','sympy/other.py']:
            with self.assertRaises(ValueError):
                self.edit(path=v)
        for args in [dict(new='same'),dict(new=None),dict(new='x\0'),dict(extra=1)]:
            with self.assertRaises(ValueError):
                self.edit(**args)
        with self.assertRaises(ValueError):
            le.patch(self.repo,self.manifest,'{"path":"sympy/x.py","start":1,"start":3,"end":3,"new":"a"}')

    def test_changed_file_and_symlink(self):
        self.src.write_bytes(self.data+b'!')
        with self.assertRaisesRegex(ValueError,'stale'):
            self.edit()
        outside = self.d/'elsewhere'
        outside.write_bytes(self.data)
        self.src.unlink()
        self.src.symlink_to(outside)
        with self.assertRaisesRegex(ValueError,'unsafe'):
            self.edit()

    def test_restore_after_error(self):
        (self.d/'m2.lines').write_text(json.dumps(self.base))
        (self.d/'issue.lines').write_text(json.dumps({'m2':self.manifest}))
        (self.d/'testfile').write_text('test_x.py')
        with patch.object(le.c,'test',side_effect=RuntimeError('container')):
            with self.assertRaises(RuntimeError):
                le.score(self.d,'m2','lines')
        self.assertEqual(self.src.read_bytes(),self.data)
