// Runs the embedded script of remediation-plan.html in a minimal DOM and browser
// API harness to verify saving, reload, conflicts, Undo, and download fallback.
const fs = require('node:fs');
const assert = require('node:assert/strict');
const { bootPage: bootHarness } = require('./dom_harness.js');

const htmlPath = process.argv[2];
const html = fs.readFileSync(htmlPath, 'utf8');

function flush() {
  return new Promise((resolve) => setTimeout(resolve, 15));
}

function bootPage(opts) {
  return bootHarness(html, opts);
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
