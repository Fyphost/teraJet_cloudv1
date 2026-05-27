<script setup lang="ts">
// Dashboard. Paste URL → analyze → preview/save.
const ingest = useIngestStore()
const router = useRouter()

async function onAnalyze(url: string) {
  await ingest.analyse(url)
  // Once handlers fill in the descriptor with stream tokens, jump to /stream/[token].
  // For now we show a flash of "raw" output so the skeleton feels alive.
  if (ingest.current?.qualities?.[0]?.stream_token) {
    router.push(`/stream/${ingest.current.qualities[0].stream_token}`)
  }
}
</script>

<template>
  <div class="space-y-8">
    <section class="max-w-3xl mx-auto">
      <h1 class="text-2xl md:text-3xl font-semibold tracking-tight mb-1">
        Stream from any TeraBox link
      </h1>
      <p class="text-sm text-neutral-400 mb-5">
        Paste a URL. We'll unlock it, give you a real player, and let you save the qualities you want.
      </p>
      <UrlInput @analyze="onAnalyze" />

      <pre
        v-if="ingest.current && !ingest.current.qualities"
        class="mt-4 text-xs text-neutral-400 bg-neutral-900 border border-neutral-800 rounded-lg p-3 overflow-x-auto"
      >{{ ingest.current }}</pre>
    </section>

    <MediaGrid v-if="ingest.recents.length" title="Recent">
      <MediaCard
        v-for="r in ingest.recents"
        :key="r.media.id"
        :to="`/stream/${r.qualities?.[0]?.stream_token || ''}`"
        :title="r.media.name"
        :subtitle="r.media.size_human"
        :thumbnail="r.media.thumbnail_url"
        :quality="r.media.default_quality"
      />
    </MediaGrid>
  </div>
</template>
