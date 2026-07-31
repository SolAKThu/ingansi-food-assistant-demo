import assert from 'node:assert/strict'
import { parseErrorEnvelope, unwrapSuccessEnvelope } from '../src/api/envelope'
import { failedImportJobFromDetails } from '../src/api/import-job'
import type { ChatResponse } from '../src/types/api'

const chatEnvelope = JSON.parse(`{
  "request_id": "req-chat-001",
  "data": {
    "answer": "静安寺附近可优先考虑两家日料。",
    "recommendations": [{
      "id": 7,
      "name": "示例日料店",
      "aliases": ["示例店"],
      "cuisine": "日料",
      "address": "静安区示例路 1 号",
      "distance_m": 360,
      "avg_price": 188,
      "rating": 4.6,
      "review_count": 120,
      "highlights": ["刺身新鲜"],
      "cautions": ["晚高峰需等位"]
    }],
    "evidence": [{
      "restaurant_id": 7,
      "restaurant_name": "示例日料店",
      "positive_topics": [{"topic": "刺身新鲜", "mention_count": 52, "summary": "多次提及食材新鲜。"}],
      "negative_topics": [],
      "neutral_topics": []
    }],
    "data_version": {"id": 1, "version_code": "demo-v1", "display_name": "演示数据 V1", "updated_at": "2026-07-31T12:00:00Z", "is_demo": true},
    "notices": ["非实时演示数据。"],
    "used_fallback": false,
    "request_id": "req-chat-001"
  }
}`) as unknown

const chat = unwrapSuccessEnvelope<ChatResponse>(chatEnvelope)
assert.equal(chat.recommendations[0].distance_m, 360)
assert.equal(chat.recommendations[0].avg_price, 188)
assert.equal(chat.evidence[0].positive_topics[0].mention_count, 52)

const error = parseErrorEnvelope(JSON.parse(`{
  "request_id": "req-import-001",
  "error": {"code": "import_validation_failed", "message": "第 3 行坐标无效。", "details": [{"row": 3, "field": "latitude", "message": "超出范围"}]}
}`) as unknown)
assert.equal(error?.error.code, 'import_validation_failed')
assert.equal(error?.request_id, 'req-import-001')
assert.equal(Array.isArray(error?.error.details), true)

const failedImport = failedImportJobFromDetails({ import_id: 'a7f0d958-5d5e-4f8a-a66e-58ca20e55f5d', error_count: 3 })
assert.equal(failedImport?.id, 'a7f0d958-5d5e-4f8a-a66e-58ca20e55f5d')
assert.equal(failedImport?.status, 'failed')
assert.equal(failedImport?.error_count, 3)
assert.equal(failedImportJobFromDetails([{ import_id: 'not-an-object' }]), null)

assert.throws(() => unwrapSuccessEnvelope<ChatResponse>({ request_id: 'missing-data' }), /缺少 data/)
console.log('API envelope adapter checks passed')
