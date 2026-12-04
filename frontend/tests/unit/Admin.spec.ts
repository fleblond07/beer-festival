import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { ref } from 'vue'
import Admin from '@/views/Admin.vue'
import { useSuggestions } from '@/composables/useSuggestions'
import type { Suggestion } from '@/types'

vi.mock('@/composables/useSuggestions')
const push = vi.fn()
vi.mock('vue-router', () => ({ useRouter: () => ({ push }) }))
vi.mock('@/services/auth', () => ({ useAuth: () => ({ isAuthenticated: () => true }) }))

const update: Suggestion = {
  id: 7,
  festival_id: 3,
  name: 'Chalon Festi Bière 2027',
  description: 'Festival',
  start_date: '2027-09-11',
  end_date: '2027-09-12',
  city: 'Chalon-sur-Saône',
  region: 'Bourgogne-Franche-Comté',
  latitude: 46.78,
  longitude: 4.85,
  image: '',
  website: 'javascript:alert(1)',
  source_url: 'https://chalon.fr/2027',
  confidence: 0.6,
  status: 'pending',
  created_at: '2026-12-04T03:30:00Z',
  current: {
    id: 3,
    name: 'Chalon Festi Bière',
    start_date: '2025-09-08',
    end_date: '2025-09-09',
    city: 'Chalon-sur-Saône',
    website: '',
  },
}

const setup = (suggestions: Suggestion[]) => {
  const review = vi.fn(() => Promise.resolve(true))
  const fetchSuggestions = vi.fn(() => Promise.resolve())
  vi.mocked(useSuggestions).mockReturnValue({
    suggestions: ref(suggestions),
    loading: ref(false),
    error: ref(null),
    fetchSuggestions,
    review,
  })
  return { wrapper: mount(Admin), review, fetchSuggestions }
}

describe('Admin review queue', () => {
  beforeEach(() => vi.clearAllMocks())

  it('shows the current and suggested dates for an update', async () => {
    const { wrapper, fetchSuggestions } = setup([update])
    await flushPromises()
    expect(fetchSuggestions).toHaveBeenCalled()
    expect(wrapper.find('[data-testid="suggestion-kind"]').text()).toBe('New dates')
    expect(wrapper.find('h2').text()).toBe('Chalon Festi Bière')
    const dates = wrapper.find('[data-testid="suggestion-dates"]').text()
    expect(dates).toContain('2025')
    expect(dates).toContain('2027')
    expect(wrapper.find('[data-testid="suggestion-source"]').attributes('href')).toBe(
      'https://chalon.fr/2027'
    )
    expect(wrapper.html()).not.toContain('javascript:')
    expect(wrapper.find('[data-testid="suggestion-confidence"]').text()).toBe('60% confident')
  })

  it('approves and rejects', async () => {
    const { wrapper, review } = setup([update])
    await wrapper.find('[data-testid="approve"]').trigger('click')
    await wrapper.find('[data-testid="reject"]').trigger('click')
    expect(review).toHaveBeenNthCalledWith(1, 7, 'approve')
    expect(review).toHaveBeenNthCalledWith(2, 7, 'reject')
  })

  it('shows an empty state', async () => {
    const { wrapper } = setup([])
    await flushPromises()
    expect(wrapper.find('[data-testid="no-suggestions"]').exists()).toBe(true)
    expect(push).not.toHaveBeenCalled()
  })
})
