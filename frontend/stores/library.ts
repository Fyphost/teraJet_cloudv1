// Library store: paginated grid of saved media + save-job tracking.
import { defineStore } from 'pinia'

export type SaveState = 'pending' | 'downloading' | 'ready' | 'failed'

export interface SavedItem {
  id: string
  media: { id: string; name: string; size_bytes: number }
  quality: string
  state: SaveState
  thumbnail_url: string
  completed_at?: string
  progress_pct?: number
}

interface State {
  items: SavedItem[]
  page: number
  pageSize: number
  total: number
  query: string
  pending: boolean
}

export const useLibraryStore = defineStore('library', {
  state: (): State => ({
    items: [],
    page: 1,
    pageSize: 24,
    total: 0,
    query: '',
    pending: false
  }),
  actions: {
    async fetch(reset = false) {
      const { call } = useApi()
      if (reset) {
        this.page = 1
        this.items = []
      }
      this.pending = true
      try {
        const data = await call<{ items: SavedItem[]; total: number }>(
          `/library?page=${this.page}&page_size=${this.pageSize}` +
            (this.query ? `&q=${encodeURIComponent(this.query)}` : '')
        )
        this.items = reset ? data.items : [...this.items, ...data.items]
        this.total = data.total
      } finally {
        this.pending = false
      }
    },
    async loadMore() {
      if (this.items.length >= this.total) return
      this.page += 1
      await this.fetch(false)
    },
    async save(mediaId: string, quality: string) {
      const { call } = useApi()
      return await call<{ saved: SavedItem }>('/library/save', {
        method: 'POST',
        body: { media_id: mediaId, quality }
      })
    },
    async remove(id: string) {
      const { call } = useApi()
      await call(`/library/${id}`, { method: 'DELETE' })
      this.items = this.items.filter(i => i.id !== id)
      this.total = Math.max(0, this.total - 1)
    }
  }
})
