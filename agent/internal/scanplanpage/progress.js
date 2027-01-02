// Progress helpers for rendering work state, pull requests, answers, decisions,
// later fixes, and merged-fix phase locks.
const lockedPhaseOf=i=>(i.work&&i.work.locked_phase)||0;
const isLocked=i=>lockedPhaseOf(i)>0;

function stateTagClass(st){
  if(st==='done')return 'go';
  if(st==='merged'||st==='approved')return 'merged';
  if(st==='fix_ready'||st==='specification_ready')return 'ready';
  if(st==='look'||st==='next_fix')return 'stop';
  return 'planned';
}

const safeHTTPSPattern=/^https:\/\/[A-Za-z0-9._-]+(:[0-9]{1,5})?(\/([A-Za-z0-9._~!$&'()*+,;=:@\/-]|%[0-9A-Fa-f]{2})*)?$/;
function isSafeHTTPS(u){
  return typeof u==='string'&&safeHTTPSPattern.test(u);
}

function renderPRRow(labelPrefix,pr,extra){
  const row=el('div',{className:'pr-row'},el('strong',{textContent:labelPrefix+':'}));
  if(isSafeHTTPS(pr.url)){
    row.append(' ',el('a',{className:'tag pr',href:pr.url,textContent:pr.label||'Pull request'}));
  }else if(pr.label){
    row.append(' ',el('span',{className:'tag pr',textContent:pr.label}));
  }
  row.append(' ',el('span',{className:'tag '+pr.state,textContent:pr.state_label||pr.state}));
  if(pr.tests&&pr.tests!=='not_run'){
    row.append(' ',el('span',{className:'tag tests '+pr.tests,textContent:pr.tests_label||pr.tests}));
  }
  if(extra)row.append(' ',extra);
  if(pr.note)row.append(' ',el('span',{className:'sub',textContent:pr.note}));
  return row;
}

function appendWorkDetails(container,i,inChoose){
  const w=i.work;
  if(!w)return;
  if(inChoose&&w.state&&w.state!=='not_started'){
    container.append(para(el('span',{className:'tag '+stateTagClass(w.state),textContent:w.state_label})));
  }
  if(w.orig_phase&&wave.get(i.n)!==w.orig_phase&&!isLocked(i)){
    container.append(el('p',{className:'sub',textContent:'Begun in phase '+w.orig_phase+'.'}));
  }
  if(inChoose&&isLocked(i)){
    container.append(el('p',{className:'sub',textContent:'Fixed and merged — stays in phase '+lockedPhaseOf(i)+'.'}));
  }
  if(w.cleared_by&&w.cleared_by.length){
    container.append(el('p',{className:'sub',textContent:'Cleared by: '+w.cleared_by.join(', ')}));
  }
  if(w.spec||(w.fixes&&w.fixes.length)){
    const box=el('div',{className:'pr-box'});
    if(w.spec){
      const specMeta=w.spec_file?el('code',{textContent:w.spec_file}):'';
      box.append(renderPRRow('Specification',w.spec,specMeta));
      if(w.approved_date)box.append(el('p',{className:'sub',textContent:'Approved on '+w.approved_date+'.'}));
    }
    if(w.fixes&&w.fixes.length){
      w.fixes.forEach((fx,idx)=>{
        const lbl=w.fixes.length>1?'Fix '+(idx+1):'Fix';
        box.append(renderPRRow(lbl,fx,''));
      });
    }
    container.append(box);
  }
  if(w.decisions&&w.decisions.length){
    const openD=w.decisions.filter(d=>!d.answer);
    const closedD=w.decisions.filter(d=>d.answer);
    if(openD.length){
      const list=el('ol');
      for(const d of openD)list.append(el('li',{textContent:d.question+' ('+d.scope_label+')'}));
      const det=el('details',{open:true},el('summary',{textContent:'Decision required ('+openD.length+')'}),el('div',{},list));
      container.append(el('div',{className:'ask'},det));
    }
    for(const d of closedD){
      container.append(el('div',{className:'decided'},el('strong',{textContent:'Decided'+(d.date?' ('+d.date+' · '+d.scope_label+')':' ('+d.scope_label+')')+': '}),d.question+' — '+d.answer));
    }
  }
  if(w.answers&&w.answers.length){
    const tbl=el('table',{className:'mini-table'});
    tbl.append(el('thead',{},el('tr',{},el('th',{textContent:'ID'}),el('th',{textContent:'Finding'}),el('th',{textContent:'Answer'}))));
    const tb=el('tbody');
    for(const a of w.answers){
      const findCell=el('td',{},a.type||'');
      if(a.where)findCell.append(' ',el('code',{textContent:a.where}));
      if(a.entry_points&&a.entry_points.length){
        findCell.append(el('div',{className:'sub',textContent:'Reached by: '+a.entry_points.join(', ')}));
      }
      const ansCell=el('td',{});
      if(a.answer_text)ansCell.append(el('span',{className:'tag ready',textContent:a.answer_text}),' ');
      if(a.settled)ansCell.append(el('span',{className:'tag go',textContent:a.settled}),' ');
      if(a.note)ansCell.append(el('span',{className:'sub',textContent:a.note}));
      tb.append(el('tr',{},el('td',{},el('code',{textContent:a.finding})),findCell,ansCell));
    }
    tbl.append(tb);
    container.append(el('details',{open:!inChoose},el('summary',{textContent:'Findings & answers ('+w.answers.length+')'}),tbl));
  }
}

function unmergedLaterFixesOf(i){
  if(!i.work||!i.work.fixes||i.work.fixes.length<2)return [];
  const out=[];
  for(let idx=1;idx<i.work.fixes.length;idx++){
    const fx=i.work.fixes[idx];
    if(fx.state!=='merged'&&fx.state!=='closed'&&fx.state!=='not_made')out.push({fx,offset:idx});
  }
  return out;
}

function laterFixCard(i,fx){
  const b=el('div',{className:'request'},para(el('strong',{textContent:i.n+'. '+i.name+' ('+fx.unit+')'}),' ',el('span',{className:'tag stop',textContent:'Later fix'})));
  b.append(el('div',{className:'pr-box'},renderPRRow(fx.unit,fx,'')));
  return b;
}

function enforceLockedPhases(){
  for(const i of items){
    const lp=lockedPhaseOf(i);
    if(lp>0){
      wave.set(i.n,lp);
      if(lp>count)count=lp;
    }
  }
}
