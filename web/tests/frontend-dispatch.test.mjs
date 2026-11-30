import assert from 'node:assert/strict'
import { spawn } from 'node:child_process'
import { once } from 'node:events'
import { readFile } from 'node:fs/promises'
import { createServer } from 'node:http'
import { createInterface } from 'node:readline'
import test from 'node:test'
import { fileURLToPath } from 'node:url'

const output = new URL('../.output/', import.meta.url)

test('production entry switches prerender + SSR at the original URL and keeps API and assets stable', { timeout: 30_000 }, async (t) => {
  let version = 'v1'
  let failSettings = false
  let lookups = 0
  let endStream
  const backend = createServer(async (req, res) => {
    if (req.url === '/site-settings') {
      lookups++
      res.writeHead(failSettings ? 503 : 200, { 'content-type': 'application/json' })
      res.end(JSON.stringify({ frontend_version: version }))
    } else if (req.url === '/probe?q=1') {
      let body = ''
      for await (const chunk of req) body += chunk
      res.writeHead(201, { 'set-cookie': ['first=1; HttpOnly', 'second=2; HttpOnly'] })
      res.end(`${req.method}:${req.headers.cookie}:${body}`)
    } else if (req.url === '/stream') {
      res.writeHead(200, { 'content-type': 'text/event-stream' })
      res.write('data: first\n\n')
      endStream = () => res.end('data: last\n\n')
    } else {
      res.writeHead(404).end()
    }
  })
  backend.listen(0, '127.0.0.1')
  await once(backend, 'listening')
  t.after(() => { backend.closeAllConnections(); backend.close() })

  const child = spawn(process.execPath, [fileURLToPath(new URL('server/index.mjs', output))], {
    env: { ...process.env, API_INTERNAL_URL: `http://127.0.0.1:${backend.address().port}`, NITRO_HOST: '127.0.0.1', NITRO_PORT: '0', NITRO_UNIX_SOCKET: '', NITRO_SSL_CERT: '', NITRO_SSL_KEY: '' },
    stdio: ['ignore', 'pipe', 'inherit'],
  })
  const exited = once(child, 'exit')
  t.after(async () => { child.kill('SIGKILL'); await exited })
  const [line] = await once(createInterface({ input: child.stdout }), 'line', { signal: AbortSignal.timeout(8000) })
  const port = /Listening on 127\.0\.0\.1:(\d+)/.exec(line)?.[1]
  assert.ok(port, line)
  const get = (path, init) => fetch(`http://127.0.0.1:${port}${path}`, { signal: AbortSignal.timeout(6000), ...init })
  const assets = []
  for (const value of ['v1', 'v2', 'v1']) {
    version = value
    const home = await get('/?campaign=test', { headers: { 'if-modified-since': 'Fri, 01 Jan 2100 00:00:00 GMT' } })
    assert.equal(home.status, 200)
    assert.match(home.headers.get('cache-control') ?? '', /no-store/)
    const html = await home.text()
    const publicPath = value === 'v1' ? 'v1/public/' : 'public/'
    assert.ok(html === await readFile(new URL(`${publicPath}index.html`, output), 'utf8'), `${value} home must equal its prerendered file`)
    const asset = new RegExp(`src="(/_nuxt/${value}/[^" ]+\\.js)"`).exec(html)?.[1]
    assert.ok(asset, `missing ${value} script`)
    assert.doesNotMatch(html, /\/_payload\.(json|js)/)
    assets.push(asset)
    const consolePage = await get('/console/logs?filter=test')
    assert.equal(consolePage.status, 200)
    assert.match(consolePage.headers.get('cache-control') ?? '', /no-store/)
    assert.match(await consolePage.text(), new RegExp(`src="/_nuxt/${value}/`))
  }
  const before = lookups
  for (const asset of new Set(assets)) {
    const js = await get(asset)
    assert.equal(js.status, 200)
    assert.match(js.headers.get('content-type'), /javascript/)
    await js.arrayBuffer()
  }
  for (const v of ['v1', 'v2']) {
    const icon = await get(`/_nuxt/${v}/site/favicon.svg`)
    assert.equal(icon.status, 200)
    assert.match(icon.headers.get('content-type'), /image\/svg/)
    const publicPath = v === 'v1' ? 'v1/public/' : 'public/'
    assert.equal(await icon.text(), await readFile(new URL(`${publicPath}favicon.svg`, output), 'utf8'))
  }
  const probe = await get('/api/probe?q=1', { method: 'POST', headers: { cookie: 'session=fake' }, body: 'posted' })
  assert.equal(probe.status, 201)
  assert.deepEqual(probe.headers.getSetCookie(), ['first=1; HttpOnly', 'second=2; HttpOnly'])
  assert.equal(await probe.text(), 'POST:session=fake:posted')
  const stream = await get('/api/stream')
  const reader = stream.body.getReader()
  assert.equal(new TextDecoder().decode((await reader.read()).value), 'data: first\n\n')
  endStream()
  assert.equal(new TextDecoder().decode((await reader.read()).value), 'data: last\n\n')
  assert.equal(lookups, before)

  for (const setting of [undefined, 'unsupported', 'backend failure']) {
    version = setting
    failSettings = setting === 'backend failure'
    assert.match(await (await get('/')).text(), /src="\/_nuxt\/v2\//)
  }
  child.kill('SIGTERM')
  const [code, signal] = await exited
  assert.deepEqual([code, signal], [0, null])
})
