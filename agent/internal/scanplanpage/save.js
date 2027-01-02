const fileName='remediation-phases.json';
const canWrite='showSaveFilePicker' in window;
const note=(title,sub,ok)=>{
  $('auto').textContent=title;
  $('auto-sub').textContent=sub||'';
  $('auto-sub').hidden=!sub;
  $('auto2').textContent=ok?title:wave.size?'Your plan choices are NOT saved. See the yellow box above.':'';
  $('auto2').className=ok?'sub ok':'sub';
  $('saving').className=ok?'saved':wave.size?'unsaved':'';
};
const memory=KIND+' '+app+' '+planSha,lastFile=memory+' file',replaced=memory+' replaced';
let handle=null,written=null,downloaded='',asleep=null,asking=null,asked=false,waiting=false,writing=false,ready=false;
const json=()=>JSON.stringify(saved(),null,2)+'\n';
const clock=()=>new Date().toLocaleTimeString([],{hour:'2-digit',minute:'2-digit',second:'2-digit'});
const store=(k,v)=>{try{localStorage.setItem(k,v);return true}catch{return false}};
const recall=k=>{try{return localStorage.getItem(k)}catch{return null}};

function folderPathForCopy(){
  if(location.protocol==='file:'){
    try{
      let p=decodeURIComponent(location.pathname||'');
      const slash=p.lastIndexOf('/');
      if(slash>=0)p=p.slice(0,slash+1);
      if(/^\/[A-Za-z]:\//.test(p))p=p.slice(1).replace(/\//g,'\\');
      if(p)return p;
    }catch{}
  }
  return plansFolder;
}

function shelf(mode,run){
  return new Promise((ok,no)=>{
    const q=indexedDB.open(KIND,1);
    q.onupgradeneeded=()=>q.result.createObjectStore('files');
    q.onerror=()=>no(q.error);
    q.onsuccess=()=>{
      const x=q.result.transaction('files',mode),a=run(x.objectStore('files'));
      x.oncomplete=()=>{q.result.close();ok(a.result)};
      x.onerror=()=>no(x.error);
    };
  });
}

const initialized=()=>!!handle&&written===handle;
const label=()=>{
  const busy=!!asking;
  const now=!busy&&!initialized()&&wave.size>0&&downloaded!==json();
  $('save').className=now?'pulse':'main';
  $('save').hidden=busy||initialized();
  $('save-foot').hidden=busy||initialized()||!!asleep;
  $('save').textContent=!canWrite?'Download phases JSON':asleep?'Reconnect '+asleep.name:'Initialize plan';
  $('save').disabled=busy||initialized();
  $('other').hidden=busy||!canWrite||(!asleep&&!initialized());
  const f=parse(recall(replaced)||'');
  $('undo').hidden=!!f.bad||same(f);
  if(!f.bad){
    $('undo').textContent='↩ Undo ('+f.next.size+')';
    $('undo').title='Restore previous phase choices ('+many(f.next.size,'item','items')+')';
  }
};

function replacing(run){
  const old=wave.size?json():'',said=run();
  if(old&&old!==json()){store(replaced,old);label()}
  return said;
}

function renderWhereHint(){
  const w=$('where');
  w.textContent='';
  if(!canWrite){
    w.append('Click ',el('strong',{textContent:'Download phases JSON'}),' and move ',el('code',{textContent:fileName}),' into the folder. Already have the file? Use ',el('strong',{textContent:'Open existing file'}),'.');
    return;
  }
  const isMac=/Mac/.test(navigator.platform||'');
  if(isMac){
    w.append('Click ',el('strong',{textContent:'Initialize plan'}),' — it copies the folder path. In the dialog press ',el('strong',{textContent:'⇧⌘G'}),', paste, and save ',el('code',{textContent:fileName}),'.');
  }else{
    w.append('Click ',el('strong',{textContent:'Initialize plan'}),' — it copies the folder path. Paste it in the dialog address bar and save ',el('code',{textContent:fileName}),'.');
  }
}
renderWhereHint();

function keep(){
  if(!ready)return;
  label();
  const ok=store(memory,json());
  if(asking)return;
  if(handle){write();return}
  if(wave.size&&downloaded===json()){
    note('Downloaded '+fileName,'Move it into '+plansFolder+' so the Agent can read it. Download again after changes.',true);
    return;
  }
  if(asleep){
    note('Reconnect '+asleep.name+' to resume auto-saving','Your browser paused file access after reload. Click Reconnect to save your latest choices.',false);
    if(!asked&&navigator.userActivation&&navigator.userActivation.isActive)wake();
    return;
  }
  if(!wave.size){
    note('Choose items for your phases below',canWrite?'Once you pick items, click Initialize plan once to enable auto-saving for the Agent.':'Once you pick items, click Download phases JSON to save '+fileName+' for the Agent.',false);
    return;
  }
  note('Not saved to a file yet',ok?(canWrite?'Remembered in this browser, but the Agent needs it saved to a file once to auto-save.':'Remembered in this browser. Download the file so the Agent can read it.'):'Choose a file once so the Agent can read your phases.',false);
}

async function wake(){
  asked=true;
  const h=asleep;
  let perm='denied';
  try{perm=await h.requestPermission({mode:'readwrite'})}catch{}
  if(perm==='granted'){
    try{await use(h,false);return}
    catch(e){
      note('Could not save to '+h.name,'Error: '+e.name+'. Click Reconnect or Change file.',false);
      label();
      return;
    }
  }
  if(asleep===h)note('Not saved — file permission declined','Click Reconnect '+h.name+' or Change file to save your plan choices.',false);
}

function parse(s){
  let f;
  try{f=JSON.parse(s)}catch{return {bad:'This is not a JSON file.'}}
  if(!f||typeof f!=='object'||Array.isArray(f)||f.schema!==KIND||!Array.isArray(f.phases))return {bad:'This is not a file of saved phases.'};
  if(f.application!==app||f.plan_sha256!==planSha)return {bad:'These phases belong to another plan.'};
  const next=new Map(),known=new Map(items.map(i=>[i.id,i.n])),seenPhases=new Set();
  let top=1;
  for(const p of f.phases){
    if(!p||!Number.isInteger(p.phase)||p.phase<1||seenPhases.has(p.phase)||!Array.isArray(p.items))return {bad:'A phase in this file is not valid.'};
    seenPhases.add(p.phase);
    top=Math.max(top,p.phase);
    for(const r of p.items){
      const id=typeof r==='string'?r:'';
      const n=known.get(id);
      if(!n)return {bad:'An item in this file is not in this plan.'};
      if(next.has(n))return {bad:'Item '+n+' has two phases in this file.'};
      next.set(n,p.phase);
    }
  }
  return {next,top,phases:f.phases.length};
}

function restore(s){
  const f=parse(s);
  if(f.bad)return f.bad+' Your phases did not change.';
  wave.clear();
  for(const [n,p] of f.next)wave.set(n,p);
  count=f.top;enforceLockedPhases();active=1;draw();
  return 'Opened: '+many(f.next.size,'item','items')+' in '+many(f.phases,'phase','phases')+'.';
}
const same=f=>f.next.size===wave.size&&[...f.next].every(([n,p])=>wave.get(n)===p);
const read=async(h,allowMissing)=>{
  try{const f=await h.getFile();return {text:await f.text(),when:f.lastModified}}
  catch(e){if(allowMissing&&e.name==='NotFoundError')return {text:''};throw e}
};

function ask(h,old,f){
  asking=h;handle=null;
  label();
  note(h.name+' has different phases than this page','Choose which version to keep.',false);
  $('which').textContent='Which phases count?';
  $('take').textContent='The file: '+many(f.next.size,'item','items')+(old.when?', saved '+new Date(old.when).toLocaleString():'');
  $('mine').textContent='This page: '+many(wave.size,'item','items');
  $('take').onclick=()=>{done();store(lastFile,old.text);$('done').textContent=replacing(()=>restore(old.text));take(h);write()};
  $('mine').onclick=()=>{done();store(lastFile,old.text);take(h);write()};
  $('ask').hidden=false;
}
function done(){asking=null;$('ask').hidden=true;label()}
function take(h){handle=h;asleep=null;label()}

function resetMissing(h){
  handle=null;written=null;asleep=null;
  shelf('readwrite',st=>st.delete(memory)).catch(()=>{});
  note(h.name+' was moved or deleted','Click Initialize plan to choose a file again.',false);
  label();
}

async function mayWrite(h,allowMissing){
  const old=await read(h,allowMissing);
  if(!old.text.trim()||old.text===recall(lastFile))return true;
  const f=parse(old.text);
  if(f.bad){handle=null;asleep=null;label();note('File not changed',f.bad+' Choose another file.',false);return false}
  if(same(f)){store(lastFile,old.text);return true}
  if(!wave.size){store(lastFile,old.text);$('done').textContent=restore(old.text);return true}
  ask(h,old,f);return false;
}
async function use(h,allowMissing){
  done();
  try{
    if(await mayWrite(h,allowMissing)){take(h);await write(allowMissing)}
  }catch(e){
    if(e.name==='NotFoundError'){resetMissing(h);return}
    throw e;
  }
}

async function write(allowMissingFirst){
  waiting=true;
  if(writing)return;
  writing=true;
  const h=handle;
  let allowMissing=!!allowMissingFirst;
  try{
    while(waiting&&handle===h){
      waiting=false;
      if(!await mayWrite(h,allowMissing))return;
      const s=json();
      if(s!==recall(lastFile)||s!==(await read(h,allowMissing)).text){
        const w=await h.createWritable();
        await w.write(s);
        await w.close();
        store(lastFile,s);
      }
      written=h;
      allowMissing=false;
      shelf('readwrite',st=>st.put(h,memory)).catch(()=>{});
      label();
      note('Auto-saving to '+h.name+' · '+clock(),'Every change in every phase is saved automatically for the Agent.',true);
    }
  }catch(e){
    const wasInit=written===h;
    if(e.name==='NotFoundError'){
      resetMissing(h);
      return;
    }else if(e.name==='NotAllowedError'){
      handle=null;
      if(wasInit){asleep=h;asked=false}else{asleep=null}
      note('Could not save to '+h.name,'Error: '+e.name+'.'+(wasInit?' Click Reconnect or Change file.':' Try Initialize plan again.'),false);
    }else{
      if(!wasInit)handle=null;
      note('Could not save to '+h.name,'Error: '+e.name+'.'+(wasInit?' Your next change will retry.':' Try Initialize plan again.'),false);
    }
    label();
  }finally{writing=false}
}

const types=[{description:'Phases',accept:{'application/json':['.json']}}];
label();

$('path').onclick=async()=>{
  const target=folderPathForCopy();
  try{
    await navigator.clipboard.writeText(target);
    $('path').textContent='Copied ✓';
    setTimeout(()=>{$('path').textContent='Copy'},1800);
  }catch{getSelection().selectAllChildren($('folder'))}
};
$('save').onclick=async()=>{
  if(!canWrite){
    const a=el('a',{href:URL.createObjectURL(new Blob([json()],{type:'application/json'})),download:fileName});
    a.click();
    setTimeout(()=>URL.revokeObjectURL(a.href),1000);
    downloaded=json();
    keep();
    return;
  }
  if(asleep){await wake();return}
  await choose();
};
async function choose(){
  try{navigator.clipboard.writeText(folderPathForCopy()).catch(()=>{})}catch{}
  const opts={suggestedName:fileName,types};
  const start=handle||asleep;
  if(start)opts.startIn=start;
  try{
    let picked;
    try{picked=await showSaveFilePicker(opts)}
    catch(e){
      if(e.name==='AbortError')return;
      if(opts.startIn){delete opts.startIn;picked=await showSaveFilePicker(opts)}
      else throw e;
    }
    await use(picked,true);
  }catch(e){
    if(e.name!=='AbortError')note('Could not choose file','Try Initialize plan again.',false);
  }
}
$('other').onclick=choose;
$('undo').onclick=()=>{
  const old=recall(replaced);
  $('done').textContent=replacing(()=>restore(old)).replace('Opened','Brought back');
};
$('load').onclick=async()=>{
  if(!canWrite){$('file').click();return}
  try{
    const opts={types};
    const start=handle||asleep;
    if(start)opts.startIn=start;
    let list;
    try{list=await showOpenFilePicker(opts)}
    catch(e){
      if(e.name==='AbortError')return;
      if(opts.startIn){delete opts.startIn;list=await showOpenFilePicker(opts)}
      else throw e;
    }
    const [h]=list;
    const old=await read(h,false),f=parse(old.text);
    if(f.bad){$('done').textContent=f.bad+' Your phases did not change.';return}
    if(await h.requestPermission({mode:'readwrite'})!=='granted'){
      $('done').textContent='NOT opened: the browser did not allow writing to '+h.name+'. Your phases did not change.';
      return;
    }
    done();handle=null;store(lastFile,old.text);
    $('done').textContent=replacing(()=>restore(old.text));
    take(h);await write();
  }catch(e){
    if(e.name!=='AbortError')note('Could not open file','Try Open existing file again.',false);
  }
};
$('file').onchange=async()=>{
  const f=$('file').files[0];
  if(f){const s=await f.text();$('done').textContent=replacing(()=>restore(s))}
  $('file').value='';
};

enforceLockedPhases();
draw();
const before=recall(memory);
if(before){
  const m=restore(before);
  $('done').textContent=m.startsWith('Opened')&&wave.size?'Your phases from last time are here.':'';
}else if(Array.isArray(data.saved_phases)&&data.saved_phases.length){
  const preload=JSON.stringify({schema:KIND,application:app,plan_sha256:planSha,phases:data.saved_phases});
  const m=restore(preload);
  if(m.startsWith('Opened')&&wave.size)$('done').textContent='Loaded saved phases from '+fileName+'.';
}
ready=true;
keep();

// Never write to disk on open. Reattach read-only if already in sync; otherwise wait for user action.
if(canWrite){
  shelf('readonly',s=>s.get(memory)).then(async h=>{
    if(!h||handle)return;
    if(await h.queryPermission({mode:'readwrite'})==='granted'){
      try{
        const old=await read(h,false);
        const f=parse(old.text);
        if(!f.bad&&(same(f)||!wave.size)){
          if(!wave.size&&f.next.size){$('done').textContent=restore(old.text)}
          store(lastFile,old.text);
          handle=h;written=h;asleep=null;
          label();
          note('Auto-saving to '+h.name+' · connected','Every change in every phase is saved automatically for the Agent.',true);
          return;
        }
      }catch(e){
        if(e.name==='NotFoundError'){
          shelf('readwrite',st=>st.delete(memory)).catch(()=>{});
          return;
        }
      }
    }
    asleep=h;label();keep();
  }).catch(()=>{});
}
addEventListener('storage',e=>{
  if(e.key===memory&&e.newValue&&e.newValue!==json()){
    const at=active;
    if(restore(e.newValue).startsWith('Opened')&&at<=count){active=at;draw()}
  }
});
