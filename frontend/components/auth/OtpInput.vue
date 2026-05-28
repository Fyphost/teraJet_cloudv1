<script setup lang="ts">
// 6-cell numeric input with iOS one-time-code autofill. Light theme.
const props = withDefaults(defineProps<{ length?: number }>(), { length: 6 })
const emit = defineEmits<{ (e: 'complete', code: string): void }>()

const value = ref('')
const inputEl = ref<HTMLInputElement | null>(null)

function onInput(e: Event) {
  const v = (e.target as HTMLInputElement).value.replace(/\D/g, '').slice(0, props.length)
  value.value = v
  if (v.length === props.length) emit('complete', v)
}

onMounted(() => inputEl.value?.focus())
</script>

<template>
  <div class="relative">
    <!-- Hidden real input — captures keyboard + OS OTP autofill. -->
    <input
      ref="inputEl"
      :value="value"
      inputmode="numeric"
      autocomplete="one-time-code"
      :maxlength="length"
      class="absolute inset-0 w-full h-full opacity-0 z-10 cursor-pointer"
      @input="onInput"
    >
    <div class="grid grid-cols-6 gap-2 pointer-events-none select-none">
      <div
        v-for="i in length"
        :key="i"
        class="aspect-[3/4] rounded-xl bg-slate-50 border-2 transition
               flex items-center justify-center
               text-2xl font-semibold text-slate-900"
        :class="i - 1 === value.length
          ? 'border-blue-500 bg-white ring-4 ring-blue-100'
          : value[i - 1]
            ? 'border-slate-200 bg-white'
            : 'border-slate-200'"
      >
        {{ value[i - 1] || '' }}
      </div>
    </div>
  </div>
</template>
