// Ingest store: holds the most recently analysed URL + descriptor and the
// list of recently analysed items shown on the dashboard.
import { defineStore } from 'pinia'

export interface QualityOption {
  quality: string
  kind: 'hls' | 'mp4'
  stream_token: string
}

export interface MediaDescriptor {
  media: {
    id: string
    name: string
    size_bytes: number
    size_human: string
    mime?: string
    thumbnail_url: string
    default_quality: string
  }
  qualities: QualityOption[]
  download_token: string
}

interface State {
  current: MediaDescriptor | null
  recents: MediaDescriptor[]
  pending: boolean
  error: string | null
}

export const useIngestStore = defineStore('ingest', {
  state: (): State => ({
    current: null,
    recents: [],
    pending: false,
    error: null
  }),
  actions: {
    async analyse(url: string) {
      const { call } = useApi()
      this.pending = true
      this.error = null
      try {
        // The backend skeleton returns { ok, raw } today; once handlers
        // are filled in this'll match MediaDescriptor exactly.
        this.current = await call<MediaDescriptor>('/ingest', {
          method: 'POST',
          body: { url }
        })
        if (this.current) {
          this.recents = [this.current, ...this.recents.filter(r => r.media?.id !== this.current!.media.id)].slice(0, 12)
        }
      } catch (e: any) {
        this.error = e?.message || 'failed to analyse'
      } finally {
        this.pending = false
      }
    },
    clear() {
      this.current = null
      this.error = null
    }
  }
})
