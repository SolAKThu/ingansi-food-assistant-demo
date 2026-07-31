import type { ImportJob } from '@/types/api'

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null
}

export function failedImportJobFromDetails(details: unknown): ImportJob | null {
  if (!isRecord(details) || typeof details.import_id !== 'string' || !details.import_id.trim()) return null
  const errorCount = typeof details.error_count === 'number' && Number.isFinite(details.error_count) ? details.error_count : 1
  return {
    id: details.import_id,
    status: 'failed',
    version_id: null,
    restaurant_rows_total: 0,
    restaurant_rows_imported: 0,
    review_summary_rows_total: 0,
    review_summary_rows_imported: 0,
    error_count: errorCount,
    completed_at: null,
  }
}
