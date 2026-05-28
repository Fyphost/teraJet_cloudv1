<script setup lang="ts">
// Saved-media playback. Streams from local storage via /media/:id/stream.

const route = useRoute()
const { public: pub } = useRuntimeConfig()
const auth = useAuthStore()

const id = String(route.params.id)
const src = computed(() => `${pub.apiBase}/media/${encodeURIComponent(id)}/stream`)
const downloadUrl = computed(() => `${pub.apiBase}/media/${encodeURIComponent(id)}/download`)
</script>

<template>
  <div class="space-y-6 max-w-4xl mx-auto">
    <div v-if="!auth.isAuthenticated" class="fy-card p-8 text-center">
      <p class="text-sm text-slate-500 mb-3">Sign in to play saved media.</p>
      <NuxtLink to="/login" class="fy-btn-primary">Sign in</NuxtLink>
    </div>

    <template v-else>
      <HlsPlayer :src="src" autoplay />

      <div class="fy-card p-5 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
        <div class="min-w-0">
          <h1 class="text-base font-semibold text-slate-900 truncate">
            Saved media
          </h1>
          <p class="text-xs text-slate-500 font-mono truncate">{{ id }}</p>
        </div>
        <a
          :href="downloadUrl"
          class="fy-btn-secondary self-start sm:self-auto"
        >
          <svg viewBox="0 0 24 24" fill="none" class="size-4">
            <path d="M12 4v12m0 0 4-4m-4 4-4-4M4 20h16" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/>
          </svg>
          Download
        </a>
      </div>
    </template>
  </div>
</template>
