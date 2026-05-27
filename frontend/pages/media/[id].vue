<script setup lang="ts">
// Saved-media playback page. Streams from local storage via /media/:id/stream
// which is range-aware MP4. (Once we segment saved files for HLS, this
// will switch to .m3u8 — the player handles both.)

const route = useRoute()
const { public: pub } = useRuntimeConfig()
const auth = useAuthStore()

const id = String(route.params.id)
const src = computed(() => `${pub.apiBase}/media/${encodeURIComponent(id)}/stream`)
const downloadUrl = computed(() => `${pub.apiBase}/media/${encodeURIComponent(id)}/download`)
</script>

<template>
  <div class="space-y-4 max-w-4xl mx-auto">
    <div v-if="!auth.isAuthenticated" class="text-sm text-neutral-400">
      Sign in to play saved media.
    </div>

    <template v-else>
      <HlsPlayer :src="src" autoplay />

      <div class="flex items-center justify-between">
        <div>
          <h1 class="text-base font-semibold">Saved media</h1>
          <p class="text-xs text-neutral-500">id: {{ id }}</p>
        </div>
        <a
          :href="downloadUrl"
          class="rounded-lg border border-neutral-800 hover:bg-neutral-900 px-3 py-2 text-sm"
        >
          Download
        </a>
      </div>
    </template>
  </div>
</template>
