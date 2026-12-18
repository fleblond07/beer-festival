import { describe, it, expect, beforeEach } from 'vitest'
import { nextTick, ref } from 'vue'
import { applyPageMeta, usePageMeta, type PageMeta } from '@/composables/usePageMeta'

const description = () =>
  document.head.querySelector<HTMLMetaElement>('meta[name="description"]')?.content
const robots = () => document.head.querySelector<HTMLMetaElement>('meta[name="robots"]')?.content
const canonical = () => document.head.querySelector<HTMLLinkElement>('link[rel="canonical"]')?.href

describe('usePageMeta', () => {
  beforeEach(() => {
    document.head.innerHTML = ''
    document.title = ''
  })

  it('sets the title, description and absolute canonical URL', () => {
    applyPageMeta({ title: 'Brasseries', description: 'Les brasseries', path: '/brasseries' })

    expect(document.title).toBe('Brasseries | Festivals de Bière')
    expect(description()).toBe('Les brasseries')
    expect(canonical()).toBe(new URL('/brasseries', window.location.origin).toString())
    expect(robots()).toBeUndefined()
  })

  it('updates existing tags instead of duplicating them', () => {
    applyPageMeta({ title: 'A', description: 'first', path: '/a' })
    applyPageMeta({ title: 'B', description: 'second', path: '/b' })

    expect(document.head.querySelectorAll('meta[name="description"]')).toHaveLength(1)
    expect(document.head.querySelectorAll('link[rel="canonical"]')).toHaveLength(1)
    expect(description()).toBe('second')
  })

  it('marks noindex pages and drops their canonical URL', () => {
    applyPageMeta({ title: 'Home', description: 'home', path: '/' })
    applyPageMeta({ title: 'Connexion', noindex: true })

    expect(robots()).toBe('noindex')
    expect(canonical()).toBeUndefined()
    expect(description()).toBeUndefined()
  })

  it('removes noindex when navigating back to an indexable page', () => {
    applyPageMeta({ title: 'Page introuvable', noindex: true })
    applyPageMeta({ title: 'Home', path: '/' })

    expect(robots()).toBeUndefined()
  })

  it('follows reactive values and ignores null', async () => {
    const meta = ref<PageMeta | null>(null)
    document.title = 'unchanged'

    usePageMeta(meta)
    await nextTick()
    expect(document.title).toBe('unchanged')

    meta.value = { title: 'Festival', path: '/festival/1-festival' }
    await nextTick()
    expect(document.title).toBe('Festival | Festivals de Bière')
  })
})
