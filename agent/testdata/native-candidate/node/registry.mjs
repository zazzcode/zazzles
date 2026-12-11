import { createHash } from 'node:crypto'
import { readFileSync } from 'node:fs'
import { createServer } from 'node:http'
import { join } from 'node:path'
import { gunzipSync } from 'node:zlib'

const root = process.argv[2]
const digest = bytes => createHash('sha256').update(bytes).digest('hex')
const corpus = JSON.parse(readFileSync(join(root, 'corpus.json')))
const entries = new Map()
for (const [name, hash] of Object.entries(corpus)) {
  const bytes = readFileSync(join(root, name))
  if (digest(bytes) !== hash) throw new Error('frozen fixture digest mismatch')
  entries.set(name, bytes)
}
const advisories = JSON.parse(entries.get('advisories.json'))

function respond(req, res, status, bytes, requestBody = Buffer.alloc(0), type = 'application/json') {
  res.writeHead(status, { 'Content-Type': type })
  res.end(bytes)
  process.stdout.write(JSON.stringify({
    method: req.method, path: req.url, request_sha256: digest(requestBody),
    response_sha256: digest(bytes), status,
  }) + '\n')
}

createServer(async (req, res) => {
  const name = req.url.slice(1)
  if (req.method === 'GET') {
    const metadata = entries.get(name + '/metadata.json')
    if (metadata) return respond(req, res, 200, metadata)
    const archive = entries.get(name.replace('/-/', '/'))
    if (name.endsWith('.tgz') && archive) {
      return respond(req, res, 200, archive, Buffer.alloc(0), 'application/octet-stream')
    }
  }
  if (req.method === 'POST' && req.url === '/-/npm/v1/security/advisories/bulk') {
    const chunks = []
    let size = 0
    for await (const chunk of req) {
      size += chunk.length
      if (size > 65536) return respond(req, res, 413, Buffer.from('{}'))
      chunks.push(chunk)
    }
    const body = Buffer.concat(chunks)
    try {
      const decoded = req.headers['content-encoding'] === 'gzip'
        ? gunzipSync(body, { maxOutputLength: 65536 })
        : body
      const packages = JSON.parse(decoded)
      const result = {}
      for (const [name, versions] of Object.entries(packages).sort(([a], [b]) => a.localeCompare(b))) {
        if (!Object.hasOwn(advisories, name) || !Array.isArray(versions)) {
          return respond(req, res, 404, Buffer.from('{}'), body)
        }
        if (name === 'pnpm' && !versions.every(version => version === '12.23.0')) {
          return respond(req, res, 404, Buffer.from('{}'), body)
        }
        if (advisories[name] && versions.includes('1.0.0')) result[name] = [advisories[name]]
      }
      return respond(req, res, 200, Buffer.from(JSON.stringify(result)), body)
    } catch {
      return respond(req, res, 400, Buffer.from('{}'), body)
    }
  }
  respond(req, res, 404, Buffer.from('{}'))
}).listen(18765, '127.0.0.1')
