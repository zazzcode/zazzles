import assert from 'node:assert/strict'
import { spawn, spawnSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { createRequire } from 'node:module'
import { cpSync, lstatSync, mkdirSync, openSync, readFileSync, readdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

const root = '/opt/fixture'
const verifyApplied = process.argv[2] === '--verify-applied'
const dispatch = process.argv[2] === '--materialize'
const run = dispatch ? '/trial/.tmp' : '/trial/evidence'
const parent = verifyApplied || dispatch ? process.argv[3] : process.env.ZAZZLES_NATIVE_FIXTURE_PARENT || '8'.repeat(40)
assert.match(parent, /^[0-9a-f]{40}$/)
const sha = data => createHash('sha256').update(data).digest('hex')
const json = path => JSON.parse(readFileSync(path))
const save = (path, data) => writeFileSync(path, JSON.stringify(data, null, 2) + '\n')
const corpusPath = join(root, 'registry/corpus.json')
const corpusSHA = sha(readFileSync(corpusPath))

function command(argv, cwd, accepted = [0], maxBuffer = 1 << 20) {
  const [file, ...args] = argv
  const result = spawnSync(file, args, { cwd, timeout: 30000, maxBuffer })
  if (result.error || !accepted.includes(result.status)) {
    throw new Error(`${argv.join(' ')}: ${result.error || result.status}\n${result.stderr}`)
  }
  return { stdout: result.stdout, stderr: result.stderr, exit: result.status }
}

function nativeAudit(cwd, scope, serviceLog, maxBuffer) {
  const result = command(['npm', 'audit', '--json', ...scope], cwd, [0, 1], maxBuffer)
  const report = JSON.parse(result.stdout)
  assert.ok(report.auditReportVersion === 2 && report.vulnerabilities, JSON.stringify(report))
  const calls = readFileSync(serviceLog, 'utf8').trim().split('\n').map(line => JSON.parse(line))
  const call = calls.filter(entry => entry.path === '/-/npm/v1/security/advisories/bulk').at(-1)
  assert.equal(call.status, 200)
  return { request_sha256: call.request_sha256, response_sha256: sha(result.stdout), fixture_sha256: corpusSHA }
}

function capture(name, cwd, ctx, receipts, scope, version = '12.2.0', maxBuffer) {
  const bundle = join(run, name)
  command(['audit', 'run', '--offline', '--no-cache', '--no-input', '--usage-scan', 'off',
    '--target', cwd, '--out', bundle, '--comparison-context', ctx], cwd, [0], maxBuffer)
  const evidence = json(join(bundle, 'raw/comparison-context.json'))
  assert.equal(evidence.observed.feed_fixture_sha256, corpusSHA)
  const projects = evidence.observed.projects
  assert.equal(projects.length, 1)
  const [project] = projects
  assert.equal(project.tool_version, version)
  assert.deepEqual(project.passes.map(item => item.scope), ['all', 'prod'])
  assert.deepEqual(project.passes.map(item => item.response_sha256),
    receipts.slice(scope, scope + 2).map(item => item.response_sha256))
  assert.ok(project.passes.every(item => item.reason === ''))
  return bundle
}

function observePNPM(name, cwd, serviceLog) {
  const offset = readFileSync(serviceLog).length
  const bundle = join(run, name)
  command(['audit', 'run', '--offline', '--no-cache', '--no-input', '--usage-scan', 'off',
    '--target', cwd, '--out', bundle], cwd)
  const projects = json(join(bundle, 'raw/run.json')).projects
  assert.equal(projects.length, 1)
  const passes = projects[0].passes
  assert.deepEqual(passes.map(pass => pass.scope), ['all', 'prod'])
  assert.ok(passes.every(pass => !pass.reason))
  const calls = readFileSync(serviceLog).subarray(offset).toString().trim().split('\n')
    .map(line => JSON.parse(line)).filter(call => call.path === '/-/npm/v1/security/advisories/bulk')
  assert.equal(calls.length, passes.length)
  return passes.map((pass, index) => {
    assert.equal(calls[index].status, 200)
    return { request_sha256: calls[index].request_sha256,
      response_sha256: sha(readFileSync(join(bundle, pass.input.path))), fixture_sha256: corpusSHA }
  })
}

function setup(side, baseline) {
  cpSync(baseline, side, { recursive: true })
  mkdirSync(join(side, '.git'))
  writeFileSync(join(side, '.git/HEAD'), parent + '\n')
}

async function qualifyNPM(version, route, serviceLog) {
  const name = `npm-v${version}-${route}`
  const baseline = join(root, `npm-v${version}`)
  const before = join(run, `${name}-input-before`)
  const after = join(run, `${name}-input-after`)
  setup(before, baseline)
  setup(after, baseline)
  const beforeReceipts = ['--include=dev', '--omit=dev'].map(
    scope => nativeAudit(before, [scope], serviceLog))
  const materialize = route === 'bulk'
    ? ['npm', 'audit', 'fix', '--package-lock-only', '--ignore-scripts', '--json']
    : ['npm', 'update', 'nc-fixture-alpha', '--package-lock-only', '--ignore-scripts']
  let preview
  if (route === 'bulk') {
    const observation = join(run, `${name}-preview`)
    setup(observation, baseline)
    const argv = ['npm', 'audit', 'fix', '--dry-run', '--json', '--package-lock-only', '--ignore-scripts']
    const observed = command(argv, observation, [0, 1])
    assert.equal(JSON.parse(observed.stdout).audit.auditReportVersion, 2)
    assert.deepEqual(readdirSync(observation).sort(), readdirSync(before).sort())
    for (const file of ['package-lock.json', 'package.json', '.npmrc']) {
      assert.deepEqual(readFileSync(join(before, file)), readFileSync(join(observation, file)))
    }
    preview = { argv, exit: observed.exit, stdout_sha256: sha(observed.stdout) }
  }
  const invocation = command(materialize, after, [0, 1])
  if (route === 'bulk') {
    const report = JSON.parse(invocation.stdout).audit
    assert.equal(report.auditReportVersion, 2)
    assert.ok(report.vulnerabilities)
  }
  assert.deepEqual(readdirSync(after).sort(), readdirSync(before).sort())
  for (const file of ['package.json', '.npmrc']) {
    assert.deepEqual(readFileSync(join(before, file)), readFileSync(join(after, file)))
  }
  const got = json(join(after, 'package-lock.json'))
  assert.equal(got.lockfileVersion, version)
  assert.equal(got.packages['node_modules/nc-fixture-alpha'].version, '1.0.1')
  const initial = json(join(before, 'package-lock.json'))
  assert.deepEqual(got.packages['node_modules/nc-fixture-hold'], initial.packages['node_modules/nc-fixture-hold'])
  assert.deepEqual(Object.keys(got.packages).sort(), Object.keys(initial.packages).sort())
  assert.deepEqual(got.packages[''], initial.packages[''])

  const receipts = [...beforeReceipts, ...['--include=dev', '--omit=dev'].map(
    scope => nativeAudit(after, [scope], serviceLog))]
  const declaration = join(run, `${name}-declaration.json`)
  save(declaration, {
    schema: 'zazzles.audit.comparison-context/v1', kind: 'declaration',
    lineage: name, baseline_revision: parent, project_roots: ['.'],
    resolver: { executable: 'npm', version: '12.2.0' },
    runtime: [{ platform: 'linux-arm64', runtime: 'node 24.21.0' }],
    evidence_origin: { class: 'frozen_fixture', feed_fixture: 'native-node-fixture',
      feed_fixture_file: corpusPath, feed_fixture_sha256: corpusSHA, receipts },
  })
  const beforeBundle = capture(`${name}-before`, before, declaration, receipts, 0)
  const afterBundle = capture(`${name}-after`, after, declaration, receipts, 2)
  const compare = command(['audit', 'compare', '--before', beforeBundle, '--after', afterBundle, '--format', 'jsonl'], after)
  const [summary, ...rows] = compare.stdout.toString().trim().split('\n').map(line => JSON.parse(line))
  assert.equal(summary.binding.status, 'bound')
  const alpha = rows.filter(row => row.kind === 'advisory' && row.subject === 'nc-fixture-alpha')
  assert.equal(alpha.length, 1)
  assert.equal(alpha[0].precision, 'copy')
  assert.equal(alpha[0].outcome, 'cleared')
  assert.ok(alpha[0].match_basis.endsWith('+frozen_source'))
  const held = rows.filter(row => row.kind === 'advisory' && row.subject === 'nc-fixture-hold')
  assert.equal(held.length, 1)
  assert.equal(held[0].outcome, 'remaining')
  assert.equal(summary.counts.advisory_transitions.whole.new, 0)
  assert.equal(summary.counts.advisory_transitions.whole.inconclusive, 0)
  writeFileSync(join(run, `${name}-comparison.jsonl`), compare.stdout)
  save(join(run, `${name}-receipt.json`), {
    recipe: materialize, exit: invocation.exit, preview, corpus_sha256: corpusSHA, comparison_id: summary.comparison_id,
    before: sha(readFileSync(join(before, 'package-lock.json'))),
    after: sha(readFileSync(join(after, 'package-lock.json'))),
    cleared_row: alpha[0].id, residual_row: held[0].id,
  })
}


function qualifyPNPM(serviceLog, peerFixture = false) {
  const name = peerFixture ? 'pnpm-workspace-peer-target' : 'pnpm-workspace-target'
  const before = join(run, `${name}-input-before`)
  const after = join(run, `${name}-input-after`)
  const member = 'packages/app'
  mkdirSync(join(before, member), { recursive: true })
  save(join(before, 'package.json'), { name: 'native-pnpm-fixture', private: true })
  const workspace = [
    'packages:', '  - packages/*', 'registry: http://127.0.0.1:18765/',
    'minimumReleaseAge: 60', 'minimumReleaseAgeExclude:', '  - nc-fixture-hold@1.0.0', '',
  ].join('\n')
  writeFileSync(join(before, 'pnpm-workspace.yaml'), workspace)
  const policy = 'registry=http://127.0.0.1:18765/\nfetch-retries=0\n'
  writeFileSync(join(before, '.npmrc'), policy)
  const manifest = {
    name: 'native-pnpm-app', version: '1.0.0',
    dependencies: { 'nc-fixture-alpha': '1.0.0' },
    devDependencies: { 'nc-fixture-hold': '1.0.0' },
  }
  if (peerFixture) manifest.dependencies['nc-fixture-peer'] = '1.0.0'
  save(join(before, member, 'package.json'), manifest)
  command(['pnpm', 'install', '--lockfile-only', '--ignore-scripts'], before)
  // Establish an old in-range resolution. Generation above used the exact
  // old release only to create a real lockfile before sealing the range.
  manifest.dependencies['nc-fixture-alpha'] = '^1.0.0'
  save(join(before, member, 'package.json'), manifest)
  const projectLock = readFileSync(join(before, 'pnpm-lock.yaml'), 'utf8')
    .replace(/(nc-fixture-alpha:\n\s+specifier: )1\.0\.0/, '$1^1.0.0')
  assert.ok(projectLock.includes('specifier: ^1.0.0'))
  // Seal the exact already-provisioned manager in pnpm's boot document.
  // A manager declaration with an empty boot graph tries to resolve its
  // package from the external registry, and the OCI policy refuses it.
  const boot = [
    '---', "lockfileVersion: '9.0'", 'importers:', '  .:', '    configDependencies: {}',
    '    packageManagerDependencies:', '      pnpm:', '        specifier: 12.23.0',
    '        version: 12.23.0', 'packages:', '  pnpm@12.23.0:',
    '    resolution: {integrity: sha512-AtqU/68TP0YHQyKv5VL5DUC19xriWa77zNrMUIWx1hfpjWXgEx9XSLm2dEWXjuUFXX1ZpHPx7vDVBIVP781ZdQ==}',
    "    engines: {node: '>=18'}", 'snapshots:', '  pnpm@12.23.0: {}', '',
  ].join('\n')
  const baseline = boot + '---\n' + projectLock
  save(join(before, 'package.json'), { name: 'native-pnpm-fixture', private: true, packageManager: 'pnpm@12.23.0' })
  writeFileSync(join(before, 'pnpm-lock.yaml'), baseline)
  // Bootstrapping the lock can create package-local scratch. Copy only the
  // sealed project controls into each tested input root.
  const files = ['package.json', 'pnpm-workspace.yaml', '.npmrc', join(member, 'package.json'), 'pnpm-lock.yaml']
  mkdirSync(join(after, member), { recursive: true })
  for (const file of files) cpSync(join(before, file), join(after, file))
  for (const side of [before, after]) {
    mkdirSync(join(side, '.git'))
    writeFileSync(join(side, '.git/HEAD'), parent + '\n')
  }
  const argv = ['pnpm', 'update', 'nc-fixture-alpha', '--lockfile-only', '--ignore-scripts', '--no-save']
  const listTrialPaths = () => readdirSync(after, { recursive: true }).sort()
  const sealedPaths = listTrialPaths()
  command(argv, join(after, member))
  assert.deepEqual(listTrialPaths(), sealedPaths)
  const replacement = readFileSync(join(after, 'pnpm-lock.yaml'), 'utf8')
  assert.notEqual(replacement, baseline)
  assert.ok(replacement.startsWith(boot), 'pnpm rewrote the sealed boot graph')
  if (peerFixture) {
    assert.match(baseline, /nc-fixture-peer@1\.0\.0\(nc-fixture-alpha@1\.0\.0\)/)
    assert.match(replacement, /nc-fixture-peer@1\.0\.0\(nc-fixture-alpha@1\.0\.1\)/)
  }
  assert.match(replacement, /nc-fixture-alpha:\n\s+specifier: \^1\.0\.0\n\s+version: 1\.0\.1/)
  assert.match(replacement, /nc-fixture-hold:\n\s+specifier: 1\.0\.0\n\s+version: 1\.0\.0/)
  for (const file of files.filter(path => path !== 'pnpm-lock.yaml')) {
    assert.deepEqual(readFileSync(join(before, file)), readFileSync(join(after, file)))
  }
  const receipts = [...observePNPM(`${name}-before-observe`, before, serviceLog),
    ...observePNPM(`${name}-after-observe`, after, serviceLog)]
  if (peerFixture) {
    const repeats = [...observePNPM(`${name}-before-repeat`, before, serviceLog),
      ...observePNPM(`${name}-after-repeat`, after, serviceLog)]
    const differed = repeats.some((pass, i) => pass.response_sha256 !== receipts[i].response_sha256)
    save(join(run, `${name}-receipt.json`), {
      recipe: argv, corpus_sha256: corpusSHA, before: sha(baseline), after: sha(replacement),
      disposition: 'held',
      reason: differed ? 'peer_detector_response_unstable' : 'peer_graph_qualification_pending',
      receipts, repeats,
    })
    return
  }
  const declaration = join(run, `${name}-declaration.json`)
  save(declaration, {
    schema: 'zazzles.audit.comparison-context/v1', kind: 'declaration',
    lineage: name, baseline_revision: parent, project_roots: ['.'],
    resolver: { executable: 'pnpm', version: '12.23.0' },
    runtime: [{ platform: 'linux-arm64', runtime: 'node 24.21.0' }],
    evidence_origin: { class: 'frozen_fixture', feed_fixture: 'native-node-fixture',
      feed_fixture_file: corpusPath, feed_fixture_sha256: corpusSHA, receipts },
  })
  const beforeBundle = capture(`${name}-before`, before, declaration, receipts, 0, '12.23.0')
  const afterBundle = capture(`${name}-after`, after, declaration, receipts, 2, '12.23.0')
  const compare = command(['audit', 'compare', '--before', beforeBundle, '--after', afterBundle, '--format', 'jsonl'], after)
  const [summary, ...rows] = compare.stdout.toString().trim().split('\n').map(line => JSON.parse(line))
  assert.equal(summary.binding.status, 'bound')
  const alpha = rows.filter(row => row.kind === 'advisory' && row.subject === 'nc-fixture-alpha')
  assert.equal(alpha.length, 1)
  assert.equal(alpha[0].precision, 'copy')
  assert.equal(alpha[0].outcome, 'cleared')
  assert.ok(alpha[0].match_basis.endsWith('+frozen_source'))
  const held = rows.filter(row => row.kind === 'advisory' && row.subject === 'nc-fixture-hold')
  assert.equal(held.length, 1)
  assert.equal(held[0].outcome, 'remaining')
  assert.equal(summary.counts.advisory_transitions.whole.new, 0)
  assert.equal(summary.counts.advisory_transitions.whole.inconclusive, 0)
  writeFileSync(join(run, `${name}-comparison.jsonl`), compare.stdout)
  save(join(run, `${name}-receipt.json`), {
    recipe: argv, corpus_sha256: corpusSHA, comparison_id: summary.comparison_id,
    before: sha(baseline), after: sha(replacement), cleared_row: alpha[0].id, residual_row: held[0].id,
  })
}

function verifyAppliedNPM(serviceLog) {
  const cwd = '/trial/input'
  const declaration = '/trial/declaration.json'
  const context = json(declaration)
  assert.equal(context.baseline_revision, parent)
  const manifest = readFileSync(join(cwd, 'package.json'))
  const lock = readFileSync(join(cwd, 'package-lock.json'))
  command(['npm', 'ci', '--ignore-scripts', '--no-audit', '--no-fund'], cwd)
  const installed = createRequire(join(cwd, 'package.json'))
  assert.equal(installed('nc-fixture-alpha/package.json').version, '1.0.1')
  assert.equal(installed('nc-fixture-hold/package.json').version, '1.0.0')
  assert.deepEqual(readFileSync(join(cwd, 'package.json')), manifest)
  assert.deepEqual(readFileSync(join(cwd, 'package-lock.json')), lock)

  // The approved phase re-audits the imported postimages. Compare each live
  // fixture response against the frozen pass receipts in the saved policy.
  const receipts = ['--include=dev', '--omit=dev'].map(scope => nativeAudit(cwd, [scope], serviceLog))
  for (const receipt of receipts) {
    assert.ok(context.evidence_origin.receipts.some(original =>
      original.response_sha256 === receipt.response_sha256 && original.fixture_sha256 === corpusSHA))
  }
  mkdirSync(join(cwd, '.git'))
  writeFileSync(join(cwd, '.git/HEAD'), parent + '\n')
  capture('installed-after', cwd, declaration, receipts, 0)
  save(join(run, 'behavior.json'), {
    install: 'passed', alpha: '1.0.1', dev: '1.0.0', lock_sha256: sha(lock),
  })
}

function checkDispatchInputs(cwd) {
  const npmrc = readFileSync(join(cwd, '.npmrc'), 'utf8').trim().split('\n')
  assert.deepEqual(npmrc.filter(line => line.startsWith('registry=')), ['registry=http://127.0.0.1:18765/'])
  assert.ok(npmrc.every(line => /^registry=http:\/\/127\.0\.0\.1:18765\/$|^min-release-age=[1-9][0-9]*$/.test(line)))
  const manifest = json(join(cwd, 'package.json'))
  assert.ok(Object.keys(manifest).every(key => ['name', 'version', 'private', 'dependencies', 'devDependencies'].includes(key)))
  const declarations = { ...manifest.dependencies, ...manifest.devDependencies }
  for (const [name, range] of Object.entries(declarations)) {
    assert.match(name, /^nc-fixture-[a-z0-9-]+$/)
    assert.match(range, /^[~^]?[0-9]+\.[0-9]+\.[0-9]+$/)
  }
  const lock = json(join(cwd, 'package-lock.json'))
  assert.ok([2, 3].includes(lock.lockfileVersion))
  for (const [location, installed] of Object.entries(lock.packages)) {
    if (location === '') continue
    assert.match(location, /^node_modules\/nc-fixture-[a-z0-9-]+$/)
    assert.match(installed.resolved, /^http:\/\/127\.0\.0\.1:18765\/nc-fixture-[a-z0-9-]+\/-\/nc-fixture-[a-z0-9.-]+\.tgz$/)
    assert.match(installed.integrity, /^sha512-[A-Za-z0-9+/]+=*$/)
    assert.ok(!installed.link && !installed.hasInstallScript)
  }
}

function matchesWriteSet(cwd, files, preimages, writable) {
  const names = readdirSync(cwd).sort()
  if (names.length !== files.length || names.some((name, index) => name !== files[index])) return false
  return files.every(file => {
    const path = join(cwd, file)
    return lstatSync(path).isFile() && (file === writable || readFileSync(path).equals(preimages[file]))
  })
}

function materializeNPM(serviceLog) {
  const cwd = '/trial/input'
  const job = JSON.parse(readFileSync(0))
  assert.ok(Number.isInteger(job.log_bytes) && job.log_bytes > 0 && job.log_bytes <= 1 << 20)
  const files = ['.npmrc', 'package-lock.json', 'package.json']
  const preimages = Object.fromEntries(files.map(file => [file, readFileSync(join(cwd, file))]))
  const frozen = ['npm-v2', 'npm-v3'].some(fixture =>
    files.every(file => preimages[file].equals(readFileSync(join(root, fixture, file)))))
  if (!frozen) return { exit: 0, unsupported: true }
  assert.equal(process.version, 'v24.21.0')
  assert.equal(sha(readFileSync('/opt/framework11/npm/bin/npm-cli.js')), job.tool_sha256)
  assert.equal(command(['npm', '--version'], cwd).stdout.toString().trim(), '12.2.0')
  const report = {}
  const terminalExits = Array.from({ length: 256 }, (_, index) => index)
  if (job.commands.observe) {
    const preview = join(run, 'preview')
    cpSync(cwd, preview, { recursive: true })
    const observed = command(job.commands.observe, preview, terminalExits, job.log_bytes)
    if (!matchesWriteSet(preview, files, preimages)) return { exit: observed.exit, write_rejected: 1 }
    assert.ok(observed.exit === 0 || observed.exit === 1)
    assert.equal(JSON.parse(observed.stdout).audit.auditReportVersion, 2)
    report.preview = { argv: job.commands.observe, exit: observed.exit, stdout_sha256: sha(observed.stdout) }
  }
  const changed = command(job.commands.materialize, cwd, terminalExits, job.log_bytes)
  report.exit = changed.exit
  const calls = job.commands.observe ? 2 : 1
  if (!matchesWriteSet(cwd, files, preimages, 'package-lock.json')) {
    return { ...report, write_rejected: calls }
  }
  if (changed.exit !== 0 && !(job.commands.observe && changed.exit === 1)) return report
  if (job.commands.observe) assert.equal(JSON.parse(changed.stdout).audit.auditReportVersion, 2)
  checkDispatchInputs(cwd)

  // Audit a private copy of the materialized inputs. The resolver's project
  // directory is exported separately so the host can check its entire diff.
  const project = join(run, 'audit-input')
  setup(project, cwd)
  const declaration = job.declaration
  assert.equal(declaration.baseline_revision, parent)
  assert.equal(declaration.evidence_origin.feed_fixture_sha256, corpusSHA)
  declaration.evidence_origin.feed_fixture_file = corpusPath
  const declarationFile = join(run, 'declaration.json')
  save(declarationFile, declaration)
  const receipts = ['--include=dev', '--omit=dev'].map(scope => nativeAudit(project, [scope], serviceLog, job.log_bytes))
  for (const receipt of receipts) {
    assert.ok(declaration.evidence_origin.receipts.some(saved =>
      saved.response_sha256 === receipt.response_sha256 && saved.fixture_sha256 === corpusSHA))
  }
  capture('after', project, declarationFile, receipts, 0, '12.2.0', job.log_bytes)
  return report
}

mkdirSync(run, { recursive: true })
if (!dispatch) {
  mkdirSync('/trial/home')
  mkdirSync('/trial/tmp')
  Object.assign(process.env, { HOME: '/trial/home', TMPDIR: '/trial/tmp' })
}
process.env.npm_config_fetch_retries = '0'
const serviceLog = join(run, 'registry.log')
const server = spawn('node', [join(root, 'registry.mjs'), join(root, 'registry')], {
  stdio: ['ignore', openSync(serviceLog, 'w'), 'inherit'],
})
try {
  let ready = false
  for (let attempt = 0; attempt < 30; attempt++) {
    try {
      ready = (await fetch('http://127.0.0.1:18765/nc-fixture-alpha')).ok
      if (ready) break
    } catch {
      await new Promise(resolve => setTimeout(resolve, 50))
    }
  }
  assert.ok(ready)
  if (dispatch) {
    process.stdout.write(JSON.stringify(materializeNPM(serviceLog)))
  } else if (verifyApplied) {
    verifyAppliedNPM(serviceLog)
  } else {
    for (const [version, route] of [[2, 'bulk'], [3, 'bulk'], [3, 'target']]) {
      await qualifyNPM(version, route, serviceLog)
    }
    assert.deepEqual(readFileSync(join(run, 'npm-v3-bulk-input-after/package-lock.json')),
      readFileSync(join(run, 'npm-v3-target-input-after/package-lock.json')))
    qualifyPNPM(serviceLog)
    qualifyPNPM(serviceLog, true)
  }
  if (!dispatch) {
    command(['tar', '-cf', join('/trial', 'evidence.tar'), '-C', '/trial', 'evidence'], run)
    process.stdout.write(readFileSync('/trial/evidence.tar'))
  }
} finally {
  server.kill()
}
