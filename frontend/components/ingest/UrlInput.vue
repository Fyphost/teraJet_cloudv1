<script setup lang="ts">
const emit = defineEmits<{ (e: 'analyze', url: string): void }>()
const url = ref('')
const ingest = useIngestStore()

function submit() {
  const v = url.value.trim()
  if (!v) return
  emit('analyze', v)
}
</script>

<template>
  <form
    class="bg-neutral-900 border border-neutral-800 rounded-2xl p-4 md:p-6 flex flex-col gap-3"
    @submit.prevent="submit"
  >
    <label class="text-sm text-neutral-400">Paste a TeraBox URL</label>
    <div class="flex flex-col md:flex-row gap-2">
      <input
        v-model="url"
        type="url"
        required
        placeholder="https://1024terabox.com/s/..."
        class="flex-1 bg-neutral-950 border border-neutral-800 rounded-lg px-3 py-2 text-sm
               focus:outline-none focus:border-brand-500"
      >
      <button
        type="submit"
        :disabled="ingest.pending"
        class="rounded-lg bg-brand-600 hover:bg-brand-500 disabled:opacity-60 px-4 py-2 text-sm font-medium"
      >
        {{ ingest.pending ? 'Analyzing…' : 'Analyze' }}
      </button>
    </div>
    <p v-if="ingest.error" class="text-sm text-red-400">{{ ingest.error }}</p>
  </form>
</template>
