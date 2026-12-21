import test from 'node:test'
import assert from 'node:assert/strict'
import { createServer } from 'node:http'
import { once } from 'node:events'
import { JSDOM } from 'jsdom'
import { createSite } from '../../server.mjs'

async function listen(t, server) {
  server.listen(0, '127.0.0.1')
  await once(server, 'listening')
  t.after(() => server.close())
  return 'http://127.0.0.1:' + server.address().port
}

test('published Vue pages, redirects and recovery use one consistent snapshot', async t => {
  let count = 0
  let broken = false
  const festival = {
    id: 1,
    slug: 'biere',
    name: 'Bière',
    website: 'javascript:void(0)',
    description: 'Lille </script> & $&',
    city: 'Lille',
    region: 'Nord',
    startDate: '2020-06-01',
    endDate: '2020-06-02',
    location: { latitude: 50, longitude: 3 },
    breweryCount: 1,
  }
  const api = await listen(
    t,
    createServer((req, res) => {
      count++
      res.end(
        broken
          ? 'invalid'
          : JSON.stringify(
              req.url === '/api/festivals' ? [festival] : [{ id: 1, name: 'La brasserie' }]
            )
      )
    })
  )
  const { server, refresh } = await createSite(api, 'https://festival-biere.fr')
  const url = await listen(t, server)
  const get = path => fetch(url + path, { redirect: 'manual' })
  assert.equal((await get('/')).status, 503)
  await refresh()
  const requests = count
  const html = await (await get('/festival/1-biere')).text()
  assert.match(html, /Terminé/)
  assert.match(html, /La brasserie/)
  assert.match(html, /application\/ld\+json/)
  assert.match(html, /og:title/)
  assert.doesNotMatch(html, /href="javascript:/)
  assert.doesNotMatch(html, /Lille <\/script>/)
  assert.doesNotMatch(html, /<!--page-/)
  assert.equal((await get('/festival/1-old?x=1')).headers.get('location'), '/festival/1-biere?x=1')
  const redirect = await get('/festival/1?next=https%3A%2F%2Fexample.org&x=1&x=2')
  const target = new URL(redirect.headers.get('location'), url)
  assert.equal(redirect.status, 301)
  assert.equal(target.origin, url)
  assert.equal(target.pathname, '/festival/1-biere')
  assert.deepEqual(target.searchParams.getAll('x'), ['1', '2'])
  assert.equal(target.searchParams.get('next'), 'https://example.org')
  assert.equal((await get('/festival/999')).status, 404)
  assert.equal((await get('/admin')).headers.get('x-robots-tag'), 'noindex')
  assert.match(await (await get('/sitemap.xml')).text(), /festival\/1-biere/)
  assert.match(await (await get('/robots.txt')).text(), /sitemap.xml/)
  const breweries = await (await get('/brasseries')).text()
  assert.match(breweries, /La brasserie/)
  const menu = JSDOM.fragment(breweries).querySelector('header nav')
  assert.equal(menu.querySelector('a[href="/"]')?.textContent.trim(), 'Festivals')
  assert.equal(menu.querySelector('a[aria-current="page"]')?.textContent.trim(), 'Brasseries')
  assert.equal(count, requests)
  broken = true
  await assert.rejects(refresh)
  assert.equal(await (await get('/festival/1-biere')).text(), html)
  broken = false
  festival.name = 'Nouvelle édition'
  await refresh()
  assert.match(await (await get('/festival/1-biere')).text(), /Nouvelle édition/)
})
