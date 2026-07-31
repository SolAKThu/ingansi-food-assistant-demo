import { download, requestJson } from '@/api/http'
import type {
  ChatRequest,
  ChatResponse,
  DataVersion,
  ImportJob,
  ImportResponse,
  LoginResponse,
  PaginatedRestaurants,
  PaginatedVersionRestaurants,
  RestaurantDetail,
  RestaurantQuery,
} from '@/types/api'

function queryString(query: Record<string, string | number | undefined>): string {
  const params = new URLSearchParams()
  Object.entries(query).forEach(([key, value]) => {
    if (value !== undefined && value !== '') params.set(key, String(value))
  })
  const encoded = params.toString()
  return encoded ? `?${encoded}` : ''
}

export const foodApi = {
  sendMessage(payload: ChatRequest) {
    return requestJson<ChatResponse>('/chat/messages', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    })
  },

  listRestaurants(query: RestaurantQuery = {}) {
    return requestJson<PaginatedRestaurants>(`/restaurants${queryString(query)}`)
  },

  getRestaurant(id: number) {
    return requestJson<RestaurantDetail>(`/restaurants/${id}`)
  },

  login(username: string, password: string) {
    return requestJson<LoginResponse>('/admin/auth/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username, password }),
    })
  },

  createImport(versionCode: string, displayName: string, restaurantsFile: File, summariesFile: File) {
    const form = new FormData()
    form.append('version_code', versionCode)
    form.append('display_name', displayName)
    form.append('restaurants_file', restaurantsFile)
    form.append('review_summaries_file', summariesFile)
    return requestJson<ImportResponse>('/admin/imports', { method: 'POST', body: form }, true)
  },

  getImport(id: string) {
    return requestJson<ImportJob>(`/admin/imports/${id}`, {}, true)
  },

  downloadImportErrors(id: string) {
    return download(`/admin/imports/${id}/errors`)
  },

  listDataVersions(status?: DataVersion['status'], limit = 20) {
    return requestJson<{ items: DataVersion[]; total: number }>(`/admin/data-versions${queryString({ status, limit })}`, {}, true)
  },

  listVersionRestaurants(id: number, options: { q?: string; limit?: number; offset?: number } = {}) {
    return requestJson<PaginatedVersionRestaurants>(
      `/admin/data-versions/${id}/restaurants${queryString(options)}`,
      {},
      true,
    )
  },
}
