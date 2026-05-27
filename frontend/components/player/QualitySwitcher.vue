<script setup lang="ts">
import type { HlsLevel } from '~/composables/useHls'

defineProps<{
  levels: HlsLevel[]
  current: number
}>()
const emit = defineEmits<{ (e: 'select', idx: number): void }>()

const open = ref(false)
function pick(i: number) {
  emit('select', i)
  open.value = false
}
</script>

<template>
  <div>
    <button
      class="rounded-md bg-black/60 hover:bg-black/80 text-xs font-medium px-2 py-1"
      @click="open = !open"
    >
      {{ current === -1 ? 'Auto' : levels[current]?.label || '—' }}
    </button>
    <ul
      v-if="open"
      class="absolute right-0 mt-1 w-28 rounded-md bg-neutral-900 border border-neutral-800 text-sm overflow-hidden"
    >
      <li>
        <button class="w-full px-3 py-2 text-left hover:bg-neutral-800" @click="pick(-1)">
          Auto
        </button>
      </li>
      <li v-for="lv in levels" :key="lv.index">
        <button
          class="w-full px-3 py-2 text-left hover:bg-neutral-800"
          :class="lv.index === current ? 'text-brand-400' : ''"
          @click="pick(lv.index)"
        >
          {{ lv.label }}
        </button>
      </li>
    </ul>
  </div>
</template>
