import { describe, it, expect } from 'vitest'
import {
  festivalLocation,
  festivalPageDescription,
  festivalPageTitle,
  festivalPath,
  parseFestivalId,
  truncateText,
} from '@/services/festivalSeo'
import type { Festival } from '@/types'

const createFestival = (overrides?: Partial<Festival>): Festival => ({
  id: 12,
  name: 'Lyon Beer Festival',
  slug: 'lyon-beer-festival',
  description: 'Trois jours de dégustation au cœur de Lyon.',
  startDate: '2027-05-12',
  endDate: '2027-05-14',
  city: 'Lyon',
  region: 'Auvergne-Rhône-Alpes',
  location: { latitude: 45.76, longitude: 4.83 },
  ...overrides,
})

describe('festivalSeo', () => {
  describe('festivalPath', () => {
    it('combines the id and the slug', () => {
      expect(festivalPath(createFestival())).toBe('/festival/12-lyon-beer-festival')
    })

    it('falls back to the id when the slug is empty', () => {
      expect(festivalPath(createFestival({ slug: '' }))).toBe('/festival/12')
    })
  })

  describe('parseFestivalId', () => {
    it('reads the id from a slugged path segment', () => {
      expect(parseFestivalId('12-lyon-beer-festival')).toBe(12)
    })

    it('reads a bare numeric id', () => {
      expect(parseFestivalId('12')).toBe(12)
    })

    it('rejects segments that do not start with an id', () => {
      expect(parseFestivalId('lyon-12')).toBeNull()
      expect(parseFestivalId('12abc')).toBeNull()
      expect(parseFestivalId('')).toBeNull()
    })
  })

  describe('truncateText', () => {
    it('keeps short text untouched', () => {
      expect(truncateText('Une bière', 20)).toBe('Une bière')
    })

    it('cuts on a word boundary and adds an ellipsis', () => {
      expect(truncateText('Une bière fraîche, une autre bière', 20)).toBe('Une bière fraîche…')
    })

    it('never exceeds the requested length', () => {
      expect(Array.from(truncateText('a'.repeat(300), 160))).toHaveLength(160)
    })
  })

  describe('festivalLocation', () => {
    it('joins city and region', () => {
      expect(festivalLocation({ city: 'Lyon', region: 'Auvergne-Rhône-Alpes' })).toBe(
        'Lyon (Auvergne-Rhône-Alpes)'
      )
    })

    it('uses whichever part is available', () => {
      expect(festivalLocation({ city: 'Lyon', region: '' })).toBe('Lyon')
      expect(festivalLocation({ city: '', region: 'Bretagne' })).toBe('Bretagne')
    })
  })

  describe('festivalPageTitle', () => {
    it('includes the name, the city and the dates', () => {
      expect(festivalPageTitle(createFestival())).toBe(
        'Lyon Beer Festival – Lyon – 12 - 14 mai 2027'
      )
    })

    it('skips a missing city', () => {
      expect(festivalPageTitle(createFestival({ city: '' }))).toBe(
        'Lyon Beer Festival – 12 - 14 mai 2027'
      )
    })
  })

  describe('festivalPageDescription', () => {
    it('starts with a factual summary followed by the description', () => {
      expect(festivalPageDescription(createFestival())).toBe(
        'Lyon Beer Festival : festival de bière à Lyon (Auvergne-Rhône-Alpes), du 12 au 14 mai 2027. Trois jours de dégustation au cœur de Lyon.'
      )
    })

    it('stays within 160 characters', () => {
      const description = 'Une très longue description. '.repeat(20)
      const result = festivalPageDescription(createFestival({ description }))
      expect(Array.from(result).length).toBeLessThanOrEqual(160)
      expect(result.endsWith('…')).toBe(true)
    })

    it('omits the location when it is unknown', () => {
      expect(
        festivalPageDescription(createFestival({ city: '', region: '', description: '' }))
      ).toBe('Lyon Beer Festival : festival de bière, du 12 au 14 mai 2027.')
    })
  })
})
