import { useSSRContext, toValue, watchEffect, type MaybeRefOrGetter } from 'vue'
import { pageTags, pageTitle, type PageMeta } from '@/services/pageMeta'
export { SITE_NAME, type PageMeta } from '@/services/pageMeta'

export function applyPageMeta(meta: PageMeta) {
  const origin = window.location.origin
  const { url, tags, items } = pageTags(meta, origin)
  document.title = pageTitle(meta)
  document.head
    .querySelectorAll(
      '[data-page],meta[name="robots"],meta[name="description"],link[rel="canonical"]'
    )
    .forEach(el => el.remove())
  const add = (name: string, attrs: Record<string, string>) => {
    const node = document.createElement(name)
    node.dataset.page = ''
    for (const [key, value] of Object.entries(attrs)) node.setAttribute(key, value)
    document.head.appendChild(node)
    return node
  }
  for (const tag of tags) add('meta', tag)
  if (url) add('link', { rel: 'canonical', href: url })
  for (const item of items)
    add('script', { type: 'application/ld+json' }).textContent = JSON.stringify(item)
}

export function usePageMeta(meta: MaybeRefOrGetter<PageMeta | null>) {
  if (typeof document === 'undefined') {
    const context = useSSRContext<{ meta: PageMeta | null }>()
    if (context) context.meta = toValue(meta)
    return
  }
  watchEffect(() => {
    const value = toValue(meta)
    if (value) {
      applyPageMeta(value)
    }
  })
}
