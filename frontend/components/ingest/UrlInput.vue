<script setup lang="ts">
// Premium URL paste input. Lives inside a card so it pops against the hero.
// Mobile-first: input + button stack, full-width touch targets.
//
// Behavior preserved: emits `analyze` with the trimmed URL; reads pending
// + error state from the ingest Pinia store.

const emit = defineEmits<{ (e: 'analyze', url: string): void }>()

const url = ref('')
const ingest = useIngestStore()
const inputRef = ref<HTMLInputElement | null>(null)

function submit() {
  const v = url.value.trim()
  if (!v) return
  emit('analyze', v)
}

async function pasteFromClipboard() {
  try {
    if (!navigator.clipboard?.readText) return
    const text = await navigator.clipboard.readText()
    if (text) {
      url.value = text.trim()
      inputRef.value?.focus()
    }
  } catch {
    // Permission denied or unsupported — silently ignore.
  }
}
</script>

<template>
  <div
    class="fy-card p-5 sm:p-6
           shadow-xl shadow-blue-100/50
           ring-1 ring-blue-50"
  >
    <form class="flex flex-col gap-4" @submit.prevent="submit">
      <div class="flex items-center gap-2">
        <span class="grid size-8 place-items-center rounded-lg bg-blue-50 text-blue-600">
          <svg viewBox="0 0 24 24" fill="none" class="size-4">
            <path d="M10 13a4 4 0 0 0 5.66 0l3-3a4 4 0 1 0-5.66-5.66l-1 1M14 11a4 4 0 0 0-5.66 0l-3 3a4 4 0 1 0 5.66 5.66l1-1" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/>
          </svg>
        </span>
        <label
          for="ingest-url"
          class="text-sm font-medium text-slate-700"
        >
          Paste a TeraBox URL
        </label>
      </div>

      <div class="flex flex-col gap-3 sm:flex-row sm:items-stretch">
        <div class="relative flex-1">
          <input
            id="ingest-url"
            ref="inputRef"
            v-model="url"
            type="url"
            required
            inputmode="url"
            autocapitalize="off"
            autocomplete="off"
            spellcheck="false"
            placeholder="https://1024terabox.com/s/…"
            class="fy-input pr-24 text-base sm:text-sm"
          >
          <button
            v-if="!url"
            type="button"
            class="absolute right-2 top-1/2 -translate-y-1/2
                   inline-flex items-center gap-1 rounded-lg
                   bg-white px-2.5 py-1.5 text-xs font-medium text-slate-600
                   border border-slate-200 hover:bg-slate-50 transition"
            @click="pasteFromClipboard"
          >
            <svg viewBox="0 0 24 24" fill="none" class="size-3.5">
              <rect x="8" y="2" width="8" height="4" rx="1" stroke="currentColor" stroke-width="1.6"/>
              <path d="M16 4h2a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h2" stroke="currentColor" stroke-width="1.6"/>
            </svg>
            Paste
          </button>
        </div>

        <button
          type="submit"
          :disabled="ingest.pending"
          class="fy-btn-primary !px-6 !py-3 sm:!py-2.5 sm:!text-sm
                 w-full sm:w-auto justify-center text-base"
        >
          <template v-if="ingest.pending">
            <svg viewBox="0 0 24 24" fill="none" class="size-4 animate-spin">
              <circle cx="12" cy="12" r="9" stroke="currentColor" stroke-width="3" opacity=".3"/>
              <path d="M21 12a9 9 0 0 0-9-9" stroke="currentColor" stroke-width="3" stroke-linecap="round"/>
            </svg>
            Analyzing…
          </template>
          <template v-else>
            Analyze
            <svg viewBox="0 0 24 24" fill="none" class="size-4">
              <path d="M5 12h14m-5-5 5 5-5 5" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
            </svg>
          </template>
        </button>
      </div>

      <p
        v-if="ingest.error"
        class="flex items-start gap-2 rounded-lg bg-rose-50 px-3 py-2 text-sm text-rose-700"
      >
        <svg viewBox="0 0 24 24" fill="none" class="size-4 shrink-0 mt-0.5">
          <circle cx="12" cy="12" r="9" stroke="currentColor" stroke-width="1.6"/>
          <path d="M12 8v5m0 3h.01" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"/>
        </svg>
        <span>{{ ingest.error }}</span>
      </p>
    </form>
  </div>
</template>
