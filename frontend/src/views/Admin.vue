<template>
  <div class="min-h-[calc(100vh-300px)] flex items-center justify-center p-4">
    <div class="bg-dark-card rounded-lg shadow-xl p-8 max-w-md w-full border border-dark-lighter">
      <h1 class="text-3xl font-bold text-white mb-4 text-center">Admin Panel</h1>
      <p class="text-accent-cyan text-xl text-center" data-testid="admin-success-message">
        Success
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { usePageMeta } from '@/composables/usePageMeta'

usePageMeta({ title: 'Administration', noindex: true })
</script>
