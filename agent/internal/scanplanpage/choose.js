const raw=document.getElementById('scan-plan-data');
if(!raw)return;
const data=JSON.parse(raw.textContent||'{}');
const items=data.items||[];
const parts=data.parts||[];
const app=data.application||'';
const planSha=data.plan_sha256||'';
const KIND=data.schema||'zazzles.scan.plan-phases/v1';
const plansFolder=data.plans_folder||'.zazzles/plans/scan/';
const UNITS={
  'http':['HTTP route','HTTP routes'],
  'graphql':['GraphQL resolver','GraphQL resolvers'],
  'grpc':['gRPC method','gRPC methods'],
  'browser component':['browser component','browser components'],
  'browser event':['browser event','browser events'],
  'browser script':['browser script','browser scripts']
};
const $=id=>document.getElementById(id);
const el=(t,p={},...k)=>{const e=Object.assign(document.createElement(t),p);e.append(...k);return e};
const unitFor=k=>UNITS[k]||[k?k+' entry point':'entry point',k?k+' entry points':'entry points'];
const joined=(v,w)=>v.length<2?v.join(''):v.slice(0,-1).join(', ')+' '+w+' '+v.at(-1);
const orderKeys=ks=>{
  const seen=new Set(ks.filter(Boolean));
  const out=Object.keys(UNITS).filter(k=>seen.has(k));
  const extra=[...seen].filter(k=>!UNITS[k]).sort();
  return out.concat(extra);
};
const units=(ks,n=2)=>{
  const keys=orderKeys(ks);
  if(!keys.length)return n===1?'entry point':'entry points';
  return joined(keys.map(k=>unitFor(k)[+(n!==1)]),'or');
};
const counted=ks=>{
  const c=new Map();
  for(const k of ks)if(k)c.set(k,(c.get(k)||0)+1);
  const out=orderKeys(ks).filter(k=>c.get(k)).map(k=>{const n=c.get(k);return n+' '+unitFor(k)[+(n!==1)]});
  return joined(out,'and')||'no entry points';
};
const upper=s=>s?s[0].toUpperCase()+s.slice(1):'';
const many=(n,a,b)=>n+' '+(n===1?a:b);
const para=(...k)=>el('p',{},...k);
const byNum=new Map(items.map(i=>[i.n,i]));

$('static-plan').hidden=true;
$('interactive').hidden=false;
$('bottom').hidden=false;

function heading(v){
  const i=v[0];
  if(i.kind==='protection')return ['Shared protection offers','Taking an offer into a phase covers several entry points at once. Leaving it out keeps each entry point on its own.'];
  const hits=v.flatMap(x=>x.hits.map(h=>h[1]));
  const what=i.kind==='route'?upper(units(v.map(x=>x.ek))):i.kind==='function'?'Other code':'Shared code';
  if(i.p===1)return ['Shared code, middleware and settings with a confirmed finding','One repair here helps several '+units(hits)+'.'];
  const gap=i.kind==='function'?' The scan does not know how this code is reached.':'';
  if(i.p===2)return [what+' with a confirmed finding',(i.kind==='route'?'Each item repairs all findings of one '+units(v.map(x=>x.ek),1)+'.':'')+gap];
  if(i.p===3)return [what+' with only poor practice','Nothing is confirmed here, but it is worth improving.'+gap];
  return [what+' with only Review items','The Agent looks into each one and repairs what turns out to be real.'+gap];
}
const rank=i=>i.kind==='protection'?5:(i.p*10+(i.p===1?0:{shared:0,setting:0,route:1,function:2}[i.kind]??2));

const wave=new Map();
let active=1,count=1,by='phase',part=-1;
const kinds=new Set(),rework=new Set();
const elsewhere=i=>wave.has(i.n)&&wave.get(i.n)!==active;

function chip(box,type,name,label,on,change){
  const i=el('input',{type,name,checked:on});
  i.setAttribute('aria-label',label);
  i.onchange=()=>change(i.checked);
  box.append(el('label',{className:'chip'},i,el('span',{textContent:label})));
}
if(parts.length>1){
  $('parts').hidden=false;
  for(const [k,l] of [[-1,'All'],...parts.map((p,i)=>[i,p.name])])chip($('parts'),'radio','part',l,k===-1,()=>{part=k;draw()});
}
for(const [k,l] of [['phase','Where it is'],['kind','Kind of weakness'],['file','File']])chip($('by'),'radio','by',l,k==='phase',()=>{by=k;draw()});

const tally=()=>{
  const m=new Map();
  for(const i of items)if(i.p>0&&i.p<4)for(const k of i.kinds)m.set(k,(m.get(k)||0)+(elsewhere(i)?0:1));
  return m;
};
for(const [k] of [...tally()].sort((a,b)=>a[0].localeCompare(b[0])))chip($('kinds'),'checkbox',k,k,false,on=>{on?kinds.add(k):kinds.delete(k);draw()});
for(const k of ['None expected','Likely','Not known'])chip($('rework'),'checkbox',k,k,false,on=>{on?rework.add(k):rework.delete(k);draw()});

const visible=()=>items.filter(i=>(part<0||i.part===part)&&(!kinds.size||(i.p>0&&i.p<4&&i.kinds.some(k=>kinds.has(k))))&&(!rework.size||rework.has(i.rw)));

function put(list,on){
  for(const i of list){
    if(isLocked(i))continue;
    if(on){if(!wave.has(i.n))wave.set(i.n,active)}
    else if(wave.get(i.n)===active)wave.delete(i.n);
  }
  draw();
}
function master(list){
  const movable=list.filter(i=>!isLocked(i));
  if(!movable.length)return null;
  const c=el('input',{type:'checkbox',className:'pick'});
  const mine=movable.filter(i=>wave.get(i.n)===active).length;
  const free=movable.filter(i=>!wave.has(i.n)).length;
  c.checked=mine>0&&free===0;
  c.indeterminate=mine>0&&free>0;
  c.onchange=()=>put(movable,c.checked);
  return mine||free?c:null;
}

function box(i){
  const w=wave.get(i.n),gone=elsewhere(i),locked=isLocked(i);
  const c=(gone||locked)?'':el('input',{type:'checkbox',className:'pick',checked:w===active});
  if(c){
    c.dataset.n=String(i.n);
    c.setAttribute('aria-label','Put '+i.name+' into phase '+active);
    c.onchange=()=>{
      put([i],c.checked);
      const again=document.querySelector('.box input[data-n="'+i.n+'"]');
      if(again)again.focus();
    };
  }
  const b=el('div',{},el('p',{},el('strong',{textContent:i.n+'. '+i.name}),' ',w?el('span',{className:'tag wave',textContent:(gone?'In phase ':'Phase ')+w}):''));
  if(i.kind==='protection'){
    b.append(el('p',{},el('span',{className:'tag offer',textContent:'Shared protection offer'})));
  }else if(i.kinds.length){
    b.append(el('p',{},...i.kinds.flatMap(k=>[el('span',{className:'tag b',textContent:k}),' '])));
  }
  const lower=i.on.filter(n=>!wave.has(n)||wave.get(n)>w);
  const orderEl=i.on.length
    ?el('b',{className:'st',textContent:'Stacked on '+i.on.join(', ')})
    :i.same.length
      ?el('b',{className:'st',textContent:'Same function as '+i.same.join(', ')})
      :el('b',{className:'ind',textContent:'Independent'});
  b.append(el('p',{className:'order'},orderEl,' ',el('span',{className:'tag',textContent:'Rework: '+i.rw.toLowerCase()})));
  if(i.same.length)b.append(el('p',{className:'sub',textContent:'In one phase, fixes of the same function are built one after another.'}));
  if(i.files.length)b.append(el('p',{className:'sub',textContent:i.files.slice(0,3).join(', ')+(i.files.length>3?' and '+(i.files.length-3)+' more':'')}));
  if(i.kind==='protection'&&i.covers&&i.covers.length){
    const covNames=i.covers.map(n=>{const t=byNum.get(n);return t?n+'. '+t.name:String(n)});
    b.append(el('details',{},el('summary',{textContent:'Covers '+many(i.covers.length,'item','items')}),el('p',{className:'sub',textContent:covNames.join(', ')})));
  }else if(i.kind!=='route'&&i.hits.length){
    b.append(el('details',{},el('summary',{textContent:counted(i.hits.map(h=>h[1]))+' affected'}),el('p',{className:'sub',textContent:i.hits.map(h=>h[0]).join(', ')})));
  }
  if(i.also_for&&i.also_for.length){
    b.append(el('p',{className:'sub',textContent:'Also repairs poor practice for: '+i.also_for.join(', ')}));
  }
  if(i.kind==='function')b.append(el('p',{className:'sub',textContent:'The scan does not know how this code is reached.'}));
  if(i.review&&i.p>0&&i.p<4)b.append(el('p',{className:'sub',textContent:'Also to look into: '+many(i.review,'Review item','Review items')}));
  if(w===active&&i.on.length&&lower.length&&!locked){
    const go=el('button',{type:'button',textContent:'Take '+lower.join(', ')+' into this phase too'});
    go.onclick=()=>{for(const n of lower){const t=byNum.get(n);if(t&&!isLocked(t))wave.set(n,active)}draw()};
    b.append(el('div',{className:'hint'},'This '+units([i.ek],1)+' runs through shared code that also needs a repair. ',go));
  }
  appendWorkDetails(b,i,true);
  return el('div',{className:'box'+(locked?' locked':w===active?' in':gone?' gone':'')},c,b);
}

function groups(list){
  const g=new Map(),add=(k,i)=>{if(!g.has(k))g.set(k,[]);g.get(k).push(i)};
  for(const i of list){
    if(by==='phase')add(rank(i),i);
    else if(i.kind==='protection')add('Shared protection offers',i);
    else if(i.p===4)add('Look closer: only Review items',i);
    else if(by==='kind'){for(const k of i.kinds)if(!kinds.size||kinds.has(k))add(k,i)}
    else{for(const f of new Set(i.files.map(f=>f.replace(/:\d+$/,''))))add(f,i)}
  }
  const k=[...g];
  if(by==='phase')return k.sort((a,b)=>a[0]-b[0]);
  return k.sort((a,b)=>{
    const aRev=a[0].startsWith('Look closer')?1:0,bRev=b[0].startsWith('Look closer')?1:0;
    if(aRev!==bRev)return aRev-bRev;
    if(by==='file'&&b[1].length!==a[1].length)return b[1].length-a[1].length;
    return a[0].localeCompare(b[0]);
  });
}

const openGroups=new Set();
const prs=list=>list.reduce((a,i)=>a+(i.p===4?1:2),0);

function renderGroupsForPart(L,pi,P,own){
  for(const [k,v] of groups(own)){
    const [title,why]=by==='phase'?heading(v):[String(k),''];
    const key=pi+' '+title;
    const m=master(v);
    if(m)m.setAttribute('aria-label','Put all of '+title+', '+P.name+', into phase '+active);
    L.append(el('div',{className:'group'},m||'',el('div',{},el('h3',{textContent:title}),el('span',{className:'sub',textContent:many(v.length,'item','items')+(v.some(elsewhere)?', '+v.filter(elsewhere).length+' already in another phase':'')+(why?'. '+why.trim():'')}))));
    const boxes=el('div',{className:'boxes'},...v.map(box));
    if(v[0].p===4){
      const d=el('details',{open:openGroups.has(key)},el('summary',{textContent:'Show them'}),boxes);
      d.ontoggle=()=>d.open?openGroups.add(key):openGroups.delete(key);
      L.append(d);
    }else L.append(boxes);
  }
}

function draw(){
  const list=visible(),L=$('list');
  L.textContent='';
  for(const [pi,P] of parts.entries()){
    const own=list.filter(i=>i.part===pi);
    if(!own.length)continue;
    if(parts.length>1)L.append(el('h2',{className:'part',textContent:P.name}),el('p',{className:'sub',textContent:many(own.length,'item','items')+', in '+P.where}));
    renderGroupsForPart(L,pi,P,own);
  }
  if(!list.length)L.append(el('p',{textContent:'Nothing matches. Choose fewer filters.'}));
  const now=tally();
  for(const c of $('kinds').querySelectorAll('input')){
    const s=c.name+' ('+(now.get(c.name)||0)+')';
    c.setAttribute('aria-label',s);
    c.nextSibling.textContent=s;
  }
  const free=list.filter(i=>!wave.has(i.n));
  $('all').textContent='Put the '+free.length+' shown into phase '+active;
  $('all').disabled=!free.length;
  $('all').hidden=!kinds.size&&!rework.size&&part<0;
  $('reset').hidden=!kinds.size&&!rework.size&&part<0;
  $('shown').textContent=by==='kind'?'An item with several kinds stands under each of them. It is still one item.':by==='file'?'An item that changes several files stands under each of them. It is still one item.':'';

  const W=$('waves');
  W.textContent='';
  for(let n=1;n<=count;n++){
    const c=[...wave.values()].filter(x=>x===n).length;
    const b=el('button',{type:'button',textContent:'Phase '+n+' · '+many(c,'item','items')});
    b.setAttribute('aria-pressed',String(n===active));
    b.onclick=()=>{active=n;draw()};
    W.append(b);
  }
  const plus=el('button',{type:'button',textContent:'+ Next phase'});
  plus.disabled=![...wave.values()].includes(count);
  plus.onclick=()=>{active=++count;draw()};
  W.append(plus);

  const mine=items.filter(i=>wave.get(i.n)===active);
  const touched=new Map(mine.flatMap(i=>i.hits.map(h=>[h[1]+'\0'+h[0],h[1]])));
  $('sum').textContent=mine.length
    ?'Phase '+active+': '+many(prs(mine),'pull request','pull requests')+': a specification for each item, and a fix for each repair. They touch '+counted([...touched.values()])+'. Rework is likely or not known for '+mine.filter(i=>i.rw!=='None expected').length+'.'
    :'Phase '+active+' is empty. Click items above, or a whole group.';
  const lines=[];
  for(let n=1;n<=count;n++){
    const v=items.filter(i=>wave.get(i.n)===n).map(i=>i.n);
    if(v.length)lines.push('Phase '+n+': '+v.join(', '));
  }
  $('text').value=lines.length?'Repair these items of the Code Scan remediation plan of '+app+' (plan '+planSha.slice(0,12)+').\n'+lines.join('\n'):'';
  $('text').rows=Math.min(6,Math.max(2,lines.length+1));
  $('text').hidden=!lines.length;
  $('copy').disabled=$('make').disabled=!lines.length;
  $('clear').disabled=!mine.length;
  $('done').textContent='';
  keep();
}

function card(i,order,extra){
  const stateTag=i.work&&i.work.state&&i.work.state!=='not_started'
    ?el('span',{className:'tag '+stateTagClass(i.work.state),textContent:i.work.state_label})
    :el('span',{className:'tag planned',textContent:'planned'});
  const b=el('div',{className:'request'},para(el('strong',{textContent:i.n+'. '+i.name}),' ',stateTag),el('p',{className:'order'},order,' ',el('span',{className:'tag',textContent:'Rework: '+i.rw.toLowerCase()})));
  if(i.kinds.length)b.append(para(...i.kinds.flatMap(k=>[el('span',{className:'tag b',textContent:k}),' '])));
  if(i.files.length)b.append(el('p',{className:'sub',textContent:i.files.slice(0,3).join(', ')+(i.files.length>3?' and '+(i.files.length-3)+' more':'')}));
  if(extra)b.append(el('div',{className:'hint',textContent:extra}));
  appendWorkDetails(b,i,false);
  return b;
}
const ind=()=>el('b',{className:'ind',textContent:'Independent'});
function step(P,no,title,sub,cards){
  const s=el('div',{className:'step '+(P.side==='browser'?'b':'a')},para(el('span',{className:'no',textContent:'Step '+no}),' ',el('strong',{textContent:title}),' ',el('span',{className:'sub',textContent:sub})));
  if(cards.length)s.append(el('div',{className:'requests'},...cards));
  return el('li',{},s);
}
function planView(){
  const D=$('drawn');
  D.textContent='';
  const path=el('ol',{className:'path'});
  const left=(P,n)=>(P.need||[]).filter(r=>(r.items||[]).some(x=>!wave.has(x)||wave.get(x)>n)).length;
  const needSummary=parts.filter(P=>P.need&&P.need.length).map(P=>counted(P.need.map(x=>x.kind))+(parts.length>1?' ('+P.name+')':''));
  path.append(el('li',{},el('p',{className:'dot',textContent:needSummary.length?'Today: '+joined(needSummary,'and')+' with a confirmed finding':'Today: no entry points with a confirmed finding'})));
  let lastOccupiedPhase=0;
  for(let n=1;n<=count;n++){
    if(items.some(i=>wave.get(i.n)===n))lastOccupiedPhase=n;
  }
  const laterByPhase=new Map();
  const stillRelease=[];
  for(const i of items){
    const later=unmergedLaterFixesOf(i);
    if(!later.length)continue;
    const basePh=wave.get(i.n)||0;
    for(const entry of later){
      const targetPh=basePh>0?basePh+entry.offset:0;
      if(targetPh>0&&targetPh<=lastOccupiedPhase){
        if(!laterByPhase.has(targetPh))laterByPhase.set(targetPh,[]);
        laterByPhase.get(targetPh).push({item:i,fx:entry.fx});
      }else{
        stillRelease.push({item:i,fx:entry.fx});
      }
    }
  }
  for(let n=1;n<=lastOccupiedPhase;n++){
    const all=items.filter(i=>wave.get(i.n)===n);
    const laterHere=laterByPhase.get(n)||[];
    if(!all.length&&!laterHere.length)continue;
    const used=parts.filter((P,pi)=>all.some(i=>i.part===pi)||laterHere.some(x=>x.item.part===pi));
    path.append(el('li',{},el('h4',{className:'phase a',textContent:'Phase '+n+' · '+many(all.length,'item','items')+', '+many(prs(all),'pull request','pull requests')}),used.length>1?el('p',{className:'sub',textContent:used.map(P=>P.name).join(' and ')+' can run in parallel during this phase.'}):''));
    for(const [pi,P] of parts.entries()){
      const v=all.filter(i=>i.part===pi);
      const partLater=laterHere.filter(x=>x.item.part===pi);
      if(!v.length&&!partLater.length)continue;
      if(parts.length>1)path.append(el('li',{},el('h5',{className:'partname',textContent:P.name+' · '+many(v.length,'item','items')})));
      let stepNo=1;
      if(v.length){
        const activeProts=items.filter(p=>p.kind==='protection'&&wave.has(p.n));
        const standsOn=i=>{
          const s=new Set(i.on);
          for(const p of activeProts)if((p.covers||[]).includes(i.n))s.add(p.n);
          return [...s].sort((a,b)=>a-b);
        };
        const here=i=>{
          const s=i.same.filter(x=>wave.get(x)===n&&x<i.n);
          if(s.length)return [Math.max(...s)];
          return standsOn(i).filter(x=>wave.get(x)===n);
        };
        const late=i=>standsOn(i).filter(x=>!wave.has(x)||wave.get(x)>n);
        const warn=i=>late(i).length?'The shared code of '+late(i).join(', ')+' comes later. This '+units([i.ek],1)+' is not finished before that.':'';
        const fixes=v.filter(i=>i.p!==4);
        const reviewItems=v.filter(i=>i.p===4);
        const reviewWithWork=reviewItems.filter(i=>i.work&&i.work.has_work);
        const free=fixes.filter(i=>!here(i).length);
        const on=fixes.filter(i=>here(i).length);
        const look=reviewItems.length;
        path.append(step(P,stepNo++,many(v.length,'specification','specifications'),v.length>1?'All written at the same time, because a specification changes no code. You say yes to each one.':'You say yes to it before the code.',[]));
        if(look)path.append(el('li',{},el('p',{className:'sub',textContent:many(look,'item has','items have')+' only Review items. Each gets an answer, and a fix only when the problem is real.'})));
        if(reviewWithWork.length)path.append(step(P,stepNo++,many(reviewWithWork.length,'Review item','Review items')+' in progress','Specification, answers, and any fix when real.',reviewWithWork.map(i=>card(i,ind(),warn(i)))));
        if(free.length)path.append(step(P,stepNo++,many(free.length,'fix','fixes'),free.length>1?'Built at the same time. Each one starts when its specification has your yes.':'Starts when its specification has your yes.',free.map(i=>card(i,ind(),warn(i)))));
        if(on.length)path.append(step(P,stepNo++,many(on.length,'fix','fixes')+' on top of another fix','Each one waits for the fix that it names.',on.map(i=>card(i,el('b',{className:'st',textContent:'Stacked on '+here(i).join(', ')}),warn(i)))));
      }
      if(partLater.length){
        path.append(step(P,stepNo++,many(partLater.length,'later fix','later fixes'),'Follow-up release from an earlier phase.',partLater.map(x=>laterFixCard(x.item,x.fx))));
      }
      path.append(el('li',{},el('p',{className:'dot a',textContent:'After Phase '+n+(parts.length>1?' ('+P.name+')':'')+': scan again'+(P.need&&P.need.length?' — '+left(P,n)+' of '+counted(P.need.map(x=>x.kind))+' left':'')})));
    }
  }
  D.append(path);
  if(stillRelease.length){
    D.append(el('section',{className:'top-panel',id:'still-to-release'},el('h3',{textContent:'Still to release'}),el('div',{className:'requests'},...stillRelease.map(x=>laterFixCard(x.item,x.fx)))));
  }
  const rest=items.filter(i=>i.kind!=='protection'&&!wave.has(i.n));
  const r4=rest.filter(i=>i.p===4).length;
  if(rest.length)D.append(el('div',{className:'note'},para(el('strong',{textContent:many(rest.length,'item has','items have')+' no phase yet.'}),' '+(r4?r4+' of them have only Review items. ':'')+'They stay on the list until you place them.')));
}

const turn=on=>{$('plan').hidden=!on;$('build').hidden=on;$('bottom').hidden=on;if(on)planView();scrollTo(0,0)};
$('make').onclick=()=>turn(true);
$('back').onclick=()=>turn(false);
$('suggest').onclick=()=>replacing(()=>{
  wave.clear();
  let top=1;
  for(const i of items){if(i.p>0){wave.set(i.n,i.p);top=Math.max(top,i.p)}}
  count=top;enforceLockedPhases();active=1;draw();
});
$('all').onclick=()=>put(visible(),true);
$('clear').onclick=()=>put(items,false);
$('reset').onclick=()=>{
  kinds.clear();rework.clear();part=-1;
  const first=document.querySelector('#parts input');
  if(first)first.checked=true;
  document.querySelectorAll('.tools input[type=checkbox]').forEach(i=>i.checked=false);
  draw();
};
$('copy').onclick=async()=>{
  try{await navigator.clipboard.writeText($('text').value)}
  catch{$('text').select();document.execCommand('copy')}
  $('done').textContent='Copied. Give it to the Agent.';
};

function saved(){
  const phases=[];
  for(let n=1;n<=count;n++){
    const v=items.filter(i=>wave.get(i.n)===n).map(i=>i.id);
    if(v.length)phases.push({phase:n,items:v});
  }
  return {schema:KIND,application:app,plan_sha256:planSha,phases};
}
