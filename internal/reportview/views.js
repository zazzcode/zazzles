// One set of native disclosures. The product supplies filters, ordering and links.
function reportViews() {
  const selector = document.querySelector('.view');
  const buttons = [...selector.querySelectorAll('button')];
  const lists = [];
  let view = document.body.dataset.defaultView;
  function activate(next) {
    document.body.dataset.view = next;
    buttons.forEach(b => b.setAttribute('aria-pressed', b.dataset.view === next));
    lists.forEach(list => list.switchTo(next, view));
    view = next;
  }
  selector.hidden = false;
  buttons.forEach(b => b.onclick = () => {
    if (view !== b.dataset.view) activate(b.dataset.view);
  });
  activate(view);

  function list(section, records, describe, draw) {
    const choices = section.querySelector('.choices');
    const nav = section.querySelector('.pane-nav');
    const [previous, next, back] = nav.querySelectorAll('button');
    const saved = {cards: new Map(), rows: new Map()};
    let current, matches = [], mode, printing;
    const disclosures = new Map();
    function focusItem() {
      const item = choices.querySelector('[aria-current]');
      if (item) item.focus();
    }
    function select(item, focus = false) {
      current = item;
      draw(item);
      if (focus) {
        const target = mode === 'split' && matches.length > 1 ? nav : item;
        target.focus({preventScroll:true});
        target.scrollIntoView({block:'start'});
      }
    }
    previous.onclick = () => select(matches[matches.indexOf(current)-1], true);
    next.onclick = () => select(matches[matches.indexOf(current)+1], true);
    back.onclick = focusItem;
    records.forEach(item => {
      item.tabIndex = -1;
      item.addEventListener('click', () => { current = item; });
    });
    function update(filtered, page, reveal) {
      const changed = !page.includes(current) || (matches.length > 1 && filtered.length === 1);
      matches = filtered;
      current = reveal || (page.includes(current) ? current : page[0]);
      const split = mode === 'split';
      const multi = split && matches.length > 1;
      section.querySelector('.layout').classList.toggle('split', multi);
      nav.hidden = choices.hidden = !multi;
      const keepScroll = choices.scrollTop;
      choices.replaceChildren();
      if (multi) {
        const i = matches.indexOf(current);
        nav.querySelector('strong').textContent = (i+1) + ' of ' + matches.length;
        previous.disabled = i === 0;
        next.disabled = i === matches.length - 1;
        page.forEach(item => {
          const button = document.createElement('button');
          button.textContent = describe(item);
          button.onclick = () => select(item, true);
          if (current === item) button.setAttribute('aria-current','true');
          choices.append(button);
        });
        choices.scrollTop = keepScroll;
        const active = choices.querySelector('[aria-current]');
        if (active && (active.offsetTop < choices.scrollTop ||
            active.offsetTop + active.offsetHeight > choices.scrollTop + choices.clientHeight)) {
          choices.scrollTop = active.offsetTop;
        }
      }
      const visible = new Set(split ? [current] : page);
      records.forEach(item => {
        item.hidden = !visible.has(item);
        if (split || item === reveal) item.open = true;
        item.firstElementChild.tabIndex = split ? -1 : 0;
      });
      if (split && current && (changed || reveal)) {
        const group = current.querySelector('.linked');
        if (group) group.open = true;
      }
    }
    function switchTo(to, from) {
      if (mode && from !== 'split') records.forEach(r => saved[from].set(r,r.open));
      if (to === 'split') {
        records.forEach(r => {
          const group = r.querySelector('.linked');
          if (group) disclosures.set(group,group.open);
        });
      } else if (from === 'split') {
        disclosures.forEach((open,group) => group.open = open);
        disclosures.clear();
      }
      mode = to;
      records.forEach(item => {
        if (to !== 'split') item.open = saved[to].get(item) ?? (to === 'cards');
      });
      draw(from === 'split' || to === 'split' ? current : null);
    }
    function print(start) {
      if (start) {
        printing = records.map(r => r.hidden);
        const scope = new Set(matches);
        records.forEach(item => item.hidden = !scope.has(item));
      } else if (printing) {
        records.forEach((item,i) => item.hidden = printing[i]);
        printing = null;
      }
    }
    lists.push({switchTo,print});
    mode = view;
    records.forEach(item => item.open = view === 'cards');
    return {update, select};
  }
  let closed;
  addEventListener('beforeprint', () => {
    if (closed) return;
    lists.forEach(list => list.print(true));
    closed = [...document.querySelectorAll('details:not([open])')];
    closed.forEach(d => d.open = true);
  });
  addEventListener('afterprint', () => {
    closed?.forEach(d => d.open = false);
    closed = null;
    lists.forEach(list => list.print(false));
  });
  return list;
}
