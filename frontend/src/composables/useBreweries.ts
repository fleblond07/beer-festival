import { ref } from 'vue'
import type { Brewery } from '@/types'

const API_URL = import.meta.env.VITE_API_URL

export function useBreweries() {
  const breweries = ref<Brewery[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)
  let latestRequest = 0

  const loadBreweries = async (url: string) => {
    const request = ++latestRequest
    loading.value = true
    error.value = null

    try {
      const response = await fetch(url)

      if (!response.ok) {
        throw new Error('Failed to fetch breweries')
      }

      const data = await response.json()
      if (request === latestRequest) {
        breweries.value = data
      }
    } catch (err) {
      if (request === latestRequest) {
        error.value = err instanceof Error ? err.message : 'An error occurred'
        breweries.value = []
      }
    } finally {
      if (request === latestRequest) {
        loading.value = false
      }
    }
  }

  const fetchBreweriesByFestival = async (festivalId: string) => {
    await loadBreweries(`${API_URL}/api/festivals/${festivalId}/breweries`)
  }

  const fetchBreweries = async () => {
    await loadBreweries(`${API_URL}/api/breweries`)
    return breweries
  }

  return {
    breweries,
    loading,
    error,
    fetchBreweries,
    fetchBreweriesByFestival,
  }
}
