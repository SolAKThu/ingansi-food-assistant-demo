import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { foodApi } from '@/api/food'
import type { AdminInfo } from '@/types/api'

const TOKEN_KEY = 'food_admin_token'
const ADMIN_KEY = 'food_admin_profile'

function readAdmin(): AdminInfo | null {
  const raw = sessionStorage.getItem(ADMIN_KEY)
  if (!raw) return null
  try {
    return JSON.parse(raw) as AdminInfo
  } catch {
    sessionStorage.removeItem(ADMIN_KEY)
    return null
  }
}

export const useAuthStore = defineStore('auth', () => {
  const token = ref(sessionStorage.getItem(TOKEN_KEY) || '')
  const admin = ref<AdminInfo | null>(readAdmin())
  const submitting = ref(false)
  const isAuthenticated = computed(() => Boolean(token.value && admin.value))

  async function login(username: string, password: string): Promise<void> {
    submitting.value = true
    try {
      const response = await foodApi.login(username, password)
      token.value = response.access_token
      admin.value = response.admin
      sessionStorage.setItem(TOKEN_KEY, response.access_token)
      sessionStorage.setItem(ADMIN_KEY, JSON.stringify(response.admin))
    } finally {
      submitting.value = false
    }
  }

  function logout(): void {
    token.value = ''
    admin.value = null
    sessionStorage.removeItem(TOKEN_KEY)
    sessionStorage.removeItem(ADMIN_KEY)
  }

  return { token, admin, submitting, isAuthenticated, login, logout }
})
