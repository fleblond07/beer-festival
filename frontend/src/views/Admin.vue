<template>
  <div class="min-h-[calc(100vh-300px)] p-4 max-w-4xl mx-auto">
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-3xl font-bold text-white">Suggested festivals</h1>
      <button
        class="text-sm text-accent-cyan hover:underline disabled:opacity-50"
        :disabled="loading"
        data-testid="refresh"
        @click="fetchSuggestions"
      >
        Refresh
      </button>
    </div>

    <p v-if="error" class="text-red-400 mb-4" data-testid="suggestions-error">{{ error }}</p>
    <p v-if="loading" class="text-gray-400">Loading…</p>
    <p v-else-if="suggestions.length === 0" class="text-gray-400" data-testid="no-suggestions">
      Nothing to review. The scraper will add suggestions after its next run.
    </p>

    <ul class="space-y-4">
      <li
        v-for="suggestion in suggestions"
        :key="suggestion.id"
        class="bg-dark-card rounded-lg p-5 border border-dark-lighter"
        data-testid="suggestion"
      >
        <div class="flex items-start justify-between gap-4">
          <div class="min-w-0">
            <span
              class="text-xs font-semibold uppercase px-2 py-0.5 rounded"
              :class="
                suggestion.festival_id
                  ? 'bg-accent-purple/20 text-accent-purple'
                  : 'bg-accent-cyan/20 text-accent-cyan'
              "
              data-testid="suggestion-kind"
            >
              {{
                suggestion.brewery
                  ? 'Brewery attendance'
                  : suggestion.festival_id
                    ? 'New dates'
                    : 'New festival'
              }}
            </span>
            <h2 class="text-xl font-semibold text-white mt-2">
              {{ suggestion.current?.name || suggestion.name }}
            </h2>
            <p v-if="suggestion.brewery" class="text-sm">
              {{ suggestion.name }} · Approval links the brewery or creates it if missing.
            </p>
            <p
              v-else-if="suggestion.current && suggestion.current.name !== suggestion.name"
              class="text-sm text-gray-400"
            >
              Found as “{{ suggestion.name }}”
            </p>
            <p class="text-gray-300 mt-1" data-testid="suggestion-dates">
              <template v-if="suggestion.current && !suggestion.brewery">
                <span class="line-through text-gray-500">
                  {{ formatDateRange(suggestion.current.start_date, suggestion.current.end_date) }}
                </span>
                →
              </template>
              <span class="text-white">
                {{ formatDateRange(suggestion.start_date, suggestion.end_date) }}
              </span>
            </p>
            <p class="text-gray-400 text-sm">
              {{ suggestion.city
              }}<template v-if="suggestion.region">, {{ suggestion.region }}</template>
            </p>
            <p v-if="suggestion.description" class="text-gray-400 text-sm mt-2">
              {{ suggestion.description }}
            </p>
            <p class="text-sm mt-2 space-x-3">
              <a
                v-if="safeUrl(suggestion.source_url)"
                :href="safeUrl(suggestion.source_url)"
                target="_blank"
                rel="noopener noreferrer"
                class="text-accent-cyan hover:underline"
                data-testid="suggestion-source"
              >
                Source
              </a>
              <a
                v-if="safeUrl(suggestion.website)"
                :href="safeUrl(suggestion.website)"
                target="_blank"
                rel="noopener noreferrer"
                class="text-accent-cyan hover:underline"
              >
                Website
              </a>
              <span
                class="text-gray-500"
                :class="{ 'text-yellow-400': suggestion.confidence < 0.75 }"
                data-testid="suggestion-confidence"
              >
                {{ Math.round(suggestion.confidence * 100) }}% confident
              </span>
            </p>
          </div>
          <div class="flex flex-col gap-2 shrink-0">
            <button
              class="bg-accent-cyan text-dark-bg font-semibold px-4 py-1.5 rounded disabled:opacity-50"
              :disabled="busy.has(suggestion.id)"
              data-testid="approve"
              @click="act(suggestion.id, 'approve')"
            >
              Approve
            </button>
            <button
              class="border border-dark-lighter text-gray-300 px-4 py-1.5 rounded hover:border-accent-pink hover:text-accent-pink disabled:opacity-50"
              :disabled="busy.has(suggestion.id)"
              data-testid="reject"
              @click="act(suggestion.id, 'reject')"
            >
              Reject
            </button>
          </div>
        </div>
      </li>
    </ul>
  </div>
</template>

<script setup lang="ts">
import { safeUrl } from '@/services/safeUrl'
import { usePageMeta } from '@/composables/usePageMeta'
import { onMounted, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useSuggestions } from '@/composables/useSuggestions'
import { formatDateRange } from '@/services/dateUtils'
import { useAuth } from '@/services/auth'
import type { ReviewAction } from '@/types'

usePageMeta({ title: 'Administration', noindex: true })

const router = useRouter()
const { isAuthenticated } = useAuth()
const { suggestions, loading, error, fetchSuggestions, review } = useSuggestions()
const busy = reactive(new Set<number>())

const leaveIfLoggedOut = () => {
  if (!isAuthenticated()) {
    router.push('/login')
  }
}

const act = async (id: number, action: ReviewAction) => {
  busy.add(id)
  await review(id, action)
  busy.delete(id)
  leaveIfLoggedOut()
}

onMounted(async () => {
  await fetchSuggestions()
  leaveIfLoggedOut()
})
</script>
