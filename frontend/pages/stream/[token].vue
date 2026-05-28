<script setup lang="ts">
// Upstream stream preview page. Player + actions (Save / Download).

const route = useRoute()
const router = useRouter()
const ingest = useIngestStore()
const lib = useLibraryStore()
const auth = useAuthStore()
const { streamMasterURL, downloadProxyURL } = useIngest()

const token = computed(() => String(route.params.token))
const masterURL = computed(() => streamMasterURL(token.value))

const showPicker = ref(false)
const saving = ref(false)

async function onSave(q: { quality: string }) {
  if (!auth.isAuthenticated) {
    router.push('/login')
    return
  }
  if (!ingest.current?.media?.id) return
  saving.value = true
  try {
    await lib.save(ingest.current.media.id, q.quality)
    showPicker.value = false
    router.push('/library')
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="space-y-5 max-w-4xl mx-auto">
    <HlsPlayer
      :src="masterURL"
      :poster="ingest.current?.media?.thumbnail_url"
      autoplay
    />

    <div class="fy-card p-5 sm:p-6 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <div class="min-w-0">
        <h1 class="text-base sm:text-lg font-semibold text-slate-900 truncate">
          {{ ingest.current?.media?.name || 'Streaming' }}
        </h1>
        <p class="mt-0.5 text-sm text-slate-500">
          {{ ingest.current?.media?.size_human || '—' }}
          <span v-if="ingest.current?.media?.default_quality" class="mx-1">·</span>
          <span v-if="ingest.current?.media?.default_quality">
            up to {{ ingest.current.media.default_quality }}
          </span>
        </p>
      </div>

      <div class="flex shrink-0 gap-2">
        <a
          v-if="ingest.current?.download_token"
          :href="downloadProxyURL(ingest.current.download_token)"
          class="fy-btn-secondary"
        >
          <svg viewBox="0 0 24 24" fill="none" class="size-4">
            <path d="M12 4v12m0 0 4-4m-4 4-4-4M4 20h16" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/>
          </svg>
          Download
        </a>
        <button
          type="button"
          class="fy-btn-primary"
          :disabled="!ingest.current?.qualities?.length"
          @click="showPicker = true"
        >
          <svg viewBox="0 0 24 24" fill="none" class="size-4">
            <path d="M19 21l-7-5-7 5V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2v16Z" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"/>
          </svg>
          Save
        </button>
      </div>
    </div>

    <QualityPickerModal
      v-model:open="showPicker"
      :qualities="ingest.current?.qualities || []"
      :pending="saving"
      @save="onSave"
    />
  </div>
</template>
