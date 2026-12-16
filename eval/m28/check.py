"""M2.8 paired repair evaluation. Never run proposed edits on the host."""
import concurrent.futures as cf
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess as sp
import sys
import shutil
import time
import urllib.request

ROOT = Path('/tmp/paired')
NEW = os.environ.get('EVAL_M29') == '1'
ARMS = ['m1', 'm2'] if NEW else ['none', 'm1', 'm2']


PROJECT = os.environ['PROJECT']
TARGET = (35 if PROJECT == 'django' else 15) if NEW else 25
PILOT = {24661,24562,24539,24443,24213,24066,23950,23824,23534,23262,22914,22714}


def passed(rc, out):
    if rc:
        return 0
    pattern = r'Ran (\d+) tests?' if PROJECT == 'django' else r'(\d+) passed'
    m = re.search(pattern, out)
    return int(m[1]) if m else 0


def test(repo, path):
    args = ['docker', 'run', '--rm', '--network=none', '--read-only',
            '--cap-drop=ALL', '--security-opt=no-new-privileges',
            '--memory=1500m', '--cpus=1', '--pids-limit=80', '--user=65534:65534',
            '--tmpfs=/tmp:rw,noexec,nosuid,size=128m', '-e', 'HOME=/tmp',
            '-e', 'PYTHONDONTWRITEBYTECODE=1', '-e', 'PYTHONHASHSEED=0',
            '-v', f'{repo}:/code:ro', '-w', '/code', 'pilot-python',
            'timeout', '65', 'python', '-m', 'pytest', '-q', '-p', 'no:cacheprovider',
            '--disable-warnings', '--tb=no', path]
    if PROJECT == 'sympy' and int(repo.parent.name.split('-')[-1]) < 19000:
        args[args.index('pilot-python')] = 'legacy-sympy'
    if PROJECT == 'django':
        label = path.removeprefix('tests/').removesuffix('.py').replace('/', '.')
        args = args[:args.index('python')] + [
            'env', 'PYTHONPATH=/code', 'python', 'tests/runtests.py',
            '--parallel=1', '--verbosity=0', label]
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
        with sp.Popen(['git', '--git-dir=/tmp/public.git', 'archive', r['base_commit']],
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
        failed = ('FAILED (failures=' in out or 'FAILED (errors=' in out) if PROJECT == 'django' else ' failed' in out
        if rc != 1 or not failed or 'ERROR collecting' in out:
            print('control rejected', name, rc, re.findall(r'[A-Za-z]+Error',out)[-3:], flush=True)
            return
        src = repo / r['source']
        original = src.read_bytes()
        apply(repo, r['patch'])
        rc, out = test(repo, path)
        src.write_bytes(original)
        if not passed(rc, out):
            print('reference rejected', name, rc, flush=True)
            return
        (d / 'testfile').write_text(path)
        (d / 'count').write_text(str(passed(rc, out)))
        (d / 'base').write_text(r['base_commit'])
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
            if r['repo'] != f'{PROJECT}/{PROJECT}' or not re.fullmatch(f'{PROJECT}__{PROJECT}-[0-9]+',r['instance_id']):
                continue
            if PROJECT == 'sympy' and int(r['instance_id'].split('-')[-1]) in PILOT:
                continue
            if not re.fullmatch('[0-9a-f]{40}',r['base_commit']):
                continue
            for key, attr in [('patch','source'),('test_patch','testfile')]:
                paths = re.findall(r'^diff --git a/([\w/]+\.py) b/\1$', r[key], re.M)
                if len(paths)!=1 or r[key].count('diff --git')!=1 or 'mode ' in r[key]:
                    break
                r[attr] = paths[0]
            else:
                test_prefix = 'tests/' if PROJECT=='django' else 'sympy/'
                if (r['source'].startswith(PROJECT+'/') and '/tests/' not in r['source']
                        and r['testfile'].startswith(test_prefix)
                        and (PROJECT=='django' or '/tests/' in r['testfile'])):
                    rows.append(r)
    return sorted(rows, key=lambda r:r['created_at'], reverse=True)


def diagnose(original, old, new, pack):
    if not old.strip():
        return 'empty', False
    count = original.count(old)
    if not count:
        reason = 'missing'
        if ' '.join(old.split()) in ' '.join(original.split()):
            reason = 'whitespace_only'
    elif count > 1:
        reason = 'ambiguous'
    elif old == new:
        reason = 'unchanged'
    else:
        reason = 'unique'
    return reason, old in pack


def score(pair):
    name, arm = pair
    d = ROOT/name
    repo = d/'src'
    # Only literal edits to one existing implementation file are accepted.
    try:
        a = json.loads((d/arm).read_text())
        path, old, new = a['path'], a['old'], a['new']
        if not re.fullmatch(PROJECT+r'/[\w/]+\.py',path) or '/tests/' in path or 'conftest' in path:
            return 'invalid'
        src = repo/path
        if src.resolve()!=src or not src.resolve().is_relative_to(repo) or not src.is_file():
            return 'invalid'
        original = src.read_text()
        if not isinstance(old,str) or not isinstance(new,str):
            return 'invalid'
        if os.environ.get('EDIT_DIAGNOSTIC') == '1':
            key = arm.split('.')[0]
            pack = json.loads((d/'packs').read_text())['m2' if key == 'guided' else key]
            reason, visible = diagnose(original,old,new,pack)
            print('EDIT',name,arm,reason,'in_pack',visible,'file_header',f'=== {path} ===' in pack,flush=True)
        if not old.strip() or original.count(old)!=1 or old==new:
            return 'unapplied'
        edited = original.replace(old,new,1)
    except (OSError,KeyError,ValueError,TypeError,AttributeError):
        return 'invalid'
    try:
        src.write_text(edited)
        rc, out = test(repo, (d/'testfile').read_text())
        if rc in (125,126,127):
            raise RuntimeError('container failure')
        return 'pass' if passed(rc,out) >= int((d/'count').read_text()) else 'fail'
    finally:
        src.write_text(original)


def evaluate(name):
    return [name]+[score((name,arm)) for arm in ARMS]


if __name__ == '__main__':
    with cf.ThreadPoolExecutor(max_workers=3) as pool:
        if sys.argv[1]=='prepare':
            ROOT.mkdir()
            rows=get_tasks()
            if NEW:
                previous = json.loads(Path(__file__).with_name('results.json').read_text())
                bases = {record['base'] for record in previous.values()}
                selected = []
                for row in rows:
                    if row['instance_id'] in previous or row['base_commit'] in bases:
                        continue
                    bases.add(row['base_commit'])
                    selected.append(row)
                rows = selected
            print('eligible',len(rows),flush=True)
            valid=[]
            for i in range(0,len(rows),5):
                valid.extend(filter(None,pool.map(prepare,rows[i:i+5])))
                for task in rows[i:i+5]:
                    if task['instance_id'] not in valid:
                        shutil.rmtree(ROOT/task['instance_id'],ignore_errors=True)
                if len(valid)>=TARGET:
                    break
            if len(valid)<TARGET: raise SystemExit('Too few valid tasks')
            (ROOT/'ids').write_text(json.dumps(valid[:TARGET]))
        else:
            ids=json.loads((ROOT/'ids').read_text())
            rows=list(pool.map(evaluate,ids))
            if len(rows)!=TARGET: raise SystemExit('Incomplete results')
            print('RESULT',ARMS,rows)
            report = {name: {'base':(ROOT/name/'base').read_text(),
                             'tests':int((ROOT/name/'count').read_text()),
                             'same_context':(lambda p:p['m1']==p['m2'])(json.loads((ROOT/name/'packs').read_text())),
                             'outcomes':dict(zip(ARMS,outcomes)),
                             'usage':{a:json.loads((ROOT/name/(a+'.usage')).read_text()) for a in ARMS}}
                      for name,*outcomes in rows}
            if NEW:
                for name, record in report.items():
                    record['model'] = os.environ['MODEL']
                    record['commit'] = os.environ['GITHUB_SHA']
                    record['digest'] = hashlib.sha256((ROOT/name/'packs').read_bytes()).hexdigest()
            Path('results.json').write_text(json.dumps(report,indent=2))
            with open(os.environ['GITHUB_STEP_SUMMARY'],'a') as f:
                print(f'### {PROJECT} paired repairs\n\nTask | ' + ' | '.join(ARMS), file=f)
                print('|'.join(['---'] * (len(ARMS)+1)), file=f)
                for row in rows:
                    print(' | '.join(row),file=f)
                print('Passed | '+' | '.join(str(sum(r[i]=='pass' for r in rows)) for i in range(1,len(ARMS)+1)),file=f)
