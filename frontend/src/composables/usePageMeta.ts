import { toValue, watchEffect, type MaybeRefOrGetter } from 'vue'

export const SITE_NAME = 'Festivals de Bière'

export interface PageMeta {
  title: string
  description?: string
  path?: string
  noindex?: boolean
}

const upsertMeta = (name: string, content?: string) => {
  let element = document.head.querySelector<HTMLMetaElement>(`meta[name="${name}"]`)
  if (content === undefined) {
    element?.remove()
    return
  }
  if (!element) {
    element = document.createElement('meta')
    element.name = name
    document.head.appendChild(element)
  }
  element.content = content
}

const upsertCanonical = (path?: string) => {
  let element = document.head.querySelector<HTMLLinkElement>('link[rel="canonical"]')
  if (path === undefined) {
    element?.remove()
    return
  }
  if (!element) {
    element = document.createElement('link')
    element.rel = 'canonical'
    document.head.appendChild(element)
  }
  element.href = new URL(path, window.location.origin).toString()
}

export const applyPageMeta = (meta: PageMeta) => {
  document.title = `${meta.title} | ${SITE_NAME}`
  upsertMeta('description', meta.description)
  upsertMeta('robots', meta.noindex ? 'noindex' : undefined)
  upsertCanonical(meta.noindex ? undefined : meta.path)
}

export function usePageMeta(meta: MaybeRefOrGetter<PageMeta | null>) {
  watchEffect(() => {
    const value = toValue(meta)
    if (value) {
      applyPageMeta(value)
    }
  })
}
