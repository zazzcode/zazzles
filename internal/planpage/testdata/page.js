// Runs the one script of a drawn page on a small document, which it makes from the page itself, and prints what a reader
// then sees. The pages close every element in order, so a small parser is enough. TestListScript gives it the pages.
const fs = require('node:fs');
const names = { '&lt;': '<', '&gt;': '>', '&amp;': '&', '&#34;': '"', '&#39;': "'", '&#43;': '+' };
const plain = (text) => text.replace(/&(?:lt|gt|amp|#34|#39|#43);/g, (mark) => names[mark]);
const alone = ['meta', 'link', 'input', 'br', 'rect'];

class Text { constructor(text) { this.text = text; } get textContent() { return this.text; } cloneNode() { return new Text(this.text); } }
class Element {
  constructor(tag, attributes = {}) { this.tag = tag; this.attributes = attributes; this.children = []; }
  get id() { return this.attributes.id ?? ''; }
  set href(value) { this.attributes.href = value; }
  set className(value) { this.attributes.class = value; }
  get dataset() { return Object.fromEntries(Object.entries(this.attributes).filter(([name]) => name.startsWith('data-')).map(([name, value]) => [name.slice(5), value])); }
  get content() { return this; }
  get textContent() { return this.children.map((child) => child.textContent).join(''); }
  set textContent(value) { this.children = [new Text(String(value))]; }
  place(at, nodes) { nodes = nodes.map((node) => typeof node === 'string' ? new Text(node) : node); for (const node of nodes) node.parent = this; this.children.splice(at, 0, ...nodes); }
  append(...nodes) { this.place(this.children.length, nodes); }
  prepend(...nodes) { this.place(0, nodes); }
  before(...nodes) { this.parent.place(this.parent.children.indexOf(this), nodes); }
  remove() { this.parent.children.splice(this.parent.children.indexOf(this), 1); }
  replaceWith(node) { this.before(node); this.remove(); }
  cloneNode() { const copy = new Element(this.tag, { ...this.attributes }); copy.append(...this.children.map((child) => child.cloneNode())); return copy; }
  matches(selector) {
    const parts = /^([a-z]*)((?:\.[a-z-]+)*)(?:\[([a-z-]+)(?:="([^"]*)")?\])?$/.exec(selector);
    if (!parts) throw new Error('selector ' + selector);
    const [, tag, classes, name, value] = parts, own = (this.attributes.class ?? '').split(' ');
    return (!tag || tag === this.tag) && classes.split('.').filter(Boolean).every((c) => own.includes(c)) && (!name || name in this.attributes && (value === undefined || value === this.attributes[name]));
  }
  // A page does not find what stands in a template, and the template itself does.
  all() { return this.children.flatMap((child) => child instanceof Element ? [child, ...(child.tag === 'template' ? [] : child.all())] : []); }
  querySelectorAll(selector) { return this.all().filter((element) => element.matches(selector)); }
  querySelector(selector) { return this.querySelectorAll(selector)[0] ?? null; }
}

const root = new Element('#root'), open = [root], code = [];
for (const [, raw, closing, tag, rest, text] of fs.readFileSync(process.argv[2], 'utf8').matchAll(/<(script|style)\b[^>]*>[^]*?<\/\1>|<(\/?)([a-z0-9]+)([^>]*)>|([^<]+)/gi)
  .map((m) => m[1] ? [m, m[0]] : [m, null, m[2], m[3], m[4], m[5]])) {
  const top = open.at(-1);
  if (raw) {
    const [, tag, attributes, body] = /^<([a-z]+)([^>]*)>([^]*)<\/[a-z]+>$/i.exec(raw), element = new Element(tag, Object.fromEntries([...attributes.matchAll(/([a-z-]+)="([^"]*)"/g)].map((a) => [a[1], a[2]])));
    element.append(body);
    top.append(element);
    if (tag === 'script' && !attributes) code.push(body);
  } else if (text !== undefined) top.append(plain(text));
  else if (closing) { if (tag === top.tag) open.pop(); } // as a browser, it passes over an end that nothing began
  else if (tag) {
    const element = new Element(tag, Object.fromEntries([...rest.matchAll(/([a-z-]+)="([^"]*)"/g)].map((a) => [a[1], plain(a[2])])));
    top.append(element);
    if (!alone.includes(tag) && !rest.endsWith('/')) open.push(element);
  }
}
globalThis.document = {
  getElementById: (id) => root.all().find((element) => element.id === id) ?? null,
  querySelector: (selector) => root.querySelector(selector),
  querySelectorAll: (selector) => root.querySelectorAll(selector),
  createElement: (tag) => new Element(tag),
};
if (code.length !== 1) throw new Error(code.length + ' scripts');
new Function(code[0])();

const read = (element) => element ? element.textContent.replace(/\s+/g, ' ').trim() : '';
const main = document.querySelector('main');
console.log(JSON.stringify({
  alarm: main.children[0].attributes?.role === 'alert' ? read(main.children[0]) : '',
  now: read(document.getElementById('plan-now')),
  behind: read(document.getElementById('agent-is-behind')) !== '',
  needs: read(document.getElementById('needs-script')) !== '',
  boxes: root.querySelectorAll('.request').map((box) => ({
    id: box.querySelector('.order').id,
    head: read(box.children[0]),
    last: read(box.children.at(-1)),
    link: box.children[0].querySelector('a')?.attributes.href ?? '',
    tags: box.children[0].querySelectorAll('.tag').map((tag) => tag.attributes.class).join(),
    elements: box.all().map((element) => element.tag).join(),
  })),
}));
