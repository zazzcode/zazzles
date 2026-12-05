const assert = require('node:assert/strict')
const { test } = require('node:test')
const { reportRow } = require('../src/report.cjs')

test('renders a plain label and an eight-character row ID', () => {
  const row = reportRow("{ label: '\\u001b[32mRelease\\u001b[0m', range: '^1.2.3', }", ['--plain'])
  assert.equal(row.label, 'Release')
  assert.match(row.id, /^[\w-]{8}$/)
})

test('preserves spacing in the displayed range from the saved report', () => {
  const row = reportRow("{ label: 'Release', range: '>=1.2.3  <2.0.0' }", [])
  assert.equal(row.displayRange, '>=1.2.3  <2.0.0')
})
