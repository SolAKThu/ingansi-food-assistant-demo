import type { ApiErrorBody } from '@/types/api'

export interface SuccessEnvelope<T> {
  request_id: string
  data: T
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null
}

export function unwrapSuccessEnvelope<T>(payload: unknown): T {
  if (!isRecord(payload) || !('data' in payload)) {
    throw new Error('服务返回格式错误：缺少 data。')
  }
  return payload.data as T
}

export function parseErrorEnvelope(payload: unknown): ApiErrorBody | undefined {
  if (!isRecord(payload) || !isRecord(payload.error)) return undefined
  const code = payload.error.code
  const message = payload.error.message
  if (typeof code !== 'string' || typeof message !== 'string') return undefined

  const details = payload.error.details
  const requestId = payload.request_id
  return {
    error: {
      code,
      message,
      ...(Array.isArray(details) || isRecord(details)
        ? { details: details as ApiErrorBody['error']['details'] }
        : {}),
    },
    ...(typeof requestId === 'string' ? { request_id: requestId } : {}),
  }
}
