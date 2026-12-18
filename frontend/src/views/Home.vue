<template>
  <div>
    <NextFestival :festival="nextFestival" :loading="loading" data-testid="next-festival-section" />

    <FestivalMap
      v-if="mounted"
      :festivals="sortedFestivals"
      data-testid="festival-map-section"
      @popup-click="handlePopupClick"
    />

    <FestivalList
      :festivals="sortedFestivals"
      :loading="loading"
      data-testid="festival-list-section"
    />
  </div>
</template>

<script setup lang="ts">
import { onMounted, defineAsyncComponent, ref } from 'vue'
import { useRouter } from 'vue-router'
import { NextFestival } from '@/components/NextFestival'
import { useInitialData } from '@/initialData'
import { FestivalList } from '@/components/FestivalList'
import { useFestivals } from '@/composables/useFestivals'
import { usePageMeta } from '@/composables/usePageMeta'
import { festivalPath } from '@/services/festivalSeo'
import type { Festival } from '@/types'

const FestivalMap = defineAsyncComponent(() => import('@/components/FestivalMap/FestivalMap.vue'))
const mounted = ref(false)
const { festivals: initial } = useInitialData()
const { festivals, nextFestival, sortedFestivals, loading, fetchFestivals } = useFestivals()
if (initial) festivals.value = initial
const router = useRouter()

usePageMeta(() => ({
  festivals: sortedFestivals.value,
  title: 'Festivals de bière en France : agenda et carte',
  description:
    'Agenda des festivals de bière en France : dates, lieux et brasseries présentes. Trouvez le prochain festival de bière artisanale près de chez vous.',
  path: '/',
}))

onMounted(() => {
  mounted.value = true
  if (!initial) void fetchFestivals()
})

const handlePopupClick = (festival: Festival) => {
  router.push(festivalPath(festival))
}
</script>

<style scoped>
:deep(.highlight-festival) {
  animation: highlight 2s ease-in-out;
}

@keyframes highlight {
  0% {
    box-shadow: 0 0 0 0 rgba(0, 100, 110, 0.7);
    transform: scale(1);
  }
  50% {
    box-shadow: 0 0 20px 10px rgba(0, 100, 110, 0.5);
    transform: scale(1.02);
  }
  100% {
    box-shadow: 0 0 0 0 rgba(0, 100, 110, 0);
    transform: scale(1);
  }
}
</style>
