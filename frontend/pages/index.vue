<script setup lang="ts">
// Dashboard / home. Hero with the URL input prominent above the fold,
// trust strip, then a grid of recents.
//
// Behavior preserved: analyse() flow on the ingest store, navigation to
// /stream/[token] when a stream token is available.

const ingest = useIngestStore()
const router = useRouter()

async function onAnalyze(url: string) {
  await ingest.analyse(url)
  if (ingest.current?.qualities?.[0]?.stream_token) {
    router.push(`/stream/${ingest.current.qualities[0].stream_token}`)
  }
}

const trustItems = [
  { label: 'No ads',                icon: 'M5 13l4 4L19 7' },
  { label: 'No fake buttons',       icon: 'M12 9v4m0 4h.01M10.3 3.86a2 2 0 0 1 3.4 0l8.4 14.27A2 2 0 0 1 20.4 21H3.6a2 2 0 0 1-1.7-2.87L10.3 3.86Z' },
  { label: 'Mobile-first streaming',icon: 'M7 4h10a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2Zm5 14h.01' }
]
</script>

<template>
  <div class="space-y-12 sm:space-y-16">
    <!-- Hero -->
    <section
      class="-mx-4 sm:-mx-6 lg:-mx-10
             px-4 sm:px-6 lg:px-10
             pt-6 sm:pt-10 pb-12 sm:pb-16
             rounded-b-3xl
             fy-hero-bg
             border-b border-slate-200/70"
    >
      <div class="mx-auto max-w-3xl text-center">
        <span
          class="inline-flex items-center gap-2 rounded-full
                 bg-white/70 backdrop-blur
                 px-3 py-1 text-xs font-medium text-blue-700
                 ring-1 ring-blue-100 shadow-sm"
        >
          <svg viewBox="0 0 24 24" fill="none" class="size-3.5">
            <path d="M12 2v4m0 12v4M2 12h4m12 0h4M5 5l3 3m8 8 3 3M5 19l3-3m8-8 3-3" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"/>
          </svg>
          Premium cloud streaming
        </span>

        <h1
          class="mt-5 text-4xl sm:text-5xl lg:text-6xl
                 font-bold tracking-tight text-slate-900
                 [text-wrap:balance]"
        >
          Stream from any
          <span class="bg-gradient-to-r from-blue-600 to-cyan-500 bg-clip-text text-transparent">
            TeraBox link
          </span>
        </h1>

        <p class="mt-4 text-base sm:text-lg text-slate-600 max-w-xl mx-auto [text-wrap:balance]">
          Paste a URL — we'll unlock it, give you a real player, and let
          you save the qualities you want into your personal cloud library.
        </p>

        <div class="mt-8">
          <UrlInput @analyze="onAnalyze" />
        </div>

        <ul class="mt-6 flex flex-wrap items-center justify-center gap-x-6 gap-y-2 text-xs sm:text-sm text-slate-600">
          <li
            v-for="t in trustItems"
            :key="t.label"
            class="inline-flex items-center gap-1.5"
          >
            <svg viewBox="0 0 24 24" fill="none" class="size-4 text-blue-600">
              <path :d="t.icon" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/>
            </svg>
            {{ t.label }}
          </li>
        </ul>
      </div>
    </section>

    <!-- Recents -->
    <section v-if="ingest.recents.length">
      <header class="mb-4 flex items-end justify-between">
        <div>
          <h2 class="text-xl font-semibold tracking-tight text-slate-900">
            Recently analyzed
          </h2>
          <p class="text-sm text-slate-500">
            Quick access to media you've previewed in this session.
          </p>
        </div>
        <NuxtLink
          to="/library"
          class="hidden sm:fy-btn-secondary sm:inline-flex"
        >
          View library
        </NuxtLink>
      </header>

      <MediaGrid>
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
    </section>

    <!-- Empty state for newcomers -->
    <section v-else>
      <div class="fy-card p-8 sm:p-10 text-center">
        <span class="grid size-12 place-items-center mx-auto rounded-2xl bg-blue-50 text-blue-600">
          <svg viewBox="0 0 24 24" fill="none" class="size-6">
            <path d="M12 4v16m8-8H4" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"/>
          </svg>
        </span>
        <h3 class="mt-4 text-lg font-semibold text-slate-900">
          Nothing here yet
        </h3>
        <p class="mt-1 text-sm text-slate-500">
          Paste a TeraBox URL above to analyze and stream instantly.
          Saved media will appear in your library.
        </p>
      </div>
    </section>
  </div>
</template>
