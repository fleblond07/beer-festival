<template>
  <div class="min-h-screen bg-dark-bg text-white flex justify-center items-center">
    <div class="text-center">
      <h1 class="text-2xl font-bold mb-4" data-testid="not-found-title">Page introuvable</h1>
      <router-link to="/" class="text-accent-cyan hover:text-accent-pink transition-colors">
        Retour à l'accueil
      </router-link>
    </div>
  </div>
</template>

<script setup lang="ts">
import { usePageMeta } from '@/composables/usePageMeta'

usePageMeta({ title: 'Page introuvable', noindex: true })
</script>
