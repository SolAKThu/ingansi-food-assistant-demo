import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { foodApi } from '@/api/food'
import type { ChatHistoryMessage, ChatResponse, LocationHint } from '@/types/api'

const HISTORY_KEY = 'jingansi_food_chat_history'
const MAX_HISTORY_MESSAGES = 12

function loadHistory(): ChatHistoryMessage[] {
  const raw = sessionStorage.getItem(HISTORY_KEY)
  if (!raw) return []
  try {
    const parsed = JSON.parse(raw) as ChatHistoryMessage[]
    return parsed.filter((item) => item.role === 'user' || item.role === 'assistant').slice(-MAX_HISTORY_MESSAGES)
  } catch {
    sessionStorage.removeItem(HISTORY_KEY)
    return []
  }
}

export const useChatStore = defineStore('chat', () => {
  const history = ref<ChatHistoryMessage[]>(loadHistory())
  const latest = ref<ChatResponse | null>(null)
  const loading = ref(false)
  const conversation = computed(() => history.value)

  function persist(): void {
    sessionStorage.setItem(HISTORY_KEY, JSON.stringify(history.value.slice(-MAX_HISTORY_MESSAGES)))
  }

  async function ask(message: string, locationHint?: LocationHint): Promise<ChatResponse> {
    loading.value = true
    const sanitized = message.trim()
    try {
      const response = await foodApi.sendMessage({
        message: sanitized,
        history: history.value.slice(-MAX_HISTORY_MESSAGES),
        ...(locationHint ? { location_hint: locationHint } : {}),
      })
      history.value = [...history.value, { role: 'user', content: sanitized }, { role: 'assistant', content: response.answer }].slice(
        -MAX_HISTORY_MESSAGES,
      )
      latest.value = response
      persist()
      return response
    } finally {
      loading.value = false
    }
  }

  function clear(): void {
    history.value = []
    latest.value = null
    sessionStorage.removeItem(HISTORY_KEY)
  }

  return { conversation, latest, loading, ask, clear }
})
