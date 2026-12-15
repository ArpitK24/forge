"""Small public SWE-bench repair pilot. Never run proposed edits on the host."""
import concurrent.futures as cf
import json
import os
from pathlib import Path
import re
import subprocess as sp
import sys
import time
import urllib.request

ROOT = Path('/tmp/paired')
ARMS = ['none', 'm1', 'm2']


def test(repo, path):
    args = ['docker', 'run', '--rm', '--network=none', '--read-only',
            '--cap-drop=ALL', '--security-opt=no-new-privileges',
            '--memory=1500m', '--cpus=1', '--pids-limit=80', '--user=65534:65534',
            '--tmpfs=/tmp:rw,noexec,nosuid,size=128m', '-e', 'HOME=/tmp',
            '-e', 'PYTHONDONTWRITEBYTECODE=1', '-e', 'PYTHONHASHSEED=0',
            '-v', f'{repo}:/code:ro', '-w', '/code', 'pilot-python',
            'timeout', '65', 'python', '-m', 'pytest', '-q', '-p', 'no:cacheprovider',
            '--disable-warnings', '--tb=no', path]
    p = sp.run(args, stdout=sp.PIPE, stderr=sp.STDOUT)
    return p.returncode, p.stdout.decode(errors='replace')


def apply(repo, patch):
    sp.run(['git', 'apply', '--whitespace=nowarn', '-'], cwd=repo,
           input=patch.encode(), check=True, stderr=sp.DEVNULL)


def prepare(r):
    name = r['instance_id']
    d = ROOT / name
    repo = d / 'src'
    repo.mkdir(parents=True)
    try:
        with sp.Popen(['git', '--git-dir=/tmp/sympy.git', 'archive', r['base_commit']],
                      stdout=sp.PIPE) as g:
            sp.run(['tar', 'xf', '-', '-C', repo], stdin=g.stdout, check=True)
        problem = d / 'issue'
        problem.write_text(r['problem_statement'])
        # Generate packs before adding any test or reference patch.
        packs = sp.check_output(['/tmp/pack', repo, problem])
        (d / 'packs').write_bytes(packs)
        path = r['testfile']
        apply(repo, r['test_patch'])
        rc, out = test(repo, path)
        if rc != 1 or ' failed' not in out or 'ERROR collecting' in out:
            print('control rejected', name, rc, out[-220:].replace('\n',' '), flush=True)
            return
        src = repo / r['source']
        original = src.read_bytes()
        apply(repo, r['patch'])
        rc, out = test(repo, path)
        src.write_bytes(original)
        if rc or ' passed' not in out:
            print('reference rejected', name, rc, flush=True)
            return
        (d / 'testfile').write_text(path)
        print('validated', name, flush=True)
        return name
    except (OSError, sp.CalledProcessError) as err:
        print('setup error', name, type(err).__name__, flush=True)


def get_tasks():
    rows = []
    for offset in range(0, 500, 100):
        url = ('https://datasets-server.huggingface.co/rows?dataset=princeton-nlp%2FSWE-bench_Verified'
               f'&config=default&split=test&offset={offset}&length=100')
        for i in range(4):
            try:
                with urllib.request.urlopen(url, timeout=60) as response:
                    page = json.load(response)
                break
            except OSError:
                if i == 3:
                    raise
                time.sleep(5 * (i+1))
        for item in page['rows']:
            r = item['row']
            if r['repo'] != 'sympy/sympy' or not re.fullmatch('sympy__sympy-[0-9]+',r['instance_id']):
                continue
            if not re.fullmatch('[0-9a-f]{40}',r['base_commit']):
                continue
            for key, attr in [('patch','source'),('test_patch','testfile')]:
                paths = re.findall(r'^diff --git a/(sympy/[\w/]+\.py) b/\1$', r[key], re.M)
                if len(paths)!=1 or r[key].count('diff --git')!=1 or 'mode ' in r[key]:
                    break
                r[attr] = paths[0]
            else:
                if '/tests/' in r['testfile'] and '/tests/' not in r['source']:
                    rows.append(r)
    return sorted(rows, key=lambda r:r['created_at'], reverse=True)


def score(pair):
    name, arm = pair
    d = ROOT/name
    repo = d/'src'
    # Only literal edits to one existing implementation file are accepted.
    try:
        a = json.loads((d/arm).read_text())
        path, old, new = a['path'], a['old'], a['new']
        if not re.fullmatch(r'sympy/[\w/]+\.py',path) or '/tests/' in path or 'conftest' in path:
            return 'invalid'
        src = repo/path
        if not src.resolve().is_relative_to(repo) or not src.is_file():
            return 'invalid'
        original = src.read_text()
        if not old.strip() or original.count(old)!=1 or old==new:
            return 'unapplied'
        edited = original.replace(old,new,1)
    except (OSError,KeyError,ValueError,TypeError,AttributeError):
        return 'invalid'
    try:
        src.write_text(edited)
        rc, out = test(repo, (d/'testfile').read_text())
        return 'pass' if rc==0 and ' passed' in out else 'fail'
    finally:
        src.write_text(original)


def evaluate(name):
    return [name]+[score((name,arm)) for arm in ARMS]


if __name__ == '__main__':
    with cf.ThreadPoolExecutor(max_workers=3) as pool:
        if sys.argv[1]=='prepare':
            ROOT.mkdir()
            rows=get_tasks()
            print('eligible',len(rows),flush=True)
            valid=[]
            for i in range(0,min(30,len(rows)),6):
                valid.extend(filter(None,pool.map(prepare,rows[i:i+6])))
                if len(valid)>=12:
                    break
            assert valid, 'no validated controls'
            (ROOT/'ids').write_text(json.dumps(valid[:12]))
        else:
            ids=json.loads((ROOT/'ids').read_text())
            rows=list(pool.map(evaluate,ids))
            print('RESULT',ARMS,rows)
            with open(os.environ['GITHUB_STEP_SUMMARY'],'a') as f:
                print('### SymPy repair pilot\n\nTask | Issue only | M1 | M2\n---|---|---|---',file=f)
                for row in rows:
                    print(' | '.join(row),file=f)
                print('Passed | '+' | '.join(str(sum(r[i]=='pass' for r in rows)) for i in (1,2,3)),file=f)
