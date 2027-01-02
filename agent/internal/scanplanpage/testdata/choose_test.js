// Runs the embedded script of remediation-plan.html in a minimal DOM and browser
// API harness to verify saving, reload, conflicts, Undo, and download fallback.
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
    failReadErr: null,
    getFileMissing: false,
    writes: 0,
    async queryPermission() { return h.permission; },
    async requestPermission() { return h.permission; },
    async getFile() {
      if (h.failReadErr) throw h.failReadErr;
      if (h.getFileMissing) {
        const err = new Error('not found');
        err.name = 'NotFoundError';
        throw err;
      }
      return { text: async () => h.text, lastModified: h.lastModified };
    },
    async createWritable() {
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

const totalItemsInJSON = (s) => JSON.parse(s).phases.reduce((a, p) => a + p.items.length, 0);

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

  // 2. Pick items across 3 phases and toggle Show the plan <-> Back to the phases
  const toggleItem = (n) => {
    const cb = env.root.querySelector(`.box input[data-n="${n}"]`);
    assert.ok(cb, `checkbox for item ${n} should exist`);
    cb.checked = !cb.checked;
    cb.onchange();
  };
  toggleItem(1);
  toggleItem(2);
  const nextPhaseBtn = () => env.$('waves').children.at(-1);
  nextPhaseBtn().click();
  toggleItem(3);
  nextPhaseBtn().click();
  toggleItem(4);
  await flush();

  assert.equal(env.$('saving').className, 'unsaved');
  assert.equal(env.$('save').className, 'pulse');
  assert.equal(env.$('auto2').textContent, 'Your plan choices are NOT saved. See the yellow box above.');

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

  // 3. Failed first write (disk error and NotAllowedError) leaves yellow panel, footer, button, and IDB untouched
  const failingHandle = makeMockHandle('remediation-phases.json', '');
  failingHandle.failWriteErr = new Error('disk full');
  env.win.showSaveFilePicker = async () => failingHandle;
  await env.$('save').click();
  await flush();
  assert.equal(env.$('saving').className, 'unsaved');
  assert.equal(env.$('save').hidden, false);
  assert.equal(env.$('save').className, 'pulse');
  assert.equal(env.$('save').textContent, 'Initialize plan');
  assert.equal(env.$('save-foot').hidden, false);
  assert.equal(idbMap.size, 0, 'failed first write must not persist handle in IndexedDB');

  const deniedFirstHandle = makeMockHandle('remediation-phases.json', '');
  const notAllowed = new Error('denied');
  notAllowed.name = 'NotAllowedError';
  deniedFirstHandle.failWriteErr = notAllowed;
  env.win.showSaveFilePicker = async () => deniedFirstHandle;
  await env.$('save').click();
  await flush();
  assert.equal(env.$('saving').className, 'unsaved');
  assert.equal(env.$('save').hidden, false);
  assert.equal(env.$('save').textContent, 'Initialize plan');
  assert.equal(env.$('save').className, 'pulse');
  assert.equal(env.$('save-foot').hidden, false);
  assert.equal(env.$('other').hidden, true);
  assert.equal(idbMap.size, 0, 'NotAllowedError on first write must not persist handle');

  // Reload after failed first write still shows yellow panel, footer, and pulsing Initialize plan
  env = bootPage({ storageMap, idbMap, canWrite: true });
  await flush();
  assert.equal(env.$('saving').className, 'unsaved');
  assert.equal(env.$('save').textContent, 'Initialize plan');
  assert.equal(env.$('save').className, 'pulse');
  assert.equal(env.$('save-foot').hidden, false);

  // 4. First write success collapses to green auto-saving bar and writes valid v1 phases JSON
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

  // 5. Reload with granted permission and matching file attaches read-only without writing on open
  let writesBeforeReload = h.writes;
  env = bootPage({ storageMap, idbMap, canWrite: true });
  await flush();
  assert.equal(h.writes, writesBeforeReload, 'reload in sync must not write on open');
  assert.equal(env.$('saving').className, 'saved');

  // Reload with granted permission and unsaved localStorage edits must NOT write on open
  const planData = JSON.parse(env.$('scan-plan-data').textContent);
  const memKey = `zazzles.scan.plan-phases/v1 ${planData.application} ${planData.plan_sha256}`;
  const unsavedJSON = JSON.stringify({
    schema: 'zazzles.scan.plan-phases/v1',
    application: planData.application,
    plan_sha256: planData.plan_sha256,
    phases: [{ phase: 1, items: [planData.items[0].id, planData.items[1].id] }],
  }, null, 2) + '\n';
  storageMap.set(memKey, unsavedJSON);
  writesBeforeReload = h.writes;
  env = bootPage({ storageMap, idbMap, canWrite: true });
  await flush();
  assert.equal(h.writes, writesBeforeReload, 'reload with unsaved edits must never write on open');
  assert.ok(env.$('save').textContent.includes('Reconnect'));

  // Restore matching storage and verify reload with prompt permission + wake() declined keeps Change file working
  storageMap.set(memKey, savedValidJSON);
  h.permission = 'denied';
  env = bootPage({ storageMap, idbMap, canWrite: true });
  await flush();
  assert.ok(env.$('save').textContent.includes('Reconnect'));
  assert.equal(env.$('other').hidden, false, 'Change file stays visible when stored handle needs permission');
  await env.$('save').click();
  await flush();
  assert.ok(env.$('auto').textContent.includes('declined'));
  assert.equal(env.$('other').hidden, false, 'Change file stays possible after permission declined');

  // Switch via Change file to a fresh handle
  const h2 = makeMockHandle('remediation-phases.json', '');
  env.win.showSaveFilePicker = async () => h2;
  await env.$('other').click();
  await flush();
  assert.equal(env.$('saving').className, 'saved');
  assert.equal(totalItemsInJSON(h2.text), 4);

  // 6. Start from suggestion + Undo twice updates both page and file
  const beforeSuggestCount = totalItemsInJSON(h2.text);
  env.$('suggest').click();
  await flush();
  const afterSuggestCount = totalItemsInJSON(h2.text);
  assert.ok(afterSuggestCount > beforeSuggestCount, 'suggestion populates phases in file');
  assert.equal(env.$('undo').hidden, false);
  env.$('undo').click();
  await flush();
  assert.equal(totalItemsInJSON(h2.text), beforeSuggestCount, 'first Undo restores prior phases to file');
  env.$('undo').click();
  await flush();
  assert.equal(totalItemsInJSON(h2.text), afterSuggestCount, 'second Undo toggles back to suggestion in file');
  env.$('undo').click();
  await flush();
  assert.equal(totalItemsInJSON(h2.text), beforeSuggestCount);

  // 7. Open existing file + Undo twice updates both page and file
  const openedJSON = JSON.stringify({
    schema: 'zazzles.scan.plan-phases/v1',
    application: planData.application,
    plan_sha256: planData.plan_sha256,
    phases: [{ phase: 1, items: [planData.items[4].id, planData.items[5].id] }],
  }, null, 2) + '\n';
  const openHandle = makeMockHandle('opened-phases.json', openedJSON);
  env.win.showOpenFilePicker = async () => [openHandle];
  await env.$('load').click();
  await flush();
  assert.equal(totalItemsInJSON(openHandle.text), 2);
  assert.equal(env.$('undo').hidden, false);
  env.$('undo').click();
  await flush();
  assert.equal(totalItemsInJSON(openHandle.text), beforeSuggestCount, 'Undo after Open existing file restores prior phases into file');
  env.$('undo').click();
  await flush();
  assert.equal(totalItemsInJSON(openHandle.text), 2, 'second Undo after Open existing file toggles back into file');

  // 8. External newer file conflict pauses without overwriting, hides conflicting save controls, and resolves via "The file" + Undo twice
  const conflictJSON = JSON.stringify({
    schema: 'zazzles.scan.plan-phases/v1',
    application: planData.application,
    plan_sha256: planData.plan_sha256,
    phases: [{ phase: 1, items: [planData.items[6].id] }],
  }, null, 2) + '\n';
  openHandle.text = conflictJSON;
  const writesBeforeConflict = openHandle.writes;
  toggleItem(1);
  await flush();
  assert.equal(openHandle.writes, writesBeforeConflict, 'must not overwrite external newer file before choice');
  assert.equal(env.$('ask').hidden, false);
  assert.equal(env.$('save').hidden, true, 'save button hidden while conflict prompt is active');
  assert.equal(env.$('save-foot').hidden, true, 'save footer hidden while conflict prompt is active');
  assert.equal(env.$('other').hidden, true, 'change file button hidden while conflict prompt is active');

  await env.$('take').click();
  await flush();
  assert.equal(env.$('ask').hidden, true);
  assert.equal(totalItemsInJSON(openHandle.text), 1);
  assert.equal(JSON.parse(openHandle.text).phases[0].items[0], planData.items[6].id);
  env.$('undo').click();
  await flush();
  assert.equal(totalItemsInJSON(openHandle.text), 3);
  env.$('undo').click();
  await flush();
  assert.equal(totalItemsInJSON(openHandle.text), 1);

  // 9. Refused files: wrong plan, unknown item, duplicate item in two phases, and permission denied
  const beforeRefusalText = openHandle.text;
  const badCases = [
    {
      name: 'other.json',
      body: JSON.stringify({ schema: 'zazzles.scan.plan-phases/v1', application: planData.application, plan_sha256: '0'.repeat(64), phases: [{ phase: 1, items: [planData.items[0].id] }] }),
    },
    {
      name: 'unknown.json',
      body: JSON.stringify({ schema: 'zazzles.scan.plan-phases/v1', application: planData.application, plan_sha256: planData.plan_sha256, phases: [{ phase: 1, items: ['entry:.:DOES_NOT_EXIST'] }] }),
    },
    {
      name: 'dup.json',
      body: JSON.stringify({ schema: 'zazzles.scan.plan-phases/v1', application: planData.application, plan_sha256: planData.plan_sha256, phases: [{ phase: 1, items: [planData.items[0].id] }, { phase: 2, items: [planData.items[0].id] }] }),
    },
  ];
  for (const bc of badCases) {
    const bh = makeMockHandle(bc.name, bc.body);
    env.win.showOpenFilePicker = async () => [bh];
    await env.$('load').click();
    await flush();
    assert.ok(env.$('done').textContent.includes('Your phases did not change.'), `refused ${bc.name}`);
    assert.equal(bh.writes, 0, `refused ${bc.name} must not be written`);
    assert.equal(openHandle.text, beforeRefusalText, `refused ${bc.name} must keep current phases`);
  }

  const deniedHandle = makeMockHandle('readonly.json', savedValidJSON);
  deniedHandle.permission = 'denied';
  env.win.showOpenFilePicker = async () => [deniedHandle];
  await env.$('load').click();
  await flush();
  assert.ok(env.$('done').textContent.includes('NOT opened:'));
  assert.equal(openHandle.text, beforeRefusalText);

  // 10. Deleted file (getFile throws NotFoundError even when createWritable would succeed) resets to yellow panel + pulsing Initialize plan
  const writesBeforeDelete = openHandle.writes;
  openHandle.getFileMissing = true;
  toggleItem(1);
  await flush();
  assert.equal(openHandle.writes, writesBeforeDelete, 'deleted file must not be silently recreated');
  assert.equal(env.$('saving').className, 'unsaved');
  assert.equal(env.$('save').hidden, false);
  assert.equal(env.$('save').className, 'pulse');
  assert.equal(env.$('save-foot').hidden, false);

  // 10b. Reconnecting after reload when the previously saved file was deleted resets cleanly without recreating it
  const hDel = makeMockHandle('remediation-phases.json', '');
  env.win.showSaveFilePicker = async () => hDel;
  await env.$('save').click();
  await flush();
  assert.equal(env.$('saving').className, 'saved');
  const writesBeforeDelReconnect = hDel.writes;
  hDel.getFileMissing = true;
  hDel.permission = 'prompt';
  env = bootPage({ storageMap, idbMap, canWrite: true });
  await flush();
  assert.ok(env.$('save').textContent.includes('Reconnect'));
  hDel.permission = 'granted';
  await env.$('save').click();
  await flush();
  assert.equal(hDel.writes, writesBeforeDelReconnect, 'reconnecting to a deleted file must not recreate it');
  assert.equal(idbMap.size, 0, 'deleted handle must be cleared from IndexedDB');
  assert.equal(env.$('saving').className, 'unsaved');
  assert.equal(env.$('save').hidden, false);
  assert.equal(env.$('save').className, 'pulse');
  assert.equal(env.$('save').textContent, 'Initialize plan');
  assert.equal(env.$('save-foot').hidden, false);

  // 10c. Reconnect hitting a non-NotFoundError read failure surfaces an error note cleanly and keeps Reconnect / Change file usable
  const hReadErr = makeMockHandle('remediation-phases.json', '');
  env.win.showSaveFilePicker = async () => hReadErr;
  await env.$('save').click();
  await flush();
  assert.equal(env.$('saving').className, 'saved');
  hReadErr.permission = 'prompt';
  env = bootPage({ storageMap, idbMap, canWrite: true });
  await flush();
  const readErr = new Error('unreadable');
  readErr.name = 'NotReadableError';
  hReadErr.permission = 'granted';
  hReadErr.failReadErr = readErr;
  await env.$('save').click();
  await flush();
  assert.ok(env.$('auto').textContent.includes('Could not save to remediation-phases.json'));
  assert.ok(env.$('auto-sub').textContent.includes('NotReadableError'));
  assert.equal(env.$('save').hidden, false);
  assert.equal(env.$('other').hidden, false);
  hReadErr.failReadErr = null;
  await env.$('save').click();
  await flush();
  assert.equal(env.$('saving').className, 'saved');

  // 11. Download-only fallback when direct file writing is unavailable
  const dlStorage = new Map();
  const dlIDB = new Map();
  let downloadedName = '';
  globalThis.__onDownloadClick = (a) => { downloadedName = a.download; };
  const dlEnv = bootPage({ storageMap: dlStorage, idbMap: dlIDB, canWrite: false });
  await flush();
  assert.equal(dlEnv.$('save').textContent, 'Download phases JSON');
  assert.ok(dlEnv.$('auto-sub').textContent.includes('Download phases JSON'));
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
  const cb2 = dlEnv.root.querySelector('.box input[data-n="2"]');
  cb2.checked = true;
  cb2.onchange();
  await flush();
  assert.equal(dlEnv.$('saving').className, 'unsaved');
  assert.equal(dlEnv.$('auto2').textContent, 'Your plan choices are NOT saved. See the yellow box above.');

  // Print the valid v1 phases JSON so Go validates it with DecodePhases + CheckPhases
  process.stdout.write(savedValidJSON);
})();
