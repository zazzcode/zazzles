"""Build the wide community rule set for Semgrep CE and OpenGrep.

Run from _test-findings with the Python of a Semgrep install (needs ruamel.yaml):
  python -I build-wide-rules.py <semgrep output dir> <opengrep output dir>
Each directory gets rules.json; rename it to rules.yaml, because both tools ignore .json.
The second copy sets taint_interfile on every taint rule, which only OpenGrep reads.
"""
import sys,json,glob,re,collections,hashlib
from ruamel.yaml import YAML
C='semgrep-rules/20261222-community-src/'
L={'javascript','typescript','js','ts','jsx','tsx','python','python2','python3','py','php','html','dockerfile','docker','yaml','json','generic','regex','terraform','hcl','bash','sh','none'}
y=YAML(typ='safe'); y.allow_duplicate_keys=True
S=[('registry','reg-r-all.yaml'),('packs','../20261222-broad/*.yaml')]+[(n,f'git-{n}/**/*.y*ml') for n in ['gitlab-sast-rules','trailofbits-semgrep-rules','elttam-semgrep-rules','kondukto-io-semgrep-rules','patched-codes-semgrep-rules']]
seen=set();ids=collections.Counter();out=[];bad=[]
for name,g in S:
  kept=0;tot=0
  for p in sorted(glob.glob(C+g,recursive=True)):
    if re.search(r'\.(test|fixed)\.|/\.git|/qa/|/test',p): continue
    try: d=y.load(open(p))
    except Exception as e: bad.append((p,str(e)[:80])); continue
    if not isinstance(d,dict) or not isinstance(d.get('rules'),list): continue
    for r in d['rules']:
      tot+=1; m=r.get('metadata') or {}
      if not ({str(x).lower() for x in r.get('languages') or []}&L): continue
      if m.get('category')!='security' and not m.get('cwe'): continue
      k=hashlib.sha256(json.dumps({a:b for a,b in r.items() if a not in('id','metadata','message','severity')},sort_keys=True,default=str).encode()).hexdigest()
      if k in seen: continue
      seen.add(k); r['id']=name+'.'+r['id']; ids[r['id']]+=1
      if ids[r['id']]>1: r['id']+=f'-{ids[r["id"]]}'
      out.append(r);kept+=1
  print(name,'read',tot,'kept',kept)
json.dump({'rules':out},open(sys.argv[1]+'/rules.json','w'),default=str)
t=0
for r in out:
  if r.get('mode')=='taint': t+=1; o=dict(r.get('options') or {}); o.pop('interfile',None); o['taint_interfile']=True; r['options']=o
json.dump({'rules':out},open(sys.argv[2]+'/rules.json','w'),default=str)
print('total',len(out),'taint',t,'bad',bad[:5])
