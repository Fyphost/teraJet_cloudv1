// Pinia auth store. Holds the in-memory access token and the current user.
// The refresh token lives in an httpOnly cookie set by the API.
import { defineStore } from 'pinia'

export interface User {
  id: string
  email: string
  display_name?: string
  avatar_url?: string
}

interface State {
  user: User | null
  accessToken: string | null
  expiresAt: number  // epoch ms
}

export const useAuthStore = defineStore('auth', {
  state: (): State => ({
    user: null,
    accessToken: null,
    expiresAt: 0
  }),
  getters: {
    isAuthenticated: (s) => !!s.accessToken && !!s.user,
    isAccessExpired: (s) => Date.now() >= s.expiresAt - 5_000 // 5s skew
  },
  actions: {
    set(user: User, accessToken: string, expiresInSec: number) {
      this.user = user
      this.accessToken = accessToken
      this.expiresAt = Date.now() + expiresInSec * 1000
    },
    clear() {
      this.user = null
      this.accessToken = null
      this.expiresAt = 0
    },
    /**
     * Hits /auth/refresh; on success, updates the access token in place.
     * Returns true on success, false otherwise.
     */
    async refresh(): Promise<boolean> {
      const { public: pub } = useRuntimeConfig()
      try {
        const data = await $fetch<{ access_token: string; expires_in: number; user?: User }>(
          '/auth/refresh',
          { baseURL: pub.apiBase, method: 'POST', credentials: 'include' }
        )
        this.accessToken = data.access_token
        this.expiresAt = Date.now() + data.expires_in * 1000
        if (data.user) this.user = data.user
        return true
      } catch {
        this.clear()
        return false
      }
    },
    async logout() {
      const { public: pub } = useRuntimeConfig()
      await $fetch('/auth/logout', {
        baseURL: pub.apiBase,
        method: 'POST',
        credentials: 'include'
      }).catch(() => {})
      this.clear()
    }
  }
})
