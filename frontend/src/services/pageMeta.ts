import { festivalPath } from './festivalSeo'
import { safeUrl } from './safeUrl'

import type { Brewery, Festival } from '@/types'

export const SITE_NAME = 'Festivals de Bière'

export interface PageMeta {
  title: string
  description?: string
  path?: string
  noindex?: boolean
  festival?: Festival
  festivals?: Festival[]
  breweries?: Brewery[]
}

export const pageTitle = (meta: PageMeta) => `${meta.title} | ${SITE_NAME}`

export function pageTags(meta: PageMeta, origin: string) {
  const url = meta.path && !meta.noindex ? new URL(meta.path, origin).href : undefined
  const image = safeUrl(meta.festival?.image, origin) ?? origin + '/logo-festival-biere.png'
  const tags: Record<string, string>[] = [
    { property: 'og:title', content: pageTitle(meta) },
    { property: 'og:site_name', content: SITE_NAME },
    { property: 'og:locale', content: 'fr_FR' },
    { property: 'og:type', content: meta.festival ? 'article' : 'website' },
    { property: 'og:image', content: image },
    { name: 'twitter:card', content: 'summary_large_image' },
  ]
  if (meta.description)
    tags.push(
      { name: 'description', content: meta.description },
      { property: 'og:description', content: meta.description }
    )
  if (url) tags.push({ property: 'og:url', content: url })
  if (meta.noindex) tags.push({ name: 'robots', content: 'noindex' })
  return { url, tags, items: structuredData(meta, origin, url, image) }
}

function structuredData(meta: PageMeta, origin: string, url: string | undefined, image: string) {
  if (!url) return []
  const f = meta.festival
  const context = { '@context': 'https://schema.org' }
  if (!f) {
    const entries =
      meta.festivals?.map(festival => ({
        name: festival.name,
        url: origin + festivalPath(festival),
      })) ??
      meta.breweries?.map(b => ({
        item: { '@type': 'Brewery', name: b.name, url: safeUrl(b.website) },
      })) ??
      []
    return [
      {
        ...context,
        '@type': meta.path === '/' ? 'WebSite' : 'CollectionPage',
        url,
        name: meta.title,
        description: meta.description,
      },
      {
        ...context,
        '@type': 'ItemList',
        itemListElement: entries.map((entry, i) => ({
          '@type': 'ListItem',
          position: i + 1,
          ...entry,
        })),
      },
    ]
  }
  return [
    {
      ...context,
      '@type': 'Festival',
      name: f.name,
      url,
      image,
      description: meta.description,
      startDate: f.startDate.slice(0, 10),
      endDate: f.endDate.slice(0, 10),
      location: {
        '@type': 'Place',
        name: f.city,
        address: {
          '@type': 'PostalAddress',
          addressLocality: f.city,
          addressRegion: f.region,
          addressCountry: 'FR',
        },
      },
    },
    {
      ...context,
      '@type': 'BreadcrumbList',
      itemListElement: [
        { '@type': 'ListItem', position: 1, name: SITE_NAME, item: origin + '/' },
        { '@type': 'ListItem', position: 2, name: f.name, item: url },
      ],
    },
  ]
}
