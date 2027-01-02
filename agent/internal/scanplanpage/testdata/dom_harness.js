// Shared minimal DOM, HTML parser, and IndexedDB mock for offline scanplanpage JS tests.
const assert = require('node:assert/strict');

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
      if (c instanceof Elem) out.push(c, ...c.all());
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

function bootPage(html, { storageMap = new Map(), idbMap = new Map(), canWrite = true, protocol = 'http:', pathname = '/remediation-plan.html', clipboardOut = [] } = {}) {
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

module.exports = { Elem, TextNode, parseDoc, makeMockIDB, bootPage };
