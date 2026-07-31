export type ChatRole = 'user' | 'assistant'

export interface ChatHistoryMessage {
  role: ChatRole
  content: string
}

export interface LocationHint {
  latitude: number
  longitude: number
  label?: string
}

export interface Topic {
  topic: string
  mention_count: number
  summary: string
}

export interface RestaurantCard {
  id: number
  name: string
  aliases: string[]
  cuisine: string
  address: string
  distance_m: number | null
  avg_price: number | null
  rating: number
  review_count: number
  highlights: string[]
  cautions: string[]
}

export interface Evidence {
  restaurant_id: number
  restaurant_name: string
  positive_topics: Topic[]
  negative_topics: Topic[]
  neutral_topics: Topic[]
}

export interface DataVersion {
  id: number
  version_code: string
  display_name: string
  updated_at: string
  is_demo: boolean
  status?: 'active' | 'archived' | 'importing' | 'failed'
  restaurant_count?: number
  review_summary_count?: number
}

export interface ChatRequest {
  message: string
  history: ChatHistoryMessage[]
  location_hint?: LocationHint
}

export interface ChatResponse {
  answer: string
  recommendations: RestaurantCard[]
  evidence: Evidence[]
  data_version: DataVersion | null
  notices: string[]
  used_fallback: boolean
  request_id: string
}

export interface RestaurantDetail extends RestaurantCard {
  description: string
  positive_topics: Topic[]
  negative_topics: Topic[]
  neutral_topics: Topic[]
  data_version: DataVersion | null
  notices: string[]
}

export interface RestaurantQuery {
  q?: string
  cuisine?: string
  center?: 'jing_an_temple'
  lat?: number
  lng?: number
  radius_m?: number
  limit?: number
}

export interface PaginatedRestaurants {
  items: RestaurantCard[]
  total: number
  request_id?: string
}

export interface VersionRestaurantDetail extends RestaurantCard {
  description?: string
  positive_topics: Topic[]
  negative_topics: Topic[]
  neutral_topics: Topic[]
}

export interface PaginatedVersionRestaurants {
  items: VersionRestaurantDetail[]
  total: number
  request_id?: string
}

export interface AdminInfo {
  id: number
  username: string
  role: string
}

export interface LoginResponse {
  access_token: string
  token_type: 'Bearer'
  expires_in: number
  admin: AdminInfo
  request_id: string
}

export interface ImportJob {
  id: string
  status: 'queued' | 'processing' | 'completed' | 'failed'
  version_id: number | null
  restaurant_rows_total: number
  restaurant_rows_imported: number
  review_summary_rows_total: number
  review_summary_rows_imported: number
  error_count: number
  completed_at: string | null
}

export interface ImportResponse {
  job: ImportJob
  data_version: DataVersion
  request_id: string
}

export interface ImportErrorDetail {
  row?: number
  field?: string
  message: string
}

export interface ApiErrorBody {
  error: {
    code: string
    message: string
    details?: unknown
  }
  request_id?: string
}
