import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useFestivals } from '@/composables/useFestivals'
import { useBreweries } from '@/composables/useBreweries'
import { usePageMeta } from '@/composables/usePageMeta'

import {
  festivalPageDescription,
  festivalPageTitle,
  festivalPath,
  parseFestivalId,
} from '@/services/festivalSeo'

export function useFestivalDetail() {
  const route = useRoute()
  const router = useRouter()
  const festivalId = computed(() => parseFestivalId(String(route.params.id ?? '')))

  const { festivals, error, fetchFestivals } = useFestivals()
  const {
    breweries,
    loading: breweriesLoading,
    error: breweriesError,
    fetchBreweriesByFestival,
  } = useBreweries()

  const ready = ref(false)

  const festival = computed(() => {
    if (festivalId.value === null) return undefined
    return festivals.value.find(f => f.id === festivalId.value)
  })

  usePageMeta(() => {
    if (!ready.value) return null
    if (error.value) return { title: 'Festival' }
    if (!festival.value) return { title: 'Festival introuvable', noindex: true }
    return {
      title: festivalPageTitle(festival.value),
      description: festivalPageDescription(festival.value),
      path: festivalPath(festival.value),
    }
  })

  // One catalog request per mounted view. Only the brewery list depends on the route.
  let catalog: Promise<void> | undefined
  watch(
    festivalId,
    async (id, _, onCleanup) => {
      let current = true
      onCleanup(() => {
        current = false
      })
      ready.value = false
      if (id !== null) {
        catalog ??= fetchFestivals()
        await Promise.all([catalog, fetchBreweriesByFestival(String(id))])
        if (!current) return
        if (error.value) catalog = undefined
      }
      ready.value = true
    },
    { immediate: true }
  )

  watch(
    [ready, () => route.path],
    () => {
      if (!ready.value || !festival.value || error.value) return
      const path = festivalPath(festival.value)
      if (route.path !== path) void router.replace({ path, query: route.query, hash: route.hash })
    },
    { immediate: true }
  )

  return { ready, festival, error, breweries, breweriesLoading, breweriesError }
}
