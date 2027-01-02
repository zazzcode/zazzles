// Verifies work-in-progress rendering, merged-fix phase locks, moving an open-spec
// item with its pull request and "Begun in phase 1." label, top summary persistence
// in Plan view, Review-only cards in Plan view, and later-fix placement rules.
const fs = require('node:fs');
const assert = require('node:assert/strict');
const { bootPage } = require('./dom_harness.js');

const htmlPath = process.argv[2];
const html = fs.readFileSync(htmlPath, 'utf8');
const { root, $ } = bootPage(html, { canWrite: false });

// 1. Merged-fix items (items 1 and 2) have NO checkbox and explain why they stay in Phase 1
assert.equal(root.querySelector('.box input[data-n="1"]'), null, 'merged item 1 must not have a checkbox');
assert.equal(root.querySelector('.box input[data-n="2"]'), null, 'merged item 2 must not have a checkbox');
const listText = $('list').textContent;
assert.ok(listText.includes('Fixed and merged — stays in phase 1.'), 'locked item explains why it stays');
assert.ok(listText.includes('Merged, not scanned again'), 'item 2 displays Merged, not scanned again');

// 2. Empty this phase and Start from suggestion keep locked merged items in Phase 1
$('clear').click();
assert.ok($('text').value.includes('Phase 1: 1, 2'), 'Empty this phase keeps merged items locked in Phase 1');
$('suggest').click();
assert.ok($('text').value.includes('Phase 1: 1, 2'), 'Start from suggestion keeps merged items locked in Phase 1');

// Reboot cleanly so phases match the saved fixture (Phase 1: items 1,2,4; Phase 2: items 5,6,reviewOnly)
const env2 = bootPage(html, { canWrite: false });
const root2 = env2.root;
const $2 = env2.$;

// 3. Open-spec item 4 (PR #105): unchecking shows "Begun in phase 1." immediately; moving to Phase 2 keeps PR + answers + "Begun in phase 1."
const cb4 = root2.querySelector('.box input[data-n="4"]');
assert.ok(cb4, 'open-spec item 4 must still have a checkbox');
cb4.checked = false;
cb4.onchange();
assert.ok($2('list').textContent.includes('Begun in phase 1.'), 'unplaced begun item shows Begun in phase 1.');

$2('waves').children[1].click();
const cb4InPhase2 = root2.querySelector('.box input[data-n="4"]');
assert.ok(cb4InPhase2, 'item 4 available to place in Phase 2');
cb4InPhase2.checked = true;
cb4InPhase2.onchange();
const updatedList = $2('list').textContent;
assert.ok(updatedList.includes('Begun in phase 1.'), 'moved open-spec item shows Begun in phase 1.');
assert.ok(updatedList.includes('PR #105'), 'moved open-spec item keeps its pull request');
assert.ok(updatedList.includes('May redirect leave this origin?'), 'moved open-spec item keeps its open decision');

// 4. Plan view keeps top summary visible (#to-look-at, #open-decisions, per-part progress)
$2('make').click();
assert.equal($2('summary').hidden, false, 'shared summary remains visible in Plan view');
assert.equal($2('to-look-at').hidden, false, 'To look at remains visible in Plan view');
assert.equal($2('open-decisions').hidden, false, 'Open decisions remains visible in Plan view');
assert.ok($2('summary').textContent.includes('Shared code'), 'per-part progress stays visible in Plan view');

const drawn = $2('drawn').textContent;
assert.ok(drawn.includes('Begun in phase 1.'), 'Plan view shows Begun in phase 1. on moved begun item');
assert.ok(drawn.includes('PR #101'), 'Plan view shows spec PR #101');
assert.ok(drawn.includes('PR #102'), 'Plan view shows fix PR #102');
assert.ok(drawn.includes('PR #105'), 'Plan view shows open spec PR #105');
assert.ok(drawn.includes('Decision required'), 'Plan view shows open decision amber box');
assert.ok(drawn.includes('Use scrypt everywhere.'), 'Plan view shows answered decision');
assert.ok(drawn.includes('Merged, not scanned again'), 'Plan view shows Merged, not scanned again');

// 5. No duplicate state badges on Plan view cards
const cards = $2('drawn').querySelectorAll('.request');
assert.ok(cards.length > 0, 'Plan view renders cards');
for (const c of cards) {
  const mergedCount = (c.textContent.match(/Merged, not scanned again/g) || []).length;
  assert.ok(mergedCount <= 1, 'card must not render duplicate state badges');
}

// 6. Later fix placement:
// - Phase 1 item 1's fix-2 (PR #109) belongs in Phase 2 (not duplicated into Still to release)
// - Last-phase (Phase 2) item 6's fix-2 (PR #119) creates NO phantom Phase 3 and appears ONLY in Still to release
assert.ok(!drawn.includes('Phase 3 · 0 items'), 'last-phase later fix must not create a phantom empty phase');
const stillEl = $2('still-to-release');
assert.ok(stillEl, 'Still to release section exists for last-phase later fix');
assert.ok(stillEl.textContent.includes('PR #119'), 'last-phase later fix PR #119 is in Still to release');
assert.ok(!stillEl.textContent.includes('PR #109'), 'Phase 1 later fix PR #109 appears in Phase 2, not duplicated in Still to release');
assert.ok(drawn.includes('PR #109'), 'Phase 1 later fix PR #109 appears inside Phase 2');
const pr109Pos = drawn.indexOf('PR #109');
const afterPhase2Pos = drawn.indexOf('After Phase 2');
assert.ok(pr109Pos > 0 && afterPhase2Pos > pr109Pos, 'Phase 2 later fix PR #109 must appear before After Phase 2 scan again dot');

// Verify strictly sequential unique step numbers inside Phase 2
const phase2Text = drawn.slice(drawn.indexOf('Phase 2 ·'), afterPhase2Pos);
const stepNums = [...phase2Text.matchAll(/Step (\d+)/g)].map((m) => Number(m[1]));
assert.ok(stepNums.length >= 3, 'Phase 2 renders multiple steps');
for (let k = 0; k < stepNums.length; k++) {
  assert.equal(stepNums[k], k + 1, `Phase 2 step numbers must be sequential without collision, got ${stepNums}`);
}

// 7. Review-only item (p === 4) with work progress renders its card in Plan view
assert.ok(drawn.includes('PR #121'), 'Review-only item with work renders its spec PR #121 in Plan view');
