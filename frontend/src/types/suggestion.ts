export interface SuggestionFestival {
  id: number
  name: string
  start_date: string
  end_date: string
  city: string
  website: string
}

export interface Suggestion {
  brewery?: boolean
  id: number
  festival_id: number | null
  name: string
  description: string
  start_date: string
  end_date: string
  city: string
  region: string
  latitude: number
  longitude: number
  image: string
  website: string
  source_url: string
  confidence: number
  status: 'pending' | 'approved' | 'rejected'
  created_at: string
  current?: SuggestionFestival
}

export type ReviewAction = 'approve' | 'reject'
