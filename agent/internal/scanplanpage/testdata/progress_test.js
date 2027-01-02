// Verifies work-in-progress rendering, merged-fix phase locks, moving an open-spec
// item with its pull request and "Begun in phase 1" label, and Plan view progress.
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
  setAttribute(k, v) { this.attributes[k] = String(v); if (k === 'hidden') this.hidden = true; }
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
  click() { if (typeof this.onclick === 'function') return this.onclick(); }
  all() {
    const out = [];
    for (const c of this.children) if (c instanceof Elem) out.push(c, ...c.all());
    return out;
  }
  matches(sel) {
    if (sel.includes(' ')) {
      const parts = sel.trim().split(/\s+/);
      if (!this.matches(parts[parts.length - 1])) return false;
      let cur = this.parent;
      let idx = parts.length - 2;
      while (cur && idx >= 0) { if (cur.matches && cur.matches(parts[idx])) idx--; cur = cur.parent; }
      return idx < 0;
    }
    const m = /^([a-z0-9]*)?(?:#([a-z0-9_-]+))?((?:\.[a-z0-9_-]+)*)(?:\[([a-z0-9_-]+)(?:="([^"]*)")?\])?$/i.exec(sel);
    if (!m) throw new Error('Unsupported selector: ' + sel);
    const [, tag, id, classes, attr, val] = m;
    if (tag && this.tag !== tag.toLowerCase()) return false;
    if (id && this.id !== id) return false;
    const own = (this.className || '').split(/\s+/).filter(Boolean);
    for (const cls of classes.split('.').filter(Boolean)) if (!own.includes(cls)) return false;
    if (attr) {
      const actual = attr.startsWith('data-') ? (this.dataset[attr.slice(5)] ?? this.attributes[attr]) : (attr === 'type' ? this.type : this.attributes[attr]);
      if (actual === undefined) return false;
      if (val !== undefined && String(actual) !== val) return false;
    }
    return true;
  }
  querySelectorAll(sel) { return this.all().filter((e) => e.matches(sel)); }
  querySelector(sel) { return this.querySelectorAll(sel)[0] ?? null; }
}

const root = new Elem('root');
const stack = [root];
const scripts = [];
const re = /<(script|style)\b([^>]*)>([\s\S]*?)<\/\1>|<(\/?)([a-z0-9]+)([^>]*)>|([^<]+)/gi;
let m;
while ((m = re.exec(html))) {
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
assert.equal(scripts.length, 1);

const storage = new Map();
const win = {
  document: {
    getElementById: (id) => root.all().find((e) => e.id === id) ?? null,
    querySelector: (sel) => root.querySelector(sel),
    querySelectorAll: (sel) => root.querySelectorAll(sel),
    createElement: (tag) => new Elem(tag),
    execCommand: () => true,
  },
  localStorage: {
    getItem: (k) => (storage.has(k) ? storage.get(k) : null),
    setItem: (k, v) => storage.set(k, String(v)),
  },
  indexedDB: { open: () => ({}) },
  navigator: { platform: 'MacIntel', clipboard: { writeText: async () => {} } },
  location: { protocol: 'http:', pathname: '/remediation-plan.html' },
  URL: { createObjectURL: () => '', revokeObjectURL: () => {} },
  Blob: class { constructor(p) { this.text = p.join(''); } },
  scrollTo: () => {},
  getSelection: () => ({ selectAllChildren() {} }),
  addEventListener: () => {},
  setTimeout,
};
win.window = win;
new Function('ctx', `with (ctx) { ${scripts[0]} }`)(win);

const $ = win.document.getElementById;

// 1. Merged-fix items (items 1 and 2) have NO checkbox and explain why they stay in Phase 1
assert.equal(root.querySelector('.box input[data-n="1"]'), null, 'merged item 1 must not have a checkbox');
assert.equal(root.querySelector('.box input[data-n="2"]'), null, 'merged item 2 must not have a checkbox');
const listText = $('list').textContent;
assert.ok(listText.includes('Fixed and merged — stays in phase 1.'), 'locked item explains why it stays');
assert.ok(listText.includes('Merged, not scanned again'), 'item 2 displays Merged, not scanned again');

// 2. Empty this phase & Start from suggestion cannot remove locked merged items from Phase 1
$('clear').click();
assert.ok($('text').value.includes('Phase 1: 1, 2'), 'Empty this phase keeps merged items locked in Phase 1');

// 3. Item 4 (index 3, open spec PR #105) CAN be moved from Phase 1 to Phase 2 and keeps its PR + shows "Begun in phase 1."
const cb4 = root.querySelector('.box input[data-n="4"]');
assert.ok(cb4, 'open-spec item 4 must still have a checkbox');
// Switch to Phase 2 (wave button index 1) and add item 4 after unchecking in Phase 1
cb4.checked = false;
cb4.onchange();
$('waves').children[1].click();
const cb4InPhase2 = root.querySelector('.box input[data-n="4"]');
assert.ok(cb4InPhase2, 'item 4 available to place in Phase 2');
cb4InPhase2.checked = true;
cb4InPhase2.onchange();
const updatedList = $('list').textContent;
assert.ok(updatedList.includes('Begun in phase 1.'), 'moved open-spec item shows Begun in phase 1.');
assert.ok(updatedList.includes('PR #105'), 'moved open-spec item keeps its pull request');
assert.ok(updatedList.includes('May redirect leave this origin?'), 'moved open-spec item keeps its open decision');

// 4. Plan view shows PR links, states, answers, decisions, later fix in Phase 2 and "Still to release"
$('make').click();
const drawn = $('drawn').textContent;
assert.ok(drawn.includes('PR #101'), 'Plan view shows spec PR #101');
assert.ok(drawn.includes('PR #102'), 'Plan view shows fix PR #102');
assert.ok(drawn.includes('PR #105'), 'Plan view shows open spec PR #105');
assert.ok(drawn.includes('PR #109'), 'Plan view shows later fix PR #109');
assert.ok(drawn.includes('Still to release'), 'Plan view shows Still to release for unmerged later fix');
assert.ok(drawn.includes('Decision required'), 'Plan view shows open decision amber box');
assert.ok(drawn.includes('Use scrypt everywhere.'), 'Plan view shows answered decision');
assert.ok(drawn.includes('Merged, not scanned again'), 'Plan view shows Merged, not scanned again');
