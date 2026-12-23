"""Compare displayed implementation lines against the base side of each patch."""
import os
import json
import re
import hashlib
import subprocess as sp
import tempfile
from pathlib import Path
import check as c


def anchors(patch):
    # Deleted source lines and the line immediately before a pure insertion.
    result = set()
    pos = None
    change = False
    for line in patch.splitlines():
        if line.startswith('@@ '):
            pos = int(re.match(r'@@ -(\d+)',line)[1])
            change = False
        elif pos is not None:
            if line.startswith('-'):
                result.add(pos)
                pos += 1
                change = True
            elif line.startswith('+'):
                if not change:
                    result.add(max(1,pos-1))
                change = True
            elif line.startswith(' '):
                pos += 1
                change = False
    return result


def prior():
    frozen = json.loads(Path('eval/m29/muse-ember-1.1.json').read_text())
    previous = json.loads(Path('eval/m28/results.json').read_text())
    return frozen, previous


def fresh(tasks):
    frozen, previous = prior()
    used = {x['base'] for x in [*previous.values(),*frozen.values()]}
    for row in tasks:
        k = row['instance_id']
        if k in frozen or k in previous or row['base_commit'] in used:
            continue
        used.add(row['base_commit'])
        yield row


def inspect(row, frozen):
    name = row['instance_id']
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        src = root/'src'
        src.mkdir()
        with sp.Popen(['git','--git-dir=/tmp/public.git','archive',row['base_commit']],stdout=sp.PIPE) as g:
            sp.run(['tar','xf','-','-C',src],stdin=g.stdout,check=True)
        issue = root/'issue'
        issue.write_text(row['problem_statement'])
        values = []
        for binary in ('/tmp/oldpack','/tmp/pack'):
            raw = sp.check_output([binary,src,issue])
            views = json.loads((root/'issue.lines').read_text())
            values.append((raw,json.loads(raw),views))
        old,new = values
        if name in frozen:
            assert hashlib.sha256(old[0]).hexdigest()==frozen[name]['digest']
        assert old[1]['m1']==new[1]['m1']
        target = anchors(row['patch'])
        assert target
        scores = []
        for record,arm in [(old,'m1'),(old,'m2'),(new,'m2')]:
            size = len(record[1][arm].encode())
            assert size <= 8192*4
            spans = record[2][arm]['Spans']
            hits = sum(any(a<=line<=b for a,b in spans.get(row['source'],[])) for line in target)
            support = sum(b-a+1 for path,parts in spans.items() if re.search(r'(^|/)(tests|docs)/',path) for a,b in parts)
            scores.append([hits,size,support])
        print('AUDIT',name,'prior' if name in frozen else 'fresh',len(target),int(old[0]!=new[0]),json.dumps(scores),flush=True)


if __name__=='__main__':
    tasks = c.get_tasks()
    frozen,_ = prior()
    known = [r for r in tasks if r['instance_id'] in frozen]
    assert len(known)==sum(k.startswith(c.PROJECT+'__') for k in frozen)
    new = list(fresh(tasks))[:10]
    print('COHORT',c.PROJECT,len(known),len(new),flush=True)
    for row in (new+known)[int(os.environ.get('SHARD','0'))::int(os.environ.get('SHARDS','1'))]:
        sha = row['base_commit']
        git = ['git','--git-dir=/tmp/public.git']
        if sp.run(git+['cat-file','-e',sha+'^{tree}']).returncode:
            sp.run(git+['fetch','--no-tags','origin',sha])
            if sp.run(git+['cat-file','-e',sha+'^{tree}']).returncode:
                print('UNAVAILABLE',row['instance_id'],sha,flush=True)
                assert row['instance_id'] not in frozen
                continue
        inspect(row,frozen)
