import { defineStore } from 'pinia'
import { ref } from 'vue'
import { api } from '../api/client'
import type { AuthUser } from '../api/types'

export const useAuthStore = defineStore('auth', () => {
  const user = ref<AuthUser | null>(null)
  const ready = ref(false)

  async function fetchMe() {
    try {
      const { data } = await api.get<AuthUser>('/auth/me')
      user.value = data
    } catch {
      user.value = null
    } finally {
      ready.value = true
    }
  }

  async function login(username: string, password: string) {
    const { data } = await api.post<AuthUser>('/auth/login', { username, password })
    user.value = data
    ready.value = true
    return data
  }

  async function updateDisplayName(displayName: string) {
    const { data } = await api.patch<AuthUser>('/auth/me', { display_name: displayName.trim() })
    user.value = data
    return data
  }

  async function changePassword(oldPassword: string, newPassword: string) {
    await api.patch('/auth/password', { old_password: oldPassword, new_password: newPassword })
  }

  async function logout() {
    try {
      await api.post('/auth/logout')
    } finally {
      user.value = null
    }
  }

  return { user, ready, fetchMe, login, logout, updateDisplayName, changePassword }
})
