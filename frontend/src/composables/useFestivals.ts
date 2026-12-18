import { ref, computed } from 'vue'
import type { Festival } from '@/types'
import { isFinished, isUpcoming } from '@/services/dateUtils'

const API_FESTIVAL_URL_PATH = `${import.meta.env.VITE_API_URL}/api/festivals`

export function useFestivals() {
  const festivals = ref<Festival[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  const fetchFestivals = async () => {
    loading.value = true
    error.value = null
    try {
      const response = await fetch(API_FESTIVAL_URL_PATH)
      if (!response.ok) {
        throw new Error('Failed to fetch festivals')
      }
      const data = await response.json()
      festivals.value = data
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'An error occurred'
    } finally {
      loading.value = false
    }
  }

  const sortedFestivals = computed(() =>
    festivals.value
      .filter(festival => !isFinished(festival.endDate))
      .sort(
        (a, b) =>
          Number(isUpcoming(b.startDate)) - Number(isUpcoming(a.startDate)) ||
          a.startDate.localeCompare(b.startDate)
      )
  )

  const nextFestival = computed(
    () => sortedFestivals.value.find(festival => isUpcoming(festival.startDate)) ?? null
  )

  const getFestivalsByRegion = (region: string): Festival[] => {
    return festivals.value.filter(festival => festival.region === region)
  }

  const getFestivalById = (id: number): Festival | undefined => {
    return festivals.value.find(festival => festival.id === id)
  }

  return {
    festivals,
    loading,
    error,
    fetchFestivals,
    nextFestival,
    sortedFestivals,
    getFestivalsByRegion,
    getFestivalById,
  }
}
