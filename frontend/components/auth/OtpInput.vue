<script setup lang="ts">
// 6-cell numeric input with iOS one-time-code autofill.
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
    <!-- Hidden real input. Mobile keyboard, OTP autofill. -->
    <input
      ref="inputEl"
      :value="value"
      inputmode="numeric"
      autocomplete="one-time-code"
      :maxlength="length"
      class="absolute inset-0 w-full h-full opacity-0 z-10"
      @input="onInput"
    >
    <div class="grid grid-cols-6 gap-2 pointer-events-none select-none">
      <div
        v-for="i in length"
        :key="i"
        class="aspect-[3/4] rounded-lg border border-neutral-800 bg-neutral-900 flex items-center justify-center text-xl font-semibold"
        :class="i - 1 === value.length ? 'ring-2 ring-brand-500 border-transparent' : ''"
      >
        {{ value[i - 1] || '' }}
      </div>
    </div>
  </div>
</template>
