// Shows what the list at the beginning of this file says of each pull request. It loads, stores and sends nothing.
// A value of the list becomes a text or a checked address, never markup. With one mistake in the list no value is used.
(() => {
  const words = document.getElementById('list-words').content;
  const word = name => words.querySelector(`[data-word="${name}"]`).textContent;
  const states = new Map([...words.querySelectorAll('[data-status]')].map(label => [label.dataset.status, label]));
  const boxes = new Map([...document.querySelectorAll('.request')].map(box => [box.querySelector('.order').id, box]));
  const text = value => String(value).replace(/[\p{C}\p{Z}]+/gu, ' ');
  const add = (parent, name, value) => {
    const element = document.createElement(name);
    element.textContent = value;
    parent.append(element);
    return element;
  };

  const problems = [];
  const report = (name, ...values) => problems.push([...values.map(value => text(value).slice(0, 120)), word(name)].join(': '));

  const address = value => {
    if (typeof value !== 'string' || !/^https:\/\/[^\s\/?#@\\]+(\/[^\s?#\\]*)?$/.test(value)) return '';
    try { return new URL(value).href.replace(/\/$/, ''); } catch { return ''; }
  };
  const entries = new Map(), addresses = new Set();
  const check = entry => {
    const { id, status, url, note } = entry, box = boxes.get(id);
    if (!box) return report('unknown-id', id);
    if (entries.has(id)) return report('twice', id);
    entries.set(id, entry);
    if (box.dataset.drawn !== undefined) {
      if (box.dataset.drawn !== [status, url, note].join('\n')) report('record', id);
      return;
    }
    if (!states.has(status)) return report('status', id, status);
    if (['planned', 'not_made'].includes(status)) {
      if (url !== word('no-address')) return report('no-pull-request', id, status);
    } else {
      if (!address(url)) return report('address', id, url);
      if (addresses.has(address(url))) return report('address-twice', id, url);
      addresses.add(address(url));
    }
    if (typeof note !== 'string' || status === 'not_made' && !note.trim()) report('note', id);
  };
  try {
    const list = JSON.parse(document.getElementById('pull-requests').textContent)?.pull_requests;
    if (Array.isArray(list)) {
      list.forEach(entry => check(Object(entry)));
      for (const id of boxes.keys()) if (!entries.has(id)) report('missing', id);
    } else report('form');
  } catch (error) {
    report('broken', error.message);
  }

  const now = document.getElementById('plan-now');
  document.getElementById('needs-script')?.remove();
  if (problems.length) {
    const alarm = words.querySelector('.alarm').cloneNode(true), list = add(alarm, 'ul', '');
    for (const problem of problems.slice(0, 10)) add(list, 'li', problem);
    if (problems.length > 10) add(list, 'li', '\u2026');
    document.querySelector('main').prepend(alarm);
    now?.remove();
    return;
  }
  if (!now) return; // The page after the work shows the same as its list already.

  const count = new Map([...states.keys()].map(status => [status, 0]));
  for (const [id, box] of boxes) {
    const { status, url, note } = entries.get(id), label = box.querySelector('.tag.planned');
    count.set(status, count.get(status) + 1);
    if (address(url)) {
      const number = /\/(\d+)\/?$/.exec(url), link = document.createElement('a');
      link.href = url;
      link.textContent = number ? word('number').replace('%d', number[1]) : word('link');
      label.before(link, ' ');
    } else if (status === 'planned') {
      const none = document.createElement('span');
      none.className = 'sub';
      none.textContent = url;
      label.before(none, ' ');
    }
    label.replaceWith(states.get(status).cloneNode(true));
    if (note.trim()) add(box, 'p', text(note));
  }
  if (count.get('planned') === boxes.size) return;
  const others = [...count].filter(([status, n]) => n && status !== 'planned' && status !== 'merged');
  now.textContent = [word('merged').replace('N', count.get('merged')), ...others.map(([status, n]) => `${n} ${states.get(status).textContent}`)].join(', ') + '. ' + word('read');
  if (count.get('closed') || count.get('not_made')) add(now, 'strong', ' ' + word('fewer'));
})();
