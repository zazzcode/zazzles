(() => {
  const one = (sel, root=document) => root.querySelector(sel);
  const all = (sel, root=document) => [...root.querySelectorAll(sel)];
  const byID = id => document.getElementById(id);
  function element(tag, text, cls) {
    const node = document.createElement(tag);
    if (text) node.textContent = text;
    if (cls) node.className = cls;
    return node;
  }
  function button(text, action) {
    const b = element('button',text);
    b.onclick = action;
    return b;
  }
  const records = new Map();
  const lists = new Map();
  const createList = reportViews();
  const sections = all('[data-list]');
  const indexes = sections.filter(s => ['instance','package','advisory'].includes(s.dataset.list));
  const related = new Map();
  function linkTo(item) {
    const a = element('a',item.id.replace('instance-',''));
    a.href = '#' + item.id;
    return a;
  }
  // Move existing detail nodes, retaining the native, script-free reading order
  // in the file and keeping only one copy of each evidence body in the DOM.
  function wrap(source, title, project, scope, band) {
    const d = element('details'), summary = element('summary');
    d.id = source.id;
    source.removeAttribute('id');
    d.dataset.record = source.dataset.record;
    delete source.dataset.record;
    summary.append(element('strong',title),element('span',project),element('small',scope),
      element('b',band,'badge '+band));
    d.append(summary);
    return d;
  }
  function asPackage(row) {
    const project = row.closest('[id^="project-"]').querySelector('h3 small').textContent.replace(/^\. ·/,'Root ·').replace(/^frontend ·/,'Frontend ·');
    const cells = row.cells;
    const d = wrap(row,row.dataset.name+' '+cells[1].textContent,project,cells[2].textContent,cells[3].textContent);
    const body = row.nextElementSibling.querySelector('details');
    const group = element('details',null,'linked');
    group.append(element('summary','Security advisories'),one('.advisory-list',body));
    all('.advisory-severity',group).forEach(b => b.className = 'badge '+b.textContent);
    d.append(element('p',one('.dependency-kind',row).textContent),element('h4','Lowest fix'),...cells[4].childNodes,group);
    one('summary',body).remove();
    one('h5',body).remove();
    d.append(...body.childNodes);
    const copies = related.get(d.id) || [];
    if (copies.length) {
      d.append(element('h4','Installed locations'));
      copies.forEach(item => {
        const link = linkTo(item);
        link.textContent = one('pre',item).textContent;
        d.append(link,element('br'));
      });
    }
    row.closest('table').parentElement.hidden = true;
    return d;
  }
  function asAdvisory(article) {
    const severity = one('.advisory-severity',article);
    const title = article.dataset.title;
    severity.nextSibling.textContent = severity.nextSibling.textContent.slice((' · '+title).length).replace(/^ · /,'');
    const d = wrap(article,article.dataset.advisory,title,'',severity.textContent);
    severity.remove();
    one('h4',article).remove();
    d.append(article);
    return d;
  }
  function identity(item) {
    const summary = item.firstElementChild;
    return [one('strong',summary).textContent,one('span',summary).textContent,
      one('small',summary).textContent].filter(Boolean).join(' · ');
  }
  function prepare(section) {
    const type = section.dataset.list;
    const pane = one('.pane',section);
    const rows = all('[data-record]',section).map(r => {
      if (type === 'package') return asPackage(r);
      if (type === 'advisory') return asAdvisory(r);
      if (type === 'instance') {
        const pkg = one('h4 a',r)?.hash.slice(1);
        if (!related.has(pkg)) related.set(pkg,[]);
        related.get(pkg).push(r);
      }
      return r;
    });
    rows.forEach(item => {
      item.firstElementChild.addEventListener('click',e=>{
        if (document.body.dataset.view==='split') e.preventDefault();
      });
      const shared = one('.shared',item);
      if (shared) {
        const source = byID(shared.hash.slice(1));
        shared.parentElement.replaceWith(one('.linked',source).cloneNode(true));
      }
      records.set(item.id,item);
      pane.append(item);
    });
    if (type === 'package') {
      all('.native .more-label[for^=dependencies-]',section).forEach(l=>l.hidden=true);
      const info = element('details',null,'no-print');
      info.append(element('summary','Project and scope details'),one('.native',section));
      section.append(info);
    }
    return rows;
  }
  const groups = sections.map(prepare);
  function facets(item) {
    const s = item.firstElementChild;
    const project = one('span',s).textContent.replace(/ step \d+$/,'').split(' · ')[0];
    return {project,scope:one('small',s).textContent,band:one('.badge',s)?.textContent};
  }
  function facts(item) {
    let refs = [];
    if (item.dataset.record === 'advisory') refs = all('.advisory-libraries a',item);
    if (item.dataset.record === 'change') refs = all('[id^="copies-"] a',item);
    const linked = refs.map(a=>records.get(a.hash.slice(1))).filter(Boolean);
    return (linked.length ? linked : [item]).map(r=>({...facets(r),text:identity(r).toLowerCase()}));
  }
  function init(section, rows) {
    const type = section.dataset.list, tools = one('.tools',section), status = one('.status',section);
    const info = new Map(rows.map(r => [r,facts(r)]));
    const counts = new Map();
    for (const r of rows) counts.set(identity(r),(counts.get(identity(r)) || 0) + 1);
    function describe(item) {
      const label = identity(item);
      if ((type === 'instance' || type === 'decision') && counts.get(label) > 1) {
        return label + ' · ' + one('pre',item).textContent;
      }
      return label;
    }
    const ui = createList(section,rows,describe,draw);
    let page=0, group, returnTo, matching;
    const size=25;
    tools.hidden=false;
    const search=element('input');
    search.placeholder='Search '+one('h2',section).textContent.split(' · ')[0].toLowerCase();
    search.setAttribute('aria-label',search.placeholder);
    search.type='search';
    tools.append(search);
    function menu(label, choices) {
      const select=element('select');
      select.setAttribute('aria-label',label);
      select.add(new Option(label,''));
      for (const [value,title] of choices) select.add(new Option(title,value));
      tools.append(select);
      return select;
    }
    const severityOrder = ['critical','high','moderate','low','info','unknown'];
    const projects = [...new Set([...info.values()].flat().map(f=>f.project))];
    const project=menu('All projects',projects.map(p=>[p,p]));
    const scope=menu('All scopes',[['prod','Production'],['dev','Development'],['unknown','Unknown']]);
    const category=type==='change' ? menu('All phases',[['1','Lockfile refresh'],['2','Dependency upgrades'],['3','Grouped overrides'],['refactor','Refactor likely']])
      : type==='decision' ? menu('All reasons',[...new Set(rows.map(r=>r.dataset.reason))].map(s=>[s,s]))
      : menu('All severities',severityOrder.map(s=>[s,s]));
    if (type==='change' && rows.some(r=>r.dataset.phase==='0')) category.add(new Option('Runtime prerequisites','0'),1);
    if (type==='change') {
      all('[data-filter-plan]',byID('actions')).forEach(a=>{
        const option=[...category.options].find(o=>o.value===a.dataset.filterPlan);
        if(option) option.text=a.querySelector('b').nextSibling.textContent.trim();
      });
    }
    const order=[['name','Name A–Z'],['reverse','Name Z–A']];
    if (type!=='change' && rows.some(r=>facets(r).band)) order.push(['severity','Severity ↓'],['least','Severity ↑']);
    const sort=menu('Saved order',order);
    const clear=button('Clear filters',()=>{reset();sort.value='';redrawFilters()});
    const back=button('Return',()=>navigate(returnTo));
    const expand=button('Expand all',()=>matching.forEach(r=>r.open=true));
    const collapse=button('Collapse all',()=>matching.forEach(r=>r.open=false));
    tools.append(clear,back,expand,collapse);
    expand.className=collapse.className='expand';
    const pager=element('div',null,'pager');
    const prev=button('Previous page',()=>{page--;draw()});
    const label=element('span');
    const next=button('Next page',()=>{page++;draw()});
    pager.append(prev,label,next);
    status.after(pager);
    tools.oninput=redrawFilters;
    function redrawFilters() {
      page=0;
      draw(undefined, document.body.dataset.view==='split' ? rows.find(row=>!row.hidden) : null);
    }
    function reset() {
      search.value=project.value=scope.value=category.value='';
      group=null;
      page=0;
    }
    function matches(item) {
      if (group && !group.ids.has(item.id)) return false;
      const filter=category.value;
      if (filter && type==='change' && !(filter==='refactor' ? item.dataset.refactor : item.dataset.phase===filter)) return false;
      if (filter && type==='decision' && item.dataset.reason!==filter) return false;
      if (filter && !['change','decision'].includes(type) && facets(item).band!==filter) return false;
      const query=search.value.trim().toLowerCase();
      const own=type==='advisory' ? item.firstElementChild.textContent+' '+(one('.sub',item)?.textContent||'')
        : identity(item)+' '+item.id+' '+(one('pre',item)?.textContent||'')+' '+(item.dataset.reason||'');
      return info.get(item).some(f=>(!project.value||project.value===f.project) &&
        (!scope.value||f.scope.split(' ').includes(scope.value)) &&
        (!query||own.toLowerCase().includes(query)||f.text.includes(query)));
    }
    function draw(reveal, keep) {
      matching=rows.filter(matches);
      if (sort.value) {
        const rank=r=>severityOrder.indexOf(facets(r).band);
        matching.sort((a,b)=>{
          if (['name','reverse'].includes(sort.value)) {
            return identity(a).localeCompare(identity(b))*(sort.value==='name'?1:-1);
          }
          const left=rank(a), right=rank(b);
          // A package review can lack a severity. Keep it after ranked decisions.
          if (left<0 || right<0) return Number(left<0)-Number(right<0);
          return (left-right)*(sort.value==='least'?-1:1);
        });
      }
      const index=matching.indexOf(reveal || keep);
      if (index>=0) page=Math.floor(index/size);
      const total=matching.length;
      const active=matching.slice(page*size,(page+1)*size);
      const criteria=[group?.label,search.value,...[project,scope,category,sort].map(s=>s.value && s.selectedOptions[0].text)].filter(Boolean);
      status.textContent=(total?'':'No matches · ')+total+' of '+rows.length+(criteria.length?' · '+criteria.join(' · '):'');
      back.hidden=!returnTo;
      if (returnTo) back.textContent='Return to '+identity(returnTo);
      label.textContent='Page '+(page+1)+' of '+Math.ceil(total/size);
      pager.hidden=total<=size;
      prev.disabled=page===0;
      next.disabled=(page+1)*size>=total;
      const pane=one('.pane',section);

      matching.forEach(r=>pane.append(r));
      ui.update(matching,active,reveal);
    }
    function open(item,origin) {
      if (!matches(item)) reset();
      if (origin && origin.closest('.dataset')!==section) returnTo=origin;
      ui.select(item,true);
    }
    function filter(value, origin, ids) {
      reset();
      returnTo=origin;
      if (ids) group={ids,label:identity(origin)};
      else category.value=value;
      draw();
    }
    lists.set(section,{open,filter});
    draw();
  }
  sections.forEach((s,i)=>init(s,groups[i]));
  function showIndex(section) {
    indexes.forEach(s=>{
      s.hidden=s!==section;
      const a=all('.indexes a').find(a=>a.hash==='#'+s.id);
      if (s===section) a.setAttribute('aria-current','page');
      else a.removeAttribute('aria-current');
    });
  }
  function navigate(target,origin) {
    if (!target) return;
    const section=target.closest('.dataset');
    if (indexes.includes(section)) showIndex(section);
    if (target.id==='findings') showIndex(indexes.find(s=>!s.hidden));
    const record=target.closest('[data-record]');
    if (record) {
      lists.get(section).open(record,origin);
      return;
    }
    for(let node=target;node;node=node.parentElement) {
      if(node.matches('details')) node.open=true;
    }
    if (target.classList.contains('more')) {
      const box=target.closest('.scroll')?.previousElementSibling;
      if (box?.matches('.more-toggle')) box.checked=true;
    }
    target.tabIndex=-1;
    target.focus({preventScroll:true});
    target.scrollIntoView();
  }
  showIndex(groups[sections.indexOf(byID('instances'))].length ? byID('instances') : byID('packages'));
  document.addEventListener('click',e=>{
    const a=e.target.closest('a[href^="#"]');
    if(!a||e.ctrlKey||e.metaKey||e.shiftKey||e.altKey)return;
    let target=byID(a.hash.slice(1));
    if (!target) return;
    e.preventDefault();
    const origin=a.closest('[data-record]');
    if(a.dataset.group) {
      const ids=new Set(all('a',target).map(link=>link.hash.slice(1)));
      target=one('[data-list="'+a.dataset.group+'"]');
      lists.get(target).filter(null,origin || byID(a.hash.slice('#packages-'.length)),ids);
    } else if(a.dataset.filterPlan) {
      target=byID('changes');
      lists.get(target).filter(a.dataset.filterPlan);
    }
    if(location.hash!=='#'+target.id)history.pushState(null,'','#'+target.id);
    navigate(target,origin);
  });
  function follow(){
    const id=location.hash.slice(1);
    const decision=id.startsWith('l-') && all('#decisions [data-record]').find(r=>all('a',r).some(a=>a.hash==='#'+id));
    navigate(decision||byID(id));
  }
  addEventListener('hashchange',follow);
  follow();
  // Filters for the action tables: scope, action class and text, read from the rows' data- attributes.
  const filters = document.querySelector('[data-filters]');
  if (filters) {
    const scope = filters.querySelector('[data-filter="scope"]');
    const action = filters.querySelector('[data-filter="class"]');
    const words = filters.querySelector('[data-filter="text"]');
    const apply = () => {
      const needle = words.value.trim().toLowerCase();
      // A filter shows its matches among the collapsed rows too.
      if (scope.value || action.value || needle) {
        for (const toggle of document.querySelectorAll('[id^="actions-"].more-toggle')) toggle.checked = true;
      }
      for (const row of document.querySelectorAll('[data-actions] tbody[data-id]')) {
        const shown = (!scope.value || row.dataset.scope === scope.value) &&
          (!action.value || row.dataset.class === action.value) &&
          (!needle || (row.dataset.id + ' ' + (row.dataset.flags || '')).toLowerCase().includes(needle));
        row.hidden = !shown;
      }
    };
    for (const control of [scope, action, words]) control.addEventListener('input', apply);
  }
  for (const table of document.querySelectorAll('[data-maintenance]')) {
    const button = table.querySelector('[data-release-age]');
    const body = table.tBodies[0];
    let descending = false;
    button.disabled = false;
    button.addEventListener('click', () => {
      descending = !descending;
      const rows = Array.from(body.rows);
      rows.sort((a, b) => {
        const x = a.dataset.age;
        const y = b.dataset.age;
        if (x === '' || y === '') return Number(x === '') - Number(y === '');
        return (Number(x) - Number(y)) * (descending ? -1 : 1);
      });
      body.append(...rows);
      button.closest('th').setAttribute('aria-sort', descending ? 'descending' : 'ascending');
      button.querySelector('span').textContent = descending ? '↓' : '↑';
    });
  }
})();
