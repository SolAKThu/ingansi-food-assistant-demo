import { parseErrorEnvelope, unwrapSuccessEnvelope } from '@/api/envelope'
import type { ApiErrorBody } from '@/types/api'

const API_PREFIX = '/api/v1'

export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly details?: ApiErrorBody['error']['details']
  readonly requestId?: string

  constructor(status: number, body: ApiErrorBody | undefined) {
    super(body?.error.message || '请求失败，请稍后再试。')
    this.name = 'ApiError'
    this.status = status
    this.code = body?.error.code || 'UNKNOWN_ERROR'
    this.details = body?.error.details
    this.requestId = body?.request_id
  }
}

function tokenHeader(): Record<string, string> {
  const token = sessionStorage.getItem('food_admin_token')
  return token ? { Authorization: `Bearer ${token}` } : {}
}

async function parseError(response: Response): Promise<ApiErrorBody | undefined> {
  try {
    return parseErrorEnvelope(await response.json())
  } catch {
    return undefined
  }
}

export async function requestJson<T>(path: string, init: RequestInit = {}, authenticated = false): Promise<T> {
  const headers = new Headers(init.headers)
  headers.set('Accept', 'application/json')
  if (authenticated) {
    Object.entries(tokenHeader()).forEach(([key, value]) => headers.set(key, value))
  }
  const response = await fetch(`${API_PREFIX}${path}`, { ...init, headers })
  if (!response.ok) {
    throw new ApiError(response.status, await parseError(response))
  }
  return unwrapSuccessEnvelope<T>(await response.json())
}

export async function download(path: string): Promise<Blob> {
  const response = await fetch(`${API_PREFIX}${path}`, { headers: tokenHeader() })
  if (!response.ok) {
    throw new ApiError(response.status, await parseError(response))
  }
  return response.blob()
}
