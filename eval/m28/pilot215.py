"""M2.15 bounded source selection and explicit file identifiers."""
import hashlib
import json
import os
import random
import re
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

import check as c
import coverage214 as audit
import line_edits as editor
import pilot214 as baseline
import retry

ARMS = ('m1','m214','m1_ids','m215')
LIMIT = baseline.LIMIT


def path_reason(path, v, full, root):
    if not isinstance(path,str) or not re.fullmatch(r'(?:\w+/)*\w+\.py',path):
        return 'malformed'
    if '/tests/' in path or path.startswith('tests/') or 'conftest' in path:
        return 'test'
    if not path.startswith(c.PROJECT+'/'):
        return 'wrong_root'
    if path in v['Spans']:
        return 'editable'
    if path in full['Spans']:
        return 'clipped'
    if path in full['Digests']:
        return 'signature_only'
    return 'not_retrieved' if (root/path).is_file() else 'nonexistent'


def prefix(issue, numbered):
    p = baseline.prefix(issue)
    if numbered:
        p = p.replace('"path" (relative path starting '+c.PROJECT+'/)', 'integer "file" (copy an editable file ID listed below)',1)
    return p


def compact(full, extra, cap):
    # Only lines already verified by the Go packer can be authorized.
    text = ''
    spans, digests, ids = {},{},[]
    for src in (full,extra):
        added = 0
        for block in re.split(r'(?m)(?=^=== .+ ===$)',src['Text']):
            if not block:
                continue
            path = block.split('\n',1)[0][4:-4]
            if path in ids or path_reason(path,src,src,Path('.'))!='editable':
                continue
            header = f'Editable file ID {len(ids)+1}\n'
            room = cap-len(text.encode())-len(header.encode())
            if src is extra:
                room = min(room,4096-added)
            if room<=0:
                break
            clipped = baseline.bounded(dict(Text=block,Spans={path:src['Spans'][path]}),room)
            if path not in clipped['Spans']:
                continue
            ids.append(path)
            spans[path] = clipped['Spans'][path]
            digests[path] = src['Digests'][path]
            text += header+clipped['Text']
            added += len((header+clipped['Text']).encode())
    assert len(text.encode())<=cap
    return dict(Text=text,Spans=spans,Digests=digests,IDs=ids)


def resolve(answer,v):
    obj = json.loads(answer,object_pairs_hook=editor.unique)
    if not isinstance(obj,dict) or set(obj)!={'file','start','end','new'}:
        raise ValueError('schema')
    i = obj.pop('file')
    if type(i) is not int or not 1<=i<=len(v['IDs']):
        raise ValueError('id')
    obj['path'] = v['IDs'][i-1]
    return json.dumps(obj)


def verify(d,v):
    for p,ranges in v['Spans'].items():
        if path_reason(p,v,v,d/'src')!='editable':
            continue
        src=d/'src'/p
        raw=src.read_bytes()
        assert hashlib.sha256(raw).hexdigest()==v['Digests'][p]
        lines=raw.decode().split('\n')
        block=v['Text'].split('=== '+p+' ===\n',1)[1].split('\n=== ',1)[0]+'\n'
        for a,b in ranges:
            assert 1<=a<=b<=len(lines)
            assert ''.join(f'{n}|{lines[n-1]}\n' for n in range(a,b+1)) in block


def prepare():
    c.ROOT.mkdir()
    ids=[]
    for r in list(audit.fresh(c.get_tasks()))[:12]:
        if os.getenv('FLINT_CHECK') == '1' and r['instance_id']!='pydata__xarray-7393':
            continue
        k=r['instance_id']
        if c.PROJECT=='sympy' and k!='sympy__sympy-20590':
            continue
        sha=r['base_commit']
        git=['git','--git-dir=/tmp/public.git']
        if c.sp.run(git+['cat-file','-e',sha+'^{tree}']).returncode:
            c.sp.run(git+['fetch','--no-tags','origin',sha],check=True)
        issue=r['problem_statement']
        if len(prefix(issue,True).encode())>LIMIT-4096 or not c.prepare(r):
            continue
        d=c.ROOT/k
        raw=json.loads((d/'issue.lines').read_text())
        views={}
        for arm in ARMS:
            key='m1' if arm.startswith('m1') else 'm2'
            full=raw[key]
            use_ids=arm in ('m215','m1_ids')
            cap=LIMIT-len(prefix(issue,use_ids).encode())
            v=compact(full,raw[key+'Extra'],cap) if use_ids else baseline.bounded(full,cap)
            verify(d,v)
            views[arm]=v
            print('INPUT',k,arm,len(v['Text'].encode()),len(v['Spans']),flush=True)
        (d/'issue.full').write_text(json.dumps(raw))
        (d/'issue.lines').write_text(json.dumps(views))
        # Reference locations are evaluated after prompt construction only.
        for arm,v in views.items():
            spans=v['Spans'].get(r['source'],[])
            gold=audit.anchors(r['patch'])
            print('COVER',k,arm,bool(spans),sum(any(a<=n<=b for a,b in spans) for n in gold),len(gold),flush=True)
        ids.append(k)
        print('BASE',k,sha,flush=True)
        if len(ids)==2:
            break
    (c.ROOT/'ids').write_text(json.dumps(ids))
    if not ids:
        raise SystemExit('No valid controls')


def run(k):
    d=c.ROOT/k
    cache={}
    arms=list(ARMS)
    random.Random(k).shuffle(arms)
    for arm in arms:
        v=editor.view(d,arm)
        prompt=prefix((d/'issue').read_text(),'IDs' in v)+v['Text']
        assert len(prompt.encode())<=LIMIT
        if prompt not in cache:
            cache[prompt]=arm,retry.request(prompt,k+' '+arm)
        source,answer=cache[prompt]
        if source!=arm:
            assert v['Spans']==editor.view(d,source)['Spans']
            print('REUSE',k,arm,source,flush=True)
        if answer is not None:
            (d/(arm+'.answer')).write_text(answer)


def score(k):
    d=c.ROOT/k
    full=json.loads((d/'issue.full').read_text())
    for arm in ARMS:
        v=editor.view(d,arm)
        src=d/(arm+'.answer')
        if not src.exists():
            print('ROW',k,arm,'excluded',flush=True)
            continue
        answer=src.read_text()
        try:
            if 'IDs' in v:
                answer=resolve(answer,v)
            path=json.loads(answer,object_pairs_hook=editor.unique)['path']
            reason=path_reason(path,v,full['m1' if arm.startswith('m1') else 'm2'],d/'src')
        except (ValueError,KeyError,TypeError,RecursionError) as e:
            print('ROW',k,arm,'invalid_id' if str(e)=='id' else 'invalid_format',flush=True)
            continue
        (d/(arm+'.lines')).write_text(answer)
        print('ROW',k,arm,reason,editor.score(d,arm,'lines'),flush=True)


if __name__=='__main__':
    if os.getenv('FLINT_CHECK') == '1':
        retry.MODEL='flint-v1.1'
    if sys.argv[1]=='prepare':
        prepare()
    else:
        with ThreadPoolExecutor(max_workers=2) as pool:
            list(pool.map(run if sys.argv[1]=='run' else score,json.loads((c.ROOT/'ids').read_text())))
