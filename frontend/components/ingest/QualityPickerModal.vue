<script setup lang="ts">
// Quality selection modal. Mobile = bottom sheet, desktop = centered dialog.
// Props/emits unchanged: open, qualities, pending; emits update:open + save.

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
watch(() => props.open, (o) => {
  if (o) selected.value = props.qualities[0] || null
})

function close() { emit('update:open', false) }
function save() { if (selected.value) emit('save', selected.value) }
</script>

<template>
  <Transition
    enter-active-class="transition duration-200"
    enter-from-class="opacity-0"
    enter-to-class="opacity-100"
    leave-active-class="transition duration-150"
    leave-from-class="opacity-100"
    leave-to-class="opacity-0"
  >
    <div
      v-if="open"
      class="fixed inset-0 z-50 bg-slate-900/30 backdrop-blur-sm
             flex items-end sm:items-center justify-center p-0 sm:p-6"
      @click.self="close"
    >
      <div
        class="w-full sm:max-w-md fy-card
               rounded-t-2xl sm:rounded-2xl
               shadow-2xl shadow-slate-900/10
               p-5 sm:p-6"
      >
        <!-- Drag handle (mobile sheet affordance) -->
        <div class="sm:hidden mx-auto mb-3 h-1 w-10 rounded-full bg-slate-200" />

        <div class="flex items-start justify-between gap-3">
          <div>
            <h3 class="text-base font-semibold text-slate-900">
              Save quality
            </h3>
            <p class="mt-1 text-sm text-slate-500">
              Only the chosen quality is permanently stored in your library.
            </p>
          </div>
          <button
            type="button"
            class="grid size-8 place-items-center rounded-lg text-slate-500 hover:bg-slate-100"
            aria-label="Close"
            @click="close"
          >
            <svg viewBox="0 0 24 24" fill="none" class="size-4">
              <path d="M6 6l12 12M18 6 6 18" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
            </svg>
          </button>
        </div>

        <div class="mt-5 grid grid-cols-3 gap-2">
          <button
            v-for="q in qualities"
            :key="q.quality"
            type="button"
            class="rounded-xl border-2 px-3 py-3 text-sm font-semibold transition
                   focus:outline-none focus-visible:ring-4 focus-visible:ring-blue-100"
            :class="selected?.quality === q.quality
              ? 'border-blue-500 bg-blue-50 text-blue-700'
              : 'border-slate-200 bg-white text-slate-700 hover:border-slate-300'"
            @click="selected = q"
          >
            {{ q.quality }}
          </button>
        </div>

        <div class="mt-6 flex flex-col-reverse sm:flex-row sm:justify-end gap-2">
          <button
            type="button"
            class="fy-btn-secondary w-full sm:w-auto"
            @click="close"
          >
            Cancel
          </button>
          <button
            type="button"
            class="fy-btn-primary w-full sm:w-auto"
            :disabled="!selected || pending"
            @click="save"
          >
            <template v-if="pending">
              <svg viewBox="0 0 24 24" fill="none" class="size-4 animate-spin">
                <circle cx="12" cy="12" r="9" stroke="currentColor" stroke-width="3" opacity=".3"/>
                <path d="M21 12a9 9 0 0 0-9-9" stroke="currentColor" stroke-width="3" stroke-linecap="round"/>
              </svg>
              Queuing…
            </template>
            <template v-else>
              Save to library
            </template>
          </button>
        </div>
      </div>
    </div>
  </Transition>
</template>
