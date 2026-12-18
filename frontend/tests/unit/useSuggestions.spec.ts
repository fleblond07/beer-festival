import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useSuggestions } from '@/composables/useSuggestions'
import { useAuth } from '@/services/auth'
import type { Suggestion } from '@/types'

const suggestion = (overrides: Partial<Suggestion> = {}): Suggestion => ({
  id: 1,
  festival_id: null,
  name: 'Brest Bière Fest',
  description: '',
  start_date: '2027-05-08',
  end_date: '2027-05-09',
  city: 'Brest',
  region: 'Bretagne',
  latitude: 48.4,
  longitude: -4.49,
  image: '',
  website: '',
  source_url: 'https://brest.fr/2027',
  confidence: 0.9,
  status: 'pending',
  created_at: '2026-12-04T03:30:00Z',
  ...overrides,
})

const respond = (status: number, body: unknown = {}) =>
  Promise.resolve({ ok: status >= 200 && status < 300, status, json: () => Promise.resolve(body) })

describe('useSuggestions', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
    useAuth().token.value = 'admin-token'
    useAuth().user.value = { id: '1', email: 'admin@example.com' }
  })

  it('fetches pending suggestions with the admin token', async () => {
    global.fetch = vi.fn(() => respond(200, [suggestion()])) as unknown as typeof fetch
    const { suggestions, fetchSuggestions, error } = useSuggestions()
    await fetchSuggestions()
    expect(suggestions.value).toHaveLength(1)
    expect(error.value).toBeNull()
    const [url, init] = vi.mocked(global.fetch).mock.calls[0]
    expect(String(url)).toContain('/api/suggestions?status=pending')
    expect(init?.headers).toEqual({ Authorization: 'Bearer admin-token' })
  })

  it('logs out when the session expired', async () => {
    global.fetch = vi.fn(() => respond(401)) as unknown as typeof fetch
    const { fetchSuggestions, error } = useSuggestions()
    await fetchSuggestions()
    expect(error.value).toMatch(/log in again/)
    expect(useAuth().isAuthenticated()).toBe(false)
  })

  it('removes approved suggestions and other pending dates for the same festival', async () => {
    global.fetch = vi.fn(() => respond(200, {})) as unknown as typeof fetch
    const { suggestions, review } = useSuggestions()
    suggestions.value = [
      suggestion({ id: 1, festival_id: 3 }),
      suggestion({ id: 2, festival_id: 3, start_date: '2027-09-18' }),
      suggestion({ id: 3 }),
    ]
    expect(await review(1, 'approve')).toBe(true)
    expect(suggestions.value.map(s => s.id)).toEqual([3])
    const [url, init] = vi.mocked(global.fetch).mock.calls[0]
    expect(String(url)).toContain('/api/suggestions/1/approve')
    expect(init?.method).toBe('POST')
  })

  it('drops a suggestion someone already reviewed but keeps it on server errors', async () => {
    const { suggestions, review, error } = useSuggestions()
    suggestions.value = [suggestion({ id: 1 }), suggestion({ id: 2 })]
    global.fetch = vi.fn(() => respond(409)) as unknown as typeof fetch
    expect(await review(1, 'reject')).toBe(true)
    global.fetch = vi.fn(() => respond(500)) as unknown as typeof fetch
    expect(await review(2, 'reject')).toBe(false)
    expect(suggestions.value.map(s => s.id)).toEqual([2])
    expect(error.value).toMatch(/reject/)
  })
})
