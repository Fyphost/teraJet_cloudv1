// Convenience wrapper around the ingest store with derived helpers used
// by pages/index.vue and pages/stream/[token].vue.

export function useIngest() {
  const store = useIngestStore()
  const { public: pub } = useRuntimeConfig()

  function streamMasterURL(token: string) {
    return `${pub.apiBase}/stream/${encodeURIComponent(token)}/master.m3u8`
  }

  function downloadProxyURL(token: string) {
    return `${pub.apiBase}/ingest/download/${encodeURIComponent(token)}`
  }

  return { store, streamMasterURL, downloadProxyURL }
}
