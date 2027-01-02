// Runs the embedded script of remediation-plan.html in a minimal DOM + browser
// API harness to verify D-2 saving, reload, conflicts, Undo, and !canWrite mode.
const fs = require('node:fs');
const assert = require('node:assert/strict');

const htmlPath = process.argv[2];
const html = fs.readFileSync(htmlPath, 'utf8');

const entities = { '&lt;': '<', '&gt;': '>', '&amp;': '&', '&#34;': '"', '&#39;': "'", '&#43;': '+' };
const unescapeHTML = (s) => s.replace(/&(?:lt|gt|amp|#34|#39|#43);/g, (m) => entities[m]);
const voidTags = new Set(['meta', 'link', 'input', 'br', 'hr', 'img']);

class TextNode {
  constructor(text) { this.text = String(text); }
  get textContent() { return this.text; }
}

class Elem {
  constructor(tag, attrs = {}) {
    this.tag = tag.toLowerCase();
    this.attributes = { ...attrs };
    this.children = [];
    this.parent = null;
    this.dataset = {};
    this.hidden = 'hidden' in attrs;
    this.disabled = 'disabled' in attrs;
    this.checked = 'checked' in attrs;
    this.indeterminate = false;
    this.open = 'open' in attrs;
    this.value = attrs.value ?? '';
    this.name = attrs.name ?? '';
    this.type = attrs.type ?? '';
    this.rows = 0;
    this.files = [];
    this.onclick = null;
    this.onchange = null;
    this.ontoggle = null;
    this.title = '';
    this.href = attrs.href ?? '';
    this.download = attrs.download ?? '';
  }
  get id() { return this.attributes.id ?? ''; }
  set id(v) { this.attributes.id = v; }
  get className() { return this.attributes.class ?? ''; }
  set className(v) { this.attributes.class = v; }
  setAttribute(k, v) {
    this.attributes[k] = String(v);
    if (k === 'hidden') this.hidden = true;
  }
  getAttribute(k) { return this.attributes[k] ?? null; }
  get nextSibling() {
    if (!this.parent) return null;
    const idx = this.parent.children.indexOf(this);
    return idx >= 0 && idx + 1 < this.parent.children.length ? this.parent.children[idx + 1] : null;
  }
  get textContent() { return this.children.map((c) => c.textContent).join(''); }
  set textContent(v) { this.children = v === '' || v === null || v === undefined ? [] : [new TextNode(v)]; }
  append(...nodes) {
    for (const n of nodes) {
      if (n === '' || n === null || n === undefined) continue;
      const node = typeof n === 'string' || typeof n === 'number' ? new TextNode(n) : n;
      node.parent = this;
      this.children.push(node);
    }
  }
  focus() {}
  select() {}
  click() {
    if (this.tag === 'a' && globalThis.__onDownloadClick) globalThis.__onDownloadClick(this);
    if (typeof this.onclick === 'function') return this.onclick();
  }
  all() {
    const out = [];
    for (const c of this.children) {
      if (c instanceof Elem) {
        out.push(c, ...c.all());
      }
    }
    return out;
  }
  matches(sel) {
    if (sel.includes(' ')) {
      const parts = sel.trim().split(/\s+/);
      if (!this.matches(parts[parts.length - 1])) return false;
      let cur = this.parent;
      let idx = parts.length - 2;
      while (cur && idx >= 0) {
        if (cur.matches && cur.matches(parts[idx])) idx--;
        cur = cur.parent;
      }
      return idx < 0;
    }
    const m = /^([a-z0-9]*)?(?:#([a-z0-9_-]+))?((?:\.[a-z0-9_-]+)*)(?:\[([a-z0-9_-]+)(?:="([^"]*)")?\])?$/i.exec(sel);
    if (!m) throw new Error('Unsupported selector: ' + sel);
    const [, tag, id, classes, attr, val] = m;
    if (tag && this.tag !== tag.toLowerCase()) return false;
    if (id && this.id !== id) return false;
    const own = (this.className || '').split(/\s+/).filter(Boolean);
    for (const cls of classes.split('.').filter(Boolean)) {
      if (!own.includes(cls)) return false;
    }
    if (attr) {
      let actual;
      if (attr.startsWith('data-')) actual = this.dataset[attr.slice(5)] ?? this.attributes[attr];
      else if (attr === 'type') actual = this.type;
      else actual = this.attributes[attr];
      if (actual === undefined) return false;
      if (val !== undefined && String(actual) !== val) return false;
    }
    return true;
  }
  querySelectorAll(sel) { return this.all().filter((e) => e.matches(sel)); }
  querySelector(sel) { return this.querySelectorAll(sel)[0] ?? null; }
}

function parseDoc(source) {
  const root = new Elem('root');
  const stack = [root];
  const scripts = [];
  const re = /<(script|style)\b([^>]*)>([\s\S]*?)<\/\1>|<(\/?)([a-z0-9]+)([^>]*)>|([^<]+)/gi;
  let m;
  while ((m = re.exec(source))) {
    const top = stack[stack.length - 1];
    if (m[1]) {
      const tag = m[1].toLowerCase();
      const attrs = Object.fromEntries([...m[2].matchAll(/([a-z-]+)(?:="([^"]*)")?/gi)].map((a) => [a[1], unescapeHTML(a[2] ?? '')]));
      const e = new Elem(tag, attrs);
      e.append(m[3]);
      top.append(e);
      if (tag === 'script' && !attrs.type) scripts.push(m[3]);
    } else if (m[7] !== undefined) {
      top.append(unescapeHTML(m[7]));
    } else if (m[4]) {
      if (stack.length > 1 && stack[stack.length - 1].tag === m[5].toLowerCase()) stack.pop();
    } else if (m[5]) {
      const tag = m[5].toLowerCase();
      const attrs = Object.fromEntries([...m[6].matchAll(/([a-z-]+)(?:="([^"]*)")?/gi)].map((a) => [a[1], unescapeHTML(a[2] ?? '')]));
      const e = new Elem(tag, attrs);
      top.append(e);
      if (!voidTags.has(tag) && !m[6].trim().endsWith('/')) stack.push(e);
    }
  }
  assert.equal(scripts.length, 1, 'expected exactly one executable script');
  return { root, script: scripts[0] };
}

function makeMockIDB(storeMap) {
  return {
    open() {
      const req = {};
      queueMicrotask(() => {
        req.result = {
          createObjectStore() {},
          close() {},
          transaction(_name, _mode) {
            const tx = {};
            return {
              objectStore() {
                return {
                  get(k) {
                    const r = { result: storeMap.get(k) };
                    queueMicrotask(() => tx.oncomplete && tx.oncomplete());
                    return r;
                  },
                  put(v, k) {
                    storeMap.set(k, v);
                    queueMicrotask(() => tx.oncomplete && tx.oncomplete());
                    return {};
                  },
                  delete(k) {
                    storeMap.delete(k);
                    queueMicrotask(() => tx.oncomplete && tx.oncomplete());
                    return {};
                  },
                };
              },
              set oncomplete(fn) { tx.oncomplete = fn; },
              set onerror(fn) { tx.onerror = fn; },
            };
          },
        };
        if (req.onsuccess) req.onsuccess();
      });
      return req;
    },
  };
}

function flush() {
  return new Promise((resolve) => setTimeout(resolve, 15));
}

function bootPage({ storageMap, idbMap, canWrite = true, protocol = 'http:', pathname = '/remediation-plan.html', clipboardOut = [] }) {
  const { root, script } = parseDoc(html);
  const listeners = new Map();
  const win = {
    document: {
      getElementById: (id) => root.all().find((e) => e.id === id) ?? null,
      querySelector: (sel) => root.querySelector(sel),
      querySelectorAll: (sel) => root.querySelectorAll(sel),
      createElement: (tag) => new Elem(tag),
      execCommand: () => true,
    },
    localStorage: {
      getItem: (k) => (storageMap.has(k) ? storageMap.get(k) : null),
      setItem: (k, v) => storageMap.set(k, String(v)),
    },
    indexedDB: makeMockIDB(idbMap),
    navigator: {
      platform: 'MacIntel',
      userActivation: { isActive: false },
      clipboard: { writeText: async (t) => { clipboardOut.push(t); } },
    },
    location: { protocol, pathname },
    URL: {
      createObjectURL: (blob) => { win.__lastBlob = blob; return 'blob:mock'; },
      revokeObjectURL: () => {},
    },
    Blob: class MockBlob { constructor(parts) { this.text = parts.join(''); } },
    scrollTo: () => {},
    getSelection: () => ({ selectAllChildren() {} }),
    addEventListener: (ev, fn) => listeners.set(ev, fn),
    setTimeout,
  };
  if (canWrite) {
    win.showSaveFilePicker = async () => { throw new Error('unconfigured save picker'); };
    win.showOpenFilePicker = async () => { throw new Error('unconfigured open picker'); };
  }
  win.window = win;

  const fn = new Function(
    'window', 'document', 'localStorage', 'indexedDB', 'navigator', 'location',
    'URL', 'Blob', 'scrollTo', 'getSelection', 'addEventListener', 'setTimeout',
    'showSaveFilePicker', 'showOpenFilePicker',
    script
  );
  // Provide dynamic lookup for pickers on window
  const run = new Function('ctx', `with (ctx) { ${script} }`);
  run(win);
  return { root, win, $: win.document.getElementById };
}

function makeMockHandle(name, initialText = '') {
  const h = {
    name,
    text: initialText,
    lastModified: Date.now(),
    permission: 'granted',
    failWriteErr: null,
    deleted: false,
    writes: 0,
    async queryPermission() { return h.permission; },
    async requestPermission() { return h.permission; },
    async getFile() {
      if (h.deleted) {
        const err = new Error('not found');
        err.name = 'NotFoundError';
        throw err;
      }
      return { text: async () => h.text, lastModified: h.lastModified };
    },
    async createWritable() {
      if (h.deleted) {
        const err = new Error('not found');
        err.name = 'NotFoundError';
        throw err;
      }
      if (h.failWriteErr) throw h.failWriteErr;
      let buf = '';
      return {
        async write(s) { buf += s; },
        async close() { h.text = buf; h.lastModified = Date.now(); h.writes++; },
      };
    },
  };
  return h;
}

(async () => {
  const storageMap = new Map();
  const idbMap = new Map();
  const clipboard = [];

  // 1. Boot on file:// URL to verify runtime folder path copy
  let env = bootPage({
    storageMap,
    idbMap,
    canWrite: true,
    protocol: 'file:',
    pathname: '/work/demo-app/.zazzles/plans/scan/remediation-plan.html',
    clipboardOut: clipboard,
  });
  await flush();
  assert.equal(env.$('static-plan').hidden, true);
  assert.equal(env.$('interactive').hidden, false);
  assert.equal(env.$('saving').className, '');
  assert.equal(env.$('save').className, 'main');

  await env.$('path').click();
  assert.equal(clipboard.at(-1), '/work/demo-app/.zazzles/plans/scan/');

  // 2. Pick items across 3 phases
  const toggleItem = (n) => {
    const cb = env.root.querySelector(`.box input[data-n="${n}"]`);
    assert.ok(cb, `checkbox for item ${n} should exist`);
    cb.checked = !cb.checked;
    cb.onchange();
  };
  toggleItem(1);
  toggleItem(2);
  // + Next phase
  const nextPhaseBtn = () => env.$('waves').children.at(-1);
  nextPhaseBtn().click();
  toggleItem(3);
  nextPhaseBtn().click();
  toggleItem(4);
  await flush();

  assert.equal(env.$('saving').className, 'unsaved');
  assert.equal(env.$('save').className, 'pulse');
  assert.equal(env.$('auto2').textContent, 'Your plan choices are NOT saved. See the yellow box above.');

  // Show the plan <-> Back to the phases
  env.$('make').click();
  assert.equal(env.$('plan').hidden, false);
  assert.equal(env.$('build').hidden, true);
  assert.equal(env.$('bottom').hidden, true);
  assert.ok(env.$('drawn').textContent.includes('Phase 1'));
  assert.ok(env.$('drawn').textContent.includes('Phase 3'));
  assert.ok(!env.$('drawn').textContent.includes('Each phase is built, merged and released'));
  env.$('back').click();
  assert.equal(env.$('plan').hidden, true);
  assert.equal(env.$('build').hidden, false);

  // 3. First write failure leaves yellow panel and pulsing button intact (AC 6a)
  const failingHandle = makeMockHandle('remediation-phases.json', '');
  failingHandle.failWriteErr = new Error('disk full');
  env.win.showSaveFilePicker = async () => failingHandle;
  await env.$('save').click();
  await flush();
  assert.equal(env.$('saving').className, 'unsaved');
  assert.equal(env.$('save').hidden, false);
  assert.equal(env.$('save').className, 'pulse');
  assert.equal(env.$('save-foot').hidden, false);

  // 4. First write success collapses to green auto-saving bar & writes valid v1 JSON (AC 6, 6a)
  const h = makeMockHandle('remediation-phases.json', '');
  env.win.showSaveFilePicker = async () => h;
  await env.$('save').click();
  await flush();
  assert.equal(env.$('saving').className, 'saved');
  assert.equal(env.$('save').hidden, true);
  assert.equal(env.$('save-foot').hidden, true);
  assert.equal(env.$('other').hidden, false);
  assert.ok(env.$('auto').textContent.startsWith('Auto-saving to remediation-phases.json · '));
  const savedDoc = JSON.parse(h.text);
  assert.equal(savedDoc.schema, 'zazzles.scan.plan-phases/v1');
  assert.deepEqual(Object.keys(savedDoc).sort(), ['application', 'phases', 'plan_sha256', 'schema']);
  assert.equal(savedDoc.phases.length, 3);
  for (const g of savedDoc.phases) {
    for (const id of g.items) assert.equal(typeof id, 'string');
  }
  const savedValidJSON = h.text;

  // 5. Reload with paused permission: nothing written on open, shows Reconnect (AC 6)
  const writesBeforeReload = h.writes;
  h.permission = 'prompt';
  env = bootPage({ storageMap, idbMap, canWrite: true });
  await flush();
  assert.equal(h.writes, writesBeforeReload, 'reload must not write on open');
  assert.ok(env.$('save').textContent.includes('Reconnect'));
  h.permission = 'granted';
  await env.$('save').click();
  await flush();
  assert.equal(env.$('saving').className, 'saved');

  // 6. External newer file conflict: stops and asks without overwriting, then "The file" + Undo twice (AC 6, 6b)
  const planData = JSON.parse(env.$('scan-plan-data').textContent);
  const altJSON = JSON.stringify({
    schema: 'zazzles.scan.plan-phases/v1',
    application: planData.application,
    plan_sha256: planData.plan_sha256,
    phases: [{ phase: 1, items: [planData.items[4].id] }],
  }, null, 2) + '\n';
  h.text = altJSON;
  const writesBeforeConflict = h.writes;
  // Trigger a change on page
  env.$('waves').children[0].click();
  toggleItem(1); // uncheck item 1 in phase 1
  await flush();
  assert.equal(h.writes, writesBeforeConflict, 'must not overwrite external newer file before choice');
  assert.equal(env.$('ask').hidden, false);
  // Choose "The file"
  await env.$('take').click();
  await flush();
  assert.equal(env.$('ask').hidden, true);
  assert.equal(env.$('undo').hidden, false);
  assert.equal(JSON.parse(h.text).phases[0].items.length, 1);
  assert.equal(JSON.parse(h.text).phases[0].items[0], planData.items[4].id);

  // Undo twice: restores previous phases in page and file, second click toggles back (AC 6b)
  env.$('undo').click();
  await flush();
  assert.equal(JSON.parse(h.text).phases.reduce((a, p) => a + p.items.length, 0), 3);
  env.$('undo').click();
  await flush();
  assert.equal(JSON.parse(h.text).phases.reduce((a, p) => a + p.items.length, 0), 1);

  // 7. Open existing file: wrong plan refused; permission denied refused (AC 6, 6b)
  const beforeOpenText = h.text;
  const wrongPlanHandle = makeMockHandle('other.json', JSON.stringify({
    schema: 'zazzles.scan.plan-phases/v1',
    application: planData.application,
    plan_sha256: '0'.repeat(64),
    phases: [{ phase: 1, items: [planData.items[0].id] }],
  }));
  env.win.showOpenFilePicker = async () => [wrongPlanHandle];
  await env.$('load').click();
  await flush();
  assert.ok(env.$('done').textContent.includes('Your phases did not change.'));
  assert.equal(h.text, beforeOpenText);

  const deniedHandle = makeMockHandle('readonly.json', savedValidJSON);
  deniedHandle.permission = 'denied';
  env.win.showOpenFilePicker = async () => [deniedHandle];
  await env.$('load').click();
  await flush();
  assert.ok(env.$('done').textContent.includes('NOT opened:'));
  assert.equal(h.text, beforeOpenText);

  // 8. Deleted file returns yellow bar + pulsing Initialize plan (AC 6, 6a)
  h.deleted = true;
  toggleItem(1);
  await flush();
  assert.equal(env.$('saving').className, 'unsaved');
  assert.equal(env.$('save').hidden, false);
  assert.equal(env.$('save').className, 'pulse');

  // 9. !canWrite download fallback turns green after download, yellow on next change (AC 6c)
  const dlStorage = new Map();
  const dlIDB = new Map();
  let downloadedName = '';
  globalThis.__onDownloadClick = (a) => { downloadedName = a.download; };
  const dlEnv = bootPage({ storageMap: dlStorage, idbMap: dlIDB, canWrite: false });
  await flush();
  assert.equal(dlEnv.$('save').textContent, 'Download phases JSON');
  const cb1 = dlEnv.root.querySelector('.box input[data-n="1"]');
  cb1.checked = true;
  cb1.onchange();
  await flush();
  assert.equal(dlEnv.$('saving').className, 'unsaved');
  await dlEnv.$('save').click();
  await flush();
  assert.equal(downloadedName, 'remediation-phases.json');
  assert.equal(dlEnv.$('saving').className, 'saved');
  assert.ok(!dlEnv.$('auto2').textContent.includes('NOT saved'));
  // Next change turns yellow again
  const cb2 = dlEnv.root.querySelector('.box input[data-n="2"]');
  cb2.checked = true;
  cb2.onchange();
  await flush();
  assert.equal(dlEnv.$('saving').className, 'unsaved');
  assert.equal(dlEnv.$('auto2').textContent, 'Your plan choices are NOT saved. See the yellow box above.');

  // Print the valid v1 phases JSON so Go test validates it with scanplan.DecodePhases + CheckPhases!
  process.stdout.write(savedValidJSON);
})();
