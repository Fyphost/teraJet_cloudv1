<script setup lang="ts">
// Upstream stream preview page. The token in the URL is the master HLS
// stream token issued by /ingest. We pass it to <HlsPlayer> via the
// rewriter URL, and offer a Save button that opens the QualityPickerModal.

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
  <div class="space-y-4 max-w-4xl mx-auto">
    <HlsPlayer :src="masterURL" :poster="ingest.current?.media?.thumbnail_url" autoplay />

    <div class="flex items-start justify-between gap-3">
      <div class="min-w-0">
        <h1 class="truncate text-base font-semibold">
          {{ ingest.current?.media?.name || 'Streaming' }}
        </h1>
        <p class="text-xs text-neutral-500">
          {{ ingest.current?.media?.size_human || '—' }}
        </p>
      </div>
      <div class="flex shrink-0 gap-2">
        <a
          v-if="ingest.current?.download_token"
          :href="downloadProxyURL(ingest.current.download_token)"
          class="rounded-lg border border-neutral-800 hover:bg-neutral-900 px-3 py-2 text-sm"
        >
          Download
        </a>
        <button
          class="rounded-lg bg-brand-600 hover:bg-brand-500 px-4 py-2 text-sm font-medium"
          :disabled="!ingest.current?.qualities?.length"
          @click="showPicker = true"
        >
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
