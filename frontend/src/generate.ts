import { createSSRApp, h } from 'vue'
import { renderToString } from 'vue/server-renderer'
import App from './App.vue'
import { makeRouter } from './router'
import { initialData, type InitialData } from './initialData'
import { pageTags, pageTitle, type PageMeta } from './services/pageMeta'
import { festivalPath } from './services/festivalSeo'
import type { Brewery, Festival } from './types'

export { parseFestivalId } from './services/festivalSeo'

function scriptJSON(value: unknown) {
  return JSON.stringify(value).replaceAll('<', String.raw`\u003c`)
}

async function renderHead(meta: PageMeta, origin: string) {
  const { tags, url, items } = pageTags(meta, origin)
  const nodes = [
    h('title', pageTitle(meta)),
    ...tags.map(tag => h('meta', { ...tag, 'data-page': '' })),
    ...items.map(item =>
      h('script', { type: 'application/ld+json', 'data-page': '', innerHTML: scriptJSON(item) })
    ),
  ]
  if (url) nodes.push(h('link', { rel: 'canonical', href: url, 'data-page': '' }))
  return (await Promise.all(nodes.map(node => renderToString(node)))).join('\n')
}

async function renderPage(template: string, origin: string, path: string, data: InitialData) {
  const router = makeRouter()
  const app = createSSRApp(App)
    .provide(initialData, () => data)
    .use(router)
  await router.push(path)
  await router.isReady()
  const context: { meta?: PageMeta } = {}
  const body = await renderToString(app, context)
  if (!context.meta) throw new Error('Missing metadata for ' + path)
  const head = await renderHead(context.meta, origin)
  const seed = '<script id="initial-data" type="application/json">' + scriptJSON(data) + '</script>'
  const parts = { head, body, data: seed }
  return template.replace(
    /<!--page-(head|body|data)-->/g,
    (_, key: keyof typeof parts) => parts[key]
  )
}

async function rows<T>(api: string, path: string): Promise<T[]> {
  const response = await fetch(api + '/api/' + path, { signal: AbortSignal.timeout(10000) })
  if (!response.ok) throw new Error(path + ' returned ' + response.status)
  const result = await response.json()
  // Go encodes nil slices as null.
  if (result === null) return []
  if (!Array.isArray(result)) throw new Error('Invalid list for ' + path)
  return result
}

export async function generate(template: string, origin: string, api: string) {
  for (const key of ['head', 'body', 'data']) {
    if (!template.includes('<!--page-' + key + '-->'))
      throw new Error('Missing template slot ' + key)
  }
  const [festivals, breweries] = await Promise.all([
    rows<Festival>(api, 'festivals'),
    rows<Brewery>(api, 'breweries'),
  ])
  const pages = new Map<string, string>()
  const paths = new Map<number, string>()
  async function add(path: string, data: InitialData) {
    pages.set(path, await renderPage(template, origin, path, data))
  }
  await Promise.all([add('/', { festivals }), add('/brasseries', { breweries })])
  // Bound concurrent API traffic on the homelab.
  for (let i = 0; i < festivals.length; i += 4) {
    await Promise.all(
      festivals.slice(i, i + 4).map(async festival => {
        const path = festivalPath(festival)
        if (
          !Number.isSafeInteger(festival.id) ||
          !/^\/festival\/\d+(-[a-z0-9-]+)?$/.test(path) ||
          paths.has(festival.id)
        ) {
          throw new Error('Invalid or duplicate festival path')
        }
        paths.set(festival.id, path)
        const list =
          festival.breweryCount === 0
            ? []
            : await rows<Brewery>(api, 'festivals/' + festival.id + '/breweries')
        await add(path, { festival, breweries: list })
      })
    )
  }
  const sitemap =
    '<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">' +
    [...pages.keys()]
      .sort((a, b) => a.localeCompare(b))
      .map(path => '<url><loc>' + origin + path + '</loc></url>')
      .join('') +
    '</urlset>'
  const notFound = await renderPage(template, origin, '/404', { missing: true })
  return { pages, paths, sitemap, notFound }
}
