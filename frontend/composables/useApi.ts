// useApi wraps $fetch with:
//   - the runtime apiBase prefix
//   - automatic Authorization header from the auth store
//   - one transparent retry on 401 by hitting /auth/refresh
//   - typed error envelopes
//
// Handlers stay simple:
//   const data = await api<MediaDescriptor>('/ingest', { method: 'POST', body: { url } })

import type { FetchOptions } from 'ofetch'

export interface ApiErrorBody {
  error: { code: string; message: string; details?: unknown }
}

export class ApiError extends Error {
  public code: string
  public status: number
  public details?: unknown
  constructor(status: number, body: ApiErrorBody | undefined, fallback: string) {
    super(body?.error?.message || fallback)
    this.status = status
    this.code = body?.error?.code || 'unknown'
    this.details = body?.error?.details
  }
}

export function useApi() {
  const { public: pub } = useRuntimeConfig()
  const auth = useAuthStore()

  async function call<T>(path: string, opts: FetchOptions = {}): Promise<T> {
    const headers: Record<string, string> = {
      ...(opts.headers as Record<string, string> | undefined)
    }
    if (auth.accessToken) {
      headers.Authorization = `Bearer ${auth.accessToken}`
    }
    try {
      return await $fetch<T>(path, {
        baseURL: pub.apiBase,
        credentials: 'include',
        ...opts,
        headers
      })
    } catch (err: any) {
      const status = err?.response?.status ?? 0
      // Single-shot refresh-and-retry on access expiry.
      if (status === 401 && auth.accessToken && path !== '/auth/refresh') {
        const refreshed = await auth.refresh().catch(() => false)
        if (refreshed) {
          headers.Authorization = `Bearer ${auth.accessToken}`
          return await $fetch<T>(path, {
            baseURL: pub.apiBase,
            credentials: 'include',
            ...opts,
            headers
          })
        }
      }
      throw new ApiError(status, err?.data as ApiErrorBody, err?.message || 'request failed')
    }
  }

  return { call }
}
