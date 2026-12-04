<template>
  <div class="min-h-screen bg-dark-bg text-white">
    <BreweryList :breweries="breweries" :loading="loading" />
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useBreweries } from '@/composables/useBreweries'
import { BreweryList } from '@/components/BreweryList'
import { usePageMeta } from '@/composables/usePageMeta'

const { breweries, loading, error, fetchBreweries } = useBreweries()

usePageMeta({
  title: 'Brasseries présentes dans les festivals de bière en France',
  description:
    'Les brasseries artisanales qui participent aux festivals de bière en France : villes, présentations et sites web.',
  path: '/brasseries',
})

onMounted(async () => {
  await fetchBreweries()
  if (error.value) {
    console.log(error.value)
  }
})
</script>
