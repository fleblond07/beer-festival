import { ref } from 'vue'
import { useAuth } from '@/services/auth'
import type { ReviewAction, Suggestion } from '@/types'

const API_URL = import.meta.env.VITE_API_URL

export class SessionExpiredError extends Error {
  constructor() {
    super('Session expired, please log in again')
  }
}

export function useSuggestions() {
  const { token, logout } = useAuth()
  const suggestions = ref<Suggestion[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  const authorized = async (path: string, method = 'GET') => {
    const response = await fetch(`${API_URL}${path}`, {
      method,
      headers: { Authorization: `Bearer ${token.value}` },
    })
    if (response.status === 401) {
      logout()
      throw new SessionExpiredError()
    }
    return response
  }

  const fetchSuggestions = async () => {
    loading.value = true
    error.value = null
    try {
      const response = await authorized('/api/suggestions?status=pending')
      if (!response.ok) {
        throw new Error('Failed to fetch suggestions')
      }
      suggestions.value = await response.json()
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'An error occurred'
      suggestions.value = []
    } finally {
      loading.value = false
    }
  }

  const review = async (id: number, action: ReviewAction) => {
    error.value = null
    try {
      const response = await authorized(`/api/suggestions/${id}/${action}`, 'POST')
      if (!response.ok && response.status !== 409 && response.status !== 404) {
        throw new Error(`Could not ${action} the suggestion`)
      }
      const reviewed = suggestions.value.find(s => s.id === id)
      suggestions.value = suggestions.value.filter(
        s =>
          s.id !== id &&
          !(
            action === 'approve' &&
            reviewed?.festival_id != null &&
            s.festival_id === reviewed.festival_id
          )
      )
      return true
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'An error occurred'
      return false
    }
  }

  return { suggestions, loading, error, fetchSuggestions, review }
}
