const ansiRegex = require('ansi-regex')
const json5 = require('json5')
const minimist = require('minimist')
const { nanoid } = require('nanoid')
const { Range } = require('semver')

function reportRow(configText, args) {
  const { label, range } = json5.parse(configText)
  const { plain } = minimist(args, { boolean: ['plain'] })
  return {
    id: nanoid(8),
    label: plain ? label.replace(ansiRegex(), '') : label,
    displayRange: new Range(range).raw,
  }
}

module.exports = { reportRow }
