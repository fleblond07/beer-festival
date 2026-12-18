import { readFile } from 'node:fs/promises'
import { createServer } from 'node:http'
import { pathToFileURL } from 'node:url'
import sirv from 'sirv'
import { generate, parseFestivalId } from './renderer/generate.js'

const refreshMs = 15 * 60_000
const staleMs = 24 * 60 * 60_000

export async function createSite(api, origin) {
  const template = await readFile('dist/index.html', 'utf8')
  const assets = sirv('dist', { etag: true })
  let snapshot
  async function refresh() {
    // Replace the whole site only after all pages have rendered successfully.
    const next = await generate(template, origin, api)
    snapshot = { ...next, expires: Date.now() + staleMs }
  }
  const server = createServer((req, res) => {
    const send = (status, body, type = 'text/html') => {
      res.writeHead(status, {
        'Content-Type': type + '; charset=utf-8',
        'Cache-Control': 'no-cache',
      })
      res.end(body)
    }
    if (!['GET', 'HEAD'].includes(req.method)) {
      res.setHeader('Allow', 'GET, HEAD')
      return send(405, 'Method not allowed', 'text/plain')
    }
    const path = req.url.split('?', 1)[0]
    if (/^\/assets\/[\w.-]+$/.test(path) || path === '/logo-festival-biere.png') {
      return assets(req, res, () => send(404, 'Not found', 'text/plain'))
    }
    if (path === '/robots.txt')
      return send(
        200,
        'User-agent: *\nAllow: /\nSitemap: ' + origin + '/sitemap.xml\n',
        'text/plain'
      )
    if (path === '/login' || path === '/admin') {
      res.setHeader('X-Robots-Tag', 'noindex')
      return send(200, template)
    }
    if (!snapshot || snapshot.expires <= Date.now()) {
      res.setHeader('Retry-After', '60')
      return send(503, 'Site temporarily unavailable', 'text/plain')
    }
    if (path === '/sitemap.xml') return send(200, snapshot.sitemap, 'application/xml')
    if (snapshot.pages.has(path)) return send(200, snapshot.pages.get(path))
    const segment = /^\/festival\/([^/]+)\/?$/.exec(path)?.[1]
    const canonical = segment ? snapshot.paths.get(parseFestivalId(segment)) : undefined
    if (canonical) {
      const target = new URL(origin)
      target.pathname = canonical
      const query = req.url.indexOf('?')
      if (query >= 0) target.search = new URLSearchParams(req.url.slice(query + 1)).toString()
      if (target.origin !== origin || !target.pathname.startsWith('/festival/')) {
        return send(404, snapshot.notFound)
      }
      res.writeHead(301, { Location: target.pathname + target.search })
      return res.end()
    }
    send(404, snapshot.notFound)
  })
  return { server, refresh }
}

if (import.meta.url === pathToFileURL(process.argv[1]).href) {
  const origin = new URL(process.env.SITE_URL || 'https://festival-biere.fr').origin
  const api = new URL(process.env.API_URL || 'http://backend:1337').origin
  const { server, refresh } = await createSite(api, origin)
  server.listen(Number(process.env.PORT || 1338))
  async function regenerate() {
    let delay = refreshMs
    try {
      await refresh()
    } catch (error) {
      console.error('Static generation failed', error)
      delay = 60_000
    }
    setTimeout(regenerate, delay).unref()
  }
  await regenerate()
}
