// Runs each program on all its ways, up to nine decisions, and notes whether the value arrives at the page. See README.md.
const fs = require('fs');
const DECISIONS = 9, RUNS = 3000, STEPS = 100;
let tape, position, steps, given, arrives, gave, shown;
const r = () => { if (++steps > STEPS) throw 'endless'; return true; }; // each round of an endless loop
const decide = () => {
  r();
  if (position < tape.length) return tape[position++];
  if (position < DECISIONS) { tape.push(0); position++; }
  return 0;
};
const b = () => !!decide();
const x = () => { if (decide()) throw 'x'; };
const n = () => decide() ? (decide() ? [1, 2] : [1]) : [];
const s = () => decide() ? (decide() ? 3 : 2) : 1;
const v = {
  put() { given = gave = true; if (decide()) throw 'put'; return b(); },
  show() { shown = true; if (given) arrives = true; return b(); },
};
const name = process.argv[2];
const out = JSON.parse(fs.readFileSync(name + '.json')).map((program) => {
  let run;
  try { run = new Function('v', 'a', 'b', 'x', 'n', 's', 'r', program); } catch (e) { return 'broken'; }
  arrives = gave = shown = false;
  tape = [];
  for (let count = 0; count < RUNS && !arrives; count++) {
    position = steps = 0;
    given = false;
    try { run(v, 1, b, x, n, s, r); } catch (e) { /* an error ends the program */ }
    while (tape.length && tape[tape.length - 1]) tape.pop();
    if (!tape.length) break;
    tape[tape.length - 1] = 1;
  }
  return arrives ? 'arrives' : gave && shown ? 'does not arrive' : 'a line never runs';
});
fs.writeFileSync(name + '.run', JSON.stringify(out));
