"""Compare displayed implementation lines against the base side of each patch."""
import os
import json
import re
import hashlib
import subprocess as sp
import tempfile
from pathlib import Path
import check as c
import pilot215 as p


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
        sp.run(['/tmp/pack',src,issue],check=True,stdout=sp.DEVNULL)
        raw=json.loads((root/'issue.lines').read_text())
        target=anchors(row['patch'])
        scores=[]
        for arm in p.ARMS:
            key='m1' if arm.startswith('m1') else 'm2'
            compact=arm in ('m1_ids','m215')
            cap=p.LIMIT-len(p.prefix(issue.read_text(),compact).encode())
            if cap<4096:
                print('OVERLONG',name)
                return
            full=raw[key]
            v=p.compact(full,raw[key+'Extra'],cap) if compact else p.baseline.bounded(full,cap)
            p.verify(root,v)
            text=len(v['Text'].encode())
            assert text<=cap
            spans=v['Spans'].get(row['source'],[])
            hits=sum(any(a<=n<=b for a,b in spans) for n in target)
            scores.append([hits,text,int(bool(spans))])
        print('AUDIT',name,'prior' if name in frozen else 'fresh',len(target),json.dumps(scores),flush=True)


if __name__=='__main__':
    tasks = c.get_tasks()
    frozen,_ = prior()
    known = [r for r in tasks if r['instance_id'] in frozen]
    assert len(known)==sum(k.startswith(c.PROJECT+'__') for k in frozen)
    new = list(fresh(tasks))[:16 if c.PROJECT=='xarray' else 10]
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
