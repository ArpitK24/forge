import json
from pathlib import Path
import unittest
import pilot215 as p


class PathTests(unittest.TestCase):
    def setUp(self):
        self.x = dict(Text='=== tests/test_x.py ===\n1|test\n=== sympy/a.py ===\n3|a\n4|b\n',
                      Digests={'sympy/a.py':'d','sympy/b.py':'d'},
                      Spans={'tests/test_x.py':[[1,1]],'sympy/a.py':[[3,4]]})
        self.y = dict(Text='=== sympy/c.py ===\n8|c\n',Digests={'sympy/c.py':'e'},Spans={'sympy/c.py':[[8,8]]})

    def test_select(self):
        v=p.compact(self.x,self.y,500)
        self.assertEqual(v['IDs'],['sympy/a.py','sympy/c.py'])
        self.assertNotIn('test_x',v['Text'])
        self.assertEqual(json.loads(p.resolve('{"file":2,"start":8,"end":8,"new":"x"}',v))['path'],'sympy/c.py')
        for i in [False,0,-1,3,'1',1.5]:
            with self.assertRaises(ValueError):
                p.resolve(json.dumps(dict(file=i,start=3,end=4,new='x')),v)

    def test_limit(self):
        for n in range(1,110):
            v=p.compact(self.x,self.y,n)
            self.assertLessEqual(len(v['Text'].encode()),n)
            self.assertEqual(set(v['IDs']),set(v['Spans']))
            for intervals in v['Spans'].values():
                for a,b in intervals:
                    for i in range(a,b+1):
                        self.assertIn(f'\n{i}|',v['Text'])

    def test_reasons(self):
        v=dict(Spans={})
        for path,reason in [('sympy/a.py','clipped'),('sympy/b.py','signature_only'),
                            ('../x.py','malformed'),('tests/t.py','test'),('other/x.py','wrong_root')]:
            self.assertEqual(p.path_reason(path,v,self.x,Path('.')),reason)
