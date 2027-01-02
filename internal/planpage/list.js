// Shows what the list at the beginning of this file says of each pull request. It loads, stores and sends nothing.
// A value of the list becomes a text or a checked address, never markup. With one mistake in the list no value is used.
(() => {
  const words = document.getElementById('list-words').content;
  const word = name => words.querySelector(`[data-word="${name}"]`).textContent;
  const states = new Map([...words.querySelectorAll('[data-state]')].map(label => [label.dataset.state, label]));
  const results = new Map([...words.querySelectorAll('[data-tests]')].map(label => [label.dataset.tests, label]));
  const places = new Map([...document.querySelectorAll('.request')].map(box => [box.querySelector('.order').id, box]));
  const boxes = new Map([...words.querySelectorAll('[data-box]')].map(of => [of.textContent, places.get(of.dataset.box)]));
  const text = value => String(value).replace(/[\p{C}\p{Z}]+/gu, ' ');
  const add = (parent, name, value) => {
    const element = document.createElement(name);
    element.textContent = value;
    parent.append(element);
    return element;
  };

  const problems = [];
  const report = (name, ...values) => problems.push([...values.map(value => text(value).slice(0, 200)), word(name)].join(': '));

  // An entry is named by what stands in the list, so that whoever wrote it finds it.
  const named = (dir, ecosystem, unit) => `unit "${unit ?? ''}", dir "${dir ?? ''}", ecosystem "${ecosystem ?? ''}"`;

  const form = new RegExp(word('address-form'));
  const address = value => value.toLowerCase().replace(/\/$/, '');
  const noRequest = state => state === 'planned' || state === 'not_made';
  const numberOf = ({ number, url }) => number !== undefined ? number : Number(/\/(\d{1,9})\/?$/.exec(url)?.[1] ?? 0);
  const entries = new Map(), addresses = new Map(), numbers = new Map();
  // One real pull request can stand for several planned ones. Then all that is said of it is the same.
  const other = (known, name, entry) => known.has(name) && !(numberOf(known.get(name)) === numberOf(entry) && ['url', 'state', 'tests'].every(key => known.get(name)[key] === entry[key]));
  const check = (project, entry) => {
    const { state, number, url, tests, note } = entry, key = [project.dir, project.ecosystem, entry.unit].join('\n'), box = boxes.get(key);
    const id = named(project.dir, project.ecosystem, entry.unit);
    if (!box) return report('unknown', id);
    if (entries.has(key)) return report('twice', id);
    entries.set(key, entry);
    if (box.dataset.drawn !== undefined) {
      if (box.dataset.drawn !== [state, number, url, tests, note].join('\n')) report('record', id);
      return;
    }
    if (!states.has(state)) return report('state', id, state);
    if (!results.has(tests)) return report('tests', id, tests);
    if (noRequest(state)) {
      if (number !== undefined || url !== word('no-address') || tests !== 'not_run') return report('no-pull-request', id, state);
    } else {
      if (url !== '' && !(typeof url === 'string' && form.test(url))) return report('address', id, url);
      if (!Number.isInteger(numberOf(entry)) || 1 > numberOf(entry) || numberOf(entry) > 999999999) return report('no-number', id, url);
      if (url && other(addresses, address(url), entry)) return report('address-twice', id, url);
      if (other(numbers, numberOf(entry), entry)) return report('number-twice', id, numberOf(entry));
      addresses.set(address(url), entry);
      numbers.set(numberOf(entry), entry);
      if (state === 'ready' && tests !== 'passed') return report('ready', id);
    }
    if (typeof note !== 'string' || [...note].length > 500 || /\p{Cc}/u.test(note) || state === 'not_made' && !/[^\p{C}\p{Z}\p{Default_Ignorable_Code_Point}]/u.test(note)) report('note', id);
  };
  try {
    const work = JSON.parse(document.getElementById('pull-requests').textContent), list = work?.projects;
    if (!Array.isArray(list) || !list.every(project => Array.isArray(project?.requests))) report('form');
    else if (work.plan_sha256 !== word('plan-sha256')) report('other-plan');
    else {
      for (const project of list) project.requests.forEach(entry => check(project, Object(entry)));
      for (const key of boxes.keys()) if (!entries.has(key)) report('missing', named(...key.split('\n')));
    }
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

  const count = new Map([...states.keys()].map(state => [state, 0]));
  for (const [key, box] of boxes) {
    const entry = entries.get(key), { state, url, tests, note } = entry, label = box.querySelector('.tag.planned'), kind = box.querySelector('.tag.tests');
    count.set(state, count.get(state) + 1);
    if (!noRequest(state)) {
      const link = document.createElement(url ? 'a' : 'span');
      if (url) link.href = url;
      link.textContent = word('number').replace('%d', numberOf(entry));
      label.before(link, ' ');
      kind.replaceWith(results.get(tests).cloneNode(true));
    } else if (state === 'planned') {
      const none = document.createElement('span');
      none.className = 'sub';
      none.textContent = url;
      label.before(none, ' ');
    } else kind.remove();
    label.replaceWith(states.get(state).cloneNode(true));
    if (note.trim()) add(box, 'p', text(note));
  }
  if (count.get('planned') === boxes.size) return;
  const others = [...count].filter(([state, n]) => n && state !== 'planned' && state !== 'merged');
  now.textContent = [word('merged').replace('N', count.get('merged')), ...others.map(([state, n]) => `${n} ${states.get(state).textContent}`)].join(', ') + '. ' + word('read');
  if (count.get('closed') || count.get('not_made')) add(now, 'strong', ' ' + word('fewer'));
})();
