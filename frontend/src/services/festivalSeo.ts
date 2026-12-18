import type { Festival } from '@/types'
import { formatDateRange, formatDateRangeProse } from './dateUtils'

const MAX_DESCRIPTION_LENGTH = 160

export const festivalPath = (festival: Pick<Festival, 'id' | 'slug'>): string =>
  festival.slug ? `/festival/${festival.id}-${festival.slug}` : `/festival/${festival.id}`

export const parseFestivalId = (param: string): number | null => {
  const match = /^(\d+)(?:-|$)/.exec(param)
  return match ? Number(match[1]) : null
}

export const truncateText = (text: string, maxLength: number): string => {
  const characters = Array.from(text)
  if (characters.length <= maxLength) {
    return text
  }
  const cut = characters.slice(0, maxLength - 1)
  const lastSpace = cut.lastIndexOf(' ')
  if (lastSpace > 0) cut.length = lastSpace
  while (cut.length && /[\s,.;:!?-]/.test(cut[cut.length - 1])) cut.pop()
  return `${cut.join('')}…`
}

export const festivalLocation = (festival: Pick<Festival, 'city' | 'region'>): string => {
  if (festival.city && festival.region) {
    return `${festival.city} (${festival.region})`
  }
  return festival.city || festival.region
}

export const festivalPageTitle = (festival: Festival): string =>
  [festival.name, festival.city, formatDateRange(festival.startDate, festival.endDate)]
    .filter(Boolean)
    .join(' – ')

export const festivalPageDescription = (festival: Festival): string => {
  const location = festivalLocation(festival)
  const where = location ? ` à ${location}` : ''
  const dates = formatDateRangeProse(festival.startDate, festival.endDate)
  const summary = `${festival.name} : festival de bière${where}, ${dates}.`
  const text = [summary, festival.description.trim()].filter(Boolean).join(' ')
  return truncateText(text, MAX_DESCRIPTION_LENGTH)
}
