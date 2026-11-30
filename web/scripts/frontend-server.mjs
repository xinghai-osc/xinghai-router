import { randomUUID } from 'node:crypto'
import { once } from 'node:events'
import { createServer, request } from 'node:http'
import { createServer as createSecureServer } from 'node:https'
import { isMainThread, parentPort, Worker, workerData } from 'node:worker_threads'

const privateHeader = 'x-nitro-worker-key'

async function startLegacyWorker() {
  const { listener } = await import('../v1/server/index.mjs')
  const server = createServer((req, res) => {
    if (req.headers[privateHeader] !== workerData.key) {
      res.writeHead(403).end()
      return
    }
    delete req.headers[privateHeader]
    listener(req, res)
  })
  server.listen(0, '127.0.0.1', () => parentPort.postMessage(server.address().port))
}

async function configuredVersion() {
  const base = process.env.API_INTERNAL_URL
  if (!base) return 'v2'
  try {
    const response = await fetch(`${base.replace(/\/+$/, '')}/site-settings`, {
      signal: AbortSignal.timeout(1500),
      redirect: 'error',
    })
    if (!response.ok) {
      await response.body?.cancel()
      return 'v2'
    }
    return (await response.json()).frontend_version === 'v1' ? 'v1' : 'v2'
  } catch {
    return 'v2'
  }
}

function serveLegacy(req, res, port, key) {
  const upstream = request({
    hostname: '127.0.0.1', port, path: req.url, method: req.method,
    headers: { ...req.headers, ...(req.socket.encrypted ? { 'x-forwarded-proto': 'https' } : {}), [privateHeader]: key },
  }, (reply) => {
    if (res.hasHeader('cache-control')) reply.headers['cache-control'] = res.getHeader('cache-control')
    res.writeHead(reply.statusCode, reply.headers)
    reply.on('error', () => res.destroy())
    reply.pipe(res)
  })
  res.once('close', () => upstream.destroy())
  upstream.on('error', () => {
    if (!res.headersSent) res.writeHead(502)
    res.end()
  })
  req.pipe(upstream)
}

async function startFrontend() {
  const { listener } = await import('./v2.mjs')
  const key = randomUUID()
  const worker = new Worker(new URL(import.meta.url), { workerData: { key } })
  const [legacyPort] = await once(worker, 'message')
  let draining = false
  worker.on('exit', () => { if (!draining) process.exit(1) })

  async function dispatch(req, res) {
    const path = req.url.split('?', 1)[0]
    if (path === '/api' || path.startsWith('/api/') || !['GET', 'HEAD'].includes(req.method)) {
      return listener(req, res)
    }
    const asset = /^\/_nuxt\/(v[12])\//.exec(path)
    const version = asset?.[1] ?? await configuredVersion()
    if (res.destroyed) return
    if (!asset) {
      delete req.headers['if-modified-since']
      res.setHeader('cache-control', 'private, no-store')
    }
    if (version === 'v1') return serveLegacy(req, res, legacyPort, key)
    return listener(req, res)
  }

  const { NITRO_SSL_CERT: cert, NITRO_SSL_KEY: tlsKey } = process.env
  const server = cert && tlsKey ? createSecureServer({ cert, key: tlsKey }, dispatch) : createServer(dispatch)
  const address = process.env.NITRO_UNIX_SOCKET || {
    host: process.env.NITRO_HOST || process.env.HOST,
    port: Number(process.env.NITRO_PORT || process.env.PORT || 3000),
  }
  server.listen(address, () => {
    const bound = server.address()
    console.info('Listening on', typeof bound === 'string' ? bound : `${bound.address}:${bound.port}`)
  })
  const close = () => {
    if (draining) return
    draining = true
    server.close(() => worker.terminate())
  }
  process.on('SIGINT', close)
  process.on('SIGTERM', close)
}

if (isMainThread) await startFrontend()
else await startLegacyWorker()
