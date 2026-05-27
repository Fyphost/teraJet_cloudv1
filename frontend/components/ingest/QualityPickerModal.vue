<script setup lang="ts">
import type { QualityOption } from '~/stores/ingest'

const props = defineProps<{
  open: boolean
  qualities: QualityOption[]
  pending?: boolean
}>()
const emit = defineEmits<{
  (e: 'update:open', v: boolean): void
  (e: 'save', q: QualityOption): void
}>()

const selected = ref<QualityOption | null>(null)
watch(() => props.open, (o) => { if (o) selected.value = props.qualities[0] || null })

function close() { emit('update:open', false) }
function save() { if (selected.value) emit('save', selected.value) }
</script>

<template>
  <div v-if="open" class="fixed inset-0 z-50 bg-black/70 flex items-end md:items-center justify-center" @click.self="close">
    <div class="w-full md:max-w-md bg-neutral-900 border border-neutral-800 rounded-t-2xl md:rounded-2xl p-5">
      <h3 class="text-base font-semibold mb-1">Save quality</h3>
      <p class="text-sm text-neutral-400 mb-4">Only the chosen quality is permanently stored.</p>

      <div class="grid grid-cols-3 gap-2 mb-5">
        <button
          v-for="q in qualities"
          :key="q.quality"
          type="button"
          class="rounded-lg border px-3 py-3 text-sm"
          :class="selected?.quality === q.quality
            ? 'border-brand-500 bg-brand-500/10 text-white'
            : 'border-neutral-800 text-neutral-300 hover:border-neutral-700'"
          @click="selected = q"
        >
          {{ q.quality }}
        </button>
      </div>

      <div class="flex justify-end gap-2">
        <button class="px-3 py-2 text-sm rounded-lg hover:bg-neutral-800" @click="close">
          Cancel
        </button>
        <button
          class="px-4 py-2 text-sm rounded-lg bg-brand-600 hover:bg-brand-500 disabled:opacity-60"
          :disabled="!selected || pending"
          @click="save"
        >
          {{ pending ? 'Queuing…' : 'Save to library' }}
        </button>
      </div>
    </div>
  </div>
</template>
