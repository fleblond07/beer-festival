import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { enableAutoUnmount, flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import dayjs from 'dayjs'
import { reactive } from 'vue'
import FestivalDetail from '@/views/FestivalDetail.vue'
import type { Festival } from '@/types'

enableAutoUnmount(afterEach)

const mockReplace = vi.fn()
const mockRoute = reactive({
  params: { id: '' },
  path: '',
  query: {},
  hash: '',
})

vi.mock('vue-router', () => ({
  useRoute: () => mockRoute,
  useRouter: () => ({ replace: mockReplace }),
}))

const day = (offset: number) => dayjs().add(offset, 'day').format('YYYY-MM-DD')

const pastFestival: Festival = {
  id: 7,
  name: 'Lille Bière Festival',
  slug: 'lille-biere-festival',
  description: 'Le rendez-vous des brasseurs du Nord.',
  startDate: day(-40),
  endDate: day(-38),
  city: 'Lille',
  region: 'Hauts-de-France',
  location: { latitude: 50.63, longitude: 3.06 },
}

const otherFestival: Festival = {
  ...pastFestival,
  id: 8,
  name: 'Brest Beer Fest',
  slug: 'brest-beer-fest',
  startDate: day(20),
  endDate: day(21),
  city: 'Brest',
  region: 'Bretagne',
}

const stubFetch = (festivals: Festival[] | null) => {
  global.fetch = vi.fn((input: string | URL | Request) => {
    if (String(input).endsWith('/breweries')) {
      return Promise.resolve({ ok: true, json: () => Promise.resolve([]) } as Response)
    }
    if (festivals === null) {
      return Promise.resolve({ ok: false, json: () => Promise.resolve({}) } as Response)
    }
    return Promise.resolve({ ok: true, json: () => Promise.resolve(festivals) } as Response)
  }) as typeof fetch
}

const mountAt = async (param: string) => {
  mockRoute.params.id = param
  mockRoute.path = `/festival/${param}`
  const wrapper = mount(FestivalDetail, {
    global: { stubs: { RouterLink: RouterLinkStub } },
  })
  await flushPromises()
  return wrapper
}

const metaContent = (name: string) =>
  document.head.querySelector<HTMLMetaElement>(`meta[name="${name}"]`)?.content

describe('FestivalDetail', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    document.head.innerHTML = ''
    document.title = ''
    stubFetch([pastFestival, otherFestival])
  })

  it('keeps showing a festival after it has ended', async () => {
    const wrapper = await mountAt('7-lille-biere-festival')

    expect(wrapper.find('[data-testid="festival-detail-name"]').text()).toBe(pastFestival.name)
    expect(wrapper.find('[data-testid="festival-detail-status"]').text()).toBe('Terminé')
    expect(metaContent('robots')).toBeUndefined()
  })

  it('requests breweries with the numeric festival id', async () => {
    await mountAt('7-lille-biere-festival')

    expect(global.fetch).toHaveBeenCalledWith(
      expect.stringMatching(/\/api\/festivals\/7\/breweries$/)
    )
  })

  it('sets the page title, description and canonical URL', async () => {
    await mountAt('7-lille-biere-festival')

    expect(document.title).toContain('Lille Bière Festival – Lille')
    expect(metaContent('description')).toMatch(
      /^Lille Bière Festival : festival de bière à Lille \(Hauts-de-France\), du /
    )
    expect(document.head.querySelector<HTMLLinkElement>('link[rel="canonical"]')?.href).toBe(
      new URL('/festival/7-lille-biere-festival', window.location.origin).toString()
    )
  })

  it('redirects a legacy numeric URL to the canonical slug URL', async () => {
    await mountAt('7')

    expect(mockReplace).toHaveBeenCalledWith({
      path: '/festival/7-lille-biere-festival',
      query: {},
      hash: '',
    })
  })

  it('does not redirect when the URL is already canonical', async () => {
    await mountAt('7-lille-biere-festival')

    expect(mockReplace).not.toHaveBeenCalled()
  })

  it('shows not found and noindex for an unknown festival', async () => {
    const wrapper = await mountAt('999-inconnu')

    expect(wrapper.find('[data-testid="festival-detail-not-found"]').exists()).toBe(true)
    expect(metaContent('robots')).toBe('noindex')
  })

  it('does not call the API for an invalid id', async () => {
    const wrapper = await mountAt('pas-un-id')

    expect(global.fetch).not.toHaveBeenCalled()
    expect(wrapper.find('[data-testid="festival-detail-not-found"]').exists()).toBe(true)
  })

  it('loads the new festival when the route param changes on the same view', async () => {
    const wrapper = await mountAt('7-lille-biere-festival')

    mockRoute.params.id = '8-brest-beer-fest'
    mockRoute.path = '/festival/8-brest-beer-fest'
    await flushPromises()

    expect(wrapper.find('[data-testid="festival-detail-name"]').text()).toBe('Brest Beer Fest')
    expect(global.fetch).toHaveBeenCalledWith(
      expect.stringMatching(/\/api\/festivals\/8\/breweries$/)
    )
    expect(document.title).toContain('Brest Beer Fest')
    const catalogCalls = vi
      .mocked(global.fetch)
      .mock.calls.filter(([url]) => String(url).endsWith('/festivals'))
    expect(catalogCalls).toHaveLength(1)
  })

  it('clears a previous noindex when the API fails', async () => {
    const robots = document.createElement('meta')
    robots.name = 'robots'
    robots.content = 'noindex'
    document.head.appendChild(robots)
    stubFetch(null)

    await mountAt('7-lille-biere-festival')

    expect(metaContent('robots')).toBeUndefined()
  })

  it('shows an error without noindex when the API fails', async () => {
    stubFetch(null)
    const wrapper = await mountAt('7-lille-biere-festival')

    expect(wrapper.find('[data-testid="festival-detail-error"]').exists()).toBe(true)
    expect(metaContent('robots')).toBeUndefined()
  })
})
